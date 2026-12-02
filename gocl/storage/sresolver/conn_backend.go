package sresolver

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type ConnBackend struct {
	closer      func(context.Context) error
	target      Target
	locator     slocator.Locator
	initialized bool
}

func (v ConnBackend) String() string {
	if !v.initialized {
		return placeholder.NotInitialized
	}

	sb := strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("target: ")
	sb.WriteString(stringsext.Stringer(v.target))

	sb.WriteByte(')')

	return sb.String()
}

func (v ConnBackend) ensureInit() {
	if !v.initialized {
		panic(fmt.Errorf("%w; type of value '%s'", errs.ErrNotInitializedValue, stringsext.TypeStringForExpr(v)))
	}
}

func (v ConnBackend) Target() Target            { v.ensureInit(); return v.target }
func (v ConnBackend) Locator() slocator.Locator { v.ensureInit(); return v.locator }

func NewConnBackend(l slocator.Locator, target Target, closer func(context.Context) error) ConnBackend {
	closerCalled := &atomic.Bool{}
	closerP := func(ctx context.Context) error {
		if closerCalled.Swap(true) {
			return errs.ErrClosed
		}

		return closer(ctx)
	}

	return ConnBackend{closer: closerP, initialized: true, locator: l, target: target}
}
