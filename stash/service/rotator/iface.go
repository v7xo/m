package rotator

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
)

type Rotator interface {
	RotateCohorts(ctx context.Context, p RotateCohortsParams, parallelism syncext.MaxDOP) (<-chan CohortRotationResult, error)
	PutJobsRotateCohorts(ctx context.Context, p RotateCohortsParams, jobs chan<- syncext.Job[CohortRotationResult]) error
}
