package toolinst

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
)

type ToolVersionSpec string

const (
	ToolVersionConstraintUnspecified = ToolVersionSpec("")
	ToolVersionConstraintLatest      = ToolVersionSpec("latest")
)

func (v ToolVersionSpec) IsUnspecified() bool {
	return stringsext.EqualFold(v, ToolVersionConstraintUnspecified)
}

func (v ToolVersionSpec) IsLatest() bool {
	return stringsext.EqualFold(v, ToolVersionConstraintLatest)
}

func (v ToolVersionSpec) String() string {
	if v.IsUnspecified() {
		return placeholder.Unspecified
	}

	return string(v)
}
