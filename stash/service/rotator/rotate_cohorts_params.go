package rotator

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type RotateCohortsParams struct {
	Report      *report.DetailColl
	Storages    RotateCohortsInStorageList
	OriginItems model.OriginItemInfoList
}

func (v *RotateCohortsParams) Validate() (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if len(v.Storages) == 0 {
		return errors.New("no storages list specified")
	}

	if err = v.Storages.Validate(); err != nil {
		return fmt.Errorf("storages list is not valid; %w", err)
	}

	storageUniq := make(map[objectid.ID]struct{}, len(v.Storages))

	for i, storage := range v.Storages {
		k := storage.Storage.Locator().NameID

		if _, ok := storageUniq[k]; ok {
			return fmt.Errorf("duplicated storage '%s' (by locator name ID '%s') occurred at '%d' position", storage.Storage, k, i)
		}

		storageUniq[k] = struct{}{}
	}

	if len(v.OriginItems) == 0 {
		return errors.New("no origin items specified")
	}

	if err = v.OriginItems.Validate(); err != nil {
		return fmt.Errorf("origin items list is not valid; %w", err)
	}

	originItemLookup := v.OriginItems.UUIDLookup()

	if len(originItemLookup) != len(v.OriginItems) {
		return errors.New("origin items list contains non-unique item(s)")
	}

	for i, item := range v.Storages {
		for _, cohortID := range item.Cohorts {
			if _, ok := originItemLookup[cohortID.OriginItemUUID]; !ok {
				return fmt.Errorf("no origin item specified for cohort ID '%s' specified for storage '%s' at '%d' position", cohortID, item.Storage, i)
			}
		}
	}

	return nil
}
