package cliplan

import (
	"context"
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
	"rn.m.vo7.io/vo7io/m/stash/client/stash"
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

func (*impl) runProgress(ctx context.Context, out io.Writer) (prog progress.Progress[report.Detail], stop func(bool), err error) {
	color.NoColor = false
	failColor := color.New(color.FgRed, color.BgYellow)
	fmtHeadBuf := &strings.Builder{}

	fmtHeadFn := func(det report.Detail, detErr error) string {
		fmtHeadBuf.WriteByte('[')
		fmtHeadBuf.WriteString(det.Timestamp().Format(time.TimeOnly))
		fmtHeadBuf.WriteByte(']')

		if !det.OriginItemAttr().IsZero() {
			fmtHeadBuf.WriteString(" [ ")
			fmtHeadBuf.WriteString(det.OriginItemAttr().Name)
			fmtHeadBuf.WriteString(" ]")
		}

		if det.Message() != "" {
			fmtHeadBuf.WriteString(" ")
			fmtHeadBuf.WriteString(det.Message())
		}

		if detErr != nil {
			fmtHeadBuf.WriteString("\nERR: ")
			fmtHeadBuf.WriteString(detErr.Error())
		}

		return fmtHeadBuf.String()
	}

	recvFn := func(det report.Detail) {
		if det == nil {
			return
		}

		fmtHeadBuf.Reset()

		detErr := det.Error()
		if !ptrof.IsNil(detErr) {
			failColor.Fprintln(out, fmtHeadFn(det, detErr))

			return
		}

		fmt.Fprintln(out, fmtHeadFn(det, nil))
	}

	newProg, err := progress.New(progress.Option[report.Detail]().Receiver(recvFn).StopDelivery(contextext.AppGracefulEnd(ctx)))
	if err != nil {
		return nil, nil, err
	}

	return newProg, newProg.StopDelivery, nil
}

func New(opts ...OptionFn) (_ CLIPlan, err error) {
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

	var use CLIPlan

	switch {
	case impl.planClient != nil:
		if impl.planMngr != nil {
			return nil,
				fmt.Errorf("'%s' not required and should not be supplied as long as service '%s' supplied",
					stringsext.TypeStringForExpr(impl.planMngr),
					stringsext.TypeStringForExpr(impl.planClient))
		}

		// use Plan gRPC API client.
		use = &implUseClient{impl}
	case impl.planMngr != nil:
		// use Plan manager directly.
		use = &implUseMngr{impl}
	default:
		return nil, fmt.Errorf("'%s' not supplied", stringsext.TypeStringForExpr(impl.planMngr))
	}

	if impl.confSet == nil {
		return nil, fmt.Errorf("'%s' not supplied", stringsext.TypeStringForExpr(impl.confSet))
	}

	return use, nil
}
