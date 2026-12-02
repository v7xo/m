package fmtr

import (
	"context"
	"io"
)

var _ FormatWriter[struct{}] = FormatWriterFn[struct{}](nil)

type FormatWriter[T any] interface {
	Write(ctx context.Context, out io.Writer, val T, args ...any) error
	Writeln(ctx context.Context, out io.Writer, val T, args ...any) error
}

type FormatWriterFn[T any] func(ctx context.Context, out io.Writer, val T, args ...any) error

func (fn FormatWriterFn[T]) Write(ctx context.Context, out io.Writer, val T, args ...any) error {
	return fn(ctx, out, val, args)
}

func (fn FormatWriterFn[T]) Writeln(ctx context.Context, out io.Writer, val T, args ...any) error {
	err := fn(ctx, out, val, args)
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
