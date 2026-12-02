package metaname

import (
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/misc/bitsext"
)

type Trailer uint64

// warning! order of items below defined by constants of enum [Part].
//
// nolint:mnd,revive
var trailerMap = bitsext.SegmentsMap{
	bitsext.SegmentSize(3),  // [PartVersion].
	bitsext.SegmentSize(21), // [PartReserved].
	bitsext.SegmentSize(9),  // [PartPlanName], 		max. 511.
	bitsext.SegmentSize(10), // [PartOriginItemName], 	max. 1023.
	bitsext.SegmentSize(6),  // [PartPlanUUID], 		max. 63.
	bitsext.SegmentSize(6),  // [PartOriginItemUUID], 	max. 63.
	bitsext.SegmentSize(5),  // [PartTimestamp], 		max. 31.
	bitsext.SegmentSize(4),  // [PartPlanRunID], 		max. 15.
	// 3 + 21 + 9 + 10 + 6 + 6 + 5 + 4 = 64 bits
}

func (Trailer) Map() bitsext.SegmentsMap { return slices.Clone(trailerMap) }

func (v Trailer) Version() byte {
	return byte(bitsext.MustSegmentVal(v, trailerMap, int(PartVersion)))
}

func (v *Trailer) SetVersion(val byte) {
	bitsext.MustSetSegmentVal(v, trailerMap, int(PartVersion), uint64(val))
}

func (Trailer) PartMaxVal(p Part) int {
	return int(trailerMap[p].MaxVal())
}

func (v Trailer) PartVal(p Part) int {
	return int(bitsext.MustSegmentVal(v, trailerMap, int(p)))
}

func (v *Trailer) SetPartVal(p Part, val int) {
	bitsext.MustSetSegmentVal(v, trailerMap, int(p), uint64(val))
}
