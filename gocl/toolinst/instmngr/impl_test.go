//go:build test_unit

package instmngr_test

import (
	"bytes"
	"context"
	"embed"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/instmngr"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/instmngr_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/scriptedinst"
)

const (
	embeddedRootDirName = "test-data/embedded"
	installScriptFile   = "gocl_test-install.sh"
)

var (
	//go:embed test-data/embedded/*
	embedded embed.FS

	testToolNameID = toolinst.MustParseToolNameID("test-tool-name-id")
)

type testToolInstaller struct {
	scripted toolinst.Installer
}

func (s *testToolInstaller) InstallTool(ctx context.Context, params toolinst.InstallParamsGetter) error {
	return s.scripted.InstallTool(ctx, params)
}

func (s *testToolInstaller) ToolNameID() toolinst.ToolNameID { return testToolNameID }

func newTestToolInstaller(t *testing.T, l logext.Logger) toolinst.NamedInstaller {
	t.Helper()

	scriptedInst, err := scriptedinst.New(
		scriptedinst.Option().
			InstallScriptFile(installScriptFile).
			SourcesDir(embeddedRootDirName).
			SourcesFS(embedded).
			Log(l),
	)
	require.NoError(t, err)
	require.NotNil(t, scriptedInst)

	return &testToolInstaller{scripted: scriptedInst}
}

func Test_InstallTools(t *testing.T) {
	ctx, log := thelper.PreLog(t)

	toolInst := newTestToolInstaller(t, log)
	tmdDir := osutil_thelper.MkdirTemp(t, "test_v7xo_gocl_*", osutil.RemoveAll)

	rootedFSLayout, err := toolinst.FSLayout().RootDir(tmdDir).Make()
	require.NoError(t, err)
	require.NotNil(t, rootedFSLayout)

	mngr := instmngr_thelper.New(t, ctx, instmngr.Option().UseNamedInstaller(toolInst).FSLayout(rootedFSLayout))

	stdoutBuf := bytes.NewBuffer(nil)

	ctx = context.WithValue(ctx, scriptedinst.ContextKeyStdout, stdoutBuf)

	err = mngr.InstallTools(
		ctx,
		toolinst.ToolInstallSpec{
			NameID:  testToolNameID,
			Version: toolinst.ToolVersionConstraintLatest,
		})
	require.NoError(t, err)
	require.Equal(t, "OK|"+testToolNameID.AsString()+"|"+toolinst.ToolVersionConstraintLatest.String(), stdoutBuf.String())
}
