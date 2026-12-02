package btrfs

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) Subvol(val subvol.Subvol) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.subvol = val })
}

func (o OptionFn) Clock(val clock.Clock) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.clock = val })
}

func Option() OptionFn { return fopt.Nop[impl] }
