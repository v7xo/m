package planmngr

import (
	"reflect"

	logging "rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logging.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) Storage(val storage.Factory) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.storage = val })
}

func (o OptionFn) Clock(val clock.Clock) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.clock = val })
}

func (o OptionFn) Conf(val Conf) OptionFn {
	return fopt.ChainErr(o, func(t *impl) error { return t.applyConf(val) })
}

func (o OptionFn) Runner[
	T any,
	I interface {
		model.PlanBlueprint
		*T
	}](runner planrunner.Runner) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.runners[reflect.TypeFor[T]()] = runner })
}

func Option() OptionFn { return fopt.Nop[impl] }
