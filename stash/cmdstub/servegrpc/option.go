package servegrpc

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/grpc/server"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	"rn.m.vo7.io/vo7io/m/stash/transport/grpcapi"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		Use("serve-grpc").
		Short("runs Stash gRPC APIs").
		ExecFn(exec).
		Conf(
			confset.
				Builder().
				Conf(&grpcapi.Conf{}).
				Conf(&server.Conf{}).
				Conf(&storage.Conf{}).
				Build())
}
