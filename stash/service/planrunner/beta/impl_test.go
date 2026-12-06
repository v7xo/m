//go:build test_unit

package beta_test

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner/beta_thelper"
)

func Test_Plan01(t *testing.T) {
	var (
		ctx         = thelper.Pre(t)
		deps        = beta_thelper.NewDeps(t)
		coverStages = model.StageList{
			model.StageSnapshot,
			model.StageSnapshotRetention,
			model.StageReplication,
			model.StageReplicaRetention,
		}
		fixture = beta_thelper.Fixture{}
	)

	fixture.Make(t, ctx, deps)
	latestAppliedChangeSetID := fixture.ApplyNopChanges(t, ctx)
	fixture.RunPlan(t, ctx, latestAppliedChangeSetID, coverStages)

	var stagesHist []model.StageList

	t.Cleanup(
		func() {
			sb := strings.Builder{}

			for i, l := range stagesHist {
				if i != 0 {
					sb.WriteByte('\n')
				}

				sb.WriteString("\t")
				sb.WriteString(strconv.FormatInt(int64(i+1), 10))
				sb.WriteString(") ")
				sb.WriteString(l.String())
			}

			t.Logf("\n[INFO] selected stages to run:\n%s", sb.String())
		},
	)

	for range len(fixture.OriginItemsNames) * len(coverStages) * fixture.MaxPolicyDefinedRetentionCount(t) {
		chosenStages := make(model.StageList, 0, max(1, rand.IntN(len(coverStages))))

		for range cap(chosenStages) - len(chosenStages) {
			for i := len(coverStages) * len(coverStages); i > 0; i-- {
				chosenStage := coverStages[rand.IntN(len(coverStages))]

				if slices.Contains(chosenStages, chosenStage) {
					continue
				}

				chosenStages = append(chosenStages, chosenStage)

				break
			}
		}

		slices.Sort(chosenStages)

		for changeSet := range beta_thelper.GenerateChangeSets(t, rand.IntN(len(fixture.OriginItemsNames)), fixture.OriginItemsNames) {
			fixture.ApplyChanges(t, ctx, changeSet)
			latestAppliedChangeSetID = changeSet.ID
		}

		stagesHist = append(stagesHist, chosenStages)

		select {
		case <-ctx.Done():
			return
		default:
		}

		fixture.RunPlan(t, ctx, latestAppliedChangeSetID, chosenStages)
	}
}
