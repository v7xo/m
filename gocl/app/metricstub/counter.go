package metricstub

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
)

func NewCounterVec(component, name, help string, labels []string) (*prometric.CounterVec, error) {
	return prometric.NewCounterVec(true, component, name, help, labels)
}

func MustNewCounterVec(component, name, help string, labels []string) *prometric.CounterVec {
	return prometric.MustNewCounterVec(true, component, name, help, labels)
}
