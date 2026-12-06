package model

import (
	"fmt"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Plan struct {
	Blueprint poly.Of[any] `yaml:"blueprint"`
	Entity    `yaml:",inline"`
}

func (v Plan) Domain() (out model.Plan, err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	out = model.Plan{
		Description: v.Description,
		ETag:        v.ETag,
		IsDisabled:  v.IsDisabled,
		NameID:      v.NameID,
		UUID:        v.UUID,
	}

	switch blueprint := v.Blueprint.Val.(type) {
	case nil:
		return out, nil
	case PlanBlueprintBeta:
		out.Blueprint, err = blueprint.Domain()

		return out, err
	default:
		return model.Plan{}, fmt.Errorf("%w; plan blueprint type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(v.Blueprint.Val))
	}
}

func (v *Plan) FromDomain(in model.Plan) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	cp := Plan{
		Description:   in.Description,
		ETag:          in.ETag,
		IsDisabled:    in.IsDisabled,
		NameID:        in.NameID,
		SchemaVersion: defaultSchemaVersion,
		UUID:          in.UUID,
	}

	switch blueprint := in.Blueprint.(type) {
	case model.PlanBlueprintBeta:
		t := PlanBlueprintBeta{}
		if err = t.FromDomain(blueprint); err != nil {
			return err
		}

		cp.Blueprint.Val = t
	case nil:
	default:
		return fmt.Errorf("%w; plan blueprint type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(in.Blueprint))
	}

	*v = cp

	return nil
}

type PlanList []Plan

func (v PlanList) SortByName() {
	slices.SortFunc(v, func(a, b Plan) int { return a.NameID.CompareTo(b.NameID) })
}

func (v *PlanList) FromDomain(in model.PlanList) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	if in == nil {
		if v == nil {
			return nil
		}

		*v = nil

		return nil
	}

	cp := make(PlanList, len(in))

	for i := range len(in) {
		if err = cp[i].FromDomain(in[i]); err != nil {
			return err
		}
	}

	*v = cp

	return nil
}

func (v PlanList) Domain() (model.PlanList, error) {
	if v == nil {
		return nil, nil
	} else if len(v) == 0 {
		return model.PlanList{}, nil
	}

	res := make(model.PlanList, len(v))

	for i := range v {
		var err error

		if res[i], err = v[i].Domain(); err != nil {
			return nil, fmt.Errorf("error occurred at '%d' position of '%s'; %w", i, typestring.TypeStringForExpr(v), err)
		}
	}

	return res, nil
}
