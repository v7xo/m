package grpcapi

import (
	"context"
	"fmt"
	"sync/atomic"

	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clgrpc "rn.m.vo7.io/vo7io/m/gocl/grpc"
	"rn.m.vo7.io/vo7io/m/gocl/grpc/server/echo"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

type (
	PlanService interface {
		clgrpc.ServiceDescGetter
		grpcapi.PlanServiceServer
	}

	plan struct {
		echo.Echo
		fopt.LogOpt

		mngr planmngr.PlanManager
	}
)

func (s *plan) Run(req *grpcapi.PlanRunRequest, stream grpc.ServerStreamingServer[grpcapi.PlanRunEvent]) error {
	runParams, err := req.To[planmngr.RunParams]()
	if err != nil {
		return err
	}

	if err = runParams.Validate(validation.DefaultValidator()); err != nil {
		return err
	}

	ctx := stream.Context()

	var (
		prog interface {
			progress.Progress[report.Detail]
			StopDelivery(wait bool)
		}
		sendErrS = &atomic.Pointer[error]{}
		runCtx   = contextext.AppGracefulEnd(ctx)
	)

	switch {
	case runParams.Progress:
		progStopDeliveryCtx, progStopDeliverySig := context.WithCancel(runCtx)

		defer progStopDeliverySig()

		prog, err = progress.Option[report.Detail]().
			StopDelivery(progStopDeliveryCtx).
			Receiver(
				func(d report.Detail) {
					if sendErrS.Load() != nil {
						return
					}

					e := &grpcapi.PlanRunEvent{}
					if mapErr := e.From(poly.Val(d)); mapErr != nil {
						s.Log().Warn(ctx).Err(mapErr).Send()

						return
					}

					if sendErr := stream.Send(e); sendErr != nil {
						s.Log().Err(ctx, fmt.Errorf("failed to send next response (plan run progress) into stream; %w", sendErr)).Send()

						sendErrS.Store(&sendErr)
						progStopDeliverySig()
					}
				}).
			Make()
		if err != nil {
			return err
		}
	}

	report := s.mngr.Run(runCtx, runParams, prog)

	if prog != nil {
		prog.StopDelivery(true)
	}

	if sendErr := sendErrS.Load(); sendErr != nil {
		return *sendErr
	}

	e := &grpcapi.PlanRunEvent{}
	if err := e.From(report); err != nil {
		return err
	}

	return stream.Send(e)
}

func (s *plan) BriefList(ctx context.Context, _ *grpcapi.PlanBriefListRequest) (*grpcapi.PlanBriefListResponse, error) {
	list, err := s.mngr.List(ctx, model.EntityFilter{}, nil)
	if err != nil {
		return nil, err
	}

	var listPb grpcapi.PlanBriefList

	if err = listPb.From(list); err != nil {
		return nil, err
	}

	return &grpcapi.PlanBriefListResponse{Items: listPb}, nil
}

func (s *plan) GRPCServiceDesc() (*grpc.ServiceDesc, error) {
	return &grpcapi.PlanService_ServiceDesc, nil
}

func NewPlanService(opts ...PlanServiceOptionFn) (_ PlanService, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[plan](), err)
		}
	}()

	impl := &plan{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.mngr == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.mngr))
	}

	return impl, nil
}

type PlanServiceOptionFn func(*plan) error

func (o PlanServiceOptionFn) Log(val logext.Logger) PlanServiceOptionFn {
	return fopt.WithLogScope(o, val, PlanServiceLogScope)
}

func (o PlanServiceOptionFn) Manager(val planmngr.PlanManager) PlanServiceOptionFn {
	return fopt.Chain(o, func(t *plan) { t.mngr = val })
}

func PlanOption() PlanServiceOptionFn { return fopt.Nop[plan] }
