package driver

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type ReplicateItemParams struct {
	Source             sresolver.Target
	Receiver           sresolver.Target
	Item               model.ReplicationCalculatedItem
	ContentFingerprint bool
	DryRun             bool
}

func (v *ReplicateItemParams) Validate() (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Source == nil {
		return errors.New("no source specified")
	}

	if v.Receiver == nil {
		return errors.New("no source specified")
	}

	if err = v.Item.Validate(); err != nil {
		return fmt.Errorf("replication item is not valid; %w", err)
	}

	return nil
}
