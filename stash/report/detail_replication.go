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
type DetailReplicationCalculated struct {
	ShouldReplicateCount    int `yaml:"should_replicate_count,omitempty" json:"should_replicate_count,omitempty"`
	SourceDiscoveredCount   int `yaml:"source_discovered_count,omitempty" json:"source_discovered_count,omitempty"`
	ReceiverDiscoveredCount int `yaml:"receiver_discovered_count,omitempty" json:"receiver_discovered_count,omitempty"`
}

// nolint:tagalign,tagliatelle
type DetailReplication struct {
	_                            poly.Name[polynamespace.ReportDetail, poly.AsTag] `polylocal:"replication"`
	Time                         time.Time                                         `yaml:"time,omitempty" json:"time,omitzero"`
	Calculated                   *DetailReplicationCalculated                      `yaml:"calculated,omitempty" json:"calculated,omitempty"`
	Err                          *errs.TextError                                   `yaml:"err,omitempty" json:"err,omitempty"`
	ReplicationSeqNum            *int                                              `yaml:"replication_seq_num,omitempty" json:"replication_seq_num,omitempty"`
	Msg                          string                                            `yaml:"msg,omitempty" json:"msg,omitempty"`
	ReplicaContentFingerpringHex string                                            `yaml:"replica_content_fingerpring_hex,omitempty" json:"replica_content_fingerpring_hex,omitempty"`
	TagsVal                      enum.Of[Tag]                                      `yaml:"tags,omitempty" json:"tags,omitzero"`
	OriginItemVal                ObjectAttrs                                       `yaml:"origin_item,omitempty" json:"origin_item,omitzero"`
	OriginStorage                ObjectAttrs                                       `yaml:"origin_storage,omitempty" json:"origin_storage,omitzero"`
	Replica                      ObjectAttrs                                       `yaml:"replica,omitempty" json:"replica,omitzero"`
	ReplicaStorage               ObjectAttrs                                       `yaml:"replica_storage,omitempty" json:"replica_storage,omitzero"`
	Replication                  ObjectAttrs                                       `yaml:"replication,omitempty" json:"replication,omitzero"`
	Snapshot                     ObjectAttrs                                       `yaml:"snapshot,omitempty" json:"snapshot,omitzero"`
	SnapshotStorage              ObjectAttrs                                       `yaml:"snapshot_storage,omitempty" json:"snapshot_storage,omitzero"`
}

var (
	_ Detail = DetailReplication{}
	_        = poly.MustRegister[DetailReplication]()
)

func (v DetailReplication) Error() error                { return v.Err }
func (v DetailReplication) Message() string             { return v.Msg }
func (v DetailReplication) OriginItemAttr() ObjectAttrs { return v.OriginItemVal }
func (v DetailReplication) Tags() Tag                   { return v.TagsVal.Val }
func (v DetailReplication) Timestamp() time.Time        { return v.Time }

func (v DetailReplication) WithAddTags(val Tag) DetailReplication {
	v.TagsVal.Val |= val

	return v
}

func (v DetailReplication) WithErr(val error) DetailReplication {
	v.Err = errs.AsText(val)

	return v
}

func (v DetailReplication) WithCalculated(val DetailReplicationCalculated) DetailReplication {
	v.Calculated = &val

	return v
}

func (v DetailReplication) WithReplicaContentFingerprintHex(val string) DetailReplication {
	v.ReplicaContentFingerpringHex = val

	return v
}

func (v DetailReplication) WithReplicaSeqNum(val int) DetailReplication {
	v.ReplicationSeqNum = &val

	return v
}

func (v DetailReplication) WithReplica(val ObjectAttrs) DetailReplication {
	v.Replica = val

	return v
}

func (v DetailReplication) WithSnapshot(val ObjectAttrs) DetailReplication {
	v.Snapshot = val

	return v
}

func (v DetailReplication) WithOriginItem(val ObjectAttrs) DetailReplication {
	v.OriginItemVal = val

	return v
}

func (v DetailReplication) WithReplication(val ObjectAttrs) DetailReplication {
	v.Replication = val

	return v
}

func (v DetailReplication) WithReplicaStorage(val ObjectAttrs) DetailReplication {
	v.ReplicaStorage = val

	return v
}

func (v DetailReplication) WithSnapshotStorage(val ObjectAttrs) DetailReplication {
	v.SnapshotStorage = val

	return v
}

func (v DetailReplication) WithOriginStorage(val ObjectAttrs) DetailReplication {
	v.OriginStorage = val

	return v
}

func NewDetailReplication(t time.Time, msg string, attrs context.Context) DetailReplication {
	res := DetailReplication{
		Time: t,
		Msg:  msg,
	}

	// nolint:errcheck
	{
		res.OriginItemVal.FromContext(attrs, attrname.OriginItem)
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
