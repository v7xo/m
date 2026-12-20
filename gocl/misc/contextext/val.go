package contextext

import (
	"context"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

func Val[V any](ctx context.Context, k Key) (V, bool, error) {
	var zero V

	if ctx == nil {
		return zero, false, nil
	}

	switch v := ctx.Value(k).(type) {
	case V:
		return v, true, nil
	case nil:
		return zero, false, nil
	default:
		return zero,
			false,
			fmt.Errorf("%w; such type '%s' of value in context (key '%s') is not expected, expected '%s'",
				errs.ErrUnexpectedTypeOfValueInContext,
				typestring.TypeStringOfVal(v),
				k,
				typestring.TypeStringForExpr(zero))
	}
}

func Val2[V any](ctx context.Context, k Key, dst *V) (bool, error) {
	val, ok, err := Val[V](ctx, k)
	if err != nil {
		return false, err
	} else if !ok {
		return false, nil
	}

	*dst = val

	return true, nil
}
