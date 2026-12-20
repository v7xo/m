package planrunner

import (
	"strconv"
	"strings"

	"rn.m.vo7.io/vo7io/m/gocl/misc/progress"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type Params struct {
	Progress               progress.Progress[report.Detail]
	RunID                  string
	RunStages              model.StageList
	Plan                   model.Plan
	CalcReplicaFingerprint bool
	DryRun                 bool
}

func (v Params) String() string {
	sb := &strings.Builder{}

	sb.WriteByte('(')

	sb.WriteString("dry run: ")
	sb.WriteString(strconv.FormatBool(v.DryRun))

	sb.WriteString(", run ID: ")
	sb.WriteString(v.RunID)

	sb.WriteString(", stages: ")
	sb.WriteString(v.RunStages.String())

	sb.WriteString(", plan: ")
	sb.WriteString(v.Plan.String())

	sb.WriteByte(')')

	return sb.String()
}
