package clicontroller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fatih/color"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/fmtr"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/client/stash"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
)

type impl struct {
	fopt.LogOpt

	outputFmtrs *fmtr.Set
	planMngr    planmngr.PlanManager
	planClient  stash.PlanClient
	confSet     confset.Set
}

func (s *impl) List(ctx context.Context, _ io.Reader, out io.Writer) error {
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

func (s *impl) Run(ctx context.Context, r io.Reader, out, errOut io.Writer) error {
	params, err := s.confSet.Confs().Get[*planmngr.RunParams]()
	if err != nil {
		return err
	}

	formatter, err := s.outputFmtrs.Get[report.PlanRun]()
	if err != nil {
		return err
	}

	var prog progress.Progress[report.Detail]

	switch {
	case params.Progress:
		color.NoColor = false
		failColor := color.New(color.FgRed, color.BgYellow)
		fmtHeadBuf := &strings.Builder{}

		fmtHeadFn := func(det report.Detail, detErr error) string {
			fmtHeadBuf.WriteByte('[')
			fmtHeadBuf.WriteString(det.Timestamp().Format(time.TimeOnly))
			fmtHeadBuf.WriteByte(']')

			if !det.OriginItemAttr().IsZero() {
				fmtHeadBuf.WriteString(" [")
				fmtHeadBuf.WriteString(det.OriginItemAttr().Name)
				fmtHeadBuf.WriteRune(']')
			}

			if det.Message() != "" {
				fmtHeadBuf.WriteString(" - ")
				fmtHeadBuf.WriteString(det.Message())
			}

			if detErr != nil {
				fmtHeadBuf.WriteString("\nERR: ")
				fmtHeadBuf.WriteString(detErr.Error())
			}

			return fmtHeadBuf.String()
		}

		progFn := func(det report.Detail) {
			if det == nil {
				return
			}

			fmtHeadBuf.Reset()

			detErr := det.Error()
			if !ptrof.IsNil(detErr) {
				failColor.Fprintln(errOut, fmtHeadFn(det, detErr))

				return
			}

			fmt.Fprintln(errOut, fmtHeadFn(det, nil))
		}

		newProg, progErr := progress.New(progress.Option[report.Detail]().Handler(progFn).Stop(contextext.AppGracefulEnd(ctx)))
		if progErr != nil {
			return progErr
		}

		defer newProg.Stop(false)

		prog = newProg
	}

	rep := s.planMngr.Run(ctx, *params, prog)
	if rep.AggregateErr() != nil {
		err = errors.New("failed to run plan (see report)")
	}

	return errs.Join(err, formatter.Writeln(ctx, out, rep))
}

func New(opts ...OptionFn) (_ CLIController, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{outputFmtrs: fmtr.Default()}
	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	if impl.outputFmtrs == nil {
		return nil, fmt.Errorf("'%s' not supplied", stringsext.TypeStringForExpr(impl.outputFmtrs))
	}

	switch {
	case impl.planClient == nil:
		if impl.planMngr == nil {
			return nil, fmt.Errorf("'%s' not supplied (nil)", stringsext.TypeStringForExpr(impl.planMngr))
		}
	case impl.planMngr != nil:
		return nil,
			fmt.Errorf("'%s' not required and should not be supplied as long as service '%s' supplied",
				stringsext.TypeStringForExpr(impl.planMngr),
				stringsext.TypeStringForExpr(impl.planClient))
	}

	if impl.confSet == nil {
		return nil, fmt.Errorf("'%s' not supplied", stringsext.TypeStringForExpr(impl.confSet))
	}

	return impl, nil
}
