package planmngr

import (
	"errors"
	"fmt"
	"reflect"

	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/storage"
)

type impl struct {
	fopt.LogOpt

	storage storage.Factory
	runners map[reflect.Type]planrunner.Runner
	clock   clock.Clock
}

func New(opts ...OptionFn) (_ PlanManager, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{runners: map[reflect.Type]planrunner.Runner{}}
	if err = fopt.Apply(impl, opts...); err != nil {
		return
	}

	if impl.storage == nil {
		return nil, fmt.Errorf("no service '%s' supplied", typestring.TypeStringForExpr(impl.storage))
	}

	blueprintTyp := reflect.TypeFor[model.PlanBlueprint]()

	for typ, r := range impl.runners {
		if typ == nil {
			return nil, errors.New("nil type occurred in plan runners collection")
		} else if !typ.Implements(blueprintTyp) {
			return nil,
				fmt.Errorf("invalid type '%s' occurred in plan runners collection, type not implements '%s'",
					stringsext.TypeString(typ),
					stringsext.TypeString(blueprintTyp))
		}

		if r == nil {
			return nil, fmt.Errorf("nil plan runner specified for blueprint type '%s'", stringsext.TypeString(typ))
		}
	}

	switch {
	case impl.clock == nil:
		if impl.clock, err = clock.New(clock.Option().Log(impl.Log())); err != nil {
			return nil, err
		}
	}

	return impl, nil
}
