package slocator

import (
	"errors"
	"fmt"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/qstring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type TargetBtrfsSubvol struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"btrfs_subvol"`

	Selector        qstring.String `yaml:"selector,omitempty" json:"selector,omitzero"`
	IncludeSnapshot bool           `yaml:"include_snapshot,omitempty" json:"include_snapshot,omitempty"`
}

var (
	_ Target = TargetBtrfsSubvol{}
	_        = poly.MustRegister[TargetBtrfsSubvol]()
)

func (v TargetBtrfsSubvol) IsSLocatorTarget() {}

func (v TargetBtrfsSubvol) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Selector.IsZero() {
		return errors.New("selector not specified")
	}

	switch v.Selector.Syntax() {
	case qstring.SyntaxRE, qstring.SyntaxLi, qstring.SyntaxPlain, qstring.SyntaxKV:
	default:
		return fmt.Errorf("%w; unknown/unsupported syntax '%s' of selector '%s'", errs.ErrNotSupported, v.Selector.Syntax(), v.Selector)
	}

	return nil
}

func (v TargetBtrfsSubvol) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(typestring.TypeStringForExpr(v))
	sb.WriteString(", ")

	sb.WriteString("selector: ")
	sb.WriteString(v.Selector.String())

	sb.WriteByte(')')

	return sb.String()
}
