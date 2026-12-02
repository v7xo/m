package replicalc_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc"
)

func New(t *testing.T, ctx context.Context, opts ...replicalc.OptionFn) replicalc.Calc {
	t.Helper()

	res, err := replicalc.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
