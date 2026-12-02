package execext

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
)

type CmdTextOut struct {
	EncCb   EndCallbackFn
	StartCb StartFn
	Log     logext.Logger
	ScanBuf []byte
	Stdin   io.Reader

	// Name represents command name.
	Name string

	// Args specifies command arguments.
	Args []string

	// StdoutMinLines specifies min. count of lines (tokens) expected in the command output.
	//
	// Special value for unlimited count not defined.
	StdoutMinLines int

	// StdoutMaxLines specifies max. count of lines (tokens) expected in the command output.
	//
	// Special value for unlimited count not defined.
	StdoutMaxLines int

	// StdoutEnoughLines specifies count of lines (token) on reaching which to stop output.
	//
	// Only positive value makes sense.
	StdoutEnoughLines int

	// NilTerminator specifies whether to use zero byte as line (token) delimiter in the command output.
	NilTerminator bool

	// RequiresSuperUser indicates whether try to run with super user (for ex., using 'sudo' program).
	RequiresSuperUser bool
}

var _ Cmd = CmdTextOut{}

func (v CmdTextOut) isCmdParams() {}

func (v CmdTextOut) args() []string       { return v.Args }
func (v CmdTextOut) endCb() EndCallbackFn { return v.EncCb }
func (v CmdTextOut) log() logext.Logger   { return v.Log }
func (v CmdTextOut) name() string         { return v.Name }
func (v CmdTextOut) requiresSU() bool     { return v.RequiresSuperUser }
func (v CmdTextOut) startCb() StartFn     { return v.StartCb }
func (v CmdTextOut) stdin() io.Reader     { return v.Stdin }
func (v CmdTextOut) stdout() io.Writer    { return nil }

func (v CmdTextOut) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.StdoutMinLines > v.StdoutMaxLines {
		return errors.New("value of min. lines can't be greater than value of max. lines")
	}

	if v.StdoutMinLines < 0 {
		return errors.New("value of min. lines can't be less than zero")
	}

	if v.StdoutEnoughLines < 0 {
		return errors.New("value of enough count of lines can't be less than zero")
	}

	if v.StdoutEnoughLines > v.StdoutMaxLines && v.StdoutMaxLines != 0 {
		return errors.New("value of enough count of lines can't be greater than max. count of lines")
	}

	if v.StdoutEnoughLines < v.StdoutMinLines && v.StdoutEnoughLines != 0 {
		return errors.New("value of enough count of lines can't be less than min. count of lines")
	}

	if len(v.Name) == 0 {
		return errors.New("no command name specified")
	}

	return
}

func (v CmdTextOut) String() string {
	return cmdParamsString(v.RequiresSuperUser, v.Name, v.Args)
}

func (v CmdTextOut) RunCollectedLines(ctx context.Context) ([][]byte, error) {
	buf := make([][]byte, 0, min(v.StdoutMaxLines, max(v.StdoutEnoughLines, 1)))

	for _, line := range v.RunLines(ctx) {
		if line.HasErr() {
			return nil, line.Err()
		}

		buf = append(buf, slices.Clone(line.MustVal()))
	}

	return buf, nil
}

func (v CmdTextOut) RunLines(ctx context.Context) iter.Seq2[int, mayberr.Of[[]byte]] {
	return func(yield func(int, mayberr.Of[[]byte]) bool) {
		r := cmdExec(ctx, v)

		s := bufio.NewScanner(r)

		if v.NilTerminator {
			s.Split(scanZeroByteLines)
		}

		if v.ScanBuf != nil {
			s.Buffer(v.ScanBuf, cap(v.ScanBuf))
		}

		lineCounter := 0
		brokenOnYield := false
		brokenOnYieldedErr := error(nil)

		for s.Scan() {
			lineCounter++

			var next mayberr.Of[[]byte]

			switch {
			case lineCounter > v.StdoutMaxLines && v.StdoutEnoughLines == 0:
				next = mayberr.Err[[]byte](
					fmt.Errorf("%w; next line read, whereas it not expected; expected max. line count: %d",
						errs.ErrCmdInvalidStandardOutput,
						v.StdoutMaxLines))
			default:
				next = mayberr.Val(s.Bytes())
			}

			if !yield(lineCounter, next) {
				brokenOnYield = true

				break
			}

			if next.HasErr() {
				brokenOnYieldedErr = next.Err()

				break
			} else if v.StdoutEnoughLines == lineCounter {
				break
			}
		}

		finErr := brokenOnYieldedErr

		if s.Err() != nil {
			finErr = errs.Join(finErr, fmt.Errorf("failed to scan command stdout; %w", s.Err()))
		} else if lineCounter < v.StdoutMinLines {
			finErr = errs.Join(finErr, fmt.Errorf("%w; output contains '%d' lines, it is less than expected '%d'", errs.ErrCmdInvalidStandardOutput, lineCounter, v.StdoutMinLines))
		}

		if finErr == nil {
			r.CloseWithError(errStdoutEnoughConsumed)
		} else if brokenOnYield || brokenOnYieldedErr != nil {
			r.CloseWithError(finErr)
		} else {
			r.CloseWithError(errStdoutEnoughConsumed)

			lineCounter++

			yield(lineCounter, mayberr.Err[[]byte](finErr))
		}
	}
}
