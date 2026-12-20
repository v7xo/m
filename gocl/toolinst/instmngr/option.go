package instmngr

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) UseInstaller(n toolinst.ToolNameID, val toolinst.Installer) OptionFn {
	return fopt.Chain(
		o,
		func(t *impl) {
			if val == nil {
				delete(t.installers, n)

				return
			}

			t.installers[n] = val
		})
}

func (o OptionFn) UseNamedInstaller(val ...toolinst.NamedInstaller) OptionFn {
	return fopt.Chain(
		o,
		func(t *impl) {
			for i := range len(val) {
				if val[i] == nil {
					continue
				}

				t.installers[val[i].ToolNameID()] = val[i]
			}
		})
}

func (o OptionFn) FSLayout(val toolinst.FSLayoutIface) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.fsLayout = val })
}

func (o OptionFn) Make() (toolinst.InstallManager, error) { return New(o) }

func Option() OptionFn { return fopt.Nop[impl] }
