package toolinst

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/valonce"
)

var (
	_ FSLayoutIface = fsLayout{}
	_ Installer     = lazyInstaller{}
)

type zeroInstallerSet struct{}

func (v zeroInstallerSet) RequireToolInstaller(_ context.Context, tc ToolNameID) (Installer, error) {
	return nil, fmt.Errorf("required tool installer error (tool code '%s'); %w; tool installer is missing in set '%s'", tc, errs.ErrNotFound, typestring.TypeStringForExpr(v))
}

func ZeroInstallerSet() InstallerSet { return zeroInstallerSet{} }

type fsLayout struct {
	r string
	c string
	b string
	s string
	i string
	d string
	t string
}

func (s fsLayout) CacheDir() string     { return s.c }
func (s fsLayout) BinDir() string       { return s.b }
func (s fsLayout) ScriptDir() string    { return s.s }
func (s fsLayout) IncludeDir() string   { return s.i }
func (s fsLayout) ContainerDir() string { return s.d }
func (s fsLayout) TempDir() string      { return s.t }

type FSLayoutOptionFn func(*fsLayout) error

func (o FSLayoutOptionFn) RootDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.r = val })
}

func (o FSLayoutOptionFn) CacheDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.c = val })
}

func (o FSLayoutOptionFn) BinDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.b = val })
}

func (o FSLayoutOptionFn) ScriptDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.s = val })
}

func (o FSLayoutOptionFn) IncludeDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.i = val })
}

func (o FSLayoutOptionFn) ContainerDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.d = val })
}

func (o FSLayoutOptionFn) TempDir(val string) FSLayoutOptionFn {
	return fopt.Chain(o, func(t *fsLayout) { t.t = val })
}

func (o FSLayoutOptionFn) Userwide() FSLayoutOptionFn {
	return fopt.ChainErr(
		o,
		func(t *fsLayout) (err error) {
			defer func() {
				if err != nil {
					err = fmt.Errorf("failed to apply user-wide options; %w", err)
				}
			}()

			cacheDir, err := os.UserCacheDir()
			if err != nil {
				return err
			}

			homeDir, err := os.UserHomeDir()
			if err != nil {
				return err
			}

			t.b = filepath.Join(homeDir, ".local", "bin")
			t.c = cacheDir
			t.d = filepath.Join(homeDir, ".local", "share")
			t.i = filepath.Join(homeDir, ".local", "include")
			t.r = ""
			t.s = filepath.Join(homeDir, ".local", "bin")
			t.t = os.TempDir()

			return nil
		})
}

func (o FSLayoutOptionFn) Systemwide() FSLayoutOptionFn {
	return fopt.ChainErr(
		o,
		func(t *fsLayout) (err error) {
			defer func() {
				if err != nil {
					err = fmt.Errorf("failed to apply system-wide options; %w", err)
				}
			}()

			if val, ok := os.LookupEnv("CACHE_DIRECTORY"); ok {
				t.c = val
			} else {
				t.c = filepath.Join("/", "var", "cache")
			}

			t.b = filepath.Join("/", "usr", "local", "bin")
			t.d = filepath.Join("/", "usr", "local", "share")
			t.i = filepath.Join("/", "usr", "local", "include")
			t.r = ""
			t.s = filepath.Join("/", "usr", "local", "bin")
			t.t = os.TempDir()

			return nil
		})
}

func (o FSLayoutOptionFn) Make(opts ...FSLayoutOptionFn) (_ FSLayoutIface, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*fsLayout](), err)
		}
	}()

	ret := &fsLayout{}
	if err = fopt.Apply(ret, fopt.Pack(o, opts...)); err != nil {
		return nil, err
	}

	calcDir := func(subdir string, val *string) error {
		if *val != "" {
			if filepath.IsAbs(*val) {
				return nil
			}

			valAbs, absErr := filepath.Abs(*val)
			if absErr != nil {
				return fmt.Errorf("failed to make absolute path to '%s'; %w", *val, absErr)
			}

			*val = valAbs

			return nil
		}

		if ret.r == "" {
			return errors.New("no root directory supplied")
		}

		if !filepath.IsAbs(ret.r) {
			var absErr error

			if ret.r, absErr = filepath.Abs(ret.r); absErr != nil {
				return fmt.Errorf("failed to make absolute path to '%s'; %w", ret.r, absErr)
			}
		}

		*val = filepath.Join(ret.r, subdir)

		return nil
	}

	if err = calcDir("cache", &ret.c); err != nil {
		return nil, err
	}

	if err = calcDir("bin", &ret.b); err != nil {
		return nil, err
	}

	if err = calcDir("script", &ret.s); err != nil {
		return nil, err
	}

	if err = calcDir("include", &ret.i); err != nil {
		return nil, err
	}

	if err = calcDir("container", &ret.d); err != nil {
		return nil, err
	}

	if err = calcDir("tmp", &ret.t); err != nil {
		return nil, err
	}

	return ret, nil
}

func FSLayout() FSLayoutOptionFn { return fopt.Nop[fsLayout] }

func ToolInstallKey(n ToolNameID, v ToolVersionSpec) (_ string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to generate tool install key; %w", err)
		}
	}()

	if n.IsZero() {
		return "", fmt.Errorf("%w; no tool name ID supplied", errs.ErrBadArgs)
	}

	if v.IsUnspecified() {
		return "", fmt.Errorf("%w; no tool version supplied", errs.ErrBadArgs)
	}

	return n.AsString() + "_" + v.String(), nil
}

type lazyInstaller struct {
	once valonce.Of[Installer]
}

func (s lazyInstaller) InstallTool(ctx context.Context, params InstallParamsGetter) error {
	inst, err := s.once.Eval(ctx)
	if err != nil {
		return err
	}

	return inst.InstallTool(ctx, params)
}

func LazyInstaller(constructor func(context.Context) (Installer, error)) Installer {
	return lazyInstaller{
		once: valonce.New(
			func(ctx context.Context) (Installer, error) {
				if constructor == nil {
					return nil,
						fmt.Errorf("%w; no installer constructor function specified (nil), whereas it required by '%s' installer",
							errs.ErrNilValue,
							typestring.TypeStringFor[lazyInstaller]())
				}

				inst, err := constructor(ctx)
				if err != nil {
					return nil, err
				}

				if inst == nil {
					return nil,
						fmt.Errorf("%w; installer constructor function '%s' has returned nil as a result, whereas it unexpected by '%s' installer",
							errs.ErrNilValue,
							typestring.TypeStringOfVal(constructor),
							typestring.TypeStringFor[lazyInstaller]())
				}

				return inst, nil
			}),
	}
}
