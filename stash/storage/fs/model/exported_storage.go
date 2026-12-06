package model

import (
	"fmt"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type ExportedStorage struct {
	StorageLocator slocator.Locator `yaml:"storage_locator"`
	Entity         `yaml:",inline"`
}

func (v ExportedStorage) Domain() (out model.ExportedStorage, err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(out, v, err)
		}
	}()

	out = model.ExportedStorage{
		Description:    v.Description,
		ETag:           v.ETag,
		IsDisabled:     v.IsDisabled,
		NameID:         v.NameID,
		UUID:           v.UUID,
		StorageLocator: v.StorageLocator,
	}

	return
}

type ExportedStorageList []ExportedStorage

func (v ExportedStorageList) SortByName() {
	slices.SortFunc(v, func(a, b ExportedStorage) int { return a.NameID.CompareTo(b.NameID) })
}

func (v ExportedStorageList) Domain() (model.ExportedStorageList, error) {
	if v == nil {
		return nil, nil
	} else if len(v) == 0 {
		return model.ExportedStorageList{}, nil
	}

	res := make(model.ExportedStorageList, len(v))

	for i := range v {
		var err error

		if res[i], err = v[i].Domain(); err != nil {
			return nil, fmt.Errorf("error occurred at '%d' position of '%s'; %w", i, typestring.TypeStringForExpr(v), err)
		}
	}

	return res, nil
}
