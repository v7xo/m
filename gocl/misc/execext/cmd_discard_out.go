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

type CmdDiscardOut struct {
	Log               logext.Logger
	Stdin             io.Reader
	EncCb             EndCallbackFn
	StartCb           StartFn
	Name              string
	Args              []string
	RequiresSuperUser bool
}

var _ Cmd = CmdDiscardOut{}

func (v CmdDiscardOut) isCmdParams() {}

func (v CmdDiscardOut) args() []string       { return v.Args }
func (v CmdDiscardOut) endCb() EndCallbackFn { return v.EncCb }
func (v CmdDiscardOut) log() logext.Logger   { return v.Log }
func (v CmdDiscardOut) name() string         { return v.Name }
func (v CmdDiscardOut) requiresSU() bool     { return v.RequiresSuperUser }
func (v CmdDiscardOut) startCb() StartFn     { return v.StartCb }
func (v CmdDiscardOut) stdin() io.Reader     { return v.Stdin }
func (v CmdDiscardOut) stdout() io.Writer    { return io.Discard }

func (v CmdDiscardOut) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if len(v.Name) == 0 {
		return errors.New("no command name specified")
	}

	return nil
}

func (v CmdDiscardOut) String() string {
	return cmdParamsString(v.RequiresSuperUser, v.Name, v.Args)
}

func (v CmdDiscardOut) Run(ctx context.Context) error {
	r := cmdExec(ctx, v)

	defer r.Close()

	buf := make([]byte, ioext.DefaultIOBufSize)

	for {
		_, readErr := r.Read(buf)
		if errors.Is(readErr, io.EOF) {
			return nil
		}

		if readErr != nil {
			return readErr
		}
	}
}
