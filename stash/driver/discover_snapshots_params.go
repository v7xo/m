package driver

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
)

type DiscoverSnapshotsParams struct {
	Storage            sresolver.Target
	OriginItemUUID     uuidext.List
	PlanUUID           uuidext.UUID
	LatestByGeneration bool
	LimitToStorageDir  bool
}

func (v *DiscoverSnapshotsParams) Validate() (err error) {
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

	return nil
}
