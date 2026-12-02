package btrfs_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/driver/btrfs"
)

func New(t *testing.T, ctx context.Context, opts ...btrfs.OptionFn) btrfs.AllInOne {
	t.Helper()

	res, err := btrfs.New(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err)
	require.NotNil(t, res)

	return res
}
