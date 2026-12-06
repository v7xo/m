package sresolver

import (
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type TargetBtrfsSubvols struct {
	B       Target
	L       slocator.Locator
	Subvols subvol.SummaryList
}

var _ Target = TargetBtrfsSubvols{}

func (TargetBtrfsSubvols) IsSResolverTarget() {}

func (v TargetBtrfsSubvols) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.L.NameID.String())

	sb.WriteString(", subvolumes count: ")
	sb.WriteString(stringsext.FormatInt(len(v.Subvols)))

	sb.WriteString(", ")
	sb.WriteString(stringsext.TypeStringForExpr(v))

	sb.WriteByte(')')

	return sb.String()
}

func (v TargetBtrfsSubvols) Backend() Target           { return v.B }
func (v TargetBtrfsSubvols) Locator() slocator.Locator { return v.L }
