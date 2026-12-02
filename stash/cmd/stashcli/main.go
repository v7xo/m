package main

import (
	"rn.m.vo7.io/vo7io/m/gocl/app/appstarter"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/ls"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/run"
	"rn.m.vo7.io/vo7io/m/stash/cmdstub/servegrpc"
)

func main() {
	appOpts := appstarter.Option().
		CmdFn(ls.Option().GenerateCmd).
		CmdFn(run.Option().GenerateCmd).
		CmdFn(servegrpc.Option().GenerateCmd)

	app := appstarter.MustNew(appOpts)

	app.ExecAndExit()
}
