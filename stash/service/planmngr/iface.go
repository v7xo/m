package planmngr

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/pagination"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type PlanManager interface {
	List(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (model.PlanList, error)
	Run(ctx context.Context, p RunParams, prog progress.Progress[report.Detail]) report.PlanRun
}
