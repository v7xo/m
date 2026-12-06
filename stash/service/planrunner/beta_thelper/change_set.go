package beta_thelper

import (
	"fmt"
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/mapsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/slicesext"
)

type (
	ChangeSetID string

	ChangeEntry struct {
		Action         ChangeAction
		OriginItemName string
	}

	ChangeSet struct {
		ID  ChangeSetID
		Set []ChangeEntry
	}
)

func (v ChangeSetID) String() string { return string(v) }

var changeSetCounter = &atomic.Int32{}

// nolint:gosec,revive,mnd
func GenerateChangeSets(t *testing.T, count int, originItemsNamesUniq map[string]struct{}) iter.Seq[ChangeSet] {
	t.Helper()

	filePaths := []string{
		"./file1",
		"./file2",
		"./file3",
		"./file4",
		"./file5",
		"./file6",
		"./file7",
		"./file8",
		"./file9",
		"./file10",
		"./file11",
		"./file12",
		"./file13",
		"./file14",
		"./file15",
	}

	return func(yield func(ChangeSet) bool) {
		t.Helper()

		if count == 0 || len(originItemsNamesUniq) == 0 {
			return
		}

		originItems := slices.Collect(maps.Keys(originItemsNamesUniq))

		for range count {
			set := ChangeSet{ID: ChangeSetID(fmt.Sprintf("changeset%d", changeSetCounter.Add(1)))}
			originItems = originItems[:len(originItemsNamesUniq)]

			slicesext.Shuf(originItems)

			for range len(filePaths) {
				var selOriginItem string

				if len(originItems) != 0 {
					selOriginItem = originItems[len(originItems)-1]

					originItems = originItems[:len(originItems)-1]
				} else {
					selOriginItem = mapsext.MustRandKey(originItemsNamesUniq)
				}

				change := ChangeEntry{OriginItemName: selOriginItem}
				filePath := filePaths[rand.IntN(len(filePaths))]

				switch rand.IntN(10) % 2 {
				case 0:
					change.Action = ChangeActionRemove{Path: filePath}
				default:
					change.Action = ChangeActionCreateFile{
						Path: filePath,
						Size: extcmd_model.DataSize{
							Unit:       extcmd_model.DataSizeUnitB,
							UnitAmount: max(rand.Int64N(8192), 2048),
						},
					}
				}

				set.Set = append(set.Set, change)
			}

			require.Empty(t, originItems, "too much count of origin items to supply the next changeset covering all of it")

			if !yield(set) {
				break
			}
		}
	}
}
