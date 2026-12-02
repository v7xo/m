package slocator

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

// nolint:tagalign
type TargetFile struct {
	_ poly.Name[polynamespace.StorageLocator, poly.AsTag] `polylocal:"file"`

	RequiredMount *extcmd_model.MountInfoFilter `yaml:"required_mount,omitempty" json:"required_mount,omitempty,omitzero"`
	Path          string                        `yaml:"path" json:"path"`
	MakeDir       bool                          `yaml:"make_dir" json:"make_dir"`
}

var (
	_ Target = TargetFile{}
	_        = poly.MustRegister[TargetFile]()
)

func (v TargetFile) IsSLocatorTarget() {}

func (v TargetFile) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Path == "" {
		return errors.New("no path specified")
	}

	if strings.HasPrefix(v.Path, string(filepath.Separator)) {
		return fmt.Errorf("specified path '%s' is not valid; path can't start with '%s'", v.Path, string(filepath.Separator))
	}

	return nil
}

func (v TargetFile) IsDir() bool { return strings.HasSuffix(v.Path, string(filepath.Separator)) }

func (v TargetFile) String() string {
	sb := strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(typestring.TypeStringForExpr(v))
	sb.WriteString(", ")

	sb.WriteString("path: ")
	sb.WriteString(placeholder.UnspecifiedIfEmpty(v.Path))

	if v.RequiredMount != nil {
		sb.WriteString(", required mount: ")
		sb.WriteString(v.RequiredMount.String())
	}

	sb.WriteByte(')')

	return sb.String()
}
