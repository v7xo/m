package model

import (
	"fmt"
	"strconv"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type RetentionCalculated struct {
	Discovered           SnapshotInfoList
	Retain               SnapshotInfoList
	Remove               SnapshotInfoList
	CohortID             CohortID
	PolicyRetainMinCount int
}

func (v RetentionCalculated) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("cohort ID: ")
	sb.WriteString(v.CohortID.String())

	sb.WriteString(", discovered count: ")
	sb.WriteString(strconv.Itoa(len(v.Discovered)))

	sb.WriteString(", retain count: ")
	sb.WriteString(strconv.Itoa(len(v.Retain)))

	sb.WriteString(", remove count: ")
	sb.WriteString(strconv.Itoa(len(v.Remove)))

	sb.WriteByte(')')

	return sb.String()
}

func (v RetentionCalculated) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if err = v.Discovered.Validate(); err != nil {
		return fmt.Errorf("discovered snapshots list not valid; %w", err)
	}

	if err = v.Retain.Validate(); err != nil {
		return fmt.Errorf("snapshots list to retain not valid; %w", err)
	}

	if err = v.Remove.Validate(); err != nil {
		return fmt.Errorf("snapshots list to remove not valid; %w", err)
	}

	if err = v.CohortID.Validate(); err != nil {
		return err
	}

	if v.PolicyRetainMinCount < 0 {
		return fmt.Errorf("value '%d' of min. retention defined by policy can't be less than zero", v.PolicyRetainMinCount)
	}

	return nil
}

type RetentionCalculatedList []RetentionCalculated

func (v RetentionCalculatedList) Validate() (err error) {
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
