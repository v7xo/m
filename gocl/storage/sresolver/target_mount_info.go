package sresolver

import (
	"strings"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type TargetMountInfo struct {
	L    slocator.Locator
	B    Target
	Info extcmd_model.MountInfo
}

var _ Target = TargetMountInfo{}

func (TargetMountInfo) IsSResolverTarget() {}

func (v TargetMountInfo) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.L.NameID.String())

	sb.WriteString(", info: ")
	sb.WriteString(v.Info.String())

	sb.WriteString(", ")
	sb.WriteString(stringsext.TypeStringForExpr(v))

	sb.WriteByte(')')

	return sb.String()
}

func (v TargetMountInfo) Backend() Target           { return v.B }
func (v TargetMountInfo) Locator() slocator.Locator { return v.L }
