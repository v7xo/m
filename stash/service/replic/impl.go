package replic

import (
	"context"
	"errors"
	"fmt"
	"strconv"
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
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc"
)

type impl struct {
	fopt.LogOpt

	clock clock.Clock
	calc  replicalc.Calc
}

func (s *impl) PutJobsReplicateCohorts(ctx context.Context, p ReplicateCohortsParams, jobsIn chan<- syncext.Job[CohortReplicationResult]) error {
	_, err := s.replicateCohorts(ctx, p, jobsIn, nil)

	return err
}

func (s *impl) ReplicateCohorts(ctx context.Context, p ReplicateCohortsParams, parallelism syncext.MaxDOP) (<-chan CohortReplicationResult, error) {
	return s.replicateCohorts(ctx, p, nil, &parallelism)
}

func (s *impl) replicateCohort(
	ctx context.Context,
	p ReplicateCohortsParams,
	recvP ReplicateCohortsToReceiver,
	cohortID model.CohortID,
	cohortSourceSnaps model.SnapshotInfoList,
) (res CohortReplicationResult) {
	res = CohortReplicationResult{
		CohortID:        cohortID,
		JobPartitionKey: recvP.JobPartitionKey,
	}

	var (
		err      error
		resItems ItemReplicationResultList
	)

	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to replicate cohort '%s' to '%s'; %w", cohortID, stringsext.Stringer(recvP.Storage), err)
			res.Result = mayberr.Err[ItemReplicationResultList](err)

			s.Log().Err(ctx, err).Send()

			if p.Report == nil {
				return
			}

			p.Report.Add(report.NewDetailReplication(s.clock.Now(ctx), "", ctx).WithErr(err))

			return
		}

		res.Result = mayberr.Val(resItems)
	}()

	cohortRecvSnaps, err := recvP.SnapshotDiscoverer.DiscoverSnapshots(
		ctx,
		driver.DiscoverSnapshotsParams{
			LimitToStorageDir: recvP.LimitDiscoveryToStorageDir,
			OriginItemUUID:    uuidext.List{cohortID.OriginItemUUID},
			PlanUUID:          cohortID.PlanUUID,
			Storage:           recvP.Storage,
		},
	)
	if err != nil {
		return
	}

	calculated, err := s.calc.CalculateReplicationForCohortID(ctx, cohortID, cohortSourceSnaps, cohortRecvSnaps)
	if err != nil {
		err = fmt.Errorf("failed to calculate replication; %w", err)

		return
	}

	if err = calculated.Validate(); err != nil {
		err = fmt.Errorf("calculated result of replication not valid; %w", err)

		return
	}

	s.Log().Trace(ctx).Msgf("succeeded to calculate replication for cohort '%s' (receiver '%s'):\n%s", cohortID, stringsext.Stringer(recvP.Storage), calculated)

	if p.Report != nil {
		p.Report.Add(
			report.
				NewDetailReplication(s.clock.Now(ctx), "replication calculated (receiver '"+recvP.Storage.String()+"')", ctx).
				WithCalculated(
					report.DetailReplicationCalculated{
						ShouldReplicateCount:    len(calculated.Seq),
						SourceDiscoveredCount:   len(cohortSourceSnaps),
						ReceiverDiscoveredCount: len(cohortRecvSnaps),
					}),
		)
	}

	if len(calculated.Seq) == 0 {
		s.Log().Trace(ctx).Msgf("replication calculation result (see log) points to no need to any snapshot replication")

		return
	}

	toBeReplicatedSnapUUIDs := calculated.Seq.SnapshotUUIDLookup()
	replicatedUUIDs := make(map[uuidext.UUID]struct{}, len(calculated.Seq))
	originalCtx := ctx

	for i, seqItem := range calculated.Seq {
		switch {
		case seqItem.Parent == nil:
			ctx = report.
				NewAttrsContext().
				Obj(attrname.Snapshot, report.ObjectAttrs{Name: seqItem.Snapshot.MetaName.String(), UUID: seqItem.Snapshot.UUID}).
				Context(originalCtx)
		default:
			ctx = report.
				NewAttrsContext().
				Obj(attrname.Snapshot, report.ObjectAttrs{Name: seqItem.Snapshot.MetaName.String(), UUID: seqItem.Snapshot.UUID}).
				Obj(attrname.SnapshotParent, report.ObjectAttrs{Name: seqItem.Parent.MetaName.String(), UUID: seqItem.Parent.UUID}).
				Context(originalCtx)
		}

		switch {
		case i != 0 && seqItem.Parent != nil:
			// check whether parent snapshot to be replicated before (if parent is in sequence of replication).
			if _, ok := toBeReplicatedSnapUUIDs[seqItem.Parent.UUID]; !ok {
				break
			}

			if _, ok := replicatedUUIDs[seqItem.Parent.UUID]; ok {
				break
			}

			resItem := ItemReplicationResult{Item: seqItem, SeqNum: i + 1}

			s.handleErr(
				ctx,
				seqItem,
				i+1,
				fmt.Errorf(
					"unable to replicate item '%s' due to its parent not replicated yet during this replication run; "+
						"among reasons might be invalid input replication sequence",
					seqItem),
				&resItem,
				p.Report,
			)

			resItems = append(resItems, resItem)

			continue
		}

		resItem := s.replicateCohort_SeqItem(ctx, p, recvP, seqItem, i+1)

		resItems = append(resItems, resItem)

		if !resItem.Replica.HasErr() {
			replicatedUUIDs[seqItem.Snapshot.UUID] = struct{}{}
		}
	}

	return
}

func (s *impl) replicateCohort_SeqItem(
	ctx context.Context,
	p ReplicateCohortsParams,
	recvP ReplicateCohortsToReceiver,
	item model.ReplicationCalculatedItem,
	itemSeqNum int,
) (res ItemReplicationResult) {
	res = ItemReplicationResult{
		Item:   item,
		SeqNum: itemSeqNum,
	}

	replica, replicateErr := recvP.Replicator.ReplicateItem(
		ctx,
		driver.ReplicateItemParams{
			ContentFingerprint: p.ContentFingerprint,
			DryRun:             recvP.DryRun,
			Item:               item,
			Receiver:           recvP.Storage,
			Source:             p.Source,
		},
	)
	if replicateErr != nil {
		s.handleErr(ctx, item, itemSeqNum, replicateErr, &res, p.Report)

		return
	}

	res.Replica = mayberr.Val(replica)

	if p.Report == nil {
		return
	}

	p.Report.Add(
		report.
			NewDetailReplication(s.clock.Now(ctx), "replicated '"+item.Snapshot.MetaName.String()+"'", ctx).
			WithReplica(report.ObjectAttrs{Name: replica.MetaName.String(), UUID: replica.UUID}).
			WithReplicaContentFingerprintHex(replica.ContentFingerprintHex).
			WithReplicaSeqNum(itemSeqNum).
			WithAddTags(report.TagReplicaCreated),
	)

	return
}

func (s *impl) handleErr(
	ctx context.Context,
	item model.ReplicationCalculatedItem,
	itemSeqNum int,
	err error,
	res *ItemReplicationResult,
	rep *report.DetailColl,
) {
	err = fmt.Errorf("failed to replicate '%s'; %w", item, err)

	s.Log().Err(ctx, err).Send()

	res.Replica = mayberr.Err[model.SnapshotInfo](err)

	if rep == nil {
		return
	}

	rep.Add(report.NewDetailReplication(s.clock.Now(ctx), "failed to replicate snapshot", ctx).WithErr(err).WithReplicaSeqNum(itemSeqNum))
}

func (s *impl) gatherSourceCohorts(ctx context.Context, p ReplicateCohortsParams) (model.SnapshotInfoCohortIDLookup, error) {
	sourceSnaps, err := p.SnapshotDiscoverer.DiscoverSnapshots(
		ctx,
		driver.DiscoverSnapshotsParams{
			Storage:           p.Source,
			PlanUUID:          p.PlanUUID,
			OriginItemUUID:    p.OriginItems.UUIDSlice(),
			LimitToStorageDir: p.LimitSourceDiscoveryToStorageDir,
		},
	)
	if err != nil {
		return nil, err
	}

	lookup := sourceSnaps.CohortIDLookup()

	for _, originItem := range p.OriginItems {
		originItemSnaps := lookup[model.CohortID{PlanUUID: p.PlanUUID, OriginItemUUID: originItem.UUID}]

		for _, receiver := range p.Receivers {
			logAttrsCtx := report.NewAttrsContext().
				Obj(attrname.OriginItem, report.ObjectAttrs{UUID: originItem.UUID, Name: originItem.Name}).
				Context(receiver.Context)

			if len(originItemSnaps) == 0 {
				s.Log().Trace(logAttrsCtx).Msgf("there are no snapshots related to origin item '%s'", originItem)

				if p.Report == nil {
					continue
				}

				p.Report.Add(
					report.
						NewDetailReplication(s.clock.Now(ctx), "there are no snapshots related to origin item", logAttrsCtx).
						WithAddTags(report.TagNoOriginItemSnapshots),
				)

				continue
			}

			s.Log().Trace(logAttrsCtx).Msgf("discovered '%d' snapshots related to origin item '%s'", len(originItemSnaps), originItem)

			if p.Report == nil {
				continue
			}

			p.Report.Add(report.NewDetailReplication(s.clock.Now(ctx), "discovered '"+strconv.Itoa(len(originItemSnaps))+"' snapshots related to origin item", logAttrsCtx))
		}
	}

	return lookup, nil
}

func (s *impl) replicateCohorts(
	ctx context.Context,
	p ReplicateCohortsParams,
	jobsIn chan<- syncext.Job[CohortReplicationResult],
	parallelism *syncext.MaxDOP,
) (_ <-chan CohortReplicationResult, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to start replication; %w", err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msg("succeeded to start replication")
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

	sourceCohorts, err := s.gatherSourceCohorts(ctx, p)
	if err != nil {
		return nil, err
	}

	if len(sourceCohorts) == 0 {
		return nil, nil
	}

	var (
		jobsEnqueued int
		ownJobsIn    chan syncext.Job[CohortReplicationResult]
	)

	if jobsIn == nil {
		ownJobsIn = make(chan syncext.Job[CohortReplicationResult], len(p.Receivers)*len(sourceCohorts))
		jobsIn = ownJobsIn
	}

	originItemLookup := p.OriginItems.UUIDLookup()

	for i := range p.Receivers {
		recvP := p.Receivers[i]

		for cohortID, cohortSourceSnaps := range sourceCohorts {
			originItem := originItemLookup[cohortID.OriginItemUUID][0]
			job := syncext.NewJob(
				func() CohortReplicationResult {
					logAttrsCtx := report.
						NewAttrsContext().
						Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
						Context(recvP.Context)

					return s.replicateCohort(logAttrsCtx, p, recvP, cohortID, cohortSourceSnaps)
				},
				recvP.JobPartitionKey,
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

func New(opts ...OptionFn) (_ Replicator, err error) {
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
