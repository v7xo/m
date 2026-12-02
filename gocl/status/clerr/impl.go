package clerr

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/status"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder/consts"
	clpbt "rn.m.vo7.io/vo7io/m/gocl/pbt/types"
	"rn.m.vo7.io/vo7io/m/gocl/status/errcode"
	"rn.m.vo7.io/vo7io/m/gocl/status/level"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
)

type impl struct {
	r error
	s opstatus.Name
	l level.Name
	b string
	f string
	c errcode.CustomErrorCode
}

var (
	_        Error = &impl{}
	errNoMsg error = errors.New(consts.Err)
)

func (e *impl) AsCustomErrorCode() errcode.CustomErrorCode {
	if e == nil {
		return errcode.CustomErrorCode(consts.Nil)
	}

	return e.c
}

func (e *impl) String() string {
	if e == nil {
		return consts.Nil
	}

	return e.f
}

func (e *impl) Error() string {
	if e == nil {
		return consts.Nil
	}

	return e.f
}

func (e *impl) Unwrap() []error {
	if e == nil || e.r == nil {
		return nil
	}

	c1, ok := e.r.(interface{ Unwrap() []error })
	if ok {
		return c1.Unwrap()
	}

	c2, ok := e.r.(interface{ Unwrap() error })
	if ok {
		return []error{c2.Unwrap()}
	}

	return nil
}

func (e *impl) WithLevel(l level.Name) Error {
	if e == nil {
		return e
	}

	return e.WithStatusLevel(e.s, l)
}

func (e *impl) WithStatus(st opstatus.Name) Error {
	if e == nil {
		return e
	}

	return e.WithStatusLevel(st, e.l)
}

// Status implements [opstatus.StatusName].
func (e *impl) StatusName() opstatus.Name {
	if e == nil {
		return opstatus.Name(consts.Nil)
	}

	return e.s
}

// Level implements [level.AsLevel].
func (e *impl) Level() level.Name {
	if e == nil {
		return level.Name(consts.Nil)
	}

	return e.l
}

//nolint:errorlint
func (e *impl) Is(t error) bool {
	if e == nil {
		return false
	}

	if tt, ok := t.(*impl); ok && tt != nil {
		return errors.Is(e.r, tt.r)
	}

	return errors.Is(e.r, t)
}

func (e *impl) WithStatusLevel(s opstatus.Name, l level.Name) Error {
	if e == nil || (e.s == s && e.l == l) {
		return e
	}

	res := *e

	res.s = s
	res.l = l

	res.setFinalMsg()

	return &res
}

func (e *impl) GRPCStatus() *status.Status {
	if e == nil {
		return nil
	}

	stat := e.s.GRPCStatus()

	if e.AsCustomErrorCode() != "" {
		statWithDetails, err := stat.
			WithDetails(
				&clpbt.Error{
					CustomCode: string(e.c),
				},
			)
		if err == nil {
			stat = statWithDetails
		}
	}

	return stat
}

func (e *impl) setFinalMsg() {
	if (e.s.IsFail() || e.s.IsUnspecified()) && e.l == level.Error {
		e.f = e.b

		return
	}

	switch {
	case len(e.b) == 0:
		if e.s.IsUnspecified() {
			e.f = fmt.Sprintf("[ %s ]", e.l)
		} else {
			e.f = fmt.Sprintf("[ %s %s ]", e.l, e.s)
		}
	default:
		if e.s.IsUnspecified() {
			e.f = fmt.Sprintf("[ %s ] %s", e.l, e.b)
		} else {
			e.f = fmt.Sprintf("[ %s %s ] %s", e.l, e.s, e.b)
		}
	}
}

func Errf(msg string, a ...any) Error {
	return ErrStatusLevelf(opstatus.Unspecified, level.Error, msg, a...)
}

func ErrStatusf(s opstatus.Name, msg string, a ...any) Error {
	return ErrStatusLevelf(s, level.Error, msg, a...)
}

func ErrStatusCustomCodef(s opstatus.Name, msg string, c errcode.CustomErrorCode, a ...any) Error {
	return ErrLevelCustomCodef(s, level.Error, msg, c, a...)
}

func ErrLevelCustomCodef(s opstatus.Name, l level.Name, msg string, c errcode.CustomErrorCode, a ...any) Error {
	var reason error

	if len(msg) == 0 {
		reason = errNoMsg
	} else {
		reason = fmt.Errorf(msg, a...)

		if s.IsUnspecified() {
			s = TranslateStatus(reason)
		}
	}

	e := &impl{
		b: reason.Error(),
		r: reason,
		l: l,
		s: s,
		c: c,
	}

	e.setFinalMsg()

	return e
}

func ErrStatusLevelf(s opstatus.Name, l level.Name, msg string, a ...any) Error {
	var reason error

	if len(msg) == 0 {
		reason = errNoMsg
	} else {
		reason = fmt.Errorf(msg, a...)

		if s.IsUnspecified() {
			s = TranslateStatus(reason)
		}
	}

	e := &impl{
		b: reason.Error(),
		r: reason,
		l: l,
		s: s,
	}

	e.setFinalMsg()

	return e
}

func Wrap(reason error) Error {
	return WrapStatusLevel(opstatus.Unspecified, level.Error, reason)
}

func WrapStatus(s opstatus.Name, reason error) Error {
	return WrapStatusLevel(s, level.Error, reason)
}

func WrapLevel(l level.Name, reason error) Error {
	return WrapStatusLevel(opstatus.Unspecified, l, reason)
}

//nolint:errorlint
func WrapStatusLevel(s opstatus.Name, l level.Name, reason error) Error {
	if reason == nil {
		return nil
	}

	if t, ok := reason.(Error); ok && t.Level() == l && t.StatusName() == s {
		return t
	}

	if s.IsUnspecified() {
		s = TranslateStatus(reason)
	}

	e := &impl{
		b: reason.Error(),
		r: reason,
		l: l,
		s: s,
	}

	e.setFinalMsg()

	return e
}
