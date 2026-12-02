package replicalc

import (
	"context"

	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Calc interface {
	CalculateReplication(ctx context.Context, source model.SnapshotInfoList, replicas model.SnapshotInfoList) (model.CohortReplicationCalculatedList, error)
	CalculateReplicationForCohortID(ctx context.Context, cohortID model.CohortID, source model.SnapshotInfoList, replicas model.SnapshotInfoList) (model.CohortReplicationCalculated, error)
}
