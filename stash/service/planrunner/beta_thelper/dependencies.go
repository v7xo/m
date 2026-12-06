package beta_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/filesystem"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/filesystem_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver_thelper"
	"rn.m.vo7.io/vo7io/m/stash/driver/btrfs"
	"rn.m.vo7.io/vo7io/m/stash/driver/btrfs_thelper"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner/beta"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
	"rn.m.vo7.io/vo7io/m/stash/service/replic_thelper"
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc"
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc_thelper"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc_thelper"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator_thelper"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs_thelper"
)

type Dependencies struct {
	BtrfsAllInOneDriver func(*testing.T, context.Context, ...btrfs.OptionFn) btrfs.AllInOne
	Clock               func(*testing.T, context.Context, ...clock.OptionFn) clock.Clock
	Cryptsetup          func(*testing.T, context.Context, ...cryptsetup.OptionFn) cryptsetup.Cryptsetup
	DBFactory           func(*testing.T, context.Context, ...fs.FactoryOptionFn) storage.Factory
	BtrfsFileSystem     func(*testing.T, context.Context, ...filesystem.OptionFn) filesystem.FileSystem
	Findmnt             func(*testing.T, context.Context, ...findmnt.OptionFn) findmnt.Findmnt
	Losetup             func(*testing.T, context.Context, ...losetup.OptionFn) losetup.Losetup
	Mount               func(*testing.T, context.Context, ...mount.OptionFn) mount.Mount
	ReplicationCalc     func(*testing.T, context.Context, ...replicalc.OptionFn) replicalc.Calc
	Replicator          func(*testing.T, context.Context, ...replic.OptionFn) replic.Replicator
	Rotator             func(*testing.T, context.Context, ...rotator.OptionFn) rotator.Rotator
	Runner              func(*testing.T, context.Context, ...beta.OptionFn) planrunner.Runner
	StorageConnector    func(*testing.T, context.Context, ...sresolver.OptionFn) sresolver.Connector
	BtrfsSubvol         func(*testing.T, context.Context, ...subvol.OptionFn) subvol.Subvol
	RetentionCalc       func(*testing.T, context.Context, ...retencalc.OptionFn) retencalc.Calc
	StorageDir          string
	PlanName            objectid.ID
}

func (v Dependencies) RequireValid(t *testing.T) {
	t.Helper()

	require.NotEmpty(t, v.StorageDir, "plans surrogate file path not specified")
	require.False(t, v.PlanName.IsZero(), "plan name is empty")

	require.NotNil(t, v.BtrfsAllInOneDriver, "BTRFS all-in-one driver is nil")
	require.NotNil(t, v.Clock, "'clock' service is nil")
	require.NotNil(t, v.Cryptsetup, "'cryptsetup' service is nil")
	require.NotNil(t, v.DBFactory, "plans DB factory is nil")
	require.NotNil(t, v.BtrfsFileSystem, "'filesystem' (BTRFS file system) service is nil")
	require.NotNil(t, v.Findmnt, "'findmnt' service is nil")
	require.NotNil(t, v.Losetup, "'losetup' service is nil")
	require.NotNil(t, v.Mount, "'mount' service is nil")
	require.NotNil(t, v.ReplicationCalc, "no helper function to create instance of '%s'", typestring.TypeStringFor[replicalc.Calc]())
	require.NotNil(t, v.Replicator, "no helper function to create instance of '%s'", typestring.TypeStringFor[replic.Replicator]())
	require.NotNil(t, v.RetentionCalc, "no helper function to create instance of '%s'", typestring.TypeStringFor[retencalc.Calc]())
	require.NotNil(t, v.Rotator, "no helper function to create instance of '%s'", typestring.TypeStringFor[rotator.Rotator]())
	require.NotNil(t, v.Runner, "'runner' service is nil")
	require.NotNil(t, v.StorageConnector, "no helper function to create instance of '%s'", typestring.TypeStringFor[sresolver.Connector]())
	require.NotNil(t, v.BtrfsSubvol, "no helper function to create instance of '%s'", typestring.TypeStringFor[subvol.Subvol]())
}

func NewDeps(t *testing.T) Dependencies {
	t.Helper()

	res := Dependencies{
		BtrfsAllInOneDriver: btrfs_thelper.New,
		Clock:               clock_thelper.New,
		Cryptsetup:          cryptsetup_thelper.New,
		DBFactory:           fs_thelper.NewFactory,
		BtrfsFileSystem:     filesystem_thelper.New,
		Findmnt:             findmnt_thelper.New,
		Losetup:             losetup_thelper.New,
		Mount:               mount_thelper.New,
		ReplicationCalc:     replicalc_thelper.New,
		Replicator:          replic_thelper.New,
		RetentionCalc:       retencalc_thelper.New,
		Rotator:             rotator_thelper.New,
		Runner:              New,
		StorageConnector:    sresolver_thelper.NewConnector,
		BtrfsSubvol:         subvol_thelper.New,

		PlanName:   objectid.MustParse("plan01"),
		StorageDir: "test-data/filestorage",
	}

	return res
}
