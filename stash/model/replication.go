package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Replication struct {
	NameID     objectid.ID
	Spec       SnapshotSpec
	IsDisabled bool
}

func (v Replication) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("name ID: ")
	sb.WriteString(v.NameID.String())

	sb.WriteString(", disabled: ")
	sb.WriteString(strconv.FormatBool(v.IsDisabled))

	sb.WriteByte(')')

	return sb.String()
}

func (v Replication) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.NameID.IsZero() {
		return errors.New("name ID can't be zero (empty)")
	}

	if err = v.Spec.Validate(); err != nil {
		return fmt.Errorf("specification is not valid; %w", err)
	}

	return nil
}

type ReplicationList []Replication

func (v ReplicationList) FindByName(n objectid.ID) (Replication, bool) {
	for i := range len(v) {
		if v[i].NameID.Equal(n) {
			return v[i], true
		}
	}

	return Replication{}, false
}

func (v ReplicationList) HasEnabled() bool {
	for i := range len(v) {
		if v[i].IsDisabled {
			continue
		}

		return true
	}

	return false
}

func (v ReplicationList) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	for i := range len(v) {
		if itemErr := v[i].Validate(); itemErr != nil {
			return fmt.Errorf("item at '%d' position is not valid; %w", i, itemErr)
		}
	}

	return nil
}
