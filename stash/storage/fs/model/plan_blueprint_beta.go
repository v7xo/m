package model

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type PlanBlueprintBeta struct {
	_ poly.Name[polynamespace.Blueprint, poly.AsTag] `polylocal:"beta"`

	Replications ReplicationSet   `yaml:"replications"`
	Driver       model.DriverSpec `yaml:"driver"`
	Origin       slocator.Locator `yaml:"origin"`
	Snapshot     SnapshotSpec     `yaml:"snapshot"`
	Parallelism  int32            `yaml:"parallelism"`
}

var _ = poly.MustRegister[PlanBlueprintBeta]()

func (v PlanBlueprintBeta) Domain() (out model.PlanBlueprintBeta, err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	out.Parallelism = syncext.MaxDOP(v.Parallelism)
	out.Driver = v.Driver
	out.Origin = v.Origin

	if out.Snapshot, err = v.Snapshot.Domain(); err != nil {
		return model.PlanBlueprintBeta{}, err
	}

	if out.Replications, err = v.Replications.Domain(); err != nil {
		return model.PlanBlueprintBeta{}, err
	}

	return out, nil
}

func (v *PlanBlueprintBeta) FromDomain(in model.PlanBlueprintBeta) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	cp := PlanBlueprintBeta{
		Origin:      in.Origin,
		Parallelism: int32(in.Parallelism),
		Driver:      in.Driver,
	}

	if err = cp.Snapshot.FromDomain(in.Snapshot); err != nil {
		return err
	}

	if err = cp.Replications.FromDomain(in.Replications); err != nil {
		return err
	}

	*v = cp

	return nil
}
