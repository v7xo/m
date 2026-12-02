package replic

import (
	"context"
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/driver"
)

type ReplicateCohortsToReceiver struct {
	Storage                    sresolver.Target
	Replicator                 driver.Replicator
	SnapshotDiscoverer         driver.SnapshotDiscoverer
	Context                    context.Context
	JobPartitionKey            syncext.JobPartitionKey
	DryRun                     bool
	LimitDiscoveryToStorageDir bool
}

func (v ReplicateCohortsToReceiver) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Storage == nil {
		return errors.New("no storage specified")
	}

	if v.Replicator == nil {
		return errors.New("no replicator specified")
	}

	if v.SnapshotDiscoverer == nil {
		return errors.New("no snapshot discoverer specified")
	}

	if v.Context == nil {
		return errors.New("no context specified")
	}

	return nil
}

type ReplicateCohortsToReceiverList []ReplicateCohortsToReceiver

func (v ReplicateCohortsToReceiverList) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	for i := range len(v) {
		if err := v[i].Validate(); err != nil {
			return fmt.Errorf("item at '%d' position not valid; %w", i, err)
		}
	}

	return nil
}
