package planrunner

import (
	"context"

	"rn.m.vo7.io/vo7io/m/stash/report"
)

type Runner interface {
	RunPlan(ctx context.Context, params Params) report.StageReportList
}
