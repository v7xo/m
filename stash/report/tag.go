package report

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
)

type Tag int64

const (
	// TagUnspecified means no state tags are set.
	TagUnspecified Tag = iota

	// TagReplicationDisabled marks a detail for a replication
	// that is explicitly disabled and therefore skipped.
	TagReplicationDisabled Tag = 1 << (iota - 1)

	// TagClosingStorageConn marks details produced while
	// closing storage connections.
	TagClosingStorageConn

	// TagNoDefinedReplication indicates that plan not defines replication.
	TagNoDefinedReplication

	// TagNoOriginItems marks that the origin storage contains
	// no items for the operation.
	TagNoOriginItems

	// TagNoOriginItemSnapshots marks a detail describing an origin item for which
	// no related snapshots were discovered.
	TagNoOriginItemSnapshots

	// TagNoDefinedRetentionPolicy marks that no retention policy is
	// configured for the affected replication or snapshots.
	TagNoDefinedRetentionPolicy

	// TagRetentionDisabled marks that retention is explicitly
	// disabled for the affected replication or snapshots.
	TagRetentionDisabled

	// TagReplicaCreated marks a detail containing the
	// result of replication operation.
	TagReplicaCreated

	// TagReplicaRetained marks a detail containing the
	// result of snapshot replica retention.
	TagReplicaRetained

	// ReportDetailTagSnapshotDeleted marks a detail containing the
	// result of snapshot replica deletion.
	TagReplicaDeleted

	// TagSnapshotCreated marks a detail containing the
	// result of origin item snapshot creation.
	TagSnapshotCreated

	// TagSnapshotRetained marks a detail containing the
	// result of snapshot retention.
	TagSnapshotRetained

	// TagSnapshotDeleted marks a detail containing the
	// result of snapshot deletion.
	TagSnapshotDeleted

	// TagNoChangesOriginItem marks a detail indicating no need to make snapshot
	// of origin item because of latter not contains changes relatively latest snapshot.
	TagNoChangesOriginItem

	// TagDryRun marks a detail indicating 'dry run' mode for all operations of plan.
	TagDryRun
)

var _ = enum.MustRegisterFlag(
	map[Tag]string{
		TagUnspecified:              "",
		TagClosingStorageConn:       "closing_storage_conn",
		TagDryRun:                   "dry_run",
		TagNoChangesOriginItem:      "no_changes_origin_item",
		TagNoDefinedReplication:     "no_defined_replication",
		TagNoDefinedRetentionPolicy: "no_defined_retention_policy",
		TagNoOriginItems:            "no_origin_items",
		TagNoOriginItemSnapshots:    "no_origin_item_snapshots",
		TagReplicaCreated:           "replica_created",
		TagReplicaDeleted:           "replica_deleted",
		TagReplicaRetained:          "replica_retained",
		TagReplicationDisabled:      "replication_disabled",
		TagRetentionDisabled:        "retention_disabled",
		TagSnapshotCreated:          "snapshot_created",
		TagSnapshotDeleted:          "snapshot_deleted",
		TagSnapshotRetained:         "snapshot_retained",
	},
)

func (v *Tag) FromContext(ctx context.Context) (bool, error) {
	if v == nil {
		return false, nil
	}

	dict, ok, err := attrname.DictFromContext(ctx)
	if err != nil || !ok {
		return false, err
	}

	val, ok := dict[attrname.ReportDetailTags]
	if !ok {
		return false, nil
	}

	switch valTyped := val.(type) {
	case nil:
		*v = TagUnspecified
	case *Tag:
		if valTyped == nil {
			*v = TagUnspecified
		} else {
			*v = *valTyped
		}
	case Tag:
		*v = valTyped
	default:
		return false, nil
	}

	return true, nil
}

func (v Tag) HasAll(f Tag) bool { return v&f == f }

func (v Tag) HasAny(f Tag) bool {
	return v&f != TagUnspecified
}

func (v Tag) String() string { return enum.String(v) }
