package stash

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type (
	PlanClient interface {
		BriefList(context.Context) (model.PlanBriefList, error)
	}

	plan struct {
		fopt.LogOpt

		wire clclient.Factory[grpcapi.PlanServiceClient]
	}
)

func (s *plan) BriefList(ctx context.Context) (model.PlanBriefList, error) {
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

	if err = list.FromProto(pb.GetItems()); err != nil {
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
