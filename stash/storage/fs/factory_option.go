package fs

import (
	"fmt"
	"io/fs"
	urlpkg "net/url"
	"path/filepath"

	logging "rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/urlext"
)

type FactoryOptionFn func(*factory_impl) error

func (o FactoryOptionFn) Log(val logging.Logger) FactoryOptionFn {
	return fopt.WithLogScope(o, val, LogScope)
}

func (o FactoryOptionFn) FileSystem(val fs.FS) FactoryOptionFn {
	return fopt.Chain(o, func(t *factory_impl) { t.dirFs = val })
}

func (o FactoryOptionFn) Dir(val string) FactoryOptionFn {
	return fopt.ChainErr(
		o,
		func(t *factory_impl) error {
			if val == "" {
				t.dir = ""

				return nil
			}

			if filepath.IsAbs(val) {
				t.dir = val

				return nil
			}

			abs, err := filepath.Abs(val)
			if err != nil {
				return err
			}

			t.dir = abs

			return nil
		},
	)
}

func (o FactoryOptionFn) URL(val *urlpkg.URL) FactoryOptionFn {
	return fopt.ChainErr(
		o,
		func(t *factory_impl) error {
			if val == nil {
				t.dir = ""

				return nil
			}

			dir, ok := urlext.IsLocalFile(val)
			if !ok {
				return fmt.Errorf("specified connection URL '%s' not reporesents local directory path", val.Redacted())
			}

			return FactoryOption().Dir(dir)(t)
		},
	)
}

func (o FactoryOptionFn) PlanDirRel(val string) FactoryOptionFn {
	return fopt.Chain(o, func(t *factory_impl) { t.planDirRel = val })
}

func (o FactoryOptionFn) ExportedStorageDirRel(val string) FactoryOptionFn {
	return fopt.Chain(o, func(t *factory_impl) { t.exportedStorageDirRel = val })
}

func FactoryOption() FactoryOptionFn { return fopt.Nop[factory_impl] }
