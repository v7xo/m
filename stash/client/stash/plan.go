package stash

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	"rn.m.vo7.io/vo7io/m/gocl/grpc/streamer"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

type (
	PlanClient interface {
		BriefList(context.Context) (model.PlanBriefList, error)
		Run(context.Context, planmngr.RunParams, progress.Progress[report.Detail]) (report.PlanRun, error)
	}

	plan struct {
		fopt.LogOpt

		wire clclient.Factory[grpcapi.PlanServiceClient]
	}
)

func (s *plan) Run(ctx context.Context, params planmngr.RunParams, prog progress.Progress[report.Detail]) (_ report.PlanRun, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to call a remote party to run a plan; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	client, clientConnCloser, err := s.wire.New()
	if err != nil {
		return report.PlanRun{}, err
	}

	req := &grpcapi.PlanRunRequest{}
	if err = req.From(params); err != nil {
		return report.PlanRun{}, err
	}

	handler, err := streamer.
		ClientRecv[grpcapi.PlanRunEvent]().
		StreamFn(
			func(ctx context.Context) (grpc.ServerStreamingClient[grpcapi.PlanRunEvent], error) {
				return client.Run(ctx, req)
			}).
		OnCompleted(clientConnCloser).
		Make()
	if err != nil {
		return report.PlanRun{}, err
	}

	var ret *report.PlanRun

	for k, r := range handler.Iter(ctx) {
		if k.Err != nil {
			return report.PlanRun{}, k.Err
		}

		det, ok, detErr := r.To[poly.Of[report.Detail]]()
		if detErr != nil {
			s.Log().Warn(ctx).Err(detErr).Send()

			continue
		} else if ok {
			if prog != nil {
				prog.Report(det.Val)
			}

			continue
		}

		rep, ok, repErr := r.To[report.PlanRun]()
		if repErr != nil {
			s.Log().Warn(ctx).Err(repErr).Send()

			continue
		} else if ok {
			ret = &rep
		}
	}

	if ret == nil {
		return report.PlanRun{}, errors.New("no plan run report was received")
	}

	return *ret, nil
}

func (s *plan) BriefList(ctx context.Context) (_ model.PlanBriefList, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to call a remote party to list plans; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	client, connCloser, err := s.wire.New()
	if err != nil {
		return nil, err
	}

	defer connCloser()

	pb, err := client.BriefList(ctx, &grpcapi.PlanBriefListRequest{})
	if err != nil {
		return nil, err
	}

	var list model.PlanBriefList

	if err = grpcapi.PlanBriefList(pb.GetItems()).To(&list); err != nil {
		return nil, err
	}

	return list, nil
}

func NewPlanClient(opts ...PlanClientOptionFn) (_ PlanClient, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[plan](), err)
		}
	}()

	impl := &plan{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.wire == nil {
		return nil, fmt.Errorf("no client '%s' specified", typestring.TypeStringForExpr(impl.wire))
	}

	return impl, nil
}

type PlanClientOptionFn func(*plan) error

func (o PlanClientOptionFn) Log(val logext.Logger) PlanClientOptionFn {
	return fopt.WithLogScope(o, val, PlanClientLogScope)
}

func (o PlanClientOptionFn) Wire(val clclient.Factory[grpcapi.PlanServiceClient]) PlanClientOptionFn {
	return fopt.Chain(o, func(t *plan) { t.wire = val })
}

func PlanClientOption() PlanClientOptionFn { return fopt.Nop[plan] }
