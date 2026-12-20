package report

import (
	"fmt"
	"strings"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

// nolint:tagalign
type PlanRun struct {
	StartTime    time.Time       `yaml:"start_time,omitempty" json:"start_time,omitzero"`
	FinishTime   time.Time       `yaml:"finish_time,omitempty" json:"finish_time,omitzero"`
	NameID       string          `yaml:"name_id,omitempty" json:"name_id,omitempty"`
	RunID        string          `yaml:"run_id,omitempty" json:"run_id,omitempty"`
	RunParams    poly.Of[any]    `yaml:"run_params,omitempty" json:"run_params,omitzero"`
	Plan         *model.Plan     `yaml:"-" json:"-"`
	Err          *errs.TextError `yaml:"err,omitempty" json:"err,omitempty"`
	Status       opstatus.Name   `yaml:"status,omitempty" json:"status,omitempty"`
	StageReports StageReportList `yaml:"stage_reports,omitempty" json:"stage_reports,omitempty"`
	DryRun       bool            `yaml:"dry_run" json:"dry_run"`
}

func (v PlanRun) AggregateErr() error {
	if ptrof.IsNil(v.Err) {
		return v.StageReports.AggregateErr()
	}

	stagesErrs := v.StageReports.AggregateErr()
	if ptrof.IsNil(stagesErrs) {
		return v.Err
	}

	return fmt.Errorf("%w\n%w", v.Err, stagesErrs)
}

func (v PlanRun) writeString(sb *strings.Builder) {
	sb.WriteByte('(')

	// nolint:exhaustive
	switch v.Status {
	case opstatus.OK, opstatus.Cancel, opstatus.CallerCancel:
		sb.WriteString(strings.ToUpper(string(v.Status)))
	case "":
		sb.WriteString(strings.ToUpper(placeholder.Unspecified))
	default:
		sb.WriteString(strings.ToUpper(string(opstatus.Fail)))
	}

	if v.DryRun {
		sb.WriteString(", ")
		sb.WriteString("DRY RUN")
	}

	sb.WriteString(", ")
	sb.WriteString(placeholder.UnknownIfEmpty(v.NameID))

	sb.WriteString(", ")
	sb.WriteString(placeholder.UnknownIfEmpty(v.RunID))

	if !v.StartTime.IsZero() && !v.FinishTime.IsZero() {
		sb.WriteString(", ")
		sb.WriteString(v.FinishTime.Sub(v.StartTime).String())
	}

	if v.Plan != nil {
		sb.WriteString(", plan: ")
		sb.WriteString(v.Plan.String())
	}

	aggErr := v.AggregateErr()
	if aggErr != nil {
		const errTextMaxLen = 1024

		sb.WriteString(", err: ")
		sb.WriteString(stringsext.Truncate(aggErr.Error(), errTextMaxLen))
	}

	sb.WriteByte(')')
}

func (v PlanRun) String() string {
	sb := &strings.Builder{}

	v.writeString(sb)

	return sb.String()
}
