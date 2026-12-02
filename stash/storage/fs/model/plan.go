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

func (v Plan) ToDomain() (res model.Plan, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map file storage model '%s' to domain model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(res), err)
		}
	}()

	res = model.Plan{
		Description: v.Description,
		ETag:        v.ETag,
		IsDisabled:  v.IsDisabled,
		NameID:      v.NameID,
		UUID:        v.UUID,
	}

	switch blueprint := v.Blueprint.Val.(type) {
	case nil:
		return res, nil
	case PlanBlueprintBeta:
		res.Blueprint, err = blueprint.ToDomain()

		return res, err
	default:
		return model.Plan{}, fmt.Errorf("%w; plan blueprint type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(v.Blueprint.Val))
	}
}

type PlanList []Plan

func (v PlanList) SortByName() {
	slices.SortFunc(v, func(a, b Plan) int { return a.NameID.CompareTo(b.NameID) })
}

func (v PlanList) ToDomain() (model.PlanList, error) {
	if v == nil {
		return nil, nil
	} else if len(v) == 0 {
		return model.PlanList{}, nil
	}

	res := make(model.PlanList, len(v))

	for i := range v {
		var err error

		if res[i], err = v[i].ToDomain(); err != nil {
			return nil, fmt.Errorf("error occurred at '%d' position of '%s'; %w", i, typestring.TypeStringForExpr(v), err)
		}
	}

	return res, nil
}
