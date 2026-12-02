package model

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/internal/polynamespace"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type PlanBlueprintBeta struct {
	_            poly.Name[polynamespace.Blueprint, poly.AsTag] `polylocal:"beta"`
	Replications ReplicationSet                                 `yaml:"replications"`
	Driver       model.DriverSpec                               `yaml:"driver"`
	Origin       slocator.Locator                               `yaml:"origin"`
	Snapshot     SnapshotSpec                                   `yaml:"snapshot"`
	Parallelism  int32                                          `yaml:"parallelism"`
}

var _ = poly.MustRegister[PlanBlueprintBeta]()

func (v PlanBlueprintBeta) ToDomain() (res model.PlanBlueprintBeta, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map file storage model '%s' to domain model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(res), err)
		}
	}()

	res.Parallelism = syncext.MaxDOP(v.Parallelism)
	res.Driver = v.Driver
	res.Origin = v.Origin

	if res.Snapshot, err = v.Snapshot.ToDomain(); err != nil {
		return model.PlanBlueprintBeta{}, err
	}

	if res.Replications, err = v.Replications.ToDomain(); err != nil {
		return model.PlanBlueprintBeta{}, err
	}

	return res, nil
}
