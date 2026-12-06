package beta_thelper

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	btrfs_fs "rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/filesystem"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/filesystem_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/execext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/execext_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fsutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/placeholder"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/textempl_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver_thelper"
	"rn.m.vo7.io/vo7io/m/gocl/thelper"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/driver/btrfs"
	"rn.m.vo7.io/vo7io/m/stash/metaname"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner/beta"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
	"rn.m.vo7.io/vo7io/m/stash/storage_thelper"
)

type FixtureServices struct {
	BTRFSSubvol         subvol.Subvol
	BTRFSFileSystem     btrfs_fs.FileSystem
	Runner              planrunner.Runner
	Clock               clock.Clock
	Findmnt             findmnt.Findmnt
	Losetup             losetup.Losetup
	Mount               mount.Mount
	StorageConnector    sresolver.Connector
	Cryptsetup          cryptsetup.Cryptsetup
	BtrfsAllInOneDriver btrfs.AllInOne
	Replicator          replic.Replicator
	ReplicationCalc     replicalc.Calc
	RetentionCalc       retencalc.Calc
	Rotator             rotator.Rotator
}

func (s *FixtureServices) Make(t *testing.T, ctx context.Context, deps Dependencies) {
	t.Helper()

	require.NotNil(t, s, "unexpected nil receiver")
	deps.RequireValid(t)

	s.Clock = deps.Clock(t, ctx)
	s.Cryptsetup = deps.Cryptsetup(t, ctx)
	s.Findmnt = deps.Findmnt(t, ctx)
	s.Losetup = deps.Losetup(t, ctx)
	s.ReplicationCalc = deps.ReplicationCalc(t, ctx)
	s.RetentionCalc = deps.RetentionCalc(t, ctx)

	s.Mount = deps.Mount(t, ctx, mount.Option().Findmnt(s.Findmnt))
	s.Replicator = deps.Replicator(t, ctx, replic.Option().Calc(s.ReplicationCalc).Clock(s.Clock))
	s.Rotator = deps.Rotator(t, ctx, rotator.Option().Calc(s.RetentionCalc).Clock(s.Clock))
	s.BTRFSSubvol = deps.BtrfsSubvol(t, ctx, subvol.Option().Findmnt(s.Findmnt))

	s.BTRFSFileSystem = deps.BtrfsFileSystem(t, ctx, btrfs_fs.Option().Mount(s.Mount))

	s.StorageConnector = deps.StorageConnector(
		t,
		ctx,
		sresolver.
			Option().
			Pooling(true).
			Resolver[slocator.TargetCrypt](sresolver_thelper.NewCryptResolver(t, ctx, sresolver.CryptResolverOption().Cryptsetup(s.Cryptsetup))).
			Resolver[slocator.TargetFileSystem](
			sresolver_thelper.NewFileSystemResolver(
				t,
				ctx,
				sresolver.FileSystemResolverOption().
					BTRFSFileSystem(s.BTRFSFileSystem).
					Findmnt(s.Findmnt).
					Mount(s.Mount))).
			Losetup(s.Losetup).
			BTRFSSubvol(s.BTRFSSubvol),
	)

	s.BtrfsAllInOneDriver = deps.BtrfsAllInOneDriver(t, ctx, btrfs.Option().Clock(s.Clock).Subvol(s.BTRFSSubvol))

	s.Runner = deps.Runner(
		t,
		ctx,
		beta.Option().
			Clock(s.Clock).
			Drivers([]driver.Driver{s.BtrfsAllInOneDriver}).
			Replicator(s.Replicator).
			Rotator(s.Rotator).
			StorageConnector(s.StorageConnector),
	)
}

type Fixture struct {
	Services                FixtureServices
	OriginItemsMounts       map[string]filesystem_thelper.MountSubvolFixture
	OriginItemsNames        map[string]struct{}
	OriginItemsFingerprints map[string]map[ChangeSetID]string
	ReplMountTarget         string
	OriginMount             filesystem_thelper.MakeMountV2Fixture
	Plan                    model.Plan
	ReplBtrfsMake           filesystem_thelper.MakeV2Fixture
	ReplCrypt               cryptsetup_thelper.FormatOpenCloserFixture
	OriginCrypt2            cryptsetup_thelper.FormatOpenFixture
	OriginCrypt1            cryptsetup_thelper.FormatOpenFixture
	ready                   bool
}

func (f *Fixture) MaxPolicyDefinedRetentionCount(t *testing.T) int {
	t.Helper()

	require.NotNil(t, f)
	require.True(t, f.ready)

	return 10 // TODO: extract from actual plan blueprint.
}

func (f *Fixture) Make(t *testing.T, ctx context.Context, deps Dependencies) {
	t.Helper()

	require.NotNil(t, f, "unexpected nil receiver")
	deps.RequireValid(t)

	res := Fixture{
		ready: true,

		OriginItemsFingerprints: make(map[string]map[ChangeSetID]string),
		OriginItemsMounts:       make(map[string]filesystem_thelper.MountSubvolFixture),
		OriginItemsNames: map[string]struct{}{
			"subvol_a": {},
			"subvol_b": {},
			"subvol_c": {},
			"subvol_d": {},
		},
	}

	res.Services.Make(t, ctx, deps)

	res.ReplCrypt = cryptsetup_thelper.FormatOpenCloser(t, ctx, res.Services.Cryptsetup, res.Services.Losetup, extcmd_model.DataSize{Unit: extcmd_model.DataSizeUnitMB, UnitAmount: 320}) //nolint:mnd,revive
	res.OriginCrypt1 = cryptsetup_thelper.FormatOpen(t, ctx, res.Services.Cryptsetup, res.Services.Losetup, extcmd_model.DataSize{Unit: extcmd_model.DataSizeUnitMB, UnitAmount: 160})    //nolint:mnd,revive
	res.OriginCrypt2 = cryptsetup_thelper.FormatOpen(t, ctx, res.Services.Cryptsetup, res.Services.Losetup, extcmd_model.DataSize{Unit: extcmd_model.DataSizeUnitMB, UnitAmount: 160})    //nolint:mnd,revive

	res.OriginMount = filesystem_thelper.MakeMountV2(t, ctx, res.Services.BTRFSFileSystem, extcmd_model.BlockDeviceIDList{res.OriginCrypt1.Device, res.OriginCrypt2.Device}, false)

	execext_thelper.RunCmdDiscardOut(
		t,
		ctx,
		execext.CmdDiscardOut{
			Name: "chown",
			Args: []string{
				strconv.FormatInt(int64(os.Geteuid()), 10) + ":" + strconv.FormatInt(int64(os.Getegid()), 10),
				res.OriginMount.Target,
			},
			RequiresSuperUser: true,
		},
	)

	res.ReplBtrfsMake = filesystem_thelper.MakeV2(t, ctx, res.Services.BTRFSFileSystem, extcmd_model.BlockDeviceIDList{res.ReplCrypt.Open.Device}, false)
	res.ReplMountTarget = osutil_thelper.MkdirTemp(t, "v7xo_*", osutil.RemoveAll|osutil.RemoveYes)

	res.ReplCrypt.Open.DeviceCloser()

	for subvolName := range res.OriginItemsNames {
		subvolReachPath := filepath.Join(res.OriginMount.Target, subvolName)

		subvol_thelper.Create(t, ctx, res.Services.BTRFSSubvol, subvolReachPath)

		subvolMount := filesystem_thelper.MountSubvol(t, ctx, res.Services.BTRFSFileSystem, subvolName, res.OriginCrypt1.Device, extcmd_model.EmptyMountOptions())

		res.OriginItemsMounts[subvolName] = subvolMount

		execext_thelper.RunCmdDiscardOut(
			t,
			ctx,
			execext.CmdDiscardOut{
				Name: "chown",
				Args: []string{
					strconv.FormatInt(int64(os.Geteuid()), 10) + ":" + strconv.FormatInt(int64(os.Getegid()), 10),
					subvolMount.Target,
				},
				RequiresSuperUser: true,
			},
		)
	}

	thelper.Cleanup(t, func() error { return res.Services.StorageConnector.Close(ctx) })

	textempl_thelper.ExecuteFileToFile(
		t,
		nil,
		filepath.Join(deps.StorageDir, fs.DefaultDirRelPlan, deps.PlanName.String()+"-template"+fs.FileBaseNameSuffixPlan+fs.YAMLFileExtension),
		filepath.Join(deps.StorageDir, fs.DefaultDirRelPlan, deps.PlanName.String()+fs.FileBaseNameSuffixPlan+fs.YAMLFileExtension),
		res)

	res.Plan = storage_thelper.PlanByName(t, ctx, deps.DBFactory(t, ctx, fs.FactoryOption().Dir(deps.StorageDir)), deps.PlanName)

	*f = res
}

func (f *Fixture) ensurePrepared(t *testing.T) {
	t.Helper()

	require.NotNil(t, f, "unexpected nil receiver")
	require.True(t, f.ready, "case fixture not prepared yet (call Make method before)")
}

func (f *Fixture) ApplyNopChanges(t *testing.T, ctx context.Context) ChangeSetID {
	t.Helper()

	f.ensurePrepared(t)

	set := ChangeSet{ID: ChangeSetID(fmt.Sprintf("nop%d", changeSetCounter.Add(1)))}

	for n := range f.OriginItemsNames {
		set.Set = append(set.Set, ChangeEntry{Action: ChangeActionNop{}, OriginItemName: n})
	}

	f.ApplyChanges(t, ctx, set)

	return set.ID
}

func (f *Fixture) ApplyChanges(t *testing.T, ctx context.Context, changes ChangeSet) {
	t.Helper()

	f.ensurePrepared(t)

	require.NotEmpty(t, changes.ID, "change set name can't be an empty string")

	recalcFingerprint := map[string]extcmd_model.MountInfo{}

	for _, change := range changes.Set {
		originMount, ok := f.OriginItemsMounts[change.OriginItemName]
		require.True(t, ok, "unexpected miss of origin '%s'; changeset name: %s", change.OriginItemName, changes.ID)

		err := change.Action.Do(ctx, originMount.Target)
		require.NoError(
			t,
			err,
			"unexpected error while applying change '%v' on mounted source subvolume '%s' (mounted on '%s'); change set name: %s",
			change,
			change.OriginItemName,
			originMount.Target,
			changes.ID,
		)

		recalcFingerprint[change.OriginItemName] = originMount.Info
	}

	for originItemName, v := range recalcFingerprint {
		fp := f.CalcFingerprint(t, ctx, v, fmt.Sprintf("source subvolume '%s' (mount '%s') after changes applied; change set name: %s", originItemName, v, changes.ID))

		fps := f.OriginItemsFingerprints[originItemName]
		if fps == nil {
			fps = make(map[ChangeSetID]string)
			f.OriginItemsFingerprints[originItemName] = fps
		}

		_, ok := fps[changes.ID]
		require.False(t, ok, "changeset '%s' already registered in origin fingerprints dictionary", changes.ID)

		fps[changes.ID] = fp
	}
}

func (f *Fixture) CalcFingerprint(t *testing.T, ctx context.Context, mi extcmd_model.MountInfo, contextMsg string) string {
	t.Helper()

	fp, err := fsutil.DirSHA256SumHex(ctx, nil, mi.Target, syncext.MaxDOPAuto, nil)
	require.NoError(t, err, "unexpected error while calculating fingerprint; context: %s", placeholder.UnspecifiedIfEmpty(contextMsg))
	require.Len(t, fp, 64, "such a length of SHA256 sum hex-string unexpected; context: %s", placeholder.UnspecifiedIfEmpty(contextMsg))

	return fp
}

func (f *Fixture) RunPlan(t *testing.T, ctx context.Context, runID ChangeSetID, stages model.StageList) {
	t.Helper()

	f.ensurePrepared(t)

	ctx = attrname.DictContext(ctx, attrname.Dict{attrname.RoutineRunID: uuidext.MustRand4BHex()})

	reps := f.Services.Runner.RunPlan(
		ctx,
		planrunner.Params{
			CalcReplicaFingerprint: true,
			Plan:                   f.Plan,
			RunID:                  runID.String(),
			RunStages:              stages,
		},
	)
	require.NoError(t, reps.AggregateErr(), "unexpected error while executing plan")

	unix.Sync()

	if stages.HasAll(model.StageReplication) {
		f.VerifyReplication(t, reps)
	}

	if stages.HasAll(model.StageReplicaRetention) {
		f.VerifyRetention(t, model.StageReplicaRetention, reps)
	}

	if stages.HasAll(model.StageSnapshotRetention) {
		f.VerifyRetention(t, model.StageSnapshotRetention, reps)
	}
}

func (f *Fixture) VerifyReplication(t *testing.T, stagesReports report.StageReportList) {
	t.Helper()

	stageReps := stagesReports.Stages(model.StageReplication)
	require.Len(t, stageReps, 1, "expected only one report for stage '%s'", model.StageReplication)
	details := stageReps[0].Details

	require.False(
		t,
		details.HasAnyTag(
			report.TagNoDefinedReplication|
				report.TagNoOriginItems|
				report.TagClosingStorageConn|
				report.TagReplicationDisabled,
		),
	)

	type replica struct {
		fingerprintHex string
		name           metaname.Name
	}

	for originItemName, originItemFps := range f.OriginItemsFingerprints {
		var (
			calculated            *report.DetailReplicationCalculated
			replicas              []replica
			noOriginItemSnapshots bool
		)

		for _, det := range stageReps[0].Details.ItemsOf[report.DetailReplication](func(y report.DetailReplication) bool { return y.OriginItem.Name == originItemName }) {
			require.False(t, det.Replication.IsZero(), "report detail not contains replication object attributes; origin item '%s'", originItemName)
			require.False(t, det.OriginStorage.IsZero(), "report detail not contains origin storage object attributes; origin item '%s'", originItemName)
			require.False(t, det.SnapshotStorage.IsZero(), "report detail not contains origin storage object attributes; origin item '%s'", originItemName)

			if det.TagsVal.HasAnyFlags(report.TagNoOriginItemSnapshots) {
				require.False(t, noOriginItemSnapshots, "second detail with tag '%s' occurred; origin item '%s'", report.TagNoOriginItemSnapshots, originItemName)
			}

			if calculated == nil {
				calculated = det.Calculated
			} else {
				require.Nil(t, det.Calculated, "second report detail with calculated replication data occurred; origin item '%s'", originItemName)
			}

			if det.Replica.IsZero() {
				require.False(
					t,
					det.TagsVal.HasAnyFlags(report.TagReplicaCreated),
					"report detail tags contain invalid tag '%s'; origin item '%s'",
					report.TagReplicaCreated,
					originItemName)
				require.Nil(t, det.ReplicationSeqNum, "replication sequence number must be nil; origin item '%s'", originItemName)
			} else {
				require.True(
					t,
					det.TagsVal.HasAnyFlags(report.TagReplicaCreated),
					"report detail tags NOT contain reqiored tag '%s'; origin item '%s'",
					report.TagReplicaCreated,
					originItemName)
				require.NotEmpty(t, det.ReplicaContentFingerpringHex, "report detail not contains replica content fingerprint; origin item '%s'", originItemName)
				require.NotNil(t, det.ReplicationSeqNum, "replication sequence number must be not nil; origin item '%s'", originItemName)
				require.GreaterOrEqual(t, *det.ReplicationSeqNum, 1, "replication sequence number must be >= 1; origin item '%s'", originItemName)

				replicaMetaName, parseErr := metaname.Parse(det.Replica.Name)
				require.NoError(t, parseErr, "report detail contains invalid replica name; origin item '%s'", originItemName)

				replicas = append(replicas, replica{fingerprintHex: det.ReplicaContentFingerpringHex, name: replicaMetaName})
			}
		}

		if noOriginItemSnapshots {
			require.Nil(t, calculated, "report contains detail about replication calculation result whereas it not expected; origin item '%s'", originItemName)
			require.Len(t, replicas, 0, "report contains details with replica object attributes; origin item '%s'", originItemName)

			continue
		}

		require.NotNil(t, calculated, "report not contains detail about replication calculation result")
		require.GreaterOrEqual(t, calculated.ReceiverDiscoveredCount, 0, "replication calculation result contains invalid discovered replicas count (receiver); origin item '%s'", originItemName)
		require.GreaterOrEqual(t, calculated.SourceDiscoveredCount, 0, "replication calculation result contains invalid discovered replicas count (source); origin item '%s'", originItemName)
		require.GreaterOrEqual(t, calculated.ShouldReplicateCount, 0, "replication calculation result contains invalid count of snapshots to be replicated; origin item '%s'", originItemName)
		require.LessOrEqual(
			t,
			calculated.ShouldReplicateCount,
			calculated.SourceDiscoveredCount,
			"replication calculation result contains invalid count of snapshots to be replicated; origin item '%s'",
			originItemName)
		require.Equal(t, len(replicas), calculated.ShouldReplicateCount, "count of replicas mismatch to count of snapshots to be replicated; origin item '%s'", originItemName)

		for _, r := range replicas {
			changeSetID := ChangeSetID(r.name.PlanRunID()) // changeset ID used as plan run ID (see code about changeset application and plan run).
			expectedFp, ok := originItemFps[changeSetID]
			require.True(t, ok, "no fingerprint found by changeset ID '%s'; origin item '%s'", changeSetID, originItemName)
			require.Equal(
				t,
				expectedFp,
				r.fingerprintHex,
				"replica fingerprint not matches expected one, changeset ID '%s'; origin item '%s'", changeSetID, originItemName,
			)
		}
	}
}

func (f *Fixture) VerifyRetention(t *testing.T, stage model.Stage, reps report.StageReportList) {
	t.Helper()

	require.True(t, stage.IsReplicaRetention() || stage.IsSnapshotRetention())

	stageReps := reps.Stages(stage)
	require.Len(t, stageReps, 1, "expected only one report for stage '%s'", stage)
	dets := stageReps[0].Details

	require.False(
		t,
		dets.HasAnyTag(
			report.TagNoDefinedReplication|
				report.TagNoOriginItems|
				report.TagNoDefinedRetentionPolicy|
				report.TagClosingStorageConn|
				report.TagReplicationDisabled,
		),
	)

	for originItemName := range f.OriginItemsNames {
		var (
			calculated        *report.DetailRetentionCalculated
			retained, deleted []metaname.Name
			failedDeletions   *int
		)

		for j, det := range dets.ItemsOf[report.DetailRetention](func(y report.DetailRetention) bool { return y.OriginItem.Name == originItemName }) {
			require.False(t, det.OriginStorage.IsZero(), "report detail not contains origin storage object attributes; origin item '%s'", originItemName)

			var (
				retainedTag, deletedTag   report.Tag
				retainedName, deletedName string
			)

			if stage.IsReplicaRetention() {
				require.True(t, det.Snapshot.IsZero(), "report detail contains snapshot object attributes; origin item '%s'", originItemName)
				require.False(t, det.Replication.IsZero(), "report detail not contains replication object attributes; origin item '%s'", originItemName)
				require.True(t, det.SnapshotStorage.IsZero(), "report detail contains snapshot storage object attributes; origin item '%s'", originItemName)
				require.False(t, det.ReplicaStorage.IsZero(), "report detail not contains replica storage object attributes; origin item '%s'", originItemName)
				require.False(
					t,
					det.TagsVal.HasAnyFlags(report.TagSnapshotRetained|report.TagSnapshotDeleted),
					"report detail contains invalid tags '%s'; origin item '%s'",
					report.TagSnapshotRetained|report.TagSnapshotDeleted,
					originItemName)

				retainedTag = report.TagReplicaRetained
				deletedTag = report.TagReplicaDeleted
				retainedName = det.Replica.Name
				deletedName = det.Replica.Name
			} else {
				require.True(t, det.Replica.IsZero(), "report detail contains replica object attributes; origin item '%s'", originItemName)
				require.True(t, det.Replication.IsZero(), "report detail contains replication object attributes; origin item '%s'", originItemName)
				require.False(t, det.SnapshotStorage.IsZero(), "report detail not contains snapshot storage object attributes; origin item '%s'", originItemName)
				require.True(t, det.ReplicaStorage.IsZero(), "report detail contains replica storage object attributes; origin item '%s'", originItemName)
				require.False(
					t,
					det.TagsVal.HasAnyFlags(report.TagReplicaRetained|report.TagReplicaDeleted),
					"report detail contains invalid tags '%s'; origin item '%s'",
					report.TagReplicaRetained|report.TagReplicaDeleted,
					originItemName)

				retainedTag = report.TagSnapshotRetained
				deletedTag = report.TagSnapshotDeleted
				retainedName = det.Snapshot.Name
				deletedName = det.Snapshot.Name
			}

			if calculated == nil {
				calculated = det.Calculated
			} else {
				require.Nil(t, det.Calculated, "second report detail with calculated retention data occurred at '%d' whereas it not expected; origin item '%s'", j, originItemName)
			}

			if failedDeletions == nil {
				failedDeletions = det.FailedDeletionsCount
			} else {
				require.Nil(t, det.FailedDeletionsCount, "second report detail with failed removals count data; origin item '%s'", originItemName)
			}

			if det.TagsVal.HasAnyFlags(retainedTag) {
				n, parseErr := metaname.Parse(retainedName)
				require.NoError(t, parseErr, "invalid retained replica/snapshot name; origin item '%s'", originItemName)

				retained = append(retained, n)
			}

			if det.TagsVal.HasAnyFlags(deletedTag) {
				n, parseErr := metaname.Parse(deletedName)
				require.NoError(t, parseErr, "invalid retained replica/snapshot name; origin item '%s'", originItemName)

				deleted = append(deleted, n)
			}
		}

		require.NotNil(t, calculated, "report not contains detail about retention calculation result")
		require.GreaterOrEqual(t, calculated.DiscoveredCount, 0, "retention calculation result contains invalid discovered count; origin item '%s'", originItemName)
		require.GreaterOrEqual(t, calculated.PolicyRetainMinCount, 0, "retention calculation result contains invalid policy defined min. count; origin item '%s'", originItemName)
		require.GreaterOrEqual(t, calculated.ShouldDeleteCount, 0, "retention calculation result contains invalid count of to be deleted; origin item '%s'", originItemName)
		require.GreaterOrEqual(t, calculated.ShouldRetainCount, 0, "retention calculation result contains invalid count of to be retained; origin item '%s'", originItemName)

		require.LessOrEqual(
			t,
			calculated.ShouldRetainCount,
			calculated.DiscoveredCount,
			"retention calculation result contains invalid count of to be retained; origin item '%s'",
			originItemName)
		require.LessOrEqual(
			t,
			calculated.ShouldDeleteCount,
			calculated.DiscoveredCount,
			"retention calculation result contains invalid count of to be deleted; origin item '%s'",
			originItemName)
		require.Equal(
			t,
			calculated.ShouldDeleteCount+calculated.ShouldRetainCount,
			calculated.DiscoveredCount,
			"count of should be deleted + should be retained not matches to discovered; origin item '%s'",
			originItemName)

		require.NotNil(t, failedDeletions, "report not contains detail about failed deletions")
		require.GreaterOrEqual(t, *failedDeletions, 0, "report details contain invalid failed deletions count; origin item '%s'", originItemName)
		require.LessOrEqual(t, *failedDeletions, calculated.ShouldDeleteCount, "report details contain invalid failed deletions count; origin item '%s'", originItemName)
		require.Equal(t, *failedDeletions, 0, "report details contain non-zero failed deletions; origin item '%s'", originItemName)

		require.Equal(t, len(retained), calculated.ShouldRetainCount, "count of retained not matches calculated; origin item '%s'", originItemName)
		require.Equal(t, len(deleted)+*failedDeletions, calculated.ShouldDeleteCount, "count of deleted + failed to delete not matches calculated; origin item '%s'", originItemName)

		require.True(
			t,
			max(calculated.DiscoveredCount-calculated.PolicyRetainMinCount, 0) == calculated.ShouldDeleteCount,
			"count of should be deleted '%d' must be equal to '%d' count of excessive snapshots/replicas relatively policy enforcing count; origin item '%s'", originItemName,
			calculated.ShouldDeleteCount,
			max(calculated.DiscoveredCount-calculated.PolicyRetainMinCount, 0),
		)
	}
}
