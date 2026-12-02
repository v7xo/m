package model

import (
	"errors"
	"fmt"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

// CohortID represents special ID unique identifying snapshots created within same backup plan and origin.
//
// In other words, it is a lineage ID of snapshots related to same backup plan and origin.
type CohortID struct {
	PlanUUID       uuidext.UUID
	OriginItemUUID uuidext.UUID
}

func (v CohortID) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("snapshot cohort ID '%s' is not valid; %w", v, err), errs.ErrBadArgs)
		}
	}()

	if v.PlanUUID == uuidext.Nil {
		return errors.New("plan UUID can't be zero")
	}

	if v.OriginItemUUID == uuidext.Nil {
		return errors.New("origin item UUID can't be zero")
	}

	return nil
}

func (v CohortID) String() string {
	sb := strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("plan UUID: ")
	sb.WriteString(v.PlanUUID.String())

	sb.WriteString(", origin item UUID: ")
	sb.WriteString(v.OriginItemUUID.String())

	sb.WriteByte(')')

	return sb.String()
}

type CohortIDList []CohortID

func (v CohortIDList) Validate() error {
	for i := range len(v) {
		if err := v[i].Validate(); err != nil {
			return fmt.Errorf("invalid cohort ID at '%d' position; %w", i, err)
		}
	}

	return nil
}
