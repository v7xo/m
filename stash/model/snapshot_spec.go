package model

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type SnapshotSpec struct {
	Driver                     DriverSpec
	Retention                  RetentionPolicy
	Storage                    slocator.Locator
	LimitDiscoveryToStorageDir bool
}

func (v SnapshotSpec) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Retention == nil {
		return errors.New("no retention policy specified")
	}

	if err = v.Retention.Validate(); err != nil {
		return fmt.Errorf("invalid retention policy; %w", err)
	}

	if err = v.Storage.Validate(); err != nil {
		return fmt.Errorf("storage locator not valid; %w", err)
	}

	return nil
}
