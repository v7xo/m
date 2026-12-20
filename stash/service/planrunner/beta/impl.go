package beta

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
)

type drivers struct {
	replicatorReg       map[objectid.ID]driver.Replicator
	retentionApplierReg map[objectid.ID]driver.RetentionApplier
	snapshotterReg      map[objectid.ID]driver.Snapshotter
	originDiscoReg      map[objectid.ID]driver.OriginDiscoverer
	snapDiscoReg        map[objectid.ID]driver.SnapshotDiscoverer
	all                 []driver.Driver
}

func (d *drivers) prepare(log logext.Logger) error {
	ctx := contextext.AppShutdownOrBg()
	warnFn := func(iface, anotherImpl, existingImpl string, id objectid.ID) {
		log.
			Warn(ctx).
			Msgf("there is another driver '%s' for '%s' with ID '%s', but driver '%s' with same ID will be used as it specified in the end of driver list",
				anotherImpl,
				iface,
				id,
				existingImpl)
	}

	for i, drv := range slices.Backward(d.all) {
		if drv == nil {
			return fmt.Errorf("nil driver specified at '%d' position of driver list", i)
		}

		id := drv.DriverID()

		if a, ok := drv.(driver.Replicator); ok {
			if e, ok := d.replicatorReg[id]; ok {
				warnFn(stringsext.TypeStringFor[driver.Replicator](), stringsext.TypeStringOfVal(a), stringsext.TypeStringOfVal(e), id)

				continue
			}

			d.replicatorReg[id] = a
		}

		if a, ok := drv.(driver.OriginDiscoverer); ok {
			if e, ok := d.originDiscoReg[id]; ok {
				warnFn(stringsext.TypeStringFor[driver.OriginDiscoverer](), stringsext.TypeStringOfVal(a), stringsext.TypeStringOfVal(e), id)

				continue
			}

			d.originDiscoReg[id] = a
		}

		if a, ok := drv.(driver.Snapshotter); ok {
			if e, ok := d.snapshotterReg[id]; ok {
				warnFn(stringsext.TypeStringFor[driver.Snapshotter](), stringsext.TypeStringOfVal(a), stringsext.TypeStringOfVal(e), id)

				continue
			}

			d.snapshotterReg[id] = a
		}

		if a, ok := drv.(driver.SnapshotDiscoverer); ok {
			if e, ok := d.snapDiscoReg[id]; ok {
				warnFn(stringsext.TypeStringFor[driver.SnapshotDiscoverer](), stringsext.TypeStringOfVal(a), stringsext.TypeStringOfVal(e), id)

				continue
			}

			d.snapDiscoReg[id] = a
		}

		if a, ok := drv.(driver.RetentionApplier); ok {
			if e, ok := d.retentionApplierReg[id]; ok {
				warnFn(stringsext.TypeStringFor[driver.RetentionApplier](), stringsext.TypeStringOfVal(a), stringsext.TypeStringOfVal(e), id)

				continue
			}

			d.retentionApplierReg[id] = a
		}
	}

	return nil
}

func (d *drivers) replicator(id ...objectid.ID) (driver.Replicator, error) {
	selID, err := d.selectID(id...)
	if err != nil {
		return nil, fmt.Errorf("unable to select driver '%s'; %w", stringsext.TypeStringFor[driver.Replicator](), err)
	}

	ret, ok := d.replicatorReg[selID]
	if !ok {
		return nil, errs.Join(errs.ErrNotFound, fmt.Errorf("no driver '%s' found by specified ID '%s'", stringsext.TypeStringFor[driver.Replicator](), id))
	}

	return ret, nil
}

func (d *drivers) retentionApplier(id ...objectid.ID) (driver.RetentionApplier, error) {
	selID, err := d.selectID(id...)
	if err != nil {
		return nil, fmt.Errorf("unable to select driver '%s'; %w", stringsext.TypeStringFor[driver.RetentionApplier](), err)
	}

	ret, ok := d.retentionApplierReg[selID]
	if !ok {
		return nil, errs.Join(errs.ErrNotFound, fmt.Errorf("no driver '%s' found by specified ID '%s'", stringsext.TypeStringFor[driver.RetentionApplier](), id))
	}

	return ret, nil
}

func (d *drivers) snapshotter(id ...objectid.ID) (driver.Snapshotter, error) {
	selID, err := d.selectID(id...)
	if err != nil {
		return nil, fmt.Errorf("unable to select driver '%s'; %w", stringsext.TypeStringFor[driver.Snapshotter](), err)
	}

	ret, ok := d.snapshotterReg[selID]
	if !ok {
		return nil, errs.Join(errs.ErrNotFound, fmt.Errorf("no driver '%s' found by specified ID '%s'", stringsext.TypeStringFor[driver.Snapshotter](), id))
	}

	return ret, nil
}

func (d *drivers) originDisco(id ...objectid.ID) (driver.OriginDiscoverer, error) {
	selID, err := d.selectID(id...)
	if err != nil {
		return nil, fmt.Errorf("unable to select driver '%s'; %w", stringsext.TypeStringFor[driver.OriginDiscoverer](), err)
	}

	ret, ok := d.originDiscoReg[selID]
	if !ok {
		return nil, errs.Join(errs.ErrNotFound, fmt.Errorf("no driver '%s' found by specified ID '%s'", stringsext.TypeStringFor[driver.OriginDiscoverer](), id))
	}

	return ret, nil
}

func (d *drivers) snapDisco(id ...objectid.ID) (driver.SnapshotDiscoverer, error) {
	selID, err := d.selectID(id...)
	if err != nil {
		return nil, fmt.Errorf("unable to select driver '%s'; %w", stringsext.TypeStringFor[driver.SnapshotDiscoverer](), err)
	}

	ret, ok := d.snapDiscoReg[selID]
	if !ok {
		return nil, errs.Join(errs.ErrNotFound, fmt.Errorf("no driver '%s' found by specified ID '%s'", stringsext.TypeStringFor[driver.SnapshotDiscoverer](), id))
	}

	return ret, nil
}

func (*drivers) selectID(id ...objectid.ID) (objectid.ID, error) {
	for i := range len(id) {
		if !id[i].IsZero() {
			return id[i], nil
		}
	}

	return objectid.ID{}, errors.New("no driver ID specified")
}

type impl struct {
	fopt.LogOpt

	drivers         *drivers
	replic          replic.Replicator
	rotator         rotator.Rotator
	storageResolver sresolver.Connector
	clock           clock.Clock
	stageRunners    map[model.Stage]StageRunnerBaseFn
	stageOrder      model.StageList
}

func (s *impl) RunPlan(ctx context.Context, params planrunner.Params) (reps report.StageReportList) {
	if !params.RunStages.Has(model.StagePost) || !params.RunStages.Has(model.StagePre) {
		// stages 'Pre' and 'Post' always presented and run.
		params.RunStages = slices.Clone(params.RunStages)

		if !params.RunStages.Has(model.StagePost) {
			params.RunStages = append(params.RunStages, model.StagePost)
		}

		if !params.RunStages.Has(model.StagePre) {
			params.RunStages = append(params.RunStages, model.StagePre)
		}
	}

	st := &RunState{
		Timestamp: s.clock.Now(ctx),
		Params:    params,
		RunID:     params.RunID,
	}

	s.Log().Info(ctx).Msgf("start to run plan; parameters: %s", st.Params)

	for _, stage := range s.stageOrder {
		if !st.Params.RunStages.Has(stage) {
			continue
		}

		if !s.runPlanStage(ctx, st, stage, &reps) {
			break
		}
	}

	s.Log().Info(ctx).Msgf("finished to run plan; parameters: %s", st.Params)

	return
}

func (s *impl) runPlanStage(ctx context.Context, st *RunState, stage model.Stage, stagesReps *report.StageReportList) (toNextStage bool) {
	repDets := report.NewDetailColl(st.Params.Progress)
	rep := &report.Stage{
		StartTime: s.clock.Now(ctx),
		Stage:     enum.Val(stage),
		Details:   repDets,
	}

	var stageErr error

	defer func() {
		if stageErr != nil {
			stageErr = fmt.Errorf("failed to run stage '%s (run ID %s)'; %w", stage, st.RunID, stageErr)

			rep.Err = errs.AsText(stageErr)

			s.Log().Err(ctx, stageErr).Send()
			repDets.Add(report.NewDetailCommon(s.clock.Now(ctx), fmt.Sprintf("failed to run stage '%s (run ID %s)'", stage, st.RunID), ctx))

			toNextStage = !stage.IsPre()
			rep.FinishTime = s.clock.Now(ctx)

			*stagesReps = append(*stagesReps, *rep)

			return
		}

		s.Log().Info(ctx).Msgf("succeeded to run stage '%s (run ID %s)'", stage, st.RunID)
		repDets.Add(report.NewDetailCommon(s.clock.Now(ctx), fmt.Sprintf("succeeded to run stage '%s (run ID %s)'", stage, st.RunID), ctx))

		toNextStage = true
		rep.FinishTime = s.clock.Now(ctx)

		*stagesReps = append(*stagesReps, *rep)
	}()

	runner, ok := s.stageRunners[stage]
	if !ok {
		stageErr = fmt.Errorf("no stage runner registered for stage '%s'", stage)

		return
	}

	func() {
		defer func() { stageErr = errs.Join(stageErr, errs.PanicErr(recover())) }()

		stageErr = runner(ctx, st, rep)
	}()

	return
}

func (s *impl) discoverOriginItems(ctx context.Context, st *RunState) (context.Context, model.OriginItemInfoList, error) {
	ctx = report.
		NewAttrsContext().
		Obj(attrname.OriginStorage, report.ObjectAttrs{Name: st.Blueprint.Origin.NameID.String()}).
		Context(ctx)

	originItems, err := st.OriginItems.Eval(ctx)
	if err != nil {
		return ctx, nil, err
	}

	return ctx, originItems, nil
}

func New(opts ...OptionFn) (_ planrunner.Runner, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{
		drivers: &drivers{
			replicatorReg:       map[objectid.ID]driver.Replicator{},
			retentionApplierReg: map[objectid.ID]driver.RetentionApplier{},
			snapshotterReg:      map[objectid.ID]driver.Snapshotter{},
			originDiscoReg:      map[objectid.ID]driver.OriginDiscoverer{},
			snapDiscoReg:        map[objectid.ID]driver.SnapshotDiscoverer{},
		},
		stageOrder: model.StageList{
			model.StagePre,
			model.StageSnapshot,
			model.StageReplication,
			model.StageReplicaRetention,
			model.StageSnapshotRetention,
			model.StagePost,
		},
	}

	impl.stageRunners = map[model.Stage]StageRunnerBaseFn{
		model.StagePost:              impl.runStagePost,
		model.StagePre:               impl.runStagePre,
		model.StageReplicaRetention:  impl.runStageReplicaRetention,
		model.StageReplication:       impl.runStageReplication,
		model.StageSnapshot:          impl.runStageSnapshot,
		model.StageSnapshotRetention: impl.runStageSnapshotRetention,
	}

	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	if !impl.stageOrder.Has(model.StagePre) || !impl.stageOrder.Has(model.StagePost) ||
		impl.stageOrder[0] != model.StagePre || impl.stageOrder[len(impl.stageOrder)-1] != model.StagePost {
		return nil, fmt.Errorf("stage order must contain mandatory stages '%s' and '%s', first at 0 position and latter at the end of order", model.StagePre, model.StagePost)
	}

	if impl.replic == nil {
		return nil, fmt.Errorf("no service '%s' specified", stringsext.TypeStringForExpr(impl.replic))
	}

	if impl.rotator == nil {
		return nil, fmt.Errorf("no service '%s' specified", stringsext.TypeStringForExpr(impl.rotator))
	}

	if impl.storageResolver == nil {
		return nil, fmt.Errorf("no service '%s' specified", stringsext.TypeStringForExpr(impl.storageResolver))
	}

	if err = impl.drivers.prepare(impl.Log()); err != nil {
		return nil, err
	}

	switch {
	case impl.clock == nil:
		if impl.clock, err = clock.New(clock.Option().Log(impl.Log())); err != nil {
			return nil, err
		}
	}

	return impl, nil
}
