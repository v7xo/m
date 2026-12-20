package scriptedinst

import (
	"io/fs"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) SourcesFS(val fs.FS) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.sourcesFS = val })
}

func (o OptionFn) SourcesDir(val string) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.sourcesDir = val })
}

func (o OptionFn) InstallScriptFile(val string) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.instScriptFile = val })
}

func Option() OptionFn { return fopt.Nop[impl] }
