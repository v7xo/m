package beta_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner/beta"
)

func New(t *testing.T, ctx context.Context, opts ...beta.OptionFn) planrunner.Runner {
	t.Helper()

	res, err := beta.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
