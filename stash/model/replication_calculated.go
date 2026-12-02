package model

import (
	"fmt"
	"strconv"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type ReplicationCalculatedItem struct {
	Parent   *SnapshotInfo
	Snapshot SnapshotInfo
}

func (v ReplicationCalculatedItem) String() string {
	sb := strings.Builder{}

	v.writeString(&sb)

	return sb.String()
}

func (v ReplicationCalculatedItem) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	sb.WriteString("snapshot: ")
	sb.WriteString(v.Snapshot.String())

	if v.Parent != nil {
		sb.WriteString(", parent: ")
		sb.WriteString(v.Parent.String())
	}

	sb.WriteByte(')')
}

func (v ReplicationCalculatedItem) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if err = v.Snapshot.Validate(); err != nil {
		return fmt.Errorf("snapshot is not valid; %w", err)
	}

	switch {
	case v.Parent != nil:
		if err = v.Parent.Validate(); err != nil {
			return fmt.Errorf("parent snapshot is not valid; %w", err)
		}

		if v.Snapshot.UUID == v.Parent.UUID {
			return fmt.Errorf("parent snapshot UUID '%s' and snapshot UUID '%s' can't be the same", v.Parent.UUID, v.Snapshot.UUID)
		}

		if v.Parent.Generation >= v.Snapshot.Generation {
			return fmt.Errorf("parent snapshot generation '%s' can't be greater than or equal to snapshot generation '%s'", v.Parent.Generation, v.Snapshot.Generation)
		}
	}

	return nil
}

type ReplicationCalculatedSequence []ReplicationCalculatedItem

func (v ReplicationCalculatedSequence) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	var (
		previosGen    ChangesGeneration
		requireParent = len(v) > 1 && (v[0].Parent != nil || v[1].Parent != nil)
	)

	for i := range len(v) {
		if itemErr := v[i].Validate(); itemErr != nil {
			return fmt.Errorf("item at '%d' position is not valid; %w", i, itemErr)
		}

		switch {
		case i != 0:
			if requireParent && v[i].Parent == nil {
				return fmt.Errorf(
					"item at '%d' position is not valid; no parent snapshot specified whereas it required due to previous item specifies parent snapshot",
					i,
				)
			}

			if previosGen >= v[i].Snapshot.Generation {
				return fmt.Errorf(
					"item at '%d' position is not valid; snapshot generation '%s' of previous item at '%d' position can't be greater than or equal to '%s'",
					i,
					v[i-1].Snapshot.Generation,
					i-1,
					v[i].Snapshot.Generation,
				)
			}

			if v[i].Parent != nil && v[i].Parent.Generation < previosGen {
				return fmt.Errorf(
					"item at '%d' position is not valid; parent snapshot generation '%s' can't be less than generation '%s' of previous item at '%d' position",
					i,
					v[i].Parent.Generation,
					previosGen,
					i-1,
				)
			}
		}

		previosGen = v[i].Snapshot.Generation
	}

	return nil
}

func (v ReplicationCalculatedSequence) SnapshotUUIDLookup() map[uuidext.UUID][]ReplicationCalculatedItem {
	if v == nil {
		return nil
	}

	res := make(map[uuidext.UUID][]ReplicationCalculatedItem, len(v))

	for i := range len(v) {
		k := v[i].Snapshot.UUID

		res[k] = append(res[k], v[i])
	}

	return res
}

func (v ReplicationCalculatedSequence) String() string {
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

		if i == 100 {
			sb.WriteRune(stringsext.TruncateElipsisSym)

			break
		}

		v[i].writeString(sb)
	}

	sb.WriteByte(']')

	return sb.String()
}

type CohortReplicationCalculated struct {
	Seq      ReplicationCalculatedSequence
	CohortID CohortID
}

func (v CohortReplicationCalculated) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if err = v.CohortID.Validate(); err != nil {
		return fmt.Errorf("cohort ID not valid; %w", err)
	}

	if err = v.Seq.Validate(); err != nil {
		return fmt.Errorf("sequence not valid; %w", err)
	}

	return nil
}

func (v CohortReplicationCalculated) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}

func (v CohortReplicationCalculated) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	sb.WriteString("cohort ID: ")
	sb.WriteString(v.CohortID.String())

	sb.WriteString(", seq: ")
	sb.WriteString(v.Seq.String())

	sb.WriteByte(')')
}

type CohortReplicationCalculatedList []CohortReplicationCalculated

func (v CohortReplicationCalculatedList) Validate() (err error) {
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

func (v CohortReplicationCalculatedList) String() string {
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
