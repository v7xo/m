package driver

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type (
	Driver interface {
		DriverID() objectid.ID
	}

	OriginDiscoverer interface {
		Driver
		DiscoverOriginItems(ctx context.Context, s sresolver.Target) (model.OriginItemInfoList, error)
	}

	Snapshotter interface {
		Driver
		MakeSnapshots(ctx context.Context, p MakeSnapshotsParams, parallelism syncext.MaxDOP) (<-chan mayberr.Of[model.SnapshotInfo], error)
		PutJobsMakeSnapshots(ctx context.Context, p MakeSnapshotsParams, jobsIn chan<- syncext.Job[mayberr.Of[model.SnapshotInfo]]) error
	}

	Replicator interface {
		Driver
		ReplicateItem(ctx context.Context, p ReplicateItemParams) (model.SnapshotInfo, error)
	}

	SnapshotDiscoverer interface {
		Driver
		DiscoverSnapshots(ctx context.Context, p DiscoverSnapshotsParams) (model.SnapshotInfoList, error)
	}

	RetentionApplier interface {
		Driver
		ApplyRetention(ctx context.Context, p ApplyRetentionParams) (removal []error, err error)
	}
)
