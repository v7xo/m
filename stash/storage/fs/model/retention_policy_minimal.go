package model

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type RetentionPolicyMinimal struct {
	_ poly.Name[polynamespace.RetentionPolicy, poly.AsTag] `polylocal:"minimal"`

	Count      *int32 `yaml:"count,omitempty"`
	IsDisabled bool   `yaml:"is_disabled,omitempty"`
}

var _ = poly.MustRegister[RetentionPolicyMinimal]()

func (v RetentionPolicyMinimal) Domain() (out model.RetentionPolicy, err error) {
	return model.RetentionPolicyMinimal{MinCount: ptrof.Copy(v.Count), IsDisabledVal: v.IsDisabled}, nil
}

func (v *RetentionPolicyMinimal) FromDomain(in model.RetentionPolicyMinimal) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	cp := RetentionPolicyMinimal{
		Count:      ptrof.Copy(in.MinCount),
		IsDisabled: in.IsDisabledVal,
	}

	*v = cp

	return nil
}
