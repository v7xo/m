package toolinst

import (
	"context"
)

type (
	InstallParamsGetter interface {
		InstallerSet() InstallerSet

		// CacheDir returns absolute path to cache directory dedicated for this tool.
		CacheDir() string
		// TargetBinDir returns absolute path to shared directory wherein this tool binaries (executable files) must be installed.
		TargetBinDir() string
		// TargetContainerdDir returns absolute path to dedicated directory wherein tool related files must be installed.
		TargetContainerDir() string
		// TargetIncludeDir returns absolute path to shared directory wherein this tool inclusion files must be installed.
		TargetIncludeDir() string
		// TargetScriptDir returns absolute path to shared directory wherein this tool scripted files must be installed.
		TargetScriptDir() string
		// TmpDir returns absolute path to temporary directory dedicated for this tool.
		TmpDir() string

		GenerateEnviron() []string
		NoCache() bool
		ToolNameID() ToolNameID
		ToolVersionSpec() ToolVersionSpec
		Validate() error

		String() string
	}

	Installer interface {
		InstallTool(ctx context.Context, params InstallParamsGetter) error
	}

	NamedInstaller interface {
		Installer

		ToolNameID() ToolNameID
	}

	InstallerSet interface {
		// RequireToolInstaller requires installer for specified tool.
		//
		// If no installer found then returns error.
		RequireToolInstaller(ctx context.Context, tc ToolNameID) (Installer, error)
	}

	InstallManager interface {
		InstallerSet

		InstallTools(ctx context.Context, spec ...ToolInstallSpec) error
		FSLayout() FSLayoutIface
	}

	FSLayoutIface interface {
		// CacheDir returns absolute path to cache directory.
		CacheDir() string
		// BinDir returns absolute path to binaries (executables) directory.
		BinDir() string
		// ScriptDir returns absolute path to scripts directory.
		ScriptDir() string
		// IncludeDir returns absolute path to inclusions directory.
		IncludeDir() string
		// ContainerDir returns absolute path to tools' containers directory.
		ContainerDir() string
		// TempDir returns absolute path to default directory to use for temporary files.
		//
		// May return an empty string meaning to use standard approach to determine temporary directory.
		TempDir() string
	}
)
