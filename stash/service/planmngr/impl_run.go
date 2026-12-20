package planmngr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
)

type runReportDownstream[T any] interface {
	progress.Progress[T]

	StopDelivery(wait bool)
}

func (s *impl) Run(ctx context.Context, runP RunParams, downstream progress.Progress[report.Detail]) (rep report.PlanRun) {
	var finishReportSaving func(time.Time, opstatus.Name, error)

	rep = report.PlanRun{
		DryRun:    runP.DryRun,
		NameID:    runP.NameID.AsString(),
		RunParams: poly.Val[any](runP),
		StartTime: s.clock.Now(ctx),
	}

	defer func() {
		rep.FinishTime = s.clock.Now(ctx)

		if finishReportSaving != nil {
			finishReportSaving(rep.FinishTime, rep.Status, rep.AggregateErr())
		}
	}()

	var err error

	defer func() {
		if err != nil {
			rep.Err = errs.AsText(errs.Join(rep.Err, fmt.Errorf("failed to run plan using specified params '%s'; %w", runP, err)))
		}

		rep.Status = errs.TranslateStatus(rep.AggregateErr())
	}()

	switch {
	case runP.RunID == "":
		if runP.RunID, err = uuidext.Rand4BHex(); err != nil {
			return
		}

		rep.RunParams = poly.Val[any](runP)
	}

	rep.RunID = runP.RunID

	logAttrs := attrname.Dict{
		attrname.PlanNameID: runP.NameID.String(),
		attrname.PlanRunID:  runP.RunID,
	}

	if runP.DryRun {
		logAttrs[attrname.DryRun] = true
		ctx = report.
			NewAttrsContext().
			AddReportDetailTags(report.TagDryRun).
			Context(attrname.DictContext(ctx, logAttrs))
	} else {
		ctx = attrname.DictContext(ctx, logAttrs)
	}

	if err = runP.Validate(validation.DefaultValidator()); err != nil {
		return
	}

	finishReportSaving, downstream, err = s.runReportSaving_start(ctx, rep.StartTime, runP, downstream)
	if err != nil {
		return
	}

	switch {
	case !runP.NotAcquireRunLock:
		var freeLock context.CancelCauseFunc

		ctx, freeLock, err = s.lockPlanByNameID(ctx, runP.NameID)
		if err != nil {
			return
		}

		defer freeLock(nil)
	}

	plan, err := s.fetchPlan(ctx, runP.NameID)
	if err != nil {
		return
	}

	ctx = attrname.DictContext(ctx, attrname.Dict{attrname.PlanUUID: plan.UUID.String()})
	rep.Plan = &plan

	switch {
	case !runP.ETag.IsZero():
		if !plan.ETag.Equal(runP.ETag) {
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
		DryRun:                 runP.DryRun,
		Plan:                   plan,
		Progress:               downstream,
		RunID:                  runP.RunID,
		RunStages:              runP.Stages.Vals(),
	}

	stageReps := runner.RunPlan(ctx, runnerParams)

	rep.StageReports = append(rep.StageReports, stageReps...)

	return
}

func (s *impl) runReportSaving_start(
	ctx context.Context,
	startTime time.Time,
	runP RunParams,
	oldDownstream progress.Progress[report.Detail]) (
	finish func(time.Time, opstatus.Name, error),
	newDownstream progress.Progress[report.Detail],
	err error,
) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to prepare report saving; %w", err)
		}
	}()

	if !s.saveRunReport {
		return func(time.Time, opstatus.Name, error) {}, oldDownstream, nil
	}

	file, fileP, err := s.runReportSaving_file(startTime, runP)
	if err != nil {
		return nil, nil, err
	}

	defer func() {
		if err != nil {
			s.Log().Info(ctx).Msgf("finished to save report of plan run to '%s'", fileP)
			file.Close()
			os.Remove(fileP)
		}
	}()

	s.Log().Info(ctx).Msgf("start to save report of plan run to '%s', new file created", fileP)

	yamlEnc := yaml.NewEncoder(file)

	yamlEnc.SetIndent(1)

	saveDownstream, err := progress.Option[any]().Receiver(s.runReportSaving_saveValReceiver(ctx, yamlEnc, file)).Make()
	if err != nil {
		return nil, nil, err
	}

	defer func() {
		if err != nil {
			saveDownstream.StopDelivery(false)
		}
	}()

	newDownstreamP, err := progress.Option[report.Detail]().Receiver(s.runReportSaving_detailReceiver(saveDownstream, oldDownstream)).Make()
	if err != nil {
		return nil, nil, err
	}

	finish = s.runReportSaving_finisher(ctx, yamlEnc, file, saveDownstream, newDownstreamP)

	saveDownstream.Report(report.PlanRun{StartTime: startTime, RunParams: poly.Val[any](runP)})

	return finish, newDownstreamP, nil
}

func (s *impl) runReportSaving_saveValReceiver(ctx context.Context, yamlEnc *yaml.Encoder, file *os.File) func(any) {
	return func(val any) {
		if encErr := yamlEnc.Encode(val); encErr != nil {
			s.Log().Err(ctx, fmt.Errorf("failed to save plan run report value (type '%s'); %w", typestring.TypeStringOfVal(val), encErr)).Send()

			return
		}

		if syncErr := file.Sync(); syncErr != nil {
			s.Log().Err(ctx, fmt.Errorf("failed to sync plan run report file '%s'; %w", file.Name(), syncErr)).Send()
		}
	}
}

func (s *impl) runReportSaving_file(startTime time.Time, runP RunParams) (file *os.File, fileP string, err error) {
	if startTime.IsZero() {
		return nil, "", errors.New("start time is zero")
	}

	if runP.RunID == "" {
		return nil, "", errors.New("no run ID specified")
	}

	if runP.NameID.IsZero() {
		return nil, "", errors.New("no plan name ID specified")
	}

	tsSuf := startTime.UTC().Format("20060102_150405Z0700")

	hostnameSuf, err := os.Hostname()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get this machine host name; %w", err)
	}

	if err = os.MkdirAll(s.saveRunReportDir, 0o744); err != nil {
		return nil, "", err
	}

	const (
		fileExt          = ".yml"
		fileFlags        = os.O_RDWR | os.O_CREATE | os.O_EXCL
		fileAttemptLimit = 9
	)

	fileP = filepath.Join(s.saveRunReportDir, fmt.Sprintf("%s_%s_%s_%s", runP.NameID.AsString(), hostnameSuf, tsSuf, runP.RunID))

	for i := 0; ; i++ {
		suff := ""

		if i != 0 {
			suff = "." + strconv.Itoa(i)
		}

		attemptP := fileP + suff + fileExt

		const filePerm = 0o644

		if file, err = os.OpenFile(attemptP, fileFlags, filePerm); err == nil {
			return file, attemptP, nil
		}

		if i == fileAttemptLimit {
			return nil, "", fmt.Errorf("failed to open file '%s'; %w", attemptP, err)
		}
	}
}

func (s *impl) runReportSaving_finisher(
	ctx context.Context,
	yamlEnc *yaml.Encoder,
	file *os.File,
	saveDownstream runReportDownstream[any],
	newDownstream runReportDownstream[report.Detail],
) func(time.Time, opstatus.Name, error) {
	return func(ft time.Time, st opstatus.Name, aggErr error) {
		saveDownstream.Report(report.PlanRun{FinishTime: ft, Status: st, Err: errs.AsText(aggErr)})
		saveDownstream.StopDelivery(true)
		newDownstream.StopDelivery(true)
		ioext.CloseWithLog(ctx, yamlEnc, s.Log())

		if syncErr := file.Sync(); syncErr != nil {
			s.Log().Err(ctx, fmt.Errorf("failed to sync report file '%s'; %w", file.Name(), syncErr)).Send()
		}

		s.Log().Info(ctx).Msgf("finished to save report of plan run to '%s'", file.Name())
		ioext.CloseWithLog(ctx, file, s.Log())
	}
}

func (s *impl) runReportSaving_detailReceiver(saveDownstream progress.Progress[any], clientDownstream progress.Progress[report.Detail]) func(report.Detail) {
	return func(d report.Detail) {
		if saveDownstream != nil {
			saveDownstream.Report(poly.Val(d))
		}

		if clientDownstream != nil {
			clientDownstream.Report(d)
		}
	}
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
