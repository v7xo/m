package driver

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type ApplyRetentionParams struct {
	Storage          sresolver.Target
	Report           *report.DetailColl
	Retention        model.RetentionCalculated
	IsReplicaStorage bool
	DryRun           bool
}

func (v *ApplyRetentionParams) Validate() (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Storage == nil {
		return errors.New("no storage specified")
	}

	if err = v.Retention.Validate(); err != nil {
		return fmt.Errorf("retention params not valid; %w", err)
	}

	return nil
}
