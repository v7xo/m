package replic

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
)

type Replicator interface {
	ReplicateCohorts(ctx context.Context, p ReplicateCohortsParams, parallelism syncext.MaxDOP) (<-chan CohortReplicationResult, error)
	PutJobsReplicateCohorts(ctx context.Context, p ReplicateCohortsParams, jobs chan<- syncext.Job[CohortReplicationResult]) error
}
