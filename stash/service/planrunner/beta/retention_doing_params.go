package beta

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/valonce"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type storageRetentionDoingParams struct {
	Context          context.Context // nolint
	Storage          valonce.Of[*sresolver.Conn]
	Spec             model.SnapshotSpec
	IsReplicaStorage bool
}
