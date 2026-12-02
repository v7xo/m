package execext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	execpkg "os/exec"
	"path/filepath"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ioext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
)

var errStdoutEnoughConsumed = errors.New("<stdout enough consumed>")

// nolint
type cmdExecutor struct {
	log           logext.Logger
	p             Cmd
	ctx           context.Context
	rP            *io.PipeReader
	wP            *io.PipeWriter
	stderrBuf     *bytes.Buffer
	name          string
	args          []string
	cmd           *execpkg.Cmd
	ecb           EndCallbackFn
	scb           StartFn
	cbStdoutBytes int64
}

func (e *cmdExecutor) done(err error) {
	log := e.log
	if log == nil {
		log = logext.NopLogger
	}

	defer func() {
		cbErr := err

		if closeErr := e.wP.CloseWithError(err); closeErr != nil {
			log.
				Err(e.ctx, fmt.Errorf("failed to close writer of pipe; %w", closeErr)).
				Str(attrname.OSExecCmd, e.p.String()).
				Send()

			cbErr = errors.Join(cbErr, closeErr)
		}

		if e.ecb != nil {
			e.ecb(cbErr, e.cbStdoutBytes)
		}
	}()

	if errors.Is(err, errStdoutEnoughConsumed) {
		log.
			Trace(e.ctx).
			Err(err).
			Str(attrname.OSExecCmd, e.p.String()).
			Msg("reader of pipe signaled that it consumed enough")

		err = nil
	}

	stderrText := ""

	if e.stderrBuf != nil {
		stderrText = strings.TrimRight(e.stderrBuf.String(), "\n")
	}

	if err != nil {
		switch {
		case stderrText == "":
			err = fmt.Errorf("failed to execute command '%s'; %w", e.p.name(), err)
		default:
			err = fmt.Errorf("failed to execute command '%s'; %w; stderr output: %s", e.p.name(), err, placeholder.UnspecifiedIfEmpty(stderrText))
		}

		log.Err(e.ctx, err).Str(attrname.OSExecCmd, e.p.String()).Send()

		return
	}

	if stderrText != "" && !log.IsNop() {
		log.Warn(e.ctx).Str(attrname.OSExecCmd, e.p.String()).Msg(stderrText)
	}

	if !log.IsNop() {
		log.Trace(e.ctx).Str(attrname.OSExecCmd, e.p.String()).Msgf("succeeded to execute command '%s'", e.p.name())
	}
}

func (e *cmdExecutor) initCmd() bool {
	e.name = e.p.name()
	e.args = make([]string, 0, 1+len(e.p.args())) // nolint:mnd,revive

	switch {
	case e.p.requiresSU() && os.Geteuid() != 0:
		var (
			lookPathErr error
			cmdFullPath string
		)

		if _, lookPathErr = execpkg.LookPath("sudo"); lookPathErr == nil {
			e.name = "sudo"
			e.args = append(e.args, e.p.name())
			e.args = append(e.args, e.p.args()...)
		} else {
			e.log.Warn(e.ctx).Err(fmt.Errorf("failed to look path for 'sudo'; %w", lookPathErr)).Send()

			cmdFullPath, lookPathErr = execpkg.LookPath(e.name)
			if lookPathErr != nil {
				e.done(fmt.Errorf("failed to look path for '%s'; %w", e.name, lookPathErr))

				return false
			}

			if cmdFullPath, lookPathErr = filepath.EvalSymlinks(cmdFullPath); lookPathErr != nil {
				e.done(fmt.Errorf("failed to evaluate sym links for '%s'; %w", cmdFullPath, lookPathErr))

				return false
			}

			e.name = "pkexec"

			e.args = append(e.args, "--keep-cwd")
			e.args = append(e.args, cmdFullPath)
			e.args = append(e.args, e.p.args()...)
		}
	default:
		e.args = e.p.args()
	}

	const stderrBufMax = 2048

	e.stderrBuf = bytes.NewBuffer(make([]byte, 0, stderrBufMax))
	stderrW := ioext.NewDiscardOverlimit(stderrBufMax, e.stderrBuf, false)

	e.cmd = execpkg.CommandContext(e.ctx, e.name, e.args...) // nolint:gosec

	e.cmd.Stderr = stderrW

	if e.p.stdin() != nil {
		e.cmd.Stdin = e.p.stdin()
	}

	return true
}

func (e *cmdExecutor) init(ctx context.Context, p Cmd) bool {
	e.ctx = ctx
	e.ecb, e.scb = p.endCb(), p.startCb()
	e.p = p
	e.rP, e.wP = io.Pipe()

	if err := e.p.Validate(); err != nil {
		e.done(err)

		return false
	}

	e.p = p

	e.log = p.log()
	if e.log == nil {
		var err error

		if e.log, err = contextext.Log(ctx); err != nil {
			e.done(err)

			return false
		}
	}

	return e.initCmd()
}

func (e *cmdExecutor) do() {
	stdout := e.p.stdout()
	if stdout == nil {
		stdout = e.wP
	}

	if e.ecb != nil {
		stdout = &wCounter{e: e, w: stdout}
	}

	e.cmd.Stdout = stdout

	err := e.cmd.Start()
	if err != nil {
		e.done(err)

		return
	}

	if e.scb != nil {
		e.scb()
	}

	err = e.cmd.Wait()

	e.done(err)
}

func cmdExec(ctx context.Context, p Cmd) *io.PipeReader {
	etor := &cmdExecutor{}

	if !etor.init(ctx, p) {
		return etor.rP
	}

	go etor.do()

	return etor.rP
}
