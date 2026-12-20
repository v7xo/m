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

// nolint:tagalign
type DetailRetentionCalculated struct {
	DiscoveredCount      int `yaml:"discovered_count" json:"discovered_count"`
	PolicyRetainMinCount int `yaml:"policy_retain_min_count" json:"policy_retain_min_count"`
	ShouldDeleteCount    int `yaml:"should_delete_count" json:"should_delete_count"`
	ShouldRetainCount    int `yaml:"should_retain_count" json:"should_retain_count"`
}

// nolint:tagalign,tagliatelle
type DetailRetention struct {
	_                    poly.Name[polynamespace.ReportDetail, poly.AsTag] `polylocal:"retention"`
	Time                 time.Time                                         `json:"time,omitzero" yaml:"time,omitempty"`
	Err                  *errs.TextError                                   `json:"err,omitempty" yaml:"err,omitempty"`
	Calculated           *DetailRetentionCalculated                        `json:"calculated,omitempty" yaml:"calculated,omitempty"`
	FailedDeletionsCount *int                                              `json:"failed_deletions_count,omitempty" yaml:"failed_deletions_count,omitempty"`
	TagsVal              enum.Of[Tag]                                      `json:"tags,omitzero" yaml:"tags,omitempty"`
	Msg                  string                                            `json:"msg,omitempty" yaml:"msg,omitempty"`
	Comment              []string                                          `yaml:"comment,omitempty" json:"comment,omitempty"`
	OriginStorage        ObjectAttrs                                       `json:"origin_storage,omitzero" yaml:"origin_storage,omitempty"`
	Replica              ObjectAttrs                                       `json:"replica,omitzero" yaml:"replica,omitempty"`
	ReplicaStorage       ObjectAttrs                                       `json:"replica_storage,omitzero" yaml:"replica_storage,omitempty"`
	Replication          ObjectAttrs                                       `json:"replication,omitzero" yaml:"replication,omitempty"`
	Snapshot             ObjectAttrs                                       `json:"snapshot,omitzero" yaml:"snapshot,omitempty"`
	SnapshotStorage      ObjectAttrs                                       `json:"snapshot_storage,omitzero" yaml:"snapshot_storage,omitempty"`
	OriginItem           ObjectAttrs                                       `json:"origin_item,omitzero" yaml:"origin_item,omitempty"`
}

var (
	_ Detail = DetailRetention{}
	_        = poly.MustRegister[DetailRetention]()
)

func (v DetailRetention) Error() error                { return v.Err }
func (v DetailRetention) Message() string             { return v.Msg }
func (v DetailRetention) OriginItemAttr() ObjectAttrs { return v.OriginItem }
func (v DetailRetention) Tags() Tag                   { return v.TagsVal.Val }
func (v DetailRetention) Timestamp() time.Time        { return v.Time }

func (v DetailRetention) WithAddComment(val string) DetailRetention {
	if val == "" {
		return v
	}

	v.Comment = append(v.Comment, val)

	return v
}

func (v DetailRetention) WithAddTags(val Tag) DetailRetention {
	v.TagsVal.Val |= val

	return v
}

func (v DetailRetention) WithErr(val error) DetailRetention {
	v.Err = errs.AsText(val)

	return v
}

func (v DetailRetention) WithCalculated(val DetailRetentionCalculated) DetailRetention {
	v.Calculated = &val

	return v
}

func (v DetailRetention) WithReplica(val ObjectAttrs) DetailRetention {
	v.Replica = val

	return v
}

func (v DetailRetention) WithSnapshot(val ObjectAttrs) DetailRetention {
	v.Snapshot = val

	return v
}

func (v DetailRetention) WithOriginItem(val ObjectAttrs) DetailRetention {
	v.OriginItem = val

	return v
}

func (v DetailRetention) WithReplication(val ObjectAttrs) DetailRetention {
	v.Replication = val

	return v
}

func (v DetailRetention) WithReplicaStorage(val ObjectAttrs) DetailRetention {
	v.ReplicaStorage = val

	return v
}

func (v DetailRetention) WithSnapshotStorage(val ObjectAttrs) DetailRetention {
	v.SnapshotStorage = val

	return v
}

func (v DetailRetention) WithOriginStorage(val ObjectAttrs) DetailRetention {
	v.OriginStorage = val

	return v
}

func (v DetailRetention) WithFailedDeletionsCount(val int) DetailRetention {
	v.FailedDeletionsCount = &val

	return v
}

func NewDetailRetention(t time.Time, msg string, attrs context.Context) DetailRetention {
	res := DetailRetention{
		Time: t,
		Msg:  msg,
	}

	// nolint:errcheck
	{
		res.OriginItem.FromContext(attrs, attrname.OriginItem)
		res.OriginStorage.FromContext(attrs, attrname.OriginStorage)
		res.Replica.FromContext(attrs, attrname.Replica)
		res.ReplicaStorage.FromContext(attrs, attrname.ReplicaStorage)
		res.Replication.FromContext(attrs, attrname.Replication)
		res.Snapshot.FromContext(attrs, attrname.Snapshot)
		res.SnapshotStorage.FromContext(attrs, attrname.SnapshotStorage)
		res.TagsVal.Val.FromContext(attrs)
	}

	return res
}
