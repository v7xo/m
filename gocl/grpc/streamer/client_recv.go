package streamer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"

	"google.golang.org/grpc"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
)

type (
	clientRecv[R any] struct {
		streamFn    func(context.Context) (grpc.ServerStreamingClient[R], error)
		onCompleted func(context.Context)
	}

	clientRecvOpt[R any] func(*clientRecv[R]) error
)

func (s *clientRecv[R]) Iter(ctx context.Context) iter.Seq2[IterKey, *R] {
	return s.do(ctx)
}

func (s *clientRecv[R]) do(ctx context.Context) iter.Seq2[IterKey, *R] {
	wrapErr := func(err error) error { return fmt.Errorf("failed to handle gRPC server streaming; %w", err) }

	return func(yield func(IterKey, *R) bool) {
		if s.onCompleted != nil {
			defer func() { s.onCompleted(ctx) }()
		}

		stream, err := s.streamFn(ctx)
		if err != nil {
			yield(IterKey{RespNum: -1, Err: wrapErr(fmt.Errorf("failed to start streaming; %w", err))}, nil)

			return
		}

		var (
			respCounter = -1
			nextMsg     *R
		)

		for {
			respCounter++

			nextMsg, err = stream.Recv()
			if errors.Is(err, io.EOF) {
				return
			}

			if err != nil {
				yield(IterKey{RespNum: respCounter, Err: wrapErr(fmt.Errorf("failed to receive next response (num. '%d'); %w", respCounter, err))}, nil)

				return
			}

			if !yield(IterKey{RespNum: respCounter}, nextMsg) {
				return
			}
		}
	}
}

func (o clientRecvOpt[R]) OnCompleted(val func()) clientRecvOpt[R] {
	return fopt.Chain(
		o,
		func(t *clientRecv[R]) {
			if val == nil {
				t.onCompleted = nil

				return
			}

			t.onCompleted = func(context.Context) { val() }
		})
}

func (o clientRecvOpt[R]) OnCompletedContext(val func(context.Context)) clientRecvOpt[R] {
	return fopt.Chain(o, func(t *clientRecv[R]) { t.onCompleted = val })
}

func (o clientRecvOpt[R]) StreamFn(val func(context.Context) (grpc.ServerStreamingClient[R], error)) clientRecvOpt[R] {
	return fopt.Chain(o, func(t *clientRecv[R]) { t.streamFn = val })
}

func (o clientRecvOpt[R]) Stream(val grpc.ServerStreamingClient[R]) clientRecvOpt[R] {
	return fopt.Chain(
		o,
		func(t *clientRecv[R]) {
			if val == nil {
				t.streamFn = nil

				return
			}

			t.streamFn = func(context.Context) (grpc.ServerStreamingClient[R], error) { return val, nil }
		})
}

func (o clientRecvOpt[R]) Make() (_ *clientRecv[R], err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[*clientRecv[R]](), err)
		}
	}()

	ret := &clientRecv[R]{}
	if err = fopt.Apply(ret, o); err != nil {
		return nil, err
	}

	if ret.streamFn == nil {
		return nil, errors.New("no stream generator function supplied (nil)")
	}

	return ret, nil
}

func ClientRecv[R any]() clientRecvOpt[R] { return fopt.Nop[clientRecv[R]] }
