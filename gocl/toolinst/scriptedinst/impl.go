package scriptedinst

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fscopier"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
)

type impl struct {
	fopt.LogOpt
	sourcesFS      fs.FS
	sourcesDir     string
	instScriptFile string
}

func (s *impl) InstallTool(ctx context.Context, params toolinst.InstallParamsGetter) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to execute scripted installation of tool using params '%s'; %w", stringsext.Stringer(params), err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to execute scripted installation of tool using params '%s'", stringsext.Stringer(params))
	}()

	instScriptsDir, err := s.extractInstallationScripts(ctx, params)
	if err != nil {
		return err
	}

	instScriptCmd, err := s.makeInstallScriptCmd(ctx, instScriptsDir, filepath.Join(instScriptsDir, s.instScriptFile), params)
	if err != nil {
		return err
	}

	return instScriptCmd.Run()
}

func (s *impl) extractInstallationScripts(ctx context.Context, params toolinst.InstallParamsGetter) (_ string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to extract installation scripts; %w", err)
		}
	}()

	tmpDir, err := osutil.MkdirAllRand(params.TmpDir(), "inst-script", 0o744)
	if err != nil {
		return "", err
	}

	instSet := params.InstallerSet()
	if instSet == nil {
		return "", fmt.Errorf("specified params not supply installers set, that is why it is unnable to install required tool '%s'", toolinst.ToolNameIDBaseScript())
	}

	baseScriptInst, err := instSet.RequireToolInstaller(ctx, toolinst.ToolNameIDBaseScript())
	if err != nil {
		return "", err
	}

	if err = baseScriptInst.InstallTool(ctx, instParams{altTargetScriptDir: tmpDir, outterParams: params}); err != nil {
		return "", err
	}

	fsCopier, err := s.makeFsCopier()
	if err != nil {
		return "", err
	}

	if err = fsCopier.CopyFileSystem(ctx, s.sourcesFS, s.sourcesDir, tmpDir); err != nil {
		return "", err
	}

	return tmpDir, nil
}

func (s *impl) makeInstallScriptCmd(ctx context.Context, wd, scriptFile string, params toolinst.InstallParamsGetter) (*exec.Cmd, error) {
	var (
		stdout io.Writer = os.Stdout
		stderr io.Writer = os.Stderr
		stdin  io.Reader = os.Stdin
	)

	if _, err := contextext.Val2(ctx, ContextKeyStderr, &stderr); err != nil {
		return nil, err
	}

	if _, err := contextext.Val2(ctx, ContextKeyStdout, &stdout); err != nil {
		return nil, err
	}

	if _, err := contextext.Val2(ctx, ContextKeyStdin, &stdin); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, scriptFile)

	cmd.Env = append(os.Environ(), params.GenerateEnviron()...)

	cmd.Dir = wd
	cmd.Stderr, cmd.Stdout, cmd.Stdin = stderr, stdout, stdin

	return cmd, nil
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

func New(opts ...OptionFn) (_ toolinst.Installer, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[*impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.sourcesFS == nil {
		return nil, errors.New("no sources file system specified")
	}

	if impl.sourcesDir == "" {
		return nil, errors.New("no sources directory specified")
	}

	if impl.instScriptFile == "" {
		return nil, errors.New("no installing script file specified")
	}

	return impl, nil
}
