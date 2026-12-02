package model

import (
	"errors"
	"fmt"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type DriverSpec struct {
	OriginDiscoverer   objectid.ID `yaml:"origin_discoverer,omitempty"`
	Snapshotter        objectid.ID `yaml:"snapshotter,omitempty"`
	Replicator         objectid.ID `yaml:"replicator,omitempty"`
	SnapshotDiscoverer objectid.ID `yaml:"snapshot_discoverer,omitempty"`
	RetentionApplier   objectid.ID `yaml:"retention_applier,omitempty"`
}

func (v DriverSpec) IsZero() bool {
	return v.OriginDiscoverer.IsZero() &&
		v.Replicator.IsZero() &&
		v.Snapshotter.IsZero() &&
		v.OriginDiscoverer.IsZero() &&
		v.SnapshotDiscoverer.IsZero() &&
		v.RetentionApplier.IsZero()
}

func (v DriverSpec) RequireFullnes() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.OriginDiscoverer.IsZero() {
		return errors.New("no origin discoverer driver ID specified")
	}

	if v.Snapshotter.IsZero() {
		return errors.New("no snapshotter driver ID specified")
	}

	if v.Replicator.IsZero() {
		return errors.New("no replicator driver ID specified")
	}

	if v.SnapshotDiscoverer.IsZero() {
		return errors.New("no snapshot discoverer driver ID specified")
	}

	if v.RetentionApplier.IsZero() {
		return errors.New("no retention applier driver ID specified")
	}

	return nil
}

func (v DriverSpec) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("origin discoverer: ")
	sb.WriteString(v.OriginDiscoverer.String())

	sb.WriteString(", snapshot discoverer: ")
	sb.WriteString(v.SnapshotDiscoverer.String())

	sb.WriteString(", snapshotter: ")
	sb.WriteString(v.Snapshotter.String())

	sb.WriteString(", replicator: ")
	sb.WriteString(v.Replicator.String())

	sb.WriteString(", retention applier: ")
	sb.WriteString(v.RetentionApplier.String())

	sb.WriteByte(')')

	return sb.String()
}
