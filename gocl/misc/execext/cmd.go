package execext

import (
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
)

type Cmd interface {
	isCmdParams()

	log() logext.Logger
	name() string
	args() []string
	requiresSU() bool
	stdin() io.Reader
	stdout() io.Writer
	endCb() EndCallbackFn
	startCb() StartFn

	Validate() error
	String() string
}

type EndCallbackFn func(err error, stdoutBytes int64)

type StartFn func()
