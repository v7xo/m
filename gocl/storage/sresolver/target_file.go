package sresolver

import (
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type TargetFile struct {
	B     Target
	Path  string
	L     slocator.Locator
	IsDir bool
}

var _ Target = TargetFile{}

func (TargetFile) IsSResolverTarget() {}

func (v TargetFile) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.L.NameID.String())

	sb.WriteString(", path: ")
	sb.WriteString(placeholder.UnspecifiedIfEmpty(v.Path))

	sb.WriteString(", ")
	sb.WriteString(stringsext.TypeStringForExpr(v))

	sb.WriteByte(')')

	return sb.String()
}

func (v TargetFile) Backend() Target           { return v.B }
func (v TargetFile) Locator() slocator.Locator { return v.L }
