package metricstub

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
)

func NewGaugeVec(component, name, help string, labels []string) (*prometric.GaugeVec, error) {
	return prometric.NewGaugeVec(true, component, name, help, labels)
}

func MustNewGaugeVec(component, name, help string, labels []string) *prometric.GaugeVec {
	return prometric.MustNewGaugeVec(true, component, name, help, labels)
}
