package beta

import (
	"context"
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/valonce"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (s *impl) runStagePre(ctx context.Context, st *RunState, rep *report.Stage) error {
	if st.RunID == "" {
		return errors.New("no required plan run ID specified")
	}

	for _, stage := range st.Params.RunStages {
		if !s.stageOrder.HasAll(stage) {
			return fmt.Errorf("stage '%s' is not defined in stage order to run", stage)
		}

		if _, ok := s.stageRunners[stage]; !ok {
			return fmt.Errorf("no stage runner registered for stage '%s'", stage)
		}
	}

	if st.Params.Plan.IsDisabled {
		return errors.New("plan running disabled by plan itself")
	}

	blueprint, ok := st.Params.Plan.Blueprint.(model.PlanBlueprintBeta)
	if !ok {
		return fmt.Errorf(
			"plan blueprint is not '%s' as it expected, specified '%s' is unknown or unsupported",
			stringsext.TypeStringFor[model.PlanBlueprintBeta](),
			stringsext.TypeStringOfVal(st.Params.Plan.Blueprint),
		)
	}

	err := blueprint.Validate()
	if err != nil {
		return err
	}

	s.Log().Info(ctx).Msgf("plan blueprint validation passed; blueprint: %s", blueprint)

	st.Blueprint = &blueprint

	if st.Parallelism = blueprint.Parallelism; st.Parallelism.IsUnspecified() {
		st.Parallelism = syncext.MaxDOPAuto
	}

	st.OriginStorage = valonce.New(
		func(ctx context.Context) (*sresolver.Conn, error) {
			origin, originErr := s.storageResolver.NewConn(ctx, blueprint.Origin)
			if originErr != nil {
				return nil, fmt.Errorf("origin storage unreachable; %w", originErr)
			}

			return origin, nil
		},
	)

	st.OriginItems = valonce.New(
		func(ctx context.Context) (model.OriginItemInfoList, error) {
			disco, discoErr := s.drivers.originDisco(blueprint.Driver.OriginDiscoverer)
			if discoErr != nil {
				return nil, discoErr
			}

			origin, originErr := st.OriginStorage.Eval(ctx)
			if originErr != nil {
				return nil, originErr
			}

			return disco.DiscoverOriginItems(ctx, origin.Target())
		},
	)

	st.SnapshotStorage = valonce.New(
		func(ctx context.Context) (*sresolver.Conn, error) {
			conn, connErr := s.storageResolver.NewConn(ctx, blueprint.Snapshot.Storage)
			if connErr != nil {
				return nil, fmt.Errorf("snapshot storage unreachable; %w", connErr)
			}

			return conn, nil
		},
	)

	st.ReplicationStorage = make([]valonce.Of[*sresolver.Conn], len(blueprint.Replications))

	for i := range blueprint.Replications {
		repl := blueprint.Replications[i]
		if repl.IsDisabled {
			s.Log().Warn(ctx).Msgf("replication '%s' disabled, skip it", blueprint.Replications[i])

			continue
		}

		st.ReplicationStorage[i] = valonce.New(
			func(ctx context.Context) (*sresolver.Conn, error) {
				conn, connErr := s.storageResolver.NewConn(ctx, repl.Spec.Storage)
				if connErr != nil {
					return nil, fmt.Errorf("storage for replication '%s' unreachable; %w", repl, connErr)
				}

				return conn, nil
			},
		)
	}

	return nil
}
