package model

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type SnapshotSpec struct {
	Driver                     model.DriverSpec `yaml:"driver,omitempty"`
	RetentionPolicy            poly.Of[any]     `yaml:"retention_policy,omitempty"`
	Storage                    slocator.Locator `yaml:"storage"`
	LimitDiscoveryToStorageDir bool             `yaml:"limit_discovery_to_storage_dir"`
}

func (v SnapshotSpec) ToDomain() (res model.SnapshotSpec, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map file storage model '%s' to domain model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(res), err)
		}
	}()

	res.Driver = v.Driver
	res.LimitDiscoveryToStorageDir = v.LimitDiscoveryToStorageDir
	res.Storage = v.Storage

	switch retentionPolicy := v.RetentionPolicy.Val.(type) {
	case nil:
	case RetentionPolicyMinimal:
		res.Retention, err = retentionPolicy.ToDomain()
	default:
		return model.SnapshotSpec{}, fmt.Errorf("%w; retention policy type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(v.RetentionPolicy.Val))
	}

	return res, nil
}
