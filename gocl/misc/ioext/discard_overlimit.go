package ioext

import (
	"fmt"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type (
	DiscardOverlimit interface {
		io.Writer

		TotalDiscarded() int
	}

	discardOverlimit struct {
		w              io.Writer
		limit          int
		totalDiscarded int
		err            bool
	}
)

func (d *discardOverlimit) Write(p []byte) (int, error) {
	if d.limit <= 0 {
		if d.err {
			d.totalDiscarded += len(p)

			return 0, d.discardError()
		}

		d.totalDiscarded += len(p)

		return len(p), nil
	}

	var (
		discLen int
		discErr error
	)

	if len(p) > d.limit {
		discLen = len(p) - d.limit
		d.totalDiscarded += discLen

		if d.err {
			discErr = d.discardError()
		}

		p = p[:d.limit]
	}

	n, wErr := d.w.Write(p)

	if n > 0 {
		d.limit -= n
	}

	if n != len(p) {
		wErr = errs.JoinIfNot(wErr, io.ErrShortWrite)
	}

	if discErr == nil {
		return discLen + n, wErr
	}

	return n, errs.Join(discErr, wErr)
}

func (d *discardOverlimit) TotalDiscarded() int { return d.totalDiscarded }

func (d *discardOverlimit) discardError() error {
	return fmt.Errorf("%w; write to '%s' writer failed; total writes reached the limit '%d' (total discarded '%d'), all subsequent writes will fail",
		io.ErrShortWrite,
		typestring.TypeStringForExpr(d),
		d.limit,
		d.totalDiscarded)
}

func NewDiscardOverlimit(lim int, w io.Writer, err bool) DiscardOverlimit {
	return &discardOverlimit{limit: lim, w: w, err: err}
}
