package sresolver

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type Conn struct {
	beConns     []ConnBackend
	closer      func(context.Context) error
	locator     slocator.Locator
	initialized bool
}

func (v Conn) Close(ctx context.Context) error {
	if err := v.ensureInitialized(); err != nil {
		return err
	}

	return v.closer(contextext.AppGracefulEnd(ctx))
}

func (v Conn) Target() Target {
	v.ensureInitializedPanic()

	return v.beConns[len(v.beConns)-1].Target()
}

func (v Conn) Locator() slocator.Locator {
	v.ensureInitializedPanic()

	return v.locator
}

func (v Conn) String() string {
	if !v.initialized {
		return placeholder.NotInitialized
	}

	return v.beConns[len(v.beConns)-1].String()
}

func (v Conn) ensureInitialized() error {
	if !v.initialized {
		return fmt.Errorf("%w; type of value '%s'", errs.ErrUninitializedValue, typestring.TypeStringForExpr(v))
	}

	return nil
}

func (v Conn) ensureInitializedPanic() {
	if err := v.ensureInitialized(); err != nil {
		panic(err)
	}
}
