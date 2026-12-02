package metaname

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
)

type AnyLookup[K comparable] map[K]Name

func (v AnyLookup[K]) OriginItemUUIDLookup() map[uuidext.UUID][]K {
	if v == nil {
		return nil
	}

	res := make(map[uuidext.UUID][]K, len(v))

	for k, v := range v {
		res[v.OriginItemUUID()] = append(res[v.OriginItemUUID()], k)
	}

	return res
}
