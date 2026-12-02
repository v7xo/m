package rotator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc"
)

type impl struct {
	fopt.LogOpt

	calc  retencalc.Calc
	clock clock.Clock
}

func (s *impl) RotateCohorts(ctx context.Context, p RotateCohortsParams, parallelism syncext.MaxDOP) (<-chan CohortRotationResult, error) {
	return s.rotateCohorts(ctx, p, nil, &parallelism)
}

func (s *impl) PutJobsRotateCohorts(ctx context.Context, p RotateCohortsParams, jobs chan<- syncext.Job[CohortRotationResult]) error {
	_, err := s.rotateCohorts(ctx, p, jobs, nil)

	return err
}

func (s *impl) rotateCohort(ctx context.Context, p RotateCohortsInStorage, cohortID model.CohortID, rep *report.DetailColl) (res CohortRotationResult) {
	res = CohortRotationResult{
		CohortID:        cohortID,
		JobPartitionKey: p.JobPartitionKey,
	}

	var err error

	defer func() {
		if err != nil {
			res.Result = mayberr.Err[RotationResult](fmt.Errorf("failed to rotate cohort '%s' (storage '%s'); %w", cohortID, stringsext.Stringer(p.Storage), err))
		}
	}()

	cohortSnaps, err := p.Discoverer.DiscoverSnapshots(
		ctx,
		driver.DiscoverSnapshotsParams{
			LimitToStorageDir: p.LimitDiscoveryToStorageDir,
			OriginItemUUID:    uuidext.List{cohortID.OriginItemUUID},
			PlanUUID:          cohortID.PlanUUID,
			Storage:           p.Storage,
		},
	)
	if err != nil {
		return
	}

	calculated, err := s.calc.CalcRetentionForCohortID(ctx, cohortID, cohortSnaps, p.Policy)
	if err != nil {
		return
	}

	s.Log().Info(ctx).Msgf("retention '%s' calculated for cohort '%s' (storage '%s')", calculated, cohortID, p.Storage)

	if rep != nil {
		rep.Add(
			report.
				NewDetailRetention(s.clock.Now(ctx), "retention calculated (storage '"+p.Storage.String()+"')", ctx).
				WithCalculated(
					report.DetailRetentionCalculated{
						DiscoveredCount:      len(calculated.Discovered),
						PolicyRetainMinCount: calculated.PolicyRetainMinCount,
						ShouldDeleteCount:    len(calculated.Remove),
						ShouldRetainCount:    len(calculated.Retain),
					}),
		)
	}

	removalErrs, err := p.Applier.ApplyRetention(
		ctx,
		driver.ApplyRetentionParams{
			Storage:          p.Storage,
			Retention:        calculated,
			Report:           rep,
			IsReplicaStorage: p.IsReplicaStorage,
			DryRun:           p.DryRun,
		})
	if err != nil {
		return
	}

	res.Result = mayberr.Val(RotationResult{ShouldRetain: calculated.Retain, ShouldRemove: calculated.Remove, Removal: removalErrs})

	if rep == nil {
		return
	}

	failedCount := 0

	for i := range len(removalErrs) {
		if removalErrs[i] != nil {
			failedCount++
		}
	}

	rep.Add(report.NewDetailRetention(s.clock.Now(ctx), "retention done", ctx).WithFailedDeletionsCount(failedCount))

	return
}

func (s *impl) rotateCohorts(ctx context.Context, p RotateCohortsParams, jobsIn chan<- syncext.Job[CohortRotationResult], parallelism *syncext.MaxDOP) (_ <-chan CohortRotationResult, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to start rotation; %w", err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Info(ctx).Msg("succeeded to start rotation")
	}()

	if err = p.Validate(); err != nil {
		return nil, err
	}

	switch {
	case parallelism == nil:
		if jobsIn == nil {
			return nil, errors.New("jobs input channel expected to be not nil")
		}
	case jobsIn != nil:
		return nil, errors.New("jobs input channel expected to be nil")
	default:
		if err = parallelism.Validate(); err != nil {
			return nil, err
		}
	}

	cohortsCount := p.Storages.CohortItemsCount()
	if cohortsCount == 0 {
		return nil, nil
	}

	var (
		jobsEnqueued int
		ownJobsIn    chan syncext.Job[CohortRotationResult]
	)

	if jobsIn == nil {
		ownJobsIn = make(chan syncext.Job[CohortRotationResult], cohortsCount)
		jobsIn = ownJobsIn
	}

	originItemsLookup := p.OriginItems.UUIDLookup()

	for i := range p.Storages {
		storage := p.Storages[i]

		for j := range storage.Cohorts {
			cohortID := storage.Cohorts[j]
			originItem := originItemsLookup[cohortID.OriginItemUUID][0]
			job := syncext.NewJob(
				func() CohortRotationResult {
					logAttrsCtx := report.
						NewAttrsContext().
						Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
						Context(storage.Context)

					return s.rotateCohort(logAttrsCtx, storage, cohortID, p.Report)
				},
				storage.JobPartitionKey,
			)

			select {
			case jobsIn <- job:
				jobsEnqueued++
			case <-ctx.Done():
				switch {
				case jobsEnqueued == 0:
					if ownJobsIn != nil {
						close(ownJobsIn)
					}

					return nil, context.Cause(ctx)
				case ownJobsIn == nil:
					return nil, nil
				}

				close(ownJobsIn)

				return nil, context.Cause(ctx)
			}
		}
	}

	if ownJobsIn == nil {
		return nil, nil
	}

	close(ownJobsIn)

	return syncext.Sched(ownJobsIn, *parallelism, time.Second, len(ownJobsIn)), nil
}

func New(opts ...OptionFn) (_ Rotator, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	if impl.calc == nil {
		return nil, fmt.Errorf("no service '%s' specified", stringsext.TypeStringForExpr(impl.calc))
	}

	switch {
	case impl.clock == nil:
		if impl.clock, err = clock.New(clock.Option().Log(impl.Log())); err != nil {
			return nil, err
		}
	}

	return impl, nil
}
