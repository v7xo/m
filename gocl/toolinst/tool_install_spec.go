package toolinst

import (
	"errors"
	"fmt"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

// nolint:tagalign
type ToolInstallSpec struct {
	NameID           ToolNameID      `json:"name_id" yaml:"name_id"`
	Version          ToolVersionSpec `json:"version" yaml:"version"`
	ContainerDirName objectid.ID     `json:"container_dir_name" yaml:"container_dir_name"`
}

func (v ToolInstallSpec) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.NameID.IsZero() {
		return errors.New("no tool name ID supplied")
	}

	if v.Version.IsUnspecified() {
		return errors.New("no version supplied")
	}

	return nil
}

func (v ToolInstallSpec) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.NameID.String())

	sb.WriteString(", ")
	sb.WriteString(v.Version.String())

	sb.WriteByte(')')

	return sb.String()
}

type ToolInstallSpecList []ToolInstallSpec

func (v ToolInstallSpecList) String() string { return stringsext.StringerSlice(v) }

func (v ToolInstallSpecList) Validate() error {
	for i := range len(v) {
		if err := v[i].Validate(); err != nil {
			return fmt.Errorf("item at '%d' position not valid; %w", i, err)
		}
	}

	return nil
}
