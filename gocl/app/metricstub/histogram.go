package metricstub

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/prometric"
)

func NewHistogramVec(component, name, help string, labels []string, buckets ...float64) (*prometric.HistogramVec, error) {
	return prometric.NewHistogramVec(true, component, name, help, labels, buckets...)
}

func MustNewHistogramVec(component, name, help string, labels []string, buckets ...float64) *prometric.HistogramVec {
	return prometric.MustNewHistogramVec(true, component, name, help, labels, buckets...)
}
