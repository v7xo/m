package upgrade

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		CLI().
		Use("upgrade").
		Short("installs latest version of Stash CLI binary").
		ExecFn(exec).
		Conf(confset.New().Make())
}
