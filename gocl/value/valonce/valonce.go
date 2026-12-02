package valonce

import (
	"context"
	"sync/atomic"

	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
)

type (
	Of[T any] interface {
		isValOnce(val T)

		Eval(ctx context.Context) (T, error)
		TryGet() (T, bool)
		TryCancel() bool
	}

	of[T any] struct {
		res atomic.Pointer[mayberr.Of[T]]
		fn  func(context.Context) (T, error)
		ch  chan struct{}
	}
)

func (v *of[T]) TryCancel() bool {
	select {
	case _, ok := <-v.ch:
		if !ok {
			return false
		}

		v.res.Store(new(mayberr.Err[T](context.Canceled)))

		return true
	default:
		return false
	}
}

func (v *of[T]) TryGet() (T, bool) {
	var zero T

	if res := v.res.Load(); res != nil {
		switch {
		case res.HasErr():
			return zero, false
		}

		return res.MustVal(), true
	}

	return zero, false
}

func (v *of[T]) Eval(ctx context.Context) (val T, err error) {
	if res := v.res.Load(); res != nil {
		return res.Val()
	}

	select {
	case _, ok := <-v.ch:
		if !ok {
			return v.res.Load().Val()
		}
	case <-ctx.Done():
		return val, context.Cause(ctx)
	}

	var (
		fnErr error
		fnVal T
	)

	defer func() {
		fnErr = errs.Join(fnErr, errs.PanicErr(recover()))
		if fnErr == nil {
			v.res.Store(new(mayberr.Val(fnVal)))
			val = fnVal
		} else {
			v.res.Store(new(mayberr.Err[T](fnErr)))
			err = fnErr
		}

		close(v.ch)
	}()

	fnVal, fnErr = v.fn(ctx)

	return
}

// nolint
func (*of[T]) isValOnce(T) {}

func New[T any](fn func(context.Context) (T, error)) Of[T] {
	ret := &of[T]{fn: fn, ch: make(chan struct{}, 1)}

	ret.ch <- struct{}{}

	return ret
}

func Val[T any](v T) Of[T] {
	ret := &of[T]{}
	ret.res.Store(new(mayberr.Val(v)))

	return ret
}

func Err[T any](err error) Of[T] {
	ret := &of[T]{}
	ret.res.Store(new(mayberr.Err[T](err)))

	return ret
}
