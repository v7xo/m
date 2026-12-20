//go:build test_unit

package basescript_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/basescript_thelper"
)

func Test_InstallTool(t *testing.T) {
	ctx := thelper.Pre(t)

	targetDir := osutil_thelper.MkdirTemp(t, "test_v7xo_gocl_*", osutil.RemoveAll)
	instlr := basescript_thelper.New(t, ctx)

	instParams, err := toolinst.
		InstallParams().
		InstallerSet(toolinst.ZeroInstallerSet()).
		NameID(instlr.ToolNameID()).
		TargetSameDir(targetDir).
		Make()
	require.NoError(t, err)

	err = instlr.InstallTool(ctx, instParams)
	require.NoError(t, err)
}
