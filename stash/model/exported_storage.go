package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type ExportedStorage struct {
	NameID         objectid.ID
	Description    string
	StorageLocator slocator.Locator
	ETag           etag.ETag
	UUID           uuidext.UUID
	IsDisabled     bool
}

func (v ExportedStorage) writeString(sb *strings.Builder) {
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

func (v ExportedStorage) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

func (v ExportedStorage) Validate() (err error) {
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
		return fmt.Errorf("invalid UUID, can't be '%s'", uuidext.Nil)
	}

	if err := v.StorageLocator.Validate(); err != nil {
		return fmt.Errorf("storage locator not valid; %w", err)
	}

	return nil
}

type ExportedStorageList []ExportedStorage

func (v ExportedStorageList) SortByName() {
	slices.SortFunc(v, func(a, b ExportedStorage) int { return a.NameID.CompareTo(b.NameID) })
}

func (v ExportedStorageList) String() string {
	if v == nil {
		return placeholder.Nil
	} else if len(v) == 0 {
		return placeholder.Empty
	}

	sb := &strings.Builder{}

	sb.WriteByte('[')

	sb.WriteString("count: ")
	sb.WriteString(stringsext.FormatInt(len(v)))

	for i := range len(v) {
		sb.WriteString(", ")

		if i == 16 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		v[i].writeString(sb)
	}

	sb.WriteByte(']')

	return sb.String()
}
