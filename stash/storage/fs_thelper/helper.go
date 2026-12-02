package fs_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
)

func NewFactory(t *testing.T, ctx context.Context, opts ...fs.FactoryOptionFn) storage.Factory {
	t.Helper()

	res, err := fs.NewFactory(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err, "unexpected error while creating file storage factory")
	require.NotNil(t, res, "unexpected nil as a result of file storage factory creation")

	return res
}
