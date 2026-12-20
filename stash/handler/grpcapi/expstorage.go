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
)

type (
	ExportedStorageService interface {
		clgrpc.ServiceDescGetter
		grpcapi.ExportedStorageServiceServer
	}

	expstorage struct {
		echo.Echo
		fopt.LogOpt
	}
)

func (*expstorage) ExportedStorageList(context.Context, *grpcapi.ExportedStorageListRequest) (*grpcapi.ExportedStorageListResponse, error) {
	return nil, errs.ErrNotImplemented
}

func (*expstorage) ExportedStorageOpen(context.Context, *grpcapi.ExportedStorageOpenRequest) (*grpcapi.ExportedStorageOpenResponse, error) {
	return nil, errs.ErrNotImplemented
}

func (*expstorage) ExportedStorageClose(context.Context, *grpcapi.ExportedStorageCloseRequest) (*grpcapi.ExportedStorageCloseResponse, error) {
	return nil, errs.ErrNotImplemented
}

func (s *expstorage) GRPCServiceDesc() (*grpc.ServiceDesc, error) {
	return &grpcapi.ExportedStorageService_ServiceDesc, nil
}

func NewExportedStorageService(opts ...ExportedStorageServiceOptionFn) (_ ExportedStorageService, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[expstorage](), err)
		}
	}()

	impl := &expstorage{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	return impl, nil
}

type ExportedStorageServiceOptionFn func(*expstorage) error

func (o ExportedStorageServiceOptionFn) Log(val logext.Logger) ExportedStorageServiceOptionFn {
	return fopt.WithLogScope(o, val, ExportedStorageServiceLogScope)
}

func ExportedStorageOption() ExportedStorageServiceOptionFn { return fopt.Nop[expstorage] }
