package retencalc

import (
	"context"

	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Calc interface {
	CalcRetention(ctx context.Context, snaps model.SnapshotInfoList, pol model.RetentionPolicy) (model.RetentionCalculatedList, error)
	CalcRetentionForCohortID(ctx context.Context, cohortID model.CohortID, snaps model.SnapshotInfoList, pol model.RetentionPolicy) (model.RetentionCalculated, error)
}
