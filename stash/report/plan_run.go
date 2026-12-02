package report

import (
	"fmt"
	"strings"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

// nolint:tagalign
type PlanRun struct {
	StartTime    time.Time       `yaml:"start_time,omitempty" json:"start_time,omitzero"`
	EndTime      time.Time       `yaml:"end_time,omitempty" json:"end_time,omitzero"`
	RunParams    poly.Of[any]    `yaml:"run_params" json:"run_params"`
	Plan         *model.Plan     `yaml:"-" json:"-"`
	Err          *errs.TextError `yaml:"err,omitempty" json:"err,omitempty"`
	Status       opstatus.Name   `yaml:"status" json:"status"`
	StageReports StageReportList `yaml:"stage_reports,omitempty" json:"stage_reports,omitempty"`
}

func (v PlanRun) AggregateErr() error {
	if ptrof.IsNil(v.Err) {
		return v.StageReports.AggregateErr()
	}

	stagesErrs := v.StageReports.AggregateErr()
	if stagesErrs == nil {
		return v.Err
	}

	return fmt.Errorf("%w\n%w", v.Err, stagesErrs)
}

func (v PlanRun) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	if v.Plan != nil {
		sb.WriteString("plan: ")
		sb.WriteString(v.Plan.String())
	}

	aggErr := v.AggregateErr()
	if aggErr != nil {
		sb.WriteString("err: ")
		sb.WriteString(aggErr.Error())
	}

	sb.WriteByte(')')
}

func (v PlanRun) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}
