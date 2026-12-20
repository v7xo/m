package confset

import (
	"fmt"
	"reflect"

	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type ConfGetter struct{ set *set }

// Get retrieves a configuration of type T from the configuration set.
// It returns an error if no configuration of the specified type exists in the set,
// or if the found configuration is not compatible with the requested type T.
//
// The method uses reflection to look up configurations by their type and performs
// type compatibility checks to ensure type safety at runtime.
//
// Returns:
//   - Configuration of type T if found and compatible
//   - [errs.ErrNotFound] if no configuration of type T exists in the set
//   - [errs.ErrTypeMismatch] if a configuration exists but is not compatible with T
func (c ConfGetter) Get[T flenv.Conf]() (T, error) {
	var (
		zero T
		typ  = reflect.TypeFor[T]()
	)

	res, ok := c.set.confs[typ]
	if !ok {
		return zero, fmt.Errorf("%w; no configuration of type '%s' found in configuration set", errs.ErrNotFound, typestring.TypeStringFor[T]())
	}

	switch resTyped := res.(type) {
	case T:
		return resTyped, nil
	default:
		return zero,
			fmt.Errorf("%w; type '%s' of configuration found in configuration set is not compatible with required '%s'",
				errs.ErrTypeMismatch,
				typestring.TypeStringOfVal(res),
				typestring.TypeStringFor[T]())
	}
}

// MustGet retrieves a configuration of type T from the configuration set.
// It panics if no configuration of the specified type exists in the set,
// or if the found configuration is not compatible with the requested type T.
//
// This method is useful when you're certain a configuration exists and want
// to fail fast with a panic rather than handle errors explicitly.
//
// Returns:
//   - Configuration of type T if found and compatible
//   - Panics if no configuration of type T exists or if incompatible
func (c ConfGetter) MustGet[T flenv.Conf]() T {
	res, err := c.Get[T]()
	if err != nil {
		panic(err)
	}

	return res
}
