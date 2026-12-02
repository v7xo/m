package rotator

import (
	"context"
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type RotateCohortsInStorage struct {
	Context                    context.Context // nolint
	Storage                    sresolver.Target
	Discoverer                 driver.SnapshotDiscoverer
	Applier                    driver.RetentionApplier
	Policy                     model.RetentionPolicy
	JobPartitionKey            syncext.JobPartitionKey
	Cohorts                    model.CohortIDList
	IsReplicaStorage           bool
	DryRun                     bool
	LimitDiscoveryToStorageDir bool
}

func (v RotateCohortsInStorage) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Context == nil {
		return errors.New("no context specified")
	}

	if v.Policy == nil {
		return errors.New("no retention policy specified")
	} else if err = v.Policy.Validate(); err != nil {
		return fmt.Errorf("invalid retention policy; %w", err)
	}

	if v.Storage == nil {
		return errors.New("no storage specified")
	}

	if v.Discoverer == nil {
		return errors.New("no snapshot discoverer specified")
	}

	if v.Applier == nil {
		return errors.New("no retention application driver specified")
	}

	if err = v.Cohorts.Validate(); err != nil {
		return fmt.Errorf("cohorts list not valid; %w", err)
	} else if len(v.Cohorts) == 0 {
		return errors.New("no cohorts list specified")
	}

	return nil
}

type RotateCohortsInStorageList []RotateCohortsInStorage

func (v RotateCohortsInStorageList) CohortItemsCount() int {
	ret := 0

	for _, item := range v {
		ret += len(item.Cohorts)
	}

	return ret
}

func (v RotateCohortsInStorageList) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	for i := range len(v) {
		if err := v[i].Validate(); err != nil {
			return fmt.Errorf("input at '%d' position not valid; %w", i, err)
		}
	}

	return nil
}
