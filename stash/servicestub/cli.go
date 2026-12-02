package servicestub

import (
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/stash/service/clictrl"
)

func MakeCLIController(c confset.Set, l logext.Logger) (clictrl.CLIController, error) {
	planMngr, err := MakePlanManager(c, l)
	if err != nil {
		return nil, err
	}

	return clictrl.New(
		clictrl.Option().
			ConfSet(c).
			PlanManager(planMngr).
			Log(l),
	)
}
