package model

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Entity struct {
	NameID        objectid.ID  `yaml:"-"`
	SchemaVersion string       `yaml:"schema_version"`
	Description   string       `yaml:"description"`
	ETag          etag.ETag    `yaml:"-"`
	UUID          uuidext.UUID `yaml:"uuid"`
	IsDisabled    bool         `yaml:"is_disabled"`
}

func (v *Entity) SetNameID(val objectid.ID) error {
	if v == nil {
		return errs.ErrNilValue
	}

	v.NameID = val

	return nil
}

func (v *Entity) SetETag(val etag.ETag) error {
	if v == nil {
		return errs.ErrNilValue
	}

	v.ETag = val

	return nil
}
