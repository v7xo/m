package metaname

import (
	"encoding/hex"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
)

type OptionFn func(*Name) error

func (o OptionFn) Timestamp(val time.Time) OptionFn {
	return fopt.Chain(
		o,
		func(t *Name) {
			t.timestamp, t.timestampString = val, ""

			if !val.IsZero() {
				t.timestampString = val.UTC().Format(DefaultTimestampFormat())
			}
		},
	)
}

func (o OptionFn) PlanUUID(val uuidext.UUID) OptionFn {
	return fopt.Chain(
		o,
		func(t *Name) {
			t.planUUID, t.planUUIDString = val, ""

			if val != uuidext.Nil {
				t.planUUIDString = hex.EncodeToString(val[:])
			}
		},
	)
}

func (o OptionFn) PlanName(val objectid.ID) OptionFn {
	return fopt.Chain(o, func(t *Name) { t.planName = val })
}

func (o OptionFn) OriginItemName(val string) OptionFn {
	return fopt.Chain(o, func(t *Name) { t.originItemName = val })
}

func (o OptionFn) PlanRunID(val string) OptionFn {
	return fopt.Chain(o, func(t *Name) { t.planRunID = val })
}

func (o OptionFn) OriginItemUUID(val uuidext.UUID) OptionFn {
	return fopt.Chain(
		o,
		func(t *Name) {
			t.originItemUUID, t.originItemUUIDString = val, ""

			if val != uuidext.Nil {
				t.originItemUUIDString = hex.EncodeToString(val[:])
			}
		},
	)
}

func Option() OptionFn { return fopt.Nop[Name] }
