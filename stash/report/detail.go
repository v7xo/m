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

type Detail interface {
	Timestamp() time.Time
	Error() error
	Message() string
	Tags() Tag
	OriginItemAttr() ObjectAttrs
}

// nolint:tagalign,tagliatelle
type DetailCommon struct {
	_               poly.Name[polynamespace.ReportDetail, poly.AsTag] `polylocal:"common"`
	Time            time.Time                                         `yaml:"time,omitempty" json:"time,omitzero"`
	Err             *errs.TextError                                   `yaml:"err,omitempty" json:"err,omitempty"`
	Msg             string                                            `yaml:"msg,omitempty" json:"msg,omitempty"`
	TagsVal         enum.Of[Tag]                                      `yaml:"tags,omitempty" json:"tags,omitzero"`
	OriginStorage   ObjectAttrs                                       `yaml:"origin_storage,omitempty" json:"origin_storage,omitzero"`
	SnapshotStorage ObjectAttrs                                       `yaml:"snapshot_storage,omitempty" json:"snapshot_storage,omitzero"`
	ReplicaStorage  ObjectAttrs                                       `yaml:"replica_storage,omitempty" json:"replica_storage,omitzero"`
}

var (
	_ Detail = DetailCommon{}
	_        = poly.MustRegister[DetailCommon]()
)

func (DetailCommon) OriginItemAttr() ObjectAttrs { return ObjectAttrs{} }
func (v DetailCommon) Error() error              { return v.Err }
func (v DetailCommon) Message() string           { return v.Msg }
func (v DetailCommon) Tags() Tag                 { return v.TagsVal.Val }
func (v DetailCommon) Timestamp() time.Time      { return v.Time }

func (v DetailCommon) WithAddTags(val Tag) DetailCommon {
	v.TagsVal.Val |= val

	return v
}

func (v DetailCommon) WithErr(val error) DetailCommon {
	v.Err = errs.AsText(val)

	return v
}

func (v DetailCommon) WithSnapshotStorage(val ObjectAttrs) DetailCommon {
	v.SnapshotStorage = val

	return v
}

func (v DetailCommon) WithOriginStorage(val ObjectAttrs) DetailCommon {
	v.OriginStorage = val

	return v
}

func (v DetailCommon) WithReplicaStorage(val ObjectAttrs) DetailCommon {
	v.ReplicaStorage = val

	return v
}

func NewDetailCommon(t time.Time, msg string, attrs context.Context) DetailCommon {
	res := DetailCommon{
		Time: t,
		Msg:  msg,
	}

	// nolint:errcheck
	{
		res.OriginStorage.FromContext(attrs, attrname.OriginStorage)
		res.ReplicaStorage.FromContext(attrs, attrname.ReplicaStorage)
		res.SnapshotStorage.FromContext(attrs, attrname.SnapshotStorage)
		res.TagsVal.Val.FromContext(attrs)
	}

	return res
}
