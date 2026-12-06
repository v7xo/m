package fmtr

import (
	"context"
	"fmt"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

var (
	_ FormatWriter[mockTypeA] = &mappedFormatWriter[mockTypeA, mockTypeB]{}
	_ FormatWriter[struct{}]  = &defArgsFormatWriter[struct{}]{}
	_ FormatWriter[struct{}]  = FormatWriterFn[struct{}](nil)
	_ initializer             = &mappedFormatWriter[mockTypeA, mockTypeB]{}
)

type (
	FormatWriter[T any] interface {
		Write(ctx context.Context, out io.Writer, val T, args ...any) error
		Writeln(ctx context.Context, out io.Writer, val T, args ...any) error
	}

	initializer interface{ initialize(*Set) error }

	mockTypeA struct{}
	mockTypeB struct{}
)

type FormatWriterFn[T any] func(ctx context.Context, out io.Writer, val T, args ...any) error

func (w FormatWriterFn[T]) Write(ctx context.Context, out io.Writer, val T, args ...any) error {
	return w(ctx, out, val, args)
}

func (w FormatWriterFn[T]) Writeln(ctx context.Context, out io.Writer, val T, args ...any) error {
	err := w(ctx, out, val, args...)
	if err != nil {
		return err
	}

	n, err := out.Write([]byte{'\n'})
	if err != nil {
		return err
	} else if n != 1 {
		return io.ErrShortWrite
	}

	return nil
}

type defArgsFormatWriter[T any] struct {
	fmtr    FormatWriter[T]
	defArgs []any
}

func (w *defArgsFormatWriter[T]) Write(ctx context.Context, out io.Writer, val T, args ...any) error {
	if len(args) == 0 {
		return w.fmtr.Write(ctx, out, val, w.defArgs...)
	}

	return w.fmtr.Write(ctx, out, val, args...)
}

func (w *defArgsFormatWriter[T]) Writeln(ctx context.Context, out io.Writer, val T, args ...any) error {
	if len(args) == 0 {
		return w.fmtr.Writeln(ctx, out, val, w.defArgs...)
	}

	return w.fmtr.Writeln(ctx, out, val, args...)
}

type mappedFormatWriter[O any, To any] struct {
	to          FormatWriter[To]
	mapper      func(O) (To, error)
	c           Code
	initialized bool
}

func (w *mappedFormatWriter[O, To]) ensureInitialized() error {
	if w == nil || !w.initialized {
		return fmt.Errorf("%w; value type '%s'", errs.ErrNotInitializedValue, typestring.TypeStringForExpr(w))
	}

	return nil
}

func (w *mappedFormatWriter[O, To]) initialize(s *Set) error {
	to, err := s.GetForCode[To](w.c)
	if err != nil {
		return err
	}

	w.to, w.initialized = to, true

	return nil
}

func (w *mappedFormatWriter[O, To]) Write(ctx context.Context, out io.Writer, val O, args ...any) error {
	if err := w.ensureInitialized(); err != nil {
		return err
	}

	mVal, err := w.mapper(val)
	if err != nil {
		return err
	}

	return w.to.Write(ctx, out, mVal, args...)
}

func (w *mappedFormatWriter[O, To]) Writeln(ctx context.Context, out io.Writer, val O, args ...any) error {
	if err := w.ensureInitialized(); err != nil {
		return err
	}

	mVal, err := w.mapper(val)
	if err != nil {
		return err
	}

	return w.to.Writeln(ctx, out, mVal, args...)
}
