package instmngr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/basescript"
)

var _ toolinst.InstallManager = &impl{}

type (
	impl struct {
		fopt.LogOpt

		installers map[toolinst.ToolNameID]toolinst.Installer
		fsLayout   toolinst.FSLayoutIface
	}

	instSpec struct {
		i toolinst.Installer
		p toolinst.InstallParamsGetter
		s toolinst.ToolInstallSpec
	}
)

func (s *impl) FSLayout() toolinst.FSLayoutIface { return s.fsLayout }

func (s *impl) RequireToolInstaller(_ context.Context, tc toolinst.ToolNameID) (_ toolinst.Installer, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("required tool installer error (tool name ID '%s'); %w", tc, err)
		}
	}()

	t, ok := s.installers[tc]
	if !ok {
		return nil, fmt.Errorf("%w; tool installer is missing in set '%s'", errs.ErrNotFound, typestring.TypeStringForExpr(s))
	}

	return t, nil
}

func (s *impl) InstallTools(ctx context.Context, spec ...toolinst.ToolInstallSpec) (err error) {
	specsList := toolinst.ToolInstallSpecList(spec)
	if len(specsList) == 0 {
		return nil
	}

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to install tools list '%s'; %w", specsList, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to install tools '%s'", specsList)
	}()

	if err = specsList.Validate(); err != nil {
		return err
	}

	prepared, err := s.prepareInst(ctx, specsList)
	if err != nil {
		return err
	}

	for _, ti := range prepared {
		if err = ti.i.InstallTool(ctx, ti.p); err != nil {
			return fmt.Errorf("failed to install tool '%s'; %w", ti.s, err)
		}
	}

	return nil
}

func (s *impl) prepareInst(ctx context.Context, list toolinst.ToolInstallSpecList) (_ map[toolinst.ToolNameID]*instSpec, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to prepare for tools installation; %w", err)
		}
	}()

	ret := make(map[toolinst.ToolNameID]*instSpec, len(list))

	for i := len(list) - 1; i > -1; i-- {
		tN := list[i].NameID
		tV := list[i].Version

		if params, ok := ret[tN]; ok {
			switch {
			case params.s.Version == tV:
				continue
			}

			return nil, fmt.Errorf("ambiguous versions '%s' and '%s' specified for tool '%s'", params.s.Version, tV, tN)
		}

		instlr, instlrErr := s.RequireToolInstaller(ctx, tN)
		if instlrErr != nil {
			return nil, instlrErr
		}

		ret[tN] = &instSpec{i: instlr, s: list[i]}
	}

	if err = s.prepareInst_params(ret); err != nil {
		return nil, err
	}

	return ret, nil
}

func (s *impl) prepareInst_params(m map[toolinst.ToolNameID]*instSpec) error {
	mkdirs := []string{
		s.fsLayout.BinDir(),
		s.fsLayout.IncludeDir(),
		s.fsLayout.ScriptDir(),
	}

	var err error

	tmpDir := s.fsLayout.TempDir()
	switch {
	case tmpDir == "":
		if tmpDir, err = osutil.MkdirTemp(toolinst.TmpDirPattern); err != nil {
			return err
		}
	default:
		var tmpSubdir string

		if tmpSubdir, err = uuidext.Rand4BHex(); err != nil {
			return err
		}

		tmpSubdir = toolinst.TmpDirPatternPrefix + tmpSubdir
		tmpDir = filepath.Join(tmpDir, tmpSubdir)
		mkdirs = append(mkdirs, tmpDir)
	}

	cacheDir := s.fsLayout.CacheDir()

	for _, spec := range m {
		key, keyErr := toolinst.ToolInstallKey(spec.s.NameID, spec.s.Version)
		if keyErr != nil {
			return keyErr
		}

		containerName := spec.s.ContainerDirName.AsString()
		if containerName == "" {
			containerName = spec.s.NameID.AsString()
		}

		toolInstContainerDir := filepath.Join(s.fsLayout.ContainerDir(), containerName)
		toolInstTmpDir := filepath.Join(tmpDir, key)

		toolInstParamsOpts := toolinst.
			InstallParams().
			InstallerSet(s).
			NameID(spec.s.NameID).
			TargetBinDir(s.fsLayout.BinDir()).
			TargetContainerDir(toolInstContainerDir).
			TargetIncludeDir(s.fsLayout.IncludeDir()).
			TargetScriptDir(s.fsLayout.ScriptDir()).
			TmpDir(toolInstTmpDir).
			VersionSpec(spec.s.Version)

		if cacheDir != "" {
			toolInstCacheDir := filepath.Join(cacheDir, key)

			toolInstParamsOpts = toolInstParamsOpts.CacheDir(toolInstCacheDir)
			mkdirs = append(mkdirs, toolInstCacheDir)
		}

		toolInstParams, paramsErr := toolInstParamsOpts.Make()
		if paramsErr != nil {
			return paramsErr
		}

		spec.p = toolInstParams
	}

	for i := range mkdirs {
		if err = os.MkdirAll(mkdirs[i], 0o744); err != nil {
			return err
		}
	}

	return nil
}

func (s *impl) makeBaseScriptInstaller(_ context.Context) (toolinst.Installer, error) {
	return basescript.Option().Log(s.Log()).Make()
}

func New(opts ...OptionFn) (_ toolinst.InstallManager, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*impl](), err)
		}
	}()

	impl := &impl{installers: map[toolinst.ToolNameID]toolinst.Installer{}}

	impl.installers[toolinst.ToolNameIDBaseScript()] = toolinst.LazyInstaller(impl.makeBaseScriptInstaller)

	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.fsLayout == nil {
		return nil, fmt.Errorf("no '%s' supplied", typestring.TypeStringForExpr(impl.fsLayout))
	}

	return impl, nil
}
