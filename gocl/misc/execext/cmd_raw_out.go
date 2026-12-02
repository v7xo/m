package execext

import (
	"context"
	"errors"
	"fmt"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type CmdRawOut struct {
	Log               logext.Logger
	Stdout            io.Writer
	Stdin             io.Reader
	EncCb             EndCallbackFn
	StartCb           StartFn
	Name              string
	Args              []string
	RequiresSuperUser bool
}

var _ Cmd = CmdRawOut{}

func (v CmdRawOut) isCmdParams() {}

func (v CmdRawOut) args() []string       { return v.Args }
func (v CmdRawOut) endCb() EndCallbackFn { return v.EncCb }
func (v CmdRawOut) log() logext.Logger   { return v.Log }
func (v CmdRawOut) name() string         { return v.Name }
func (v CmdRawOut) requiresSU() bool     { return v.RequiresSuperUser }
func (v CmdRawOut) startCb() StartFn     { return v.StartCb }
func (v CmdRawOut) stdin() io.Reader     { return v.Stdin }
func (v CmdRawOut) stdout() io.Writer    { return v.Stdout }

func (v CmdRawOut) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Name == "" {
		return errors.New("no command name specified")
	}

	return nil
}

func (v CmdRawOut) String() string {
	return cmdParamsString(v.RequiresSuperUser, v.Name, v.Args)
}

func (v CmdRawOut) RunReader(ctx context.Context) io.Reader {
	w1 := v.Stdout
	if w1 == nil {
		return cmdExec(ctx, v)
	}

	v.Stdout = nil

	log := v.Log
	if log == nil {
		log = logext.NopLogger
	}

	res, w2 := io.Pipe()
	cmdR := cmdExec(ctx, v)

	go func() {
		var cmdRCloseWithErr error

		defer func() {
			cmdR.CloseWithError(cmdRCloseWithErr)
		}()

		f := &fanout{[]io.Writer{w1, w2}}
		cmdRErr, wErrs := f.do(cmdR, make([]byte, ioext.DefaultIOBufSize))

		w2.CloseWithError(cmdRErr)

		if cmdRErr == nil {
			cmdRCloseWithErr = errs.Join(wErrs...)
		} else if !errors.Is(cmdRErr, io.EOF) {
			log.Err(ctx, fmt.Errorf("failed to read command stdout; %w", cmdRErr)).Send()
		}

		for _, wErr := range wErrs {
			if wErr == nil {
				continue
			}

			log.Err(ctx, fmt.Errorf("failed to write content of command stdout; %w", wErr)).Send()
		}
	}()

	return res
}

func (v CmdRawOut) Run(ctx context.Context) error {
	cmdR := cmdExec(ctx, v)

	defer cmdR.Close()

	buf := make([]byte, ioext.DefaultIOBufSize)

	for {
		_, readErr := cmdR.Read(buf)
		if errors.Is(readErr, io.EOF) {
			return nil
		}

		if readErr != nil {
			return readErr
		}
	}
}
