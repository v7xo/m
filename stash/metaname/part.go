package metaname

import "rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"

type Part int32

const (
	PartVersion Part = iota
	PartReserved
	PartPlanName
	PartOriginItemName
	PartPlanUUID
	PartOriginItemUUID
	PartTimestamp
	PartPlanRunID
)

func (v Part) String() string {
	switch v {
	case PartVersion:
		return "version"
	case PartReserved:
		return "reserved"
	case PartPlanName:
		return "plan_name"
	case PartOriginItemName:
		return "origin_item_name"
	case PartPlanUUID:
		return "plan_uuid"
	case PartOriginItemUUID:
		return "origin_item_uuid"
	case PartTimestamp:
		return "timestamp"
	case PartPlanRunID:
		return "plan_run_id"
	default:
		return placeholder.UnknownEnumInt(v)
	}
}

func (v Part) MaxLen() int { return Trailer(0).PartMaxVal(v) }
