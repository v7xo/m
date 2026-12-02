package model

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/metaname"
)

type SnapshotInfo struct {
	ContentFingerprintHex string            `yaml:"content_fingerprint_hex,omitempty"`
	MetaName              metaname.Name     `yaml:"meta_name,omitempty,omitempty"`
	Generation            ChangesGeneration `yaml:"generation,omitempty"`
	UUID                  uuidext.UUID      `yaml:"uuid,omitempty"`
	ReceivedUUID          uuidext.UUID      `yaml:"received_uuid,omitempty"`
}

func (v SnapshotInfo) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v.UUID == uuidext.Nil {
		return fmt.Errorf("snapshot UUID can't be '%s'", uuid.Nil)
	}

	if !v.Generation.IsValid() {
		return fmt.Errorf("generation '%s' is not valid", v.Generation)
	}

	if err = v.MetaName.Validate(); err != nil {
		return err
	}

	return nil
}

func (v SnapshotInfo) CohortID() CohortID {
	return CohortID{PlanUUID: v.MetaName.PlanUUID(), OriginItemUUID: v.MetaName.OriginItemUUID()}
}

func (v SnapshotInfo) String() string {
	sb := strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString(v.MetaName.String())

	sb.WriteString(", generation: ")
	sb.WriteString(v.Generation.String())

	if v.ContentFingerprintHex != "" {
		sb.WriteString(", content fingerprint (hex): ")
		sb.WriteString(v.ContentFingerprintHex)
	}

	sb.WriteByte(')')

	return sb.String()
}

func SnapshotInfoCompareGenerationDesc(a, b SnapshotInfo) int {
	if a.Generation < b.Generation {
		return 1
	}

	if a.Generation > b.Generation {
		return -1
	}

	return 0
}

func SnapshotInfoCompareGenerationAsc(a, b SnapshotInfo) int {
	if a.Generation < b.Generation {
		return -1
	}

	if a.Generation > b.Generation {
		return 1
	}

	return 0
}

func SnapshotInfoCompareReceivedUUID(a, b SnapshotInfo) int {
	aUUID, bUUID := a.ReceivedUUID, b.ReceivedUUID

	return slices.Compare(aUUID[:], bUUID[:])
}

type SnapshotInfoList []SnapshotInfo

func (v SnapshotInfoList) Validate() (err error) {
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

func (v SnapshotInfoList) CohortIDLookup() SnapshotInfoCohortIDLookup {
	if v == nil {
		return nil
	}

	res := make(SnapshotInfoCohortIDLookup, min(64, len(v)))

	for i := range len(v) {
		k := v[i].CohortID()

		res[k] = append(res[k], v[i])
	}

	return res
}

func (v SnapshotInfoList) SortByGenerationDesc() {
	slices.SortFunc(v, SnapshotInfoCompareGenerationDesc)
}

func (v SnapshotInfoList) SortByGenerationAsc() {
	slices.SortFunc(v, SnapshotInfoCompareGenerationAsc)
}

func (v SnapshotInfoList) SortByReceivedUUID() {
	slices.SortFunc(v, SnapshotInfoCompareReceivedUUID)
}

func (v SnapshotInfoList) BinarySearchByReceivedUUID(u uuidext.UUID) (int, bool) {
	return slices.BinarySearchFunc(v, SnapshotInfo{ReceivedUUID: u}, SnapshotInfoCompareReceivedUUID)
}

func (v SnapshotInfoList) UUIDSlice() uuidext.List {
	if v == nil {
		return nil
	}

	res := make(uuidext.List, len(v))

	for i := range len(v) {
		res[i] = v[i].UUID
	}

	return res
}

type SnapshotInfoCohortIDLookup map[CohortID]SnapshotInfoList
