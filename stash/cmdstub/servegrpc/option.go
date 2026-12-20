package servegrpc

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/grpc/server"
	"rn.m.vo7.io/vo7io/m/stash/handler/grpcapi"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		Use("serve-grpc").
		Short("runs Stash gRPC APIs").
		ExecFn(exec).
		Conf(
			confset.
				New().
				Conf(&grpcapi.Conf{}).
				Conf(&planmngr.Conf{}).
				Conf(&server.Conf{}).
				Conf(&storage.Conf{}).
				Make())
}
