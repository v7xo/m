package sresolver

import (
	"reflect"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type OptionFn func(*connector) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

// Deprecated: will be removed.
func (o OptionFn) Losetup(val losetup.Losetup) OptionFn {
	return fopt.Chain(o, func(t *connector) { t.losetup = val })
}

// Deprecated: will be removed.
func (o OptionFn) BTRFSSubvol(val subvol.Subvol) OptionFn {
	return fopt.Chain(o, func(t *connector) { t.subvol = val })
}

func (o OptionFn) Pooling(val bool) OptionFn {
	return fopt.Chain(o, func(t *connector) { t.pooling = val })
}

func (o OptionFn) Resolver[
	T any,
	I interface {
		slocator.Target
		*T
	}](val Resolver) OptionFn {
	return fopt.Chain(o, func(t *connector) { t.resolvers[reflect.TypeFor[T]()] = val })
}

func Option() OptionFn { return fopt.Nop[connector] }
