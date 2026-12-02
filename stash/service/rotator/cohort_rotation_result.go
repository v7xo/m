package rotator

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type CohortRotationResult struct {
	Result          mayberr.Of[RotationResult]
	JobPartitionKey syncext.JobPartitionKey
	CohortID        model.CohortID
}

type RotationResult struct {
	ShouldRetain model.SnapshotInfoList
	ShouldRemove model.SnapshotInfoList
	Removal      []error
}
