package planmngr

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/pagination"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

func (s *impl) List(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (res model.PlanList, err error) {
	st, closer, ctx, err := s.storage.New(ctx)
	if err != nil {
		return
	}

	defer closer()

	return st.PlanList(ctx, model.EntityFilter{}, nil)
}
