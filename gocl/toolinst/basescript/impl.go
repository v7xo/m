package basescript

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fscopier"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
)

type impl struct {
	fopt.LogOpt
}

func (s *impl) ToolNameID() toolinst.ToolNameID { return toolinst.ToolNameIDBaseScript() }

func (s *impl) InstallTool(ctx context.Context, params toolinst.InstallParamsGetter) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to install tool '%s', params '%s'; %w", s.ToolNameID(), stringsext.Stringer(params), err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to install tool '%s', params '%s'", s.ToolNameID(), stringsext.Stringer(params))
	}()

	fsCopier, err := s.makeFsCopier()
	if err != nil {
		return err
	}

	return fsCopier.CopyFileSystem(ctx, embedded, embeddedRootDirName, params.TargetScriptDir())
}

func (s *impl) makeFsCopier() (fscopier.FileSystemCopier, error) {
	return fscopier.New(
		fscopier.Option().
			DisableDeletedSuffix(true).
			DisableNameUnescaping(true).
			ExistingAction(fscopier.ExistingActionOverwrite).
			FilePermFilter(
				fscopier.ZeroPermFilter().
					Read().
					Shell(),
			).
			Log(s.Log()),
	)
}

func New(opts ...OptionFn) (_ toolinst.NamedInstaller, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[*impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	return impl, nil
}
