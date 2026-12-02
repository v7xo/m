package storage

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/pagination"
	"rn.m.vo7.io/vo7io/m/stash/model"
)

type Storage interface {
	PlanList(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (model.PlanList, error)
	ExportedStorageList(ctx context.Context, filt model.EntityFilter, pag *pagination.Params) (model.ExportedStorageList, error)
}

type Factory interface {
	New(ctx context.Context) (s Storage, closer func(), out context.Context, err error)
	FromContext(ctx context.Context) (s Storage, err error)
}
