package scriptedinst

import (
	"cmp"

	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
)

var _ toolinst.InstallParamsGetter = instParams{}

type (
	outterParams = toolinst.InstallParamsGetter
	instParams   struct {
		outterParams
		altTargetScriptDir string
	}
)

func (v instParams) TargetScriptDir() string {
	return cmp.Or(v.altTargetScriptDir, v.outterParams.TargetScriptDir())
}
