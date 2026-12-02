package slocator

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type TargetLoop struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"loop"`

	BackingFile string `yaml:"backing_file" json:"backing_file"`
}

var (
	_ Target = TargetLoop{}
	_        = poly.MustRegister[TargetLoop]()
)

func (v TargetLoop) IsSLocatorTarget() {}

func (v TargetLoop) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.BackingFile == "" {
		return errors.New("backing file path not specified")
	}

	return nil
}

func (v TargetLoop) String() string {
	return "(" + typestring.TypeStringForExpr(v) + ", backing file: " + placeholder.UnspecifiedIfEmpty(v.BackingFile) + ")"
}
