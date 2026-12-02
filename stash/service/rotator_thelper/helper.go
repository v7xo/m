package rotator_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
)

func New(t *testing.T, ctx context.Context, opts ...rotator.OptionFn) rotator.Rotator {
	t.Helper()

	res, err := rotator.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
