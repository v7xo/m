package beta

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
)

func (s *impl) runStageReplication(ctx context.Context, st *RunState, rep *report.Stage) error {
	ctx, originItems, err := s.discoverOriginItems(ctx, st)
	if err != nil {
		return err
	}

	if len(originItems) == 0 {
		s.Log().Warn(ctx).Msg("no need to run replication, no origin items")
		rep.Details.Add(report.NewDetailReplication(s.clock.Now(ctx), "no need to run replication, no origin items", ctx).WithAddTags(report.TagNoOriginItems))

		return nil
	}

	ctx = report.
		NewAttrsContext().
		Obj(attrname.SnapshotStorage, report.ObjectAttrs{Name: st.Blueprint.Snapshot.Storage.NameID.String()}).
		Context(ctx)

	if !st.Blueprint.Replications.HasEnabled() {
		switch len(st.Blueprint.Replications) {
		case 0:
			for i := range len(originItems) {
				logAttrsCtx := report.NewAttrsContext().
					Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItems[i].Name, UUID: originItems[i].UUID}).
					Context(ctx)

				s.Log().Trace(logAttrsCtx).Msgf("plan not defines replication, nothing to replicate")
				rep.Details.Add(
					report.
						NewDetailReplication(s.clock.Now(logAttrsCtx), "plan not defines replication, nothing to replicate", logAttrsCtx).
						WithAddTags(report.TagNoDefinedReplication),
				)
			}
		default:
			for i := range len(originItems) {
				for j := range len(st.Blueprint.Replications) {
					logAttrsCtx := report.NewAttrsContext().
						Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItems[i].Name, UUID: originItems[i].UUID}).
						Obj(attrname.Replication, report.ObjectAttrs{Name: st.Blueprint.Replications[j].NameID.String()}).
						Context(ctx)

					s.Log().Trace(logAttrsCtx).Msgf(replicationDisabledMsg)
					rep.Details.Add(
						report.
							NewDetailReplication(s.clock.Now(logAttrsCtx), replicationDisabledMsg, logAttrsCtx).
							WithAddTags(report.TagReplicationDisabled),
					)
				}
			}
		}

		return nil
	}

	snapshotDiscoverer, err := s.drivers.snapDisco(st.Blueprint.Snapshot.Driver.SnapshotDiscoverer, st.Blueprint.Driver.SnapshotDiscoverer)
	if err != nil {
		return err
	}

	receiversSpec, err := s.runStageReplication_prepareReceiversSpec(ctx, st, rep.Details, originItems)
	if err != nil {
		return err
	} else if len(receiversSpec) == 0 {
		return errors.New("unable to do replicate, no any replication (receiver) storage reachable (see logs and report)")
	}

	snapshotStorage, err := st.SnapshotStorage.Eval(ctx)
	if err != nil {
		return err
	}

	jobsIn := make(chan syncext.Job[replic.CohortReplicationResult])
	jobsCompletion := syncext.SchedAndCollect(jobsIn, syncext.SchedAndCollectParams{Partitions: st.Parallelism, IdleTimeout: time.Second})

	err = s.replic.PutJobsReplicateCohorts(
		ctx,
		replic.ReplicateCohortsParams{
			ContentFingerprint:               st.Params.CalcReplicaFingerprint,
			LimitSourceDiscoveryToStorageDir: st.Blueprint.Snapshot.LimitDiscoveryToStorageDir,
			OriginItems:                      originItems,
			PlanUUID:                         st.Params.Plan.UUID,
			Receivers:                        receiversSpec,
			Report:                           rep.Details,
			SnapshotDiscoverer:               snapshotDiscoverer,
			Source:                           snapshotStorage.Target(),
		},
		jobsIn,
	)

	close(jobsIn)

	if err != nil {
		return err
	}

	<-jobsCompletion

	return nil
}

func (s *impl) runStageReplication_prepareReceiversSpec(
	ctx context.Context,
	st *RunState,
	rep *report.DetailColl,
	originItems model.OriginItemInfoList,
) (replic.ReplicateCohortsToReceiverList, error) {
	dop, err := st.Parallelism.Effective()
	if err != nil {
		return nil, err
	}

	dop = min(dop, len(st.Blueprint.Replications))

	type item struct {
		replication model.Replication
		index       int
	}

	items := make(chan item, len(st.Blueprint.Replications))

	for i := range len(st.Blueprint.Replications) {
		items <- item{replication: st.Blueprint.Replications[i], index: i}
	}

	close(items)

	var (
		wg       = &sync.WaitGroup{}
		buf      = make([]*replic.ReplicateCohortsToReceiver, len(items))
		logErrFn = func(ctx context.Context, localErr error, r model.Replication, o model.OriginItemInfoList) {
			for j := range len(o) {
				logAttrsCtx := report.
					NewAttrsContext().
					Obj(attrname.OriginItem, report.ObjectAttrs{Name: o[j].Name, UUID: o[j].UUID}).
					Context(ctx)

				s.Log().Err(logAttrsCtx, localErr).Msgf("failed to prepare for replication '%s'", r)
				rep.Add(report.NewDetailReplication(s.clock.Now(logAttrsCtx), "failed to prepare for replication", logAttrsCtx).WithErr(localErr))
			}
		}
	)

	for range dop {
		wg.Go(
			func() {
				for item := range items {
					logAttrsCtx := report.
						NewAttrsContext().
						Obj(attrname.Replication, report.ObjectAttrs{Name: item.replication.NameID.String()}).
						Obj(attrname.ReplicaStorage, report.ObjectAttrs{Name: item.replication.Spec.Storage.NameID.String()}).
						Context(ctx)

					if item.replication.IsDisabled {
						for j := range len(originItems) {
							logAttrsCtx2 := report.
								NewAttrsContext().
								Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItems[j].Name, UUID: originItems[j].UUID}).
								Context(logAttrsCtx)

							s.Log().Trace(logAttrsCtx2).Msgf("replication '%s' disabled, skip it", item.replication)
							rep.Add(
								report.
									NewDetailReplication(s.clock.Now(logAttrsCtx2), "replication disabled, skip it", logAttrsCtx2).
									WithAddTags(report.TagReplicationDisabled),
							)
						}

						continue
					}

					snapDisco, localErr := s.drivers.snapDisco(item.replication.Spec.Driver.SnapshotDiscoverer, st.Blueprint.Driver.SnapshotDiscoverer)
					if localErr != nil {
						logErrFn(logAttrsCtx, localErr, item.replication, originItems)

						continue
					}

					replicator, localErr := s.drivers.replicator(item.replication.Spec.Driver.Replicator, st.Blueprint.Driver.Replicator)
					if localErr != nil {
						logErrFn(logAttrsCtx, localErr, item.replication, originItems)

						continue
					}

					storage, localErr := st.ReplicationStorage[item.index].Eval(logAttrsCtx)
					if localErr != nil {
						logErrFn(logAttrsCtx, localErr, item.replication, originItems)

						continue
					}

					buf[item.index] = &replic.ReplicateCohortsToReceiver{
						// replication serves cohorts in one-by-one approach.
						JobPartitionKey:            syncext.JobPartitionKey("replication_" + strconv.Itoa(item.index)),
						Context:                    logAttrsCtx,
						DryRun:                     st.Params.DryRun,
						LimitDiscoveryToStorageDir: item.replication.Spec.LimitDiscoveryToStorageDir,
						Replicator:                 replicator,
						SnapshotDiscoverer:         snapDisco,
						Storage:                    storage.Target(),
					}
				}
			},
		)
	}

	wg.Wait()

	var ret replic.ReplicateCohortsToReceiverList

	for i := range buf {
		if buf[i] == nil {
			// no need for replication or error (see above).
			continue
		}

		ret = append(ret, *buf[i])
	}

	return ret, nil
}
