package model

import (
	"slices"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
)

type Stage int32

const (
	StageUnspecified Stage = iota
	StagePre
	StageSnapshot
	StageReplication
	StageReplicaRetention
	StageSnapshotRetention
	StagePost
)

var _ = enum.MustRegister(
	map[Stage]string{
		StagePost:              "post",
		StagePre:               "pre",
		StageReplication:       "replication",
		StageReplicaRetention:  "replica_retention",
		StageSnapshot:          "snapshot",
		StageSnapshotRetention: "snapshot_retention",
		StageUnspecified:       "",
	})

func (v Stage) IsPost() bool              { return v == StagePost }
func (v Stage) IsPre() bool               { return v == StagePre }
func (v Stage) IsReplicaRetention() bool  { return v == StageReplicaRetention }
func (v Stage) IsReplication() bool       { return v == StageReplication }
func (v Stage) IsSnapshot() bool          { return v == StageSnapshot }
func (v Stage) IsSnapshotRetention() bool { return v == StageSnapshotRetention }
func (v Stage) IsUnspecified() bool       { return v == StageUnspecified }

func (v Stage) String() string { return enum.String(v) }

type StageList []Stage

func (v StageList) Has(s Stage) bool { return slices.Contains(v, s) }

func (v StageList) HasAll(s ...Stage) bool {
	for i := range len(s) {
		contains := false

		for j := range len(v) {
			if s[i] == v[j] {
				contains = true

				break
			}
		}

		if !contains {
			return false
		}
	}

	return true
}

func (v StageList) String() string {
	if v == nil {
		return placeholder.Nil
	}

	sb := strings.Builder{}

	sb.WriteByte('[')

	for i := range len(v) {
		if i != 0 {
			sb.WriteString(", ")
		}

		sb.WriteString(v[i].String())
	}

	sb.WriteByte(']')

	return sb.String()
}
