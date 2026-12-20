package grpcapi

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

func (v *PlanRunEvent) To[
	R interface {
		poly.Of[report.Detail] | report.PlanRun
	}]() (out R, ok bool, err error) {
	if v == nil {
		return out, false, nil
	}

	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	var resS R

	switch res := any(&resS).(type) {
	case *poly.Of[report.Detail]:
		switch e := v.GetEvent().(type) {
		case *PlanRunEvent_Detail:
			switch payload := e.Detail.GetPayload().(type) {
			case *PlanRunEventReportDetail_Yaml:
				if err := yaml.Unmarshal(payload.Yaml, &res); err != nil {
					return out, false, err
				}
			default:
				return out, false, fmt.Errorf("%w; type '%s'", errs.ErrProtoUnknownOneofCase, typestring.TypeStringOfVal(e.Detail.GetPayload()))
			}
		default:
			return out, false, nil
		}
	case *report.PlanRun:
		switch e := v.GetEvent().(type) {
		case *PlanRunEvent_Report:
			switch payload := e.Report.GetPayload().(type) {
			case *PlanRunEventReport_Yaml:
				if err := yaml.Unmarshal(payload.Yaml, &res); err != nil {
					return out, false, err
				}
			default:
				return out, false, fmt.Errorf("%w; type '%s'", errs.ErrProtoUnknownOneofCase, typestring.TypeStringOfVal(e.Report.GetPayload()))
			}
		default:
			return out, false, nil
		}
	default:
		return out, false, fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(out))
	}

	return resS, true, nil
}

func (v *PlanRunEvent) From[
	In interface {
		poly.Of[report.Detail] | report.PlanRun
	}](in In) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	switch inTyped := any(in).(type) {
	case poly.Of[report.Detail]:
		yamlPayload, err := yaml.Marshal(inTyped)
		if err != nil {
			return err
		}

		*v = PlanRunEvent{Event: &PlanRunEvent_Detail{Detail: &PlanRunEventReportDetail{Payload: &PlanRunEventReportDetail_Yaml{Yaml: yamlPayload}}}}
	case report.PlanRun:
		yamlPayload, err := yaml.Marshal(inTyped)
		if err != nil {
			return err
		}

		*v = PlanRunEvent{Event: &PlanRunEvent_Report{Report: &PlanRunEventReport{Payload: &PlanRunEventReport_Yaml{Yaml: yamlPayload}}}}
	default:
		return fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(in))
	}

	return nil
}
