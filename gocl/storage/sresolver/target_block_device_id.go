package sresolver

import (
	"strings"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type TargetBlockDeviceID struct {
	Devices extcmd_model.BlockDeviceIDList
	B       Target
	L       slocator.Locator
}

var _ Target = TargetBlockDeviceID{}

func (TargetBlockDeviceID) IsSResolverTarget() {}

func (v TargetBlockDeviceID) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.L.NameID.String())

	sb.WriteString(", device ID: ")
	sb.WriteString(v.Devices.String())

	sb.WriteString(", ")
	sb.WriteString(stringsext.TypeStringForExpr(v))

	sb.WriteByte(')')

	return sb.String()
}

func (v TargetBlockDeviceID) Backend() Target           { return v.B }
func (v TargetBlockDeviceID) Locator() slocator.Locator { return v.L }
