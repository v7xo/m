package storage_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

type NewResult struct {
	Service storage.Storage
	Closer  func()
	Context context.Context
}

func New(t *testing.T, ctx context.Context, f storage.Factory) NewResult {
	t.Helper()

	s, closer, sCtx, err := f.New(ctx)
	require.NoError(t, err, "unexpected error while creating a new instance of storage service (API) using specified factory")
	require.NotNil(t, sCtx, "unexpected nil context as a result of creation of storage service (API) using specified factory")
	require.NotNil(t, closer, "unexpected nil closer function as a result of creation of storage service (API) using specified factory")
	require.NotNil(t, s, "unexpected nil as a result of creation of storage service (API) using specified factory")

	t.Cleanup(closer)

	return NewResult{Service: s, Closer: closer, Context: sCtx}
}

func PlanByName(t *testing.T, ctx context.Context, f storage.Factory, n objectid.ID) model.Plan {
	t.Helper()

	s := New(t, ctx, f)

	list, err := s.Service.PlanList(ctx, model.EntityFilter{Name: &objectid.List{n}}, nil)
	require.NoError(t, err, "unexpected error while listing backup plans")
	require.Len(t, list, 1, "plan list expected to be size of 1")

	s.Closer()

	require.NoError(t, list[0].Validate(), "plan expected to be valid")

	return list[0]
}
