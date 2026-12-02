package planmngr

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
)

func (s *impl) Run(ctx context.Context, p RunParams, prog progress.Progress[report.Detail]) (rep report.PlanRun) {
	rep = report.PlanRun{
		RunParams: poly.Val[any](p),
		StartTime: s.clock.Now(ctx),
	}

	defer func() { rep.EndTime = s.clock.Now(ctx) }()

	var err error

	defer func() {
		if err != nil {
			rep.Err = errs.AsText(errs.Join(rep.Err, fmt.Errorf("failed to run plan using specified params '%s'; %w", p, err)))
		}

		rep.Status = errs.TranslateStatus(rep.AggregateErr())
	}()

	switch {
	case p.RunID == "":
		if p.RunID, err = uuidext.Rand4BHex(); err != nil {
			return
		}

		rep.RunParams = poly.Val[any](p)
	}

	logAttrs := attrname.Dict{
		attrname.PlanNameID: p.NameID.String(),
		attrname.PlanRunID:  p.RunID,
	}

	if p.DryRun {
		logAttrs[attrname.DryRun] = true
		ctx = report.
			NewAttrsContext().
			AddReportDetailTags(report.TagDryRun).
			Context(attrname.DictContext(ctx, logAttrs))
	} else {
		ctx = attrname.DictContext(ctx, logAttrs)
	}

	if err = p.Validate(validation.DefaultValidator()); err != nil {
		return
	}

	switch {
	case !p.NotAcquireRunLock:
		var freeLock context.CancelCauseFunc

		ctx, freeLock, err = s.lockPlanByNameID(ctx, p.NameID)
		if err != nil {
			return
		}

		defer freeLock(nil)
	}

	plan, err := s.fetchPlan(ctx, p.NameID)
	if err != nil {
		return
	}

	ctx = attrname.DictContext(ctx, attrname.Dict{attrname.PlanUUID: plan.UUID.String()})
	rep.Plan = &plan

	switch {
	case !p.ETag.IsZero():
		if !plan.ETag.Equal(p.ETag) {
			err = fmt.Errorf("%w; current version '%s' of plan doesn't match to expected one specified by params", errs.ErrConflict, plan.ETag)

			return
		}
	default:
		s.Log().Warn(ctx).Msg("required version of plan not speicified, skip version check")
	}

	if plan.Blueprint == nil {
		err = errors.New("plan doesn't define blueprint")

		return
	}

	runner, ok := s.runners[reflect.TypeOf(plan.Blueprint)]
	if !ok {
		err = fmt.Errorf("plan blueprint '%s' not supported", typestring.TypeStringOfVal(plan.Blueprint))

		return
	}

	runnerParams := planrunner.Params{
		CalcReplicaFingerprint: false,
		DryRun:                 p.DryRun,
		Plan:                   plan,
		Progress:               prog,
		RunID:                  p.RunID,
		RunStages:              p.Stages.Vals(),
	}

	stageReps := runner.RunPlan(ctx, runnerParams)

	rep.StageReports = append(rep.StageReports, stageReps...)

	return
}

func (s *impl) fetchPlan(ctx context.Context, nameID objectid.ID) (model.Plan, error) {
	storage, closer, ctx, err := s.storage.New(ctx)
	if err != nil {
		return model.Plan{}, err
	}

	defer closer()

	plans, err := storage.PlanList(ctx, model.EntityFilter{Name: &objectid.List{nameID}}, nil)
	if err != nil {
		return model.Plan{}, err
	} else if len(plans) == 0 {
		return model.Plan{}, fmt.Errorf("%w; plan not found by specified name ID '%s'", errs.ErrNotFound, nameID)
	} else if len(plans) != 1 {
		return model.Plan{}, fmt.Errorf("%w; more than one plan found by specified name ID '%s'", errs.ErrAmbiguousMatch, nameID)
	}

	return plans[0], nil
}
