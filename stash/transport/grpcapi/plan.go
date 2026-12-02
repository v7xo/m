package grpcapi

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clgrpc "rn.m.vo7.io/vo7io/m/gocl/grpc"
	"rn.m.vo7.io/vo7io/m/gocl/grpc/server/echo"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	"rn.m.vo7.io/vo7io/m/stash/model"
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

func (s *plan) Run(*grpcapi.PlanRunRequest, grpc.ServerStreamingServer[grpcapi.PlanRunEvent]) error {
	return errs.ErrNotImplemented
}

func (s *plan) BriefList(ctx context.Context, _ *grpcapi.PlanBriefListRequest) (*grpcapi.PlanBriefListResponse, error) {
	list, err := s.mngr.List(ctx, model.EntityFilter{}, nil)
	if err != nil {
		return nil, err
	}

	listPb, err := list.BriefProto()
	if err != nil {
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
