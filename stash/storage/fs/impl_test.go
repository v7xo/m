//go:build test_unit

package fs_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/misc/etag"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/qstring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs/test-data/filesys"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs_thelper"
	"rn.m.vo7.io/vo7io/m/stash/storage_thelper"
)

func Test_ExportedStorageList(t *testing.T) {
	ctx := thelper.Pre(t)

	factory := fs_thelper.NewFactory(t, ctx, fs.FactoryOption().FileSystem(filesys.Source))
	st := storage_thelper.New(t, ctx, factory)

	actual, err := st.Service.ExportedStorageList(ctx, model.EntityFilter{}, nil)
	require.NoError(t, err)

	for i := range len(actual) {
		t.Logf("exported storage at '%d': %s", i, actual[i].String())
	}

	expected := model.ExportedStorageList{
		model.ExportedStorage{
			Description: "exported storage 'storage-x'.",
			ETag:        etag.MustParseETagBase64("QrUCgtXc3X+D1Nw7HRbOSQSIVxLHGmBABXTRNcA6WUQ="),
			IsDisabled:  true,
			NameID:      objectid.MustParse("storage-x"),
			UUID:        uuidext.MustParse("10000000-beef-feed-cafe-000000000001"),

			StorageLocator: slocator.Locator{
				NameID:      objectid.MustParse("loc"),
				Description: "",
				Target:      poly.Val[slocator.Target](slocator.TargetBlockDevice{Selector: qstring.MustParse("li:/dev/sda1,/dev/sdb1")}),
			},
		},
	}
	require.Equal(t, len(expected), len(actual), "count of actual not equals to expected")
	require.Equal(t, expected, actual)
}

func Test_PlanList(t *testing.T) {
	ctx := thelper.Pre(t)

	factory := fs_thelper.NewFactory(t, ctx, fs.FactoryOption().FileSystem(filesys.Source))
	st := storage_thelper.New(t, ctx, factory)

	actual, err := st.Service.PlanList(ctx, model.EntityFilter{}, nil)
	require.NoError(t, err)

	for i := range len(actual) {
		t.Logf("plan at '%d': %s", i, actual[i].String())
	}

	expected := hlpExpectedPlanList(t)
	require.Equal(t, len(expected), len(actual), "count of actual plans not equals to expected one")
	require.Equal(t, expected, actual)
}

func hlpExpectedPlanList(t *testing.T) model.PlanList {
	t.Helper()

	return model.PlanList{
		model.Plan{
			Description: "backup plan 'test01'.",
			ETag:        etag.MustParseETagBase64("8IrsKqpwh2CH+3D5mEdZc4PY3yiyEAiwXeZfKgTp2ro="),
			IsDisabled:  true,
			NameID:      objectid.MustParse("test1"),
			UUID:        uuidext.MustParse("00000000-beef-feed-cafe-000000000001"),

			Blueprint: model.PlanBlueprintBeta{
				Driver: model.DriverSpec{
					OriginDiscoverer:   objectid.MustParse("btrfs"),
					Replicator:         objectid.MustParse("btrfs"),
					RetentionApplier:   objectid.MustParse("btrfs"),
					SnapshotDiscoverer: objectid.MustParse("btrfs"),
					Snapshotter:        objectid.MustParse("btrfs"),
				},
				Replications: model.ReplicationList{
					model.Replication{
						NameID: objectid.MustParse("replication1"),
						Spec: model.SnapshotSpec{
							Driver: model.DriverSpec{},
							Retention: model.RetentionPolicyMinimal{
								MinCount:      new(int32(3)),
								IsDisabledVal: false,
							},
							Storage: slocator.Locator{
								NameID:      objectid.MustParse("replicas1"),
								Description: "snapshots storage directory",
								Target: poly.Of[slocator.Target]{
									Val: slocator.TargetFile{
										Path: "replicas1/",
									},
								},
							},
						},
						IsDisabled: true,
					},
					model.Replication{
						NameID: objectid.MustParse("replication2"),
						Spec: model.SnapshotSpec{
							Driver: model.DriverSpec{},
							Retention: model.RetentionPolicyMinimal{
								MinCount:      new(int32(1)),
								IsDisabledVal: false,
							},
							Storage: slocator.Locator{
								NameID:      objectid.MustParse("replicas2"),
								Description: "snapshots storage directory",
								Target: poly.Of[slocator.Target]{
									Val: slocator.TargetFile{
										Path: "replicas2/",
									},
								},
							},
						},
						IsDisabled: false,
					},
				},
				Parallelism: 1,
				Origin: slocator.Locator{
					NameID:      objectid.MustParse("foo"),
					Description: "foo origin",
					Target: poly.Of[slocator.Target]{
						Val: slocator.TargetBtrfsSubvol{
							Selector:        qstring.MustParse("li:ws-develop,ws-dossier"),
							IncludeSnapshot: true,
						},
					},
					Backend: slocator.LocatorList{
						slocator.Locator{
							NameID:      objectid.MustParse("backend1"),
							Description: "this is backend1",
							Target: poly.Of[slocator.Target]{
								Val: slocator.TargetFileSystem{
									Mounted: &extcmd_model.MountInfoFilter{
										Target: &[]string{"/"},
										FileSystemType: &[]enum.Of[extcmd_model.FileSystemTypeCode]{
											{Val: extcmd_model.FileSystemTypeCodeBtrfs},
										},
									},
								},
							},
						},
					},
				},
				Snapshot: model.SnapshotSpec{
					Driver: model.DriverSpec{},
					Retention: model.RetentionPolicyMinimal{
						MinCount:      new(int32(7)),
						IsDisabledVal: true,
					},
					Storage: slocator.Locator{
						NameID:      objectid.MustParse("snapshots"),
						Description: "snapshots storage directory",
						Target: poly.Of[slocator.Target]{
							Val: slocator.TargetFile{
								Path: "snapshots/",
							},
						},
						Backend: nil,
					},
				},
			},
		},
		model.Plan{
			Description: "backup plan 'test02'.",
			NameID:      objectid.MustParse("test2"),
			ETag:        etag.MustParseETagBase64("lhgaU3aIFiX21uGGkVr3QC8eJRwld4C2Txl3FwWTSZQ="),
			IsDisabled:  false,
			UUID:        uuidext.MustParse("00000000-beef-feed-cafe-000000000002"),

			Blueprint: model.PlanBlueprintBeta{
				Driver: model.DriverSpec{
					OriginDiscoverer:   objectid.MustParse("btrfs"),
					Replicator:         objectid.MustParse("btrfs"),
					RetentionApplier:   objectid.MustParse("btrfs"),
					SnapshotDiscoverer: objectid.MustParse("btrfs"),
					Snapshotter:        objectid.MustParse("btrfs"),
				},
				Parallelism: syncext.MaxDOPAuto,
				Origin: slocator.Locator{
					NameID:      objectid.MustParse("foo"),
					Description: "foo origin",
					Target: poly.Of[slocator.Target]{
						Val: slocator.TargetBtrfsSubvol{
							Selector:        qstring.MustParse("li:ws-develop,ws-dossier"),
							IncludeSnapshot: false,
						},
					},
					Backend: slocator.LocatorList{
						slocator.Locator{
							NameID:      objectid.MustParse("backend1"),
							Description: "this is backend1",
							Target: poly.Of[slocator.Target]{
								Val: slocator.TargetFileSystem{
									Mounted: &extcmd_model.MountInfoFilter{
										Target: &[]string{"/"},
										FileSystemType: &[]enum.Of[extcmd_model.FileSystemTypeCode]{
											{Val: extcmd_model.FileSystemTypeCodeBtrfs},
										},
									},
								},
							},
						},
					},
				},
				Snapshot: model.SnapshotSpec{
					Driver: model.DriverSpec{},
					Retention: model.RetentionPolicyMinimal{
						MinCount:      new(int32(8)),
						IsDisabledVal: false,
					},
					Storage: slocator.Locator{
						NameID:      objectid.MustParse("snapshots"),
						Description: "snapshots storage directory",
						Target: poly.Of[slocator.Target]{
							Val: slocator.TargetFile{
								Path: "snapshotsx/",
							},
						},
						Backend: nil,
					},
				},
			},
		},
	}
}
