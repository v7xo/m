package basescript_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst"
	"rn.m.vo7.io/vo7io/m/gocl/toolinst/basescript"
)

func New(t *testing.T, ctx context.Context, opts ...basescript.OptionFn) toolinst.NamedInstaller {
	t.Helper()

	ret, err := basescript.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, ret)

	return ret
}
