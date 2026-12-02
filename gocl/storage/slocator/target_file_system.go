package slocator

import (
	"errors"
	"fmt"
	"strings"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type TargetFileSystem struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"fs"`

	Mounted *extcmd_model.MountInfoFilter `yaml:"mounted,omitempty" json:"mounted,omitempty,omitzero"`
	Mount   *TargetFileSystemMountParams  `yaml:"mount,omitempty" json:"mount,omitempty"`
}

var (
	_ Target = TargetFileSystem{}
	_        = poly.MustRegister[TargetFileSystem]()
)

func (v TargetFileSystem) IsSLocatorTarget() {}

func (v TargetFileSystem) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Mount == nil && v.Mounted == nil {
		return errors.New("target must define either parameters to mount or mounted file system filter")
	} else if v.Mount == nil {
		return nil
	} else if v.Mounted == nil {
		return v.Mount.Validate()
	}

	return errors.New("target must define either parameters to mount or mounted file system filter, not both")
}

func (v TargetFileSystem) String() string {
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

	if v.Mount != nil {
		w("mount", v.Mount.String())
	}

	if v.Mounted != nil {
		w("mounted", v.Mounted.String())
	}

	sb.WriteByte(')')

	return sb.String()
}

// nolint:tagalign
type TargetFileSystemMountParams struct {
	Target              string                                   `yaml:"target,omitempty" json:"target,omitempty"`
	Options             extcmd_model.MountOptions                `yaml:"options,omitempty" json:"options,omitzero"`
	FileSystemTypeCode  enum.Of[extcmd_model.FileSystemTypeCode] `yaml:"file_system_type_code,omitempty" json:"file_system_type_code,omitzero"`
	TakeTargetOwnership bool                                     `yaml:"take_target_ownership,omitempty" json:"take_target_ownership,omitempty"`
}

func (v TargetFileSystemMountParams) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.FileSystemTypeCode.Val.IsUnspecified() {
		return errors.New("file system type code not specified")
	}

	if v.FileSystemTypeCode.Val.IsOther() {
		return fmt.Errorf("invalid file system type code '%s'", v.FileSystemTypeCode)
	}

	return nil
}

func (v TargetFileSystemMountParams) String() string {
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

	w("target", placeholder.UnspecifiedIfEmpty(v.Target))
	w("file system type", v.FileSystemTypeCode.String())
	w("options", v.Options.String())

	sb.WriteByte(')')

	return sb.String()
}
