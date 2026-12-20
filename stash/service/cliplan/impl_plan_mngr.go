package cliplan

import (
	"context"
	"errors"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

var _ CLIPlan = &implUseMngr{}

type implUseMngr struct{ *impl }

func (s *implUseMngr) List(ctx context.Context, in io.Reader, out io.Writer) error {
	formatter, err := s.outputFmtrs.Get[model.PlanList]()
	if err != nil {
		return err
	}

	list, err := s.planMngr.List(ctx, model.EntityFilter{}, nil)
	if err != nil {
		return err
	}

	return formatter.Writeln(ctx, out, list)
}

func (s *implUseMngr) Run(ctx context.Context, in io.Reader, out, errOut io.Writer) error {
	params, err := s.confSet.Confs().Get[*planmngr.RunParams]()
	if err != nil {
		return err
	}

	formatter, err := s.outputFmtrs.Get[report.PlanRun]()
	if err != nil {
		return err
	}

	var (
		prog     progress.Progress[report.Detail]
		progStop func(bool)
	)

	switch {
	case params.Progress:
		if prog, progStop, err = s.runProgress(ctx, errOut); err != nil {
			return err
		}

		defer progStop(false)
	}

	rep := s.planMngr.Run(ctx, *params, prog)
	if rep.AggregateErr() != nil {
		err = errors.New("failed to run plan (see report)")
	}

	return errs.Join(err, formatter.Writeln(ctx, out, rep))
}
