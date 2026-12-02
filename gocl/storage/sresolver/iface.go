package sresolver

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type (
	Connector interface {
		NewConn(context.Context, slocator.Locator) (*Conn, error)
		Close(ctx context.Context) error
	}

	Resolver interface {
		Resolve(ctx context.Context, downward *ConnBackend, l slocator.Locator) (ConnBackend, error)
	}

	ResolverFn func(ctx context.Context, downward *ConnBackend, l slocator.Locator) (ConnBackend, error)
)

var _ Resolver = ResolverFn(nil)

func (fn ResolverFn) Resolve(ctx context.Context, downward *ConnBackend, l slocator.Locator) (ConnBackend, error) {
	return fn(ctx, downward, l)
}
