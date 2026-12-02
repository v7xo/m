package replic

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type ReplicateCohortsParams struct {
	Source                           sresolver.Target
	SnapshotDiscoverer               driver.SnapshotDiscoverer
	Report                           *report.DetailColl
	Receivers                        ReplicateCohortsToReceiverList
	OriginItems                      model.OriginItemInfoList
	PlanUUID                         uuidext.UUID
	ContentFingerprint               bool
	LimitSourceDiscoveryToStorageDir bool
}

func (v *ReplicateCohortsParams) Validate() (err error) {
	if v == nil {
		return nil
	}

	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.PlanUUID == uuidext.Nil {
		return fmt.Errorf("plan UUID can't be '%s'", uuidext.Nil)
	}

	if v.Source == nil {
		return errors.New("no source storage specified")
	}

	if v.SnapshotDiscoverer == nil {
		return errors.New("no snapshot discoverer specified")
	}

	if len(v.Receivers) == 0 {
		return errors.New("no replication receivers specified")
	}

	if len(v.OriginItems) == 0 {
		return errors.New("no origin items specified")
	}

	if err = v.Receivers.Validate(); err != nil {
		return fmt.Errorf("receivers list is not valid; %w", err)
	}

	if err = v.OriginItems.Validate(); err != nil {
		return fmt.Errorf("origin items list is not valid; %w", err)
	}

	uniq := make(map[string]struct{}, len(v.OriginItems))

	for i := range len(v.OriginItems) {
		if _, ok := uniq[v.OriginItems[i].Name]; ok {
			return fmt.Errorf("non-unique item name '%s' occurred among specified origin items", v.OriginItems[i].Name)
		}

		uniq[v.OriginItems[i].Name] = struct{}{}
	}

	return nil
}
