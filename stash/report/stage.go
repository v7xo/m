package report

import (
	"fmt"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

// nolint:tagalign
type Stage struct {
	Details    *DetailColl          `json:"details,omitempty" yaml:"details,omitempty"`
	Err        *errs.TextError      `json:"err,omitempty" yaml:"err,omitempty"`
	StartTime  time.Time            `json:"start_time,omitzero" yaml:"start_time,omitempty"`
	FinishTime time.Time            `json:"finish_time,omitzero" yaml:"finish_time,omitempty"`
	Stage      enum.Of[model.Stage] `json:"stage,omitzero" yaml:"stage,omitempty"`
}

func (v Stage) AggregateErr() error {
	var res error = v.Err

	c := 0

	if !ptrof.IsNil(res) {
		c++

		res = fmt.Errorf("\t%d. %w", c, res)
	}

	for _, d := range v.Details.Items() {
		if ptrof.IsNil(d.Error()) {
			continue
		}

		c++

		if ptrof.IsNil(res) {
			res = fmt.Errorf("\t%d. %w", c, d.Error())

			continue
		}

		res = errs.Joinf(res, "\n\t%d. %w", c, d.Error())
	}

	if ptrof.IsNil(res) {
		return nil
	}

	return fmt.Errorf("report for stage '%s' contains error(s):\n%w", v.Stage, res)
}

type StageReportList []Stage

func (v StageReportList) AggregateErr() error {
	var res error

	for i := range len(v) {
		itemErr := v[i].AggregateErr()
		if itemErr == nil {
			continue
		}

		if res == nil {
			res = itemErr

			continue
		}

		res = fmt.Errorf("%w\n%w", res, itemErr)
	}

	return res
}

func (v StageReportList) Stages(s ...model.Stage) StageReportList {
	if v == nil || len(s) == 0 {
		return nil
	}

	var (
		res StageReportList
		sl  = model.StageList(s)
	)

	for i := range len(v) {
		if sl.HasAll(v[i].Stage.Val) {
			res = append(res, v[i])
		}
	}

	return res
}
