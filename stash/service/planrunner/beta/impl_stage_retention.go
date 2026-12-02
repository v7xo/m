package beta

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
)

func (s *impl) runStageRetention_do(ctx context.Context, st *RunState, rep *report.DetailColl, originItems model.OriginItemInfoList, p []storageRetentionDoingParams) error {
	storages, err := s.runStageRetention_prepareStoragesSpec(st, rep, originItems, p)
	if err != nil {
		return err
	} else if len(storages) == 0 {
		return errors.New("unable to do retention, no any storage reachable (see logs and report)")
	}

	jobsIn := make(chan syncext.Job[rotator.CohortRotationResult])
	jobsCompletion := syncext.SchedAndCollect(jobsIn, syncext.SchedAndCollectParams{Partitions: st.Parallelism, IdleTimeout: time.Second})

	err = s.rotator.PutJobsRotateCohorts(
		ctx,
		rotator.RotateCohortsParams{
			OriginItems: originItems,
			Report:      rep,
			Storages:    storages,
		},
		jobsIn)

	close(jobsIn)

	if err != nil {
		return err
	}

	<-jobsCompletion

	return nil
}

func (s *impl) runStageRetention_prepareStoragesSpec(
	st *RunState,
	rep *report.DetailColl,
	originItems model.OriginItemInfoList,
	storagesParams []storageRetentionDoingParams,
) (rotator.RotateCohortsInStorageList, error) {
	dop, err := st.Parallelism.Effective()
	if err != nil {
		return nil, err
	}

	cohorts := make(model.CohortIDList, len(originItems))
	for i := range len(cohorts) {
		cohorts[i] = model.CohortID{PlanUUID: st.Params.Plan.UUID, OriginItemUUID: originItems[i].UUID}
	}

	dop = min(dop, len(storagesParams))

	var (
		wg       = &sync.WaitGroup{}
		storages = make([]*rotator.RotateCohortsInStorage, len(storagesParams))
		logErrFn = func(ctx context.Context, err error) {
			s.Log().Err(ctx, fmt.Errorf("%s; %w", failedPrepareForRetentionMsg, err)).Send()
			rep.Add(report.NewDetailRetention(s.clock.Now(ctx), failedPrepareForRetentionMsg, ctx).WithErr(err))
		}
	)

	for range dop {
		wg.Go(
			func() {
				for i, storageParams := range storagesParams {
					ctx := storageParams.Context

					disco, err := s.drivers.snapDisco(storageParams.Spec.Driver.SnapshotDiscoverer, st.Blueprint.Driver.SnapshotDiscoverer)
					if err != nil {
						logErrFn(ctx, err)

						continue
					}

					applier, err := s.drivers.retentionApplier(storageParams.Spec.Driver.RetentionApplier, st.Blueprint.Driver.RetentionApplier)
					if err != nil {
						logErrFn(ctx, err)

						continue
					}

					storage, err := storageParams.Storage.Eval(ctx)
					if err != nil {
						logErrFn(ctx, err)

						continue
					}

					storages[i] = &rotator.RotateCohortsInStorage{
						// all retention maintenance related to storage must be executed one-by-one (no parallel).
						JobPartitionKey:            syncext.JobPartitionKey("retention_" + strconv.Itoa(i)),
						Applier:                    applier,
						Cohorts:                    cohorts,
						Context:                    ctx,
						Discoverer:                 disco,
						DryRun:                     st.Params.DryRun,
						IsReplicaStorage:           storageParams.IsReplicaStorage,
						LimitDiscoveryToStorageDir: storageParams.Spec.LimitDiscoveryToStorageDir,
						Policy:                     storageParams.Spec.Retention,
						Storage:                    storage.Target(),
					}
				}
			},
		)
	}

	wg.Wait()

	var ret rotator.RotateCohortsInStorageList

	for i := range storages {
		if storages[i] == nil {
			// no need for replication or error (see above).
			continue
		}

		ret = append(ret, *storages[i])
	}

	return ret, nil
}
