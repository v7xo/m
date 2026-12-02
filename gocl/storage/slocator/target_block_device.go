package slocator

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/qstring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type TargetBlockDevice struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"block_device"`

	Selector qstring.String `yaml:"selector,omitempty" json:"selector,omitzero"`
}

var (
	_ Target = TargetBlockDevice{}
	_        = poly.MustRegister[TargetBlockDevice]()
)

func (v TargetBlockDevice) IsSLocatorTarget() {}

func (v TargetBlockDevice) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Selector.IsZero() {
		return errors.New("selector not specified")
	}

	switch v.Selector.Syntax() {
	case qstring.SyntaxRE, qstring.SyntaxPlain, qstring.SyntaxKV, qstring.SyntaxLi:
	default:
		return fmt.Errorf("%w; unknown/unsupported syntax '%s' of selector '%s'", errs.ErrNotSupported, v.Selector.Syntax(), v.Selector)
	}

	return nil
}

func (v TargetBlockDevice) String() string { return "(selector: " + v.Selector.String() + ")" }
