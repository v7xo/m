package retencalc_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc"
)

func New(t *testing.T, ctx context.Context, opts ...retencalc.OptionFn) retencalc.Calc {
	t.Helper()

	res, err := retencalc.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
