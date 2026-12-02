package mayberr

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Of[T any] struct {
	_           [0]*T
	val         T
	err         error
	initialized bool
}

func (m *Of[T]) ensureInitializedPanic() {
	if m == nil {
		panic(fmt.Errorf("%w; type '%s'", errs.ErrNilValue, typestring.TypeStringForExpr(m)))
	}

	if !m.initialized {
		panic(fmt.Errorf("%w; type '%s'", errs.ErrUninitializedValue, typestring.TypeStringForExpr(m)))
	}
}

func (m *Of[T]) HasErr() bool {
	m.ensureInitializedPanic()

	return m.err != nil
}

func (m *Of[T]) Err() error {
	m.ensureInitializedPanic()

	return m.err
}

func (m *Of[T]) Val() (T, error) {
	m.ensureInitializedPanic()

	return m.val, m.err
}

func (m *Of[T]) MustVal() T {
	v, err := m.Val()
	if err != nil {
		panic(err)
	}

	return v
}

func (m *Of[TValue]) Valid() bool {
	return m != nil && m.initialized
}

func Val[T any](v T) Of[T] {
	return Of[T]{val: v, initialized: true}
}

func Err[T any](err error) Of[T] {
	return Of[T]{err: err, initialized: true}
}

func ValPointer[T any](v T) *Of[T] {
	return &Of[T]{val: v, initialized: true}
}

func ErrPointer[T any](err error) *Of[T] {
	return &Of[T]{err: err, initialized: true}
}
