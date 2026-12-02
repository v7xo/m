package servicestub

import (
	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clgrpc "rn.m.vo7.io/vo7io/m/gocl/grpc"
	clclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	clserver "rn.m.vo7.io/vo7io/m/gocl/grpc/server"
	grpcapi_stubs "rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	client_stash "rn.m.vo7.io/vo7io/m/stash/client/stash"
	"rn.m.vo7.io/vo7io/m/stash/transport/grpcapi"
)

func MakeGRPCServer(c confset.Set, l logext.Logger) (clserver.Server, error) {
	srvConf, err := c.Confs().Require[*clserver.Conf]()
	if err != nil {
		return nil, err
	}

	conf, err := c.Confs().Require[*grpcapi.Conf]()
	if err != nil {
		return nil, err
	}

	services := []clgrpc.ServiceDescGetter{}

	if conf.ServeExportedStorage {
		svc, svcErr := MakeGRPCExportedStorageService(c, l)
		if svcErr != nil {
			return nil, svcErr
		}

		services = append(services, svc)
	}

	if conf.ServePlan {
		svc, svcErr := MakeGRPCPlanService(c, l)
		if svcErr != nil {
			return nil, svcErr
		}

		services = append(services, svc)
	}

	unaryInterceptors, err := MakeGRPCUnaryInterceptors(c, l)
	if err != nil {
		return nil, err
	}

	return clserver.New(
		clserver.Option().
			Conf(*srvConf).
			Services(services...).
			UnaryInterceptorsAppend(unaryInterceptors...).
			Log(l),
	)
}

func MakeGRPCUnaryInterceptors(c confset.Set, l logext.Logger) ([]grpc.UnaryServerInterceptor, error) {
	return nil, nil
}

func MakeGRPCPlanService(c confset.Set, l logext.Logger) (grpcapi.PlanService, error) {
	mngr, err := MakePlanManager(c, l)
	if err != nil {
		return nil, err
	}

	return grpcapi.NewPlanService(grpcapi.PlanOption().Manager(mngr).Log(l))
}

func MakeGRPCPlanClient(c confset.Set, l logext.Logger) (client_stash.PlanClient, error) {
	conf, err := c.Confs().Require[*clclient.Conf]()
	if err != nil {
		return nil, err
	}

	wire, err := clclient.NewFactoryConf(*conf, grpcapi_stubs.NewPlanServiceClient, l)
	if err != nil {
		return nil, err
	}

	return client_stash.NewPlanClient(client_stash.PlanClientOption().Wire(wire).Log(l))
}

func MakeGRPCExportedStorageService(c confset.Set, l logext.Logger) (grpcapi.ExportedStorageService, error) {
	return grpcapi.NewExportedStorageService(grpcapi.ExportedStorageOption().Log(l))
}
