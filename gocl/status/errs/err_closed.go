package errs

import (
	"errors"
	"net"
	"net/http"
	"os"

	"rn.m.vo7.io/vo7io/m/gocl/status/clerr"
)

var ErrClosed = clerr.Errf("already closed")

func IsClosed(err error) bool {
	return errors.Is(err, ErrClosed) ||
		errors.Is(err, os.ErrClosed) ||
		errors.Is(err, net.ErrClosed) ||
		errors.Is(err, http.ErrServerClosed)
}
