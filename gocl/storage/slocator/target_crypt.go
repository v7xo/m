package slocator

import (
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

type TargetCrypt struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"crypt"`

	MapperName string            `yaml:"mapper_name,omitempty"`
	Options    stringsext.KVOpts `yaml:"options,omitempty"`
}

var (
	_ Target = TargetCrypt{}
	_        = poly.MustRegister[TargetCrypt]()
)

func (v TargetCrypt) IsSLocatorTarget() {}

func (TargetCrypt) Validate() error { return nil }

func (v TargetCrypt) String() string {
	sb := strings.Builder{}
	w := func(n, v string) {
		if sb.Len() > 1 {
			sb.WriteString(", ")
		}

		sb.WriteString(n)
		sb.WriteString(": ")
		sb.WriteString(v)
	}

	sb.WriteByte('(')
	sb.WriteString(typestring.TypeStringForExpr(v))

	if v.MapperName != "" {
		w("mapper name", v.MapperName)
	}

	if !v.Options.IsZero() {
		w("options", v.Options.String())
	}

	sb.WriteByte(')')

	return sb.String()
}
