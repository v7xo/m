package driver

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type MakeSnapshotsParams struct {
	PlanRunTimestamp time.Time
	Storage          sresolver.Target
	Report           *report.DetailColl
	PlanName         objectid.ID
	PlanRunID        string
	OriginItems      model.OriginItemInfoList
	PlanUUID         uuidext.UUID
	DryRun           bool
}

func (v *MakeSnapshotsParams) Validate() (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.PlanRunTimestamp.IsZero() {
		return errors.New("plan run timestamp is zero")
	}

	if v.Storage == nil {
		return errors.New("no storage specified")
	}

	if v.PlanName.IsZero() {
		return errors.New("no plan name ID is zero")
	}

	if strings.TrimSpace(v.PlanRunID) == "" {
		return errors.New("plan run ID not specified or contains whitespace symbols only")
	}

	if len(v.OriginItems) == 0 {
		return errors.New("no origin items list specified")
	}

	if err = v.OriginItems.Validate(); err != nil {
		return fmt.Errorf("origin items list not valid; %w", err)
	}

	originItemUniq := make(map[uuidext.UUID]struct{}, len(v.OriginItems))

	for i, originItem := range v.OriginItems {
		if _, ok := originItemUniq[v.OriginItems[i].UUID]; ok {
			return fmt.Errorf("duplicated origin item '%s' occurred at '%d' position of list", originItem, i)
		}

		originItemUniq[originItem.UUID] = struct{}{}
	}

	if v.PlanUUID == uuidext.Nil {
		return fmt.Errorf("plan UUID can't be '%s'", uuid.Nil)
	}

	return nil
}
