package cliupgrade

import (
	"context"
	"fmt"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/instmngr"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/scriptedinst"
)

type impl struct {
	fopt.LogOpt
}

func (s *impl) Upgrade(ctx context.Context, in io.Reader, out, errOut io.Writer) error {
	instlr, err := scriptedinst.New(
		scriptedinst.
			Option().
			InstallScriptFile(installScriptFile).
			SourcesDir(embeddedRootDirName).
			SourcesFS(embedded))
	if err != nil {
		return err
	}

	fsLayout, err := toolinst.FSLayout().Userwide().Make()
	if err != nil {
		return err
	}

	instlrMngr, err := instmngr.
		Option().
		FSLayout(fsLayout).
		UseInstaller(stashCLIToolNameID, instlr).
		Log(s.Log()).
		Make()
	if err != nil {
		return err
	}

	return instlrMngr.InstallTools(ctx, toolinst.ToolInstallSpec{NameID: stashCLIToolNameID, Version: toolinst.ToolVersionConstraintLatest})
}

func New(opts ...OptionFn) (_ CLIUpgrade, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	return impl, nil
}
