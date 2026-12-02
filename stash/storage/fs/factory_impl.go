package fs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

type factory_impl struct {
	fopt.LogOpt
	dirFs                 fs.FS
	planDirRel            string
	exportedStorageDirRel string
	dir                   string
}

func (s *factory_impl) New(ctx context.Context) (res storage.Storage, closer func(), out context.Context, err error) {
	out = ctx

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of file storage service; %w", err)
		}
	}()

	fileSysName := ""

	fileSys := s.dirFs
	switch fileSys {
	case nil:
		root, openErr := os.OpenRoot(s.dir)
		if os.IsNotExist(openErr) {
			s.Log().Warn(ctx).Err(openErr).Send()

			closer = func() {}
			fileSys = ioext.ZeroFS()
			fileSysName = typestring.TypeStringOfVal(fileSys)

			break
		} else if err != nil {
			return nil, nil, out, err
		}

		fileSys = root.FS()
		fileSysName = s.dir
		closer = func() {
			if closeErr := root.Close(); closeErr != nil {
				s.Log().Err(ctx, closeErr).Msgf("failed to close file storage '%s'", s.dir)
			} else {
				s.Log().Trace(ctx).Msgf("succeeded to close file storage '%s'", s.dir)
			}
		}
	default:
		closer = func() {}
		fileSysName = typestring.TypeStringOfVal(fileSys)
	}

	res, err = New(
		Option().
			ExportedStorageDirRel(s.exportedStorageDirRel).
			FileSystem(fileSys, fileSysName).
			PlanDirRel(s.planDirRel).
			Log(s.Log()))
	if err != nil {
		return nil, nil, out, err
	}

	return res, closer, out, nil
}

func (s *factory_impl) FromContext(ctx context.Context) (storage.Storage, error) {
	return nil, errs.ErrNotSupported
}

func NewFactory(opts ...FactoryOptionFn) (_ storage.Factory, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[factory_impl](), err)
		}
	}()

	impl := &factory_impl{
		dir:                   DefaultDir,
		planDirRel:            DefaultDirRelPlan,
		exportedStorageDirRel: DefaultDirRelExportedStorage,
	}
	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	if impl.dirFs == nil {
		if impl.dir == "" {
			return nil, errors.New("neither storage directory nor file system object specified")
		}
	} else if impl.dir != "" {
		impl.
			Log().
			Warn(contextext.AppShutdownOrFb(context.Background())).
			Msgf("storage directory '%s' will be ignored in favor of specified file system object", impl.dir)
	}

	return impl, nil
}
