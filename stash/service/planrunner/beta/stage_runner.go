package beta

import (
	"context"

	"rn.m.vo7.io/vo7io/m/stash/report"
)

type (
	StageRunner interface {
		RunPlanStage(ctx context.Context, s *RunState, r *report.Stage, b StageRunnerBaseFn) error
	}

	StageRunnerBaseFn func(ctx context.Context, s *RunState, r *report.Stage) error
)
