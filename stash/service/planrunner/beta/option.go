package beta

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
)

type OptionFn func(*impl) error

func (o OptionFn) Log(val logext.Logger) OptionFn { return fopt.WithLogScope(o, val, LogScope) }

func (o OptionFn) Drivers(val []driver.Driver) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.drivers.all = val })
}

func (o OptionFn) DriverAppend(val ...driver.Driver) OptionFn {
	return fopt.Chain(o, func(t *impl) { t.drivers.all = append(t.drivers.all, val...) })
}

func (o OptionFn) Clock(val clock.Clock) OptionFn {
	return fopt.Chain(o, func(i *impl) { i.clock = val })
}

func (o OptionFn) StorageConnector(val sresolver.Connector) OptionFn {
	return fopt.Chain(o, func(i *impl) { i.storageResolver = val })
}

func (o OptionFn) OverrideStageOrder(val model.StageList) OptionFn {
	return fopt.Chain(o, func(i *impl) { i.stageOrder = val })
}

func (o OptionFn) Replicator(val replic.Replicator) OptionFn {
	return fopt.Chain(o, func(i *impl) { i.replic = val })
}

func (o OptionFn) Rotator(val rotator.Rotator) OptionFn {
	return fopt.Chain(o, func(i *impl) { i.rotator = val })
}

func (o OptionFn) OverrideStageRunner(stage model.Stage, r StageRunner) OptionFn {
	return fopt.ChainErr(
		o,
		func(i *impl) error {
			if stage.IsUnspecified() {
				return fmt.Errorf("unable to apply stage runner option, stage can't be '%s'", stage)
			}

			if r == nil {
				delete(i.stageRunners, stage)

				return nil
			}

			b, ok := i.stageRunners[stage]

			if !ok {
				switch stage {
				case model.StagePost:
					b = i.runStagePost
				case model.StagePre:
					b = i.runStagePre
				case model.StageSnapshot:
					b = i.runStageSnapshot
				case model.StageReplication:
					b = i.runStageReplication
				case model.StageSnapshotRetention:
					b = i.runStageSnapshotRetention
				case model.StageReplicaRetention:
					b = i.runStageReplicaRetention
				case model.StageUnspecified:
				}
			}

			i.stageRunners[stage] = func(ctx context.Context, s *RunState, rep *report.Stage) error {
				return r.RunPlanStage(ctx, s, rep, b)
			}

			return nil
		},
	)
}

func Option() OptionFn { return fopt.Nop[impl] }
