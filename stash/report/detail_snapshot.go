package report

import (
	"context"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/internal/polynamespace"
)

// nolint:tagalign,tagliatelle
type DetailSnapshot struct {
	_ poly.Name[polynamespace.ReportDetail, poly.AsTag] `polylocal:"snapshot"`

	Time            time.Time       `yaml:"time,omitempty" json:"time,omitzero"`
	Err             *errs.TextError `yaml:"err,omitempty" json:"err,omitempty"`
	Msg             string          `yaml:"msg,omitempty" json:"msg,omitempty"`
	TagsVal         enum.Of[Tag]    `yaml:"tags,omitempty" json:"tags,omitzero"`
	Comment         []string        `yaml:"comment,omitempty" json:"comment,omitempty"`
	OriginItem      ObjectAttrs     `yaml:"origin_item,omitempty" json:"origin_item,omitzero"`
	OriginStorage   ObjectAttrs     `yaml:"origin_storage,omitempty" json:"origin_storage,omitzero"`
	Snapshot        ObjectAttrs     `yaml:"snapshot,omitempty" json:"snapshot,omitzero"`
	SnapshotStorage ObjectAttrs     `yaml:"snapshot_storage,omitempty" json:"snapshot_storage,omitzero"`
}

var (
	_ Detail = DetailSnapshot{}
	_        = poly.MustRegister[DetailSnapshot]()
)

func (v DetailSnapshot) Error() error                { return v.Err }
func (v DetailSnapshot) Message() string             { return v.Msg }
func (v DetailSnapshot) OriginItemAttr() ObjectAttrs { return v.OriginItem }
func (v DetailSnapshot) Tags() Tag                   { return v.TagsVal.Val }
func (v DetailSnapshot) Timestamp() time.Time        { return v.Time }

func (v DetailSnapshot) WithAddComment(val string) DetailSnapshot {
	if val == "" {
		return v
	}

	v.Comment = append(v.Comment, val)

	return v
}

func (v DetailSnapshot) WithAddTags(val Tag) DetailSnapshot {
	v.TagsVal.Val |= val

	return v
}

func (v DetailSnapshot) WithErr(val error) DetailSnapshot {
	v.Err = errs.AsText(val)

	return v
}

func (v DetailSnapshot) WithSnapshot(val ObjectAttrs) DetailSnapshot {
	v.Snapshot = val

	return v
}

func (v DetailSnapshot) WithOriginItem(val ObjectAttrs) DetailSnapshot {
	v.OriginItem = val

	return v
}

func (v DetailSnapshot) WithSnapshotStorage(val ObjectAttrs) DetailSnapshot {
	v.SnapshotStorage = val

	return v
}

func (v DetailSnapshot) WithOriginStorage(val ObjectAttrs) DetailSnapshot {
	v.OriginStorage = val

	return v
}

func NewDetailSnapshot(t time.Time, msg string, attrs context.Context) DetailSnapshot {
	res := DetailSnapshot{
		Time: t,
		Msg:  msg,
	}

	// nolint:errcheck
	{
		res.OriginItem.FromContext(attrs, attrname.OriginItem)
		res.OriginStorage.FromContext(attrs, attrname.OriginStorage)
		res.Snapshot.FromContext(attrs, attrname.Snapshot)
		res.SnapshotStorage.FromContext(attrs, attrname.SnapshotStorage)
		res.TagsVal.Val.FromContext(attrs)
	}

	return res
}
