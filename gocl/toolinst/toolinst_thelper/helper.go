package toolinst_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
)

func RootedFSLayout(t *testing.T, ctx context.Context, opts ...toolinst.FSLayoutOptionFn) toolinst.FSLayoutIface {
	t.Helper()

	rootDir := osutil_thelper.MkdirTemp(t, "test_v7xo_gocl_*", osutil.RemoveAll)

	ret, err := toolinst.FSLayout().RootDir(rootDir).Make(opts...)
	require.NoError(t, err)
	require.NotNil(t, ret)

	return ret
}
