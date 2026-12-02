package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type OriginItemInfo struct {
	Obj        any
	Name       string
	UUID       uuidext.UUID
	Generation ChangesGeneration
}

func (v OriginItemInfo) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.Name == "" {
		return errors.New("name can't be an empty string")
	}

	if v.UUID == uuidext.Nil {
		return fmt.Errorf("UUID can't be '%s'", uuid.Nil)
	}

	if !v.Generation.IsValid() {
		return fmt.Errorf("generation '%s' is not valid", v.Generation)
	}

	if v.Obj == nil {
		return errors.New("object repsenting origin item can't be a nil")
	}

	return nil
}

func (v OriginItemInfo) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

func (v OriginItemInfo) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	sb.WriteString("name: ")
	sb.WriteString(placeholder.UnspecifiedIfEmpty(v.Name))

	sb.WriteString(", UUID: ")
	sb.WriteString(v.UUID.String())

	sb.WriteString(", generation: ")
	sb.WriteString(v.Generation.String())

	sb.WriteString(", object type: ")
	sb.WriteString(typestring.TypeStringOfVal(v.Obj))

	sb.WriteByte(')')
}

type OriginItemInfoList []OriginItemInfo

func (v OriginItemInfoList) UUIDSlice() uuidext.List {
	if v == nil {
		return nil
	}

	ret := make(uuidext.List, len(v))

	for i := range len(v) {
		ret[i] = v[i].UUID
	}

	return ret
}

func (v OriginItemInfoList) UUIDLookup() OriginItemInfoUUIDLookup {
	if v == nil {
		return nil
	}

	res := make(OriginItemInfoUUIDLookup, min(64, len(v)))

	for i := range len(v) {
		k := v[i].UUID

		res[k] = append(res[k], v[i])
	}

	return res
}

func (v OriginItemInfoList) String() string {
	if v == nil {
		return placeholder.Nil
	} else if len(v) == 0 {
		return placeholder.Empty
	}

	sb := &strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(strconv.Itoa(len(v)))

	for i := range len(v) {
		sb.WriteString(", ")

		if i == 32 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		v[i].writeString(sb)
	}

	sb.WriteByte(']')

	return sb.String()
}

func (v OriginItemInfoList) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	for i := range len(v) {
		if itemErr := v[i].Validate(); itemErr != nil {
			return fmt.Errorf("item at '%d' position is not valid; %w", i, itemErr)
		}
	}

	return nil
}

type OriginItemInfoUUIDLookup map[uuidext.UUID]OriginItemInfoList
