package systemd

import (
	"rn.m.vo7.io/vo7io/m/gocl/appcmd/fluentcmd"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
)

func Option() fluentcmd.OptionConfSetFn {
	return fluentcmd.OptionConfSet().
		CLI().
		Use("systemd").
		Short("manipulates with systemd units related to Stash").
		ExecFn(exec).
		Conf(confset.New().Make())
}
