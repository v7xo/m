package retencalc

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type impl struct {
	fopt.LogOpt
}

func (s *impl) CalcRetentionForCohortID(ctx context.Context, cohortID model.CohortID, snaps model.SnapshotInfoList, pol model.RetentionPolicy) (_ model.RetentionCalculated, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to calculate snapshot retention (snapshot cohort ID '%s', policy '%s'); %w", cohortID, stringsext.Stringer(pol), err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if err = cohortID.Validate(); err != nil {
		return model.RetentionCalculated{}, err
	}

	if err = snaps.Validate(); err != nil {
		return model.RetentionCalculated{}, err
	}

	if err = pol.Validate(); err != nil {
		return model.RetentionCalculated{}, err
	}

	switch polTyped := pol.(type) {
	case model.RetentionPolicyMinimal:
		cohortSnaps := make(model.SnapshotInfoList, 0, min(len(snaps), 1000)) // nolint

		for i := range len(snaps) {
			if snaps[i].CohortID() != cohortID {
				continue
			}

			cohortSnaps = append(cohortSnaps, snaps[i])
		}

		retain, remove := s.calcMinimal(cohortSnaps, polTyped)

		return model.RetentionCalculated{
			CohortID:             cohortID,
			Discovered:           cohortSnaps,
			PolicyRetainMinCount: int(*polTyped.MinCount),
			Remove:               remove,
			Retain:               retain,
		}, nil
	case nil:
		return model.RetentionCalculated{}, fmt.Errorf("%w; no retention policy specified", errs.ErrNilValue)
	default:
		return model.RetentionCalculated{}, fmt.Errorf("type '%s' of retention policy not supported", stringsext.TypeStringOfVal(pol))
	}
}

func (s *impl) CalcRetention(ctx context.Context, snaps model.SnapshotInfoList, pol model.RetentionPolicy) (_ model.RetentionCalculatedList, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to calculate snapshot retention (policy '%s'); %w", stringsext.Stringer(pol), err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if err = snaps.Validate(); err != nil {
		return nil, err
	}

	switch polTyped := pol.(type) {
	case model.RetentionPolicyMinimal:
		if err = polTyped.Validate(); err != nil {
			return nil, err
		}

		cohortLookup := snaps.CohortIDLookup()
		res := make(model.RetentionCalculatedList, 0, len(cohortLookup))

		for cohortID, cohortSnaps := range cohortLookup {
			retain, remove := s.calcMinimal(cohortSnaps, polTyped)

			res = append(
				res,
				model.RetentionCalculated{
					CohortID:             cohortID,
					Discovered:           cohortSnaps,
					PolicyRetainMinCount: int(*polTyped.MinCount),
					Remove:               remove,
					Retain:               retain,
				})
		}

		return res, nil
	case nil:
		return nil, fmt.Errorf("%w; no retention policy specified", errs.ErrNilValue)
	default:
		return nil, fmt.Errorf("type '%s' of retention policy not supported", stringsext.TypeStringOfVal(pol))
	}
}

func (s *impl) calcMinimal(snaps model.SnapshotInfoList, pol model.RetentionPolicyMinimal) (retain, remove model.SnapshotInfoList) {
	if pol.IsDisabledVal {
		return snaps, nil
	}

	snaps.SortByGenerationDesc()

	retainCounter := *pol.MinCount

	for _, snap := range snaps {
		if retainCounter != 0 {
			retainCounter--

			retain = append(retain, snap)

			continue
		}

		remove = append(remove, snap)
	}

	return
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
