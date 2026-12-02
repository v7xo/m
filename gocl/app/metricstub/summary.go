package metricstub

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
)

func NewSummaryVec(component, name, help string, labels []string) (*prometric.SummaryVec, error) {
	return prometric.NewSummaryVec(true, component, name, help, labels)
}

func MustNewSummaryVec(component, name, help string, labels []string) *prometric.SummaryVec {
	return prometric.MustNewSummaryVec(true, component, name, help, labels)
}
