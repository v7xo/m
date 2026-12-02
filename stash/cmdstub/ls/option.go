package ls

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	clgrpclient "rn.m.vo7.io/vo7io/m/gocl/grpc/client"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		CLI().
		Use("ls").
		Short("lists existing plans").
		ExecFn(exec).
		Conf(
			confset.
				Builder().
				Conf(&fmtr.OutputFormatConf{}).
				Conf(&clgrpclient.Conf{}).
				Conf(&storage.Conf{}).
				Build())
}
