package instmngr_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/instmngr"
)

func New(t *testing.T, ctx context.Context, opts ...instmngr.OptionFn) toolinst.InstallManager {
	t.Helper()

	res, err := instmngr.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
