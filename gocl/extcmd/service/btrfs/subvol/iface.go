package subvol

import (
	"context"
	"io"

	"rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
)

type Subvol interface {
	Create(ctx context.Context, path string) error

	DeleteByID(ctx context.Context, id int64, path string, flag SubvolDel) error

	IsReadOnly(ctx context.Context, id int64, path string) (bool, error)

	// Deprecated: use [Subvol.ListV2] instead.
	List(ctx context.Context, mi model.MountInfo, excludeSnapshots bool) (SummaryList, error)
	ListV2(ctx context.Context, mi extcmd_model.MountInfo, filt ListFilter) (SummaryList, error)
	ByUUID(ctx context.Context, mi model.MountInfo, uuid uuidext.UUID) (Summary, error)
	ByDirList(ctx context.Context, dir string) (SummaryList, error)

	SnapshotV2(ctx context.Context, subvol, dest string) (Summary, error)

	Receive(ctx context.Context, dest string, r io.Reader) error
	Send(ctx context.Context, parent, subvol string, w io.Writer) error
	Transmit(ctx context.Context, p TransmitParams) (Summary, error)
}
