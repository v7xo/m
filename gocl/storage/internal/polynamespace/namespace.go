package polynamespace

import "rn.m.vo7.io/vo7io/m/gocl/value/poly"

type (
	StorageLocator struct {
		_ poly.Namespace[poly.AsTag] `polynamespace:"gocl/slocator/"`
	}
)

func (StorageLocator) IsPolyContractNamespaceLocator() {}
