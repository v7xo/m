package model

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type RetentionPolicyMinimal struct {
	MinCount      *int32
	IsDisabledVal bool
}

var _ RetentionPolicy = RetentionPolicyMinimal{}

func (v RetentionPolicyMinimal) IsRetentionPolicy() {}

func (v RetentionPolicyMinimal) IsDisabled() bool { return v.IsDisabledVal }

func (v RetentionPolicyMinimal) String() string {
	return fmt.Sprintf("(%s, disabled: %v, min. count: %s)", stringsext.TypeStringForExpr(v), v.IsDisabledVal, stringsext.FormatIntPtr(v.MinCount))
}

func (v RetentionPolicyMinimal) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.MinCount == nil {
		return errors.New("minimum count to retain not specified")
	}

	if *v.MinCount < 0 {
		return errors.New("minimum count to retain can't be less than 0")
	}

	return nil
}
