package replic

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type CohortReplicationResult struct {
	Result          mayberr.Of[ItemReplicationResultList]
	JobPartitionKey syncext.JobPartitionKey
	CohortID        model.CohortID
}

type ItemReplicationResult struct {
	Replica mayberr.Of[model.SnapshotInfo]
	Item    model.ReplicationCalculatedItem
	SeqNum  int
}

type ItemReplicationResultList []ItemReplicationResult
