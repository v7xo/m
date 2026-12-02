package planmngr

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

// nolint
func (s *impl) lockPlanByNameID(_ context.Context, _ objectid.ID) (_ context.Context, _ context.CancelCauseFunc, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to acquire plan run lock; %w", err)
		}
	}()

	return nil, nil, errs.ErrNotImplemented
}
