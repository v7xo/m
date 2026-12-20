package cliplan

import (
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/client/stash"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) ConfSet(val confset.Set) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.confSet = val })
}

func (o OptionFn) PlanManager(val planmngr.PlanManager) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.planMngr = val })
}

func (o OptionFn) PlanClient(val stash.PlanClient) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.planClient = val })
}

func (o OptionFn) OutputFormatters(val *fmtr.Set) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.outputFmtrs = val })
}

func (o OptionFn) Make() (CLIPlan, error) { return New(o) }

func Option() OptionFn { return fopt.Nop[impl] }
