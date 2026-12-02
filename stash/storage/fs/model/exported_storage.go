package model

import (
	"fmt"
	"slices"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type ExportedStorage struct {
	StorageLocator slocator.Locator `yaml:"storage_locator"`
	Entity         `yaml:",inline"`
}

func (v ExportedStorage) ToDomain() (res model.ExportedStorage, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to map file storage model '%s' to domain model '%s'; %w", typestring.TypeStringForExpr(v), typestring.TypeStringForExpr(res), err)
		}
	}()

	res = model.ExportedStorage{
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

func (v ExportedStorageList) ToDomain() (model.ExportedStorageList, error) {
	if v == nil {
		return nil, nil
	} else if len(v) == 0 {
		return model.ExportedStorageList{}, nil
	}

	res := make(model.ExportedStorageList, len(v))

	for i := range v {
		var err error

		if res[i], err = v[i].ToDomain(); err != nil {
			return nil, fmt.Errorf("error occurred at '%d' position of '%s'; %w", i, typestring.TypeStringForExpr(v), err)
		}
	}

	return res, nil
}
