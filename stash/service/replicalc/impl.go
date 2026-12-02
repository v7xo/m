package replicalc

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type impl struct {
	fopt.LogOpt
}

func (s *impl) CalculateReplicationForCohortID(ctx context.Context, cohortID model.CohortID, source, replicas model.SnapshotInfoList) (model.CohortReplicationCalculated, error) {
	sourceCp := source
	replicasCp := replicas
	fl := true

	for i := range len(source) {
		if source[i].CohortID() == cohortID && fl {
			continue
		}

		if source[i].CohortID() == cohortID {
			sourceCp = append(sourceCp, source[i])

			continue
		}

		if !fl {
			continue
		}

		sourceCp = make(model.SnapshotInfoList, i)

		copy(sourceCp, source)

		fl = false
	}

	fl = true

	for i := range len(replicas) {
		if replicas[i].CohortID() == cohortID && fl {
			continue
		}

		if replicas[i].CohortID() == cohortID {
			replicasCp = append(replicasCp, replicas[i])

			continue
		}

		if !fl {
			continue
		}

		replicasCp = make(model.SnapshotInfoList, i)

		copy(replicasCp, replicas)

		fl = false
	}

	res, err := s.CalculateReplication(ctx, sourceCp, replicasCp)
	if err != nil {
		return model.CohortReplicationCalculated{}, err
	}

	switch len(res) {
	case 0:
		return model.CohortReplicationCalculated{CohortID: cohortID}, nil
	case 1:
		return res[0], nil
	default:
		return model.CohortReplicationCalculated{}, fmt.Errorf("unexpected state got as a result of calculation of replication for cohort '%s'", cohortID)
	}
}

func (s *impl) CalculateReplication(ctx context.Context, source, replicas model.SnapshotInfoList) (res model.CohortReplicationCalculatedList, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to calculate replication list; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if len(source) == 0 {
		return nil, nil
	}

	if err = source.Validate(); err != nil {
		return nil, fmt.Errorf("source list not valid; %w", err)
	}

	if err = replicas.Validate(); err != nil {
		return nil, fmt.Errorf("replicas list not valid; %w", err)
	}

	cohortsSources := source.CohortIDLookup()
	cohortsReplicas := replicas.CohortIDLookup()

	for cohortID, cohortSources := range cohortsSources {
		cohortReplicas := cohortsReplicas[cohortID]

		cohortSources.SortByGenerationDesc()
		cohortReplicas.SortByReceivedUUID()

		recentReceivedSourcePointer := -1

		for i, sourceSnap := range cohortSources {
			if _, ok := cohortReplicas.BinarySearchByReceivedUUID(sourceSnap.UUID); ok {
				recentReceivedSourcePointer = i

				break
			}
		}

		if recentReceivedSourcePointer == -1 {
			recentReceivedSourcePointer = len(cohortSources)
		}

		if recentReceivedSourcePointer == 0 {
			continue
		}

		transfer := model.CohortReplicationCalculated{
			CohortID: cohortID,
			Seq:      make([]model.ReplicationCalculatedItem, 0, recentReceivedSourcePointer),
		}

		for i := recentReceivedSourcePointer - 1; i > -1; i-- {
			item := model.ReplicationCalculatedItem{Snapshot: cohortSources[i]}

			if i+1 < len(cohortSources) {
				item.Parent = &cohortSources[i+1]
			}

			transfer.Seq = append(transfer.Seq, item)
		}

		if res == nil {
			res = make(model.CohortReplicationCalculatedList, 0, len(cohortsSources))
		}

		res = append(res, transfer)
	}

	return res, nil
}

func New(opts ...OptionFn) (_ Calc, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	return impl, nil
}
