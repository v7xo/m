package beta

import (
	"context"
	"fmt"
	"slices"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (s *impl) runStageSnapshot(ctx context.Context, st *RunState, rep *report.Stage) error {
	ctx, originItems, err := s.discoverOriginItems(ctx, st)
	if err != nil || len(originItems) == 0 {
		return err
	}

	if len(originItems) == 0 {
		s.Log().Warn(ctx).Msg(noNeedToMakesnapshots + ", no origin items")
		rep.
			Details.
			Add(
				report.
					NewDetailSnapshot(s.clock.Now(ctx), noNeedToMakesnapshots, ctx).
					WithAddComment(noNeedToMakesnapshots + ", no origin items").
					WithAddTags(report.TagNoOriginItems),
			)

		return nil
	}

	snapStorage, err := st.SnapshotStorage.Eval(ctx)
	if err != nil {
		return err
	}

	snapshotter, err := s.drivers.snapshotter(st.Blueprint.Snapshot.Driver.Snapshotter, st.Blueprint.Driver.Snapshotter)
	if err != nil {
		return err
	}

	snapDisco, err := s.drivers.snapDisco(st.Blueprint.Snapshot.Driver.SnapshotDiscoverer, st.Blueprint.Driver.SnapshotDiscoverer)
	if err != nil {
		return err
	}

	latestSnaps, err := snapDisco.DiscoverSnapshots(
		ctx,
		driver.DiscoverSnapshotsParams{
			LatestByGeneration: true,
			LimitToStorageDir:  st.Blueprint.Snapshot.LimitDiscoveryToStorageDir,
			OriginItemUUID:     originItems.UUIDSlice(),
			PlanUUID:           st.Params.Plan.UUID,
			Storage:            snapStorage.Target(),
		})
	if err != nil {
		return err
	}

	i, originItemsCloned := 0, false
	for i < len(originItems) {
		var (
			originItem = originItems[i]
			latestSnap *model.SnapshotInfo
		)

		for j, item := range latestSnaps {
			if item.MetaName.OriginItemUUID() == originItem.UUID {
				latestSnap = &item
				latestSnaps = slices.Delete(latestSnaps, j, j+1)

				break
			}
		}

		if latestSnap == nil || latestSnap.Generation != originItem.Generation {
			i++

			continue
		}

		logAttrsCtx := report.
			NewAttrsContext().
			Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
			Context(ctx)

		logMsg := fmt.Sprintf(noNeedToMakesnapshots+" for origin item '%s', "+
			"both latest snapshot '%s' and origin item belong to the same change generation '%s' (origin item not differs from latest snapshot)",
			originItem,
			latestSnap.String(),
			latestSnap.Generation)

		s.Log().Trace(logAttrsCtx).Msg(logMsg)
		rep.
			Details.
			Add(
				report.
					NewDetailSnapshot(s.clock.Now(logAttrsCtx), noNeedToMakesnapshots, logAttrsCtx).
					WithAddComment(logMsg).
					WithAddTags(report.TagNoChangesOriginItem),
			)

		if !originItemsCloned {
			originItems, originItemsCloned = slices.Clone(originItems), true
		}

		originItems = slices.Delete(originItems, i, i+1)
	}

	if len(originItems) == 0 {
		return nil
	}

	jobsIn := make(chan syncext.Job[mayberr.Of[model.SnapshotInfo]])
	jobsCompletion := syncext.SchedAndCollect(jobsIn, syncext.SchedAndCollectParams{Partitions: st.Parallelism, IdleTimeout: time.Second})

	err = snapshotter.PutJobsMakeSnapshots(
		ctx,
		driver.MakeSnapshotsParams{
			DryRun:           st.Params.DryRun,
			OriginItems:      originItems,
			PlanName:         st.Params.Plan.NameID,
			PlanRunID:        st.RunID,
			PlanRunTimestamp: st.Timestamp,
			PlanUUID:         st.Params.Plan.UUID,
			Report:           rep.Details,
			Storage:          snapStorage.Target(),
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
