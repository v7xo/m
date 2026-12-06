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

func (v SnapshotSpec) Domain() (out model.SnapshotSpec, err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	out.Driver = v.Driver
	out.LimitDiscoveryToStorageDir = v.LimitDiscoveryToStorageDir
	out.Storage = v.Storage

	switch retentionPolicy := v.RetentionPolicy.Val.(type) {
	case nil:
	case RetentionPolicyMinimal:
		out.Retention, err = retentionPolicy.Domain()
	default:
		return model.SnapshotSpec{}, fmt.Errorf("%w; retention policy type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(v.RetentionPolicy.Val))
	}

	return out, nil
}

func (v *SnapshotSpec) FromDomain(in model.SnapshotSpec) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	cp := SnapshotSpec{
		Driver:                     in.Driver,
		Storage:                    in.Storage,
		LimitDiscoveryToStorageDir: in.LimitDiscoveryToStorageDir,
	}

	switch retentionPol := in.Retention.(type) {
	case model.RetentionPolicyMinimal:
		t := RetentionPolicyMinimal{}
		if err = t.FromDomain(retentionPol); err != nil {
			return err
		}

		cp.RetentionPolicy.Val = t
	case nil:
	default:
		return fmt.Errorf("%w; retention policy type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringOfVal(in.Retention))
	}

	*v = cp

	return nil
}
