package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Plan struct {
	Blueprint   PlanBlueprint
	NameID      objectid.ID
	Description string
	ETag        etag.ETag
	UUID        uuidext.UUID
	IsDisabled  bool
}

func (v Plan) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	sb.WriteString(v.NameID.String())

	if v.UUID != uuidext.Nil {
		sb.WriteString(", UUID: ")
		sb.WriteString(v.UUID.String())
	}

	if len(v.ETag) != 0 {
		sb.WriteString(", etag: ")
		sb.WriteString(v.ETag.String())
	}

	sb.WriteByte(')')
}

func (v Plan) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

func (v Plan) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.ETag == nil {
		return errors.New("ETag can't be nil")
	} else if len(v.ETag) == 0 {
		return errors.New("ETag can't be empty")
	}

	if v.NameID.IsZero() {
		return errors.New("name can't be empty")
	}

	if v.UUID == uuidext.Nil {
		return fmt.Errorf("invalid UUID, can't be '%s'", uuid.Nil)
	}

	if v.Blueprint == nil {
		return errors.New("blueprint undefined")
	}

	return v.Blueprint.Validate()
}

type PlanList []Plan

func (v PlanList) SortByName() {
	slices.SortFunc(v, func(a, b Plan) int { return a.NameID.CompareTo(b.NameID) })
}

func (v PlanList) String() string { return stringsext.StringerSlice(v) }
