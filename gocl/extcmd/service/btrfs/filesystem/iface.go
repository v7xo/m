package filesystem

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
)

type FileSystem interface {
	// Deprecated: use [FileSystem.MountV2] instead.
	Mount(ctx context.Context, source model.BlockDeviceID, explicitTarget string, opts model.MountOptions) (target string, umount func(context.Context) error, err error)
	MountV2(ctx context.Context, source model.BlockDeviceID, explicitTarget string, opts model.MountOptions, takeTargetOwnership bool) (mi model.MountInfo, umount func(context.Context) error, err error)

	Info(ctx context.Context, source model.BlockDeviceID) (model.BtrfsInfo, error)
	Make(ctx context.Context, p MakeParams) error
	Sync(ctx context.Context, path string) error
}
