package fs

import (
	"io/fs"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) FileSystem(fs fs.FS, name string) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.fs, t.fsName = fs, name })
}

func (o OptionFn) PlanDirRel(val string) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.planDirRel = val })
}

func (o OptionFn) ExportedStorageDirRel(val string) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.exportedStorageDirRel = val })
}

func Option() OptionFn { return fopt.Nop[impl] }
