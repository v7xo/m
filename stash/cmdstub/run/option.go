package run

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	clgrpclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	"rn.m.vo7.io/vo7io/m/stash/service/cliplan"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		CLI().
		Use("run").
		Short("runs a plan").
		ExecFn(exec).
		Conf(
			confset.
				New().
				Conf(&clgrpclient.Conf{}).
				Conf(&cliplan.Conf{}).
				Conf(&fmtr.OutputFormatConf{}).
				Conf(&planmngr.Conf{}).
				Conf(&planmngr.RunParams{}).
				Conf(&storage.Conf{}).
				Make())
}
