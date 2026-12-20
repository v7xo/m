package main

import (
	"rn.m.vo7.io/vo7io/m/gocl/app/appstarter"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/ls"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/run"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/servegrpc"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/systemd"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/upgrade"
)

func main() {
	appOpts := appstarter.Option().
		CmdFn(ls.Option().GenerateCmd).
		CmdFn(run.Option().GenerateCmd).
		CmdFn(servegrpc.Option().GenerateCmd).
		CmdFn(systemd.Option().GenerateCmd).
		CmdFn(upgrade.Option().GenerateCmd)

	app := appstarter.MustNew(appOpts)

	app.ExecAndExit()
}
