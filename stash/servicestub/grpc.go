package servicestub

import (
	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	clgrpc "rn.m.vo7.io/vo7io/m/gocl/grpc"
	clgrpcclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	clgrpcserver "rn.m.vo7.io/vo7io/m/gocl/grpc/server"
	grpcapi_stubs "rn.m.vo7.io/vo7io/m/stash/api/grpcapi"
	client_stash "rn.m.vo7.io/vo7io/m/stash/client/stash"
	"rn.m.vo7.io/vo7io/m/stash/transport/grpcapi"
)

// MakeGRPCServer creates and configures a gRPC server for stash operations.
//
// This function initializes a gRPC server by:
// 1. Reading server configuration from the configuration set
// 2. Building service descriptors based on enabled features
// 3. Setting up unary interceptors
// 4. Creating and returning a configured gRPC server instance
//
// Parameters:
//   - c: Configuration set containing all necessary configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured [clgrpcserver.Server] instance ready for use
//   - An error if any component fails to initialize
func MakeGRPCServer(c confset.Set, l logext.Logger) (clgrpcserver.Server, error) {
	srvConf, err := c.Confs().Get[*clgrpcserver.Conf]()
	if err != nil {
		return nil, err
	}

	conf, err := c.Confs().Get[*grpcapi.Conf]()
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

	return clgrpcserver.New(
		clgrpcserver.Option().
			Conf(*srvConf).
			Services(services...).
			UnaryInterceptorsAppend(unaryInterceptors...).
			Log(l),
	)
}

func MakeGRPCUnaryInterceptors(c confset.Set, l logext.Logger) ([]grpc.UnaryServerInterceptor, error) {
	return nil, nil
}

// MakeGRPCPlanService creates and configures a gRPC plan service.
//
// This function initializes a plan service by:
// 1. Creating a plan manager using MakePlanManager
// 2. Building and returning a new plan service instance
//
// Parameters:
//   - c: Configuration set containing all necessary configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured [grpcapi.PlanService] instance ready for use
//   - An error if any component fails to initialize
func MakeGRPCPlanService(c confset.Set, l logext.Logger) (grpcapi.PlanService, error) {
	mngr, err := MakePlanManager(c, l)
	if err != nil {
		return nil, err
	}

	return grpcapi.NewPlanService(grpcapi.PlanOption().Manager(mngr).Log(l))
}

func MakeGRPCPlanClient(c confset.Set, l logext.Logger) (client_stash.PlanClient, error) {
	conf, err := c.Confs().Get[*clgrpcclient.Conf]()
	if err != nil {
		return nil, err
	}

	wire, err := clgrpcclient.NewFactoryConf(*conf, grpcapi_stubs.NewPlanServiceClient, l)
	if err != nil {
		return nil, err
	}

	return client_stash.NewPlanClient(client_stash.PlanClientOption().Wire(wire).Log(l))
}

// MakeGRPCExportedStorageService creates and configures a gRPC exported storage service.
//
// This function initializes an exported storage service that provides access to
// storage operations through gRPC interface.
//
// Parameters:
//   - c: Configuration set containing all necessary configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured [grpcapi.ExportedStorageService] instance ready for use
//   - An error if initialization fails
func MakeGRPCExportedStorageService(c confset.Set, l logext.Logger) (grpcapi.ExportedStorageService, error) {
	return grpcapi.NewExportedStorageService(grpcapi.ExportedStorageOption().Log(l))
}
