package sresolver_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
)

func NewConnector(t *testing.T, ctx context.Context, opts ...sresolver.OptionFn) sresolver.Connector {
	t.Helper()

	res, err := sresolver.NewConnector(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err, "unexpected error while creating instance of storage resolver service")
	require.NotNil(t, res, "unexpected nil as a result of storage resolver service creation")

	return res
}

func NewCryptResolver(t *testing.T, ctx context.Context, opts ...sresolver.CryptResolverOptionFn) sresolver.Resolver {
	t.Helper()

	res, err := sresolver.NewCryptResolver(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err, "unexpected error while creating a new instance")
	require.NotNil(t, res, "unexpected nil as a result of new instance creation")

	return res
}

func NewFileSystemResolver(t *testing.T, ctx context.Context, opts ...sresolver.FileSystemResolverOptionFn) sresolver.Resolver {
	t.Helper()

	res, err := sresolver.NewFileSystemResolver(fopt.PrependFromContext(ctx, opts...))
	require.NoError(t, err, "unexpected error while creating a new instance")
	require.NotNil(t, res, "unexpected nil as a result of new instance creation")

	return res
}
