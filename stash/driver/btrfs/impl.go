package btrfs

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	subvolpkg "rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/misc/clock"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fsutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/ptrof"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/syncext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/gocl/value/mayberr"
	"rn.m.vo7.io/vo7io/m/stash/driver"
	"rn.m.vo7.io/vo7io/m/stash/metaname"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/report"
)

type impl struct {
	fopt.LogOpt

	subvol subvolpkg.Subvol
	clock  clock.Clock
}

func (*impl) DriverID() objectid.ID { return driverID }

func (s *impl) DiscoverOriginItems(ctx context.Context, storage sresolver.Target) (res model.OriginItemInfoList, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to discover origin items in storage '%s'; %w", stringsext.Stringer(storage), err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to discover origin items in storage '%s', items '%s'", stringsext.Stringer(storage), res.String())
	}()

	var (
		subvols subvolpkg.SummaryList
		mountBE sresolver.Target
	)

	switch typed := storage.(type) {
	case sresolver.TargetBtrfsSubvols:
		subvols, mountBE = typed.Subvols, storage.Backend()
	case *sresolver.TargetBtrfsSubvols:
		if typed == nil {
			return nil, errors.New("no storage speicified (nil)")
		}

		subvols, mountBE = typed.Subvols, typed.Backend()
	case nil:
		return nil, errors.New("no storage speicified (nil)")
	default:
		return nil, fmt.Errorf("type '%s' of storage not supported", stringsext.TypeStringOfVal(storage))
	}

	if len(subvols) == 0 {
		return nil, nil
	}

	mi, _, err := s.requireBtrfsMount(mountBE)
	if err != nil {
		return nil, err
	}

	subvols, err = s.subvol.ByUUIDListResolve(ctx, mi, subvols.UUIDSlice())
	if err != nil {
		return nil, err
	}

	res = make(model.OriginItemInfoList, len(subvols))

	for i := range len(subvols) {
		res[i] = model.OriginItemInfo{
			Generation: model.ChangesGeneration(subvols[i].Generation),
			Name:       filepath.Base(subvols[i].Path),
			Obj:        subvols[i],
			UUID:       subvols[i].UUID,
		}
	}

	return res, nil
}

func (s *impl) ApplyRetention(ctx context.Context, p driver.ApplyRetentionParams) (removal []error, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to apply retention (storage '%s', dry run mode '%v'); %w", stringsext.Stringer(p.Storage), p.DryRun, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		removalErrCount := 0

		for i := range removal {
			if removal[i] != nil {
				removalErrCount++
			}
		}

		if removalErrCount == 0 {
			s.Log().
				Trace(ctx).
				Msgf("succeeded to apply retention (storage '%s', dry run mode '%v'); '%d' snapshots removed", stringsext.Stringer(p.Storage), p.DryRun, len(removal))

			return
		}

		s.Log().
			Warn(ctx).
			Msgf("succeeded to apply retention (storage '%s', dry run mode '%v'), but '%d' from '%d' snapshot(s) failed to be removed",
				stringsext.Stringer(p.Storage),
				p.DryRun,
				removalErrCount,
				len(removal))
	}()

	if err = p.Validate(); err != nil {
		return nil, err
	}

	for _, snap := range p.Retention.Retain {
		var logAttrsCtx context.Context

		if p.IsReplicaStorage {
			logAttrsCtx = report.NewAttrsContext().
				Obj(attrname.Replica, report.ObjectAttrs{Name: snap.MetaName.String(), UUID: snap.UUID}).
				Context(ctx)
		} else {
			logAttrsCtx = report.NewAttrsContext().
				Obj(attrname.Snapshot, report.ObjectAttrs{Name: snap.MetaName.String(), UUID: snap.UUID}).
				Context(ctx)
		}

		if p.Report == nil {
			continue
		}

		if p.IsReplicaStorage {
			p.Report.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx), "retained '"+snap.MetaName.String()+"'", logAttrsCtx).WithAddTags(report.TagReplicaRetained))

			continue
		}

		p.Report.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx), "retained '"+snap.MetaName.String()+"'", logAttrsCtx).WithAddTags(report.TagSnapshotRetained))
	}

	if p.Retention.Remove == nil {
		return nil, nil
	} else if len(p.Retention.Remove) == 0 {
		return []error{}, nil
	}

	mi, _, err := s.requireBtrfsMount(p.Storage)
	if err != nil {
		return nil, err
	}

	subvols, err := s.subvol.List(
		ctx,
		mi,
		subvolpkg.ListFilter{
			IsSnapshot: new(true),
			UUID:       p.Retention.Remove.UUIDSlice(),
		})
	if err != nil {
		return
	}

	return s.deleteSnapshots(ctx, p.Retention.Remove, p.IsReplicaStorage, subvols, p.Report, p.DryRun), nil
}

func (s *impl) DiscoverSnapshots(ctx context.Context, p driver.DiscoverSnapshotsParams) (res model.SnapshotInfoList, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to discover snapshots in '%s' (plan UUID '%s', origin item UUID '%s'); %w",
				stringsext.Stringer(p.Storage),
				p.PlanUUID,
				p.OriginItemUUID,
				err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().
			Trace(ctx).
			Msgf("succeeded to discover snapshots in '%s' (plan UUID '%s', origin item UUID '%s'), discovered '%d' items",
				p.Storage,
				p.PlanUUID,
				p.OriginItemUUID,
				len(res))
	}()

	if err = p.Validate(); err != nil {
		return nil, err
	}

	mi, dir, err := s.requireBtrfsMount(p.Storage)
	if err != nil {
		return nil, err
	}

	filt := subvolpkg.ListFilter{IsSnapshot: new(true)}

	if p.LimitToStorageDir {
		filt.ReachPathDir = []string{dir}
	}

	subvols, err := s.subvol.List(ctx, mi, filt)
	if err != nil {
		return nil, err
	}

	var (
		originItemUUIDFilt = p.OriginItemUUID.Uniq()
		lastByGen          map[model.CohortID]model.SnapshotInfo
	)

	for i := range len(subvols) {
		subvol := subvols[i]
		name := filepath.Base(subvol.Path)

		metaName, metaNameErr := metaname.Parse(name)
		if metaNameErr != nil {
			metaNameErr = fmt.Errorf("unable to recognize name of fetched item '%s' as snapshot meta name; %w", subvol, metaNameErr)

			s.Log().Warn(ctx).Err(metaNameErr).Send()

			continue
		}

		if p.PlanUUID != uuidext.Nil && metaName.PlanUUID() != p.PlanUUID {
			continue
		}

		if _, ok := originItemUUIDFilt[metaName.OriginItemUUID()]; !ok && originItemUUIDFilt != nil {
			continue
		}

		resItem := model.SnapshotInfo{
			Generation:   model.ChangesGeneration(subvol.CreationGeneration),
			MetaName:     metaName,
			ReceivedUUID: subvol.ReceivedUUID,
			UUID:         subvol.UUID,
		}

		switch {
		case !p.LatestByGeneration:
			if res == nil {
				res = make(model.SnapshotInfoList, 0, len(subvols))
			}

			res = append(res, resItem)

			continue
		}

		resItemCohortID := resItem.CohortID()

		if lastByGen == nil {
			lastByGen = make(map[model.CohortID]model.SnapshotInfo)
		}

		if e, ok := lastByGen[resItemCohortID]; !ok || resItem.Generation > e.Generation {
			lastByGen[resItemCohortID] = resItem
		}
	}

	if !p.LatestByGeneration {
		return res, nil
	}

	return slices.Collect(maps.Values(lastByGen)), nil
}

func (s *impl) PutJobsMakeSnapshots(ctx context.Context, p driver.MakeSnapshotsParams, jobsIn chan<- syncext.Job[mayberr.Of[model.SnapshotInfo]]) error {
	_, err := s.makeSnapshots(ctx, p, jobsIn, nil)

	return err
}

func (s *impl) MakeSnapshots(ctx context.Context, p driver.MakeSnapshotsParams, parallelism syncext.MaxDOP) (<-chan mayberr.Of[model.SnapshotInfo], error) {
	return s.makeSnapshots(ctx, p, nil, &parallelism)
}

func (s *impl) ReplicateItem(ctx context.Context, p driver.ReplicateItemParams) (replica model.SnapshotInfo, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to replicate '%s' to '%s' (dry run mode '%v'); %w", p.Item, stringsext.Stringer(p.Receiver), p.DryRun, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to replicate '%s' to '%s' (dry run mode '%v'), replica is '%s'", p.Item, p.Receiver, p.DryRun, replica)
	}()

	if err = p.Validate(); err != nil {
		return model.SnapshotInfo{}, err
	}

	srcMount, _, err := s.requireBtrfsMount(p.Source)
	if err != nil {
		return model.SnapshotInfo{}, fmt.Errorf("invalid source storage; %w", err)
	}

	_, destDir, err := s.requireBtrfsMount(p.Receiver)
	if err != nil {
		return model.SnapshotInfo{}, fmt.Errorf("invalid receiver storage; %w", err)
	}

	return s.replicateItem_LocalToLocal(ctx, p.Item, srcMount, destDir, p.ContentFingerprint, p.DryRun)
}

func (s *impl) replicateItem_LocalToLocal(
	ctx context.Context,
	item model.ReplicationCalculatedItem,
	src model.MountInfo,
	destPath string,
	contentFingerprint bool,
	dryRun bool,
) (replica model.SnapshotInfo, err error) {
	itemSubvol, err := s.subvol.ByUUID(ctx, src, item.Snapshot.UUID)
	if err != nil {
		return model.SnapshotInfo{}, fmt.Errorf("failed to retrieve BTRFS subvolume info for source; %w", err)
	}

	itemReachPath := itemSubvol.ReachPath

	var itemParentReachPath string

	switch {
	case item.Parent != nil:
		var parentSubvol subvolpkg.Summary

		if parentSubvol, err = s.subvol.ByUUID(ctx, src, item.Parent.UUID); err != nil {
			return model.SnapshotInfo{}, fmt.Errorf("failed to retrieve BTRFS subvolume info for source parent; %w", err)
		}

		itemParentReachPath = parentSubvol.ReachPath
	}

	var contentFingerprintPath string

	switch {
	case dryRun:
		replica = model.SnapshotInfo{
			MetaName:     item.Snapshot.MetaName,
			Generation:   item.Snapshot.Generation + 1,
			UUID:         uuidext.MustNewV7(),
			ReceivedUUID: item.Snapshot.UUID,
		}
		contentFingerprintPath = itemReachPath
	default:
		var replicaSubvol subvolpkg.Summary

		replicaSubvol, err = s.subvol.Transmit(
			ctx,
			subvolpkg.TransmitParams{
				Destination:  destPath,
				SourceParent: itemParentReachPath,
				Source:       itemReachPath,
			},
		)
		if err != nil {
			return model.SnapshotInfo{}, err
		}

		contentFingerprintPath = replicaSubvol.ReachPath

		replica = model.SnapshotInfo{
			MetaName:     item.Snapshot.MetaName,
			Generation:   model.ChangesGeneration(replicaSubvol.CreationGeneration),
			UUID:         replicaSubvol.UUID,
			ReceivedUUID: replicaSubvol.ReceivedUUID,
		}
	}

	if replica.ReceivedUUID != item.Snapshot.UUID {
		return model.SnapshotInfo{},
			fmt.Errorf("received UUID '%s' of replica '%s' not match to source UUID '%s' as it expected", replica.ReceivedUUID, replica, item.Snapshot.UUID)
	}

	if contentFingerprint {
		if replica.ContentFingerprintHex, err = fsutil.DirSHA256SumHex(ctx, nil, contentFingerprintPath, syncext.MaxDOPAuto, nil); err != nil {
			return model.SnapshotInfo{},
				fmt.Errorf("failed to calculate content fingerprint of replica '%s (%s)', dry run mode '%v'; %w", replica, contentFingerprintPath, dryRun, err)
		}
	}

	return replica, nil
}

func (*impl) requireBtrfsMount(s sresolver.Target) (mi model.MountInfo, absDir string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("unable to determine BTRFS file system mount information; %w", err)
		}
	}()

	var (
		fMountInf *model.MountInfo
		fMount    bool
		fDir      *sresolver.TargetFile
		curr      = s
		depth     = 0
	)

	for curr != nil && !fMount && depth <= 1 {
		switch be := curr.(type) {
		case sresolver.TargetFile:
			if depth == 0 {
				fDir = &be
			}
		case *sresolver.TargetFile:
			if depth == 0 {
				fDir = be
			}
		case sresolver.TargetMountInfo:
			fMountInf, fMount = &be.Info, true
		case *sresolver.TargetMountInfo:
			fMount = true

			if be != nil {
				fMountInf = &be.Info
			}
		default:
			return model.MountInfo{}, "", fmt.Errorf("type '%s' of storage not supported", stringsext.TypeStringOfVal(curr))
		}

		curr = curr.Backend()
		depth++
	}

	if fMountInf == nil {
		return model.MountInfo{}, "", errors.New("storage doesn't represent required mount")
	}

	if !fMountInf.FileSystemType.IsBtrfs() {
		return model.MountInfo{}, "", errors.New("storage doesn't represent mounted BTRFS file system as it required")
	}

	switch {
	case fDir != nil:
		if !fDir.IsDir {
			return model.MountInfo{}, "", fmt.Errorf("storage '%s' doesn't represent a directory", stringsext.Stringer(fDir))
		}

		if filepath.IsAbs(fDir.Path) {
			if _, relErr := filepath.Rel(fMountInf.Target, fDir.Path); relErr != nil {
				return model.MountInfo{},
					"",
					fmt.Errorf("storage '%s' doesn't represent a directory within file tree of mount '%s'", stringsext.Stringer(fDir), stringsext.Stringer(fMountInf))
			}

			absDir = fDir.Path

			break
		}

		absDir = filepath.Join(fMountInf.Target, fDir.Path)
	}

	return *fMountInf, absDir, nil
}

func (*impl) calcSnapshotMetaName(p driver.MakeSnapshotsParams, originSubvol subvolpkg.Summary) (_ metaname.Name, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to calculate snapshot meta name for '%s'; %w", originSubvol, err)
		}
	}()

	return metaname.New(
		metaname.Option().
			OriginItemName(filepath.Base(originSubvol.Path)).
			OriginItemUUID(originSubvol.UUID).
			PlanName(p.PlanName).
			PlanRunID(p.PlanRunID).
			PlanUUID(p.PlanUUID).
			Timestamp(p.PlanRunTimestamp.Truncate(time.Second)),
	)
}

func (s *impl) makeDestinationDir(ctx context.Context, p driver.MakeSnapshotsParams) (string, error) {
	destDir := ""

	switch typed := p.Storage.(type) {
	case sresolver.TargetFile:
		if !typed.IsDir {
			return "", fmt.Errorf("snapshot storage '%s' (%s) is not a directory", typed.Path, p.Storage)
		}

		if !filepath.IsAbs(typed.Path) {
			return "", fmt.Errorf("snapshot storage path '%s' (%s) is not absolute", typed.Path, p.Storage)
		}

		destDir = typed.Path
	default:
		return "", fmt.Errorf("type '%s' of snapshot storage not supported", typestring.TypeStringOfVal(p.Storage))
	}

	destDirStat, destDirErr := os.Stat(destDir)
	if os.IsNotExist(destDirErr) {
		if p.DryRun {
			return destDir, nil
		}

		if destDirErr = os.Mkdir(destDir, 0o775); os.IsExist(destDirErr) {
			s.Log().Trace(ctx).Msgf("snapshot destination directory '%s' already exists", destDir)

			return destDir, nil
		} else if destDirErr != nil {
			s.Log().Err(ctx, destDirErr).Msgf("failed to create snapshot destination directory '%s'", destDir)

			return "", destDirErr
		}

		s.Log().Trace(ctx).Msgf("succeeded to create a snapshot destination directory '%s'", destDir)

		return destDir, nil
	} else if destDirErr != nil {
		return "", fmt.Errorf("error while getting stat for snapshot destination directory; %w", destDirErr)
	}

	if !destDirStat.IsDir() {
		return "", fmt.Errorf("snapshot destination path '%s' not points to a directory", destDir)
	}

	return destDir, nil
}

func (s *impl) makeSnapshot(ctx context.Context, p driver.MakeSnapshotsParams, subvol subvolpkg.Summary, destDir string) (res mayberr.Of[model.SnapshotInfo]) {
	var err error

	defer func() {
		if err == nil {
			return
		}

		err = fmt.Errorf("failed to make BTRFS snasphot of '%s' (dry run mode '%v'); %w", subvol, p.DryRun, err)

		s.Log().Err(ctx, err).Send()

		res = mayberr.Err[model.SnapshotInfo](err)

		if p.Report != nil {
			p.Report.Add(report.NewDetailSnapshot(s.clock.Now(ctx), "failed to make snapshot", ctx).WithErr(err))
		}
	}()

	snapshotMetaName, err := s.calcSnapshotMetaName(p, subvol)
	if err != nil {
		return
	}

	var (
		snapshotReachPath = filepath.Join(destDir, snapshotMetaName.String())
		originReachPath   = subvol.ReachPath
		snapshotInfo      model.SnapshotInfo
		snapshot          *subvolpkg.Summary
	)

	switch {
	case p.DryRun:
		snapshotInfo = model.SnapshotInfo{
			MetaName:   snapshotMetaName,
			Generation: model.ChangesGeneration(subvol.Generation),
			UUID:       uuidext.MustNewV7(),
		}
	default:
		snapshot, err = ptrof.OfErr(s.subvol.Snapshot(ctx, originReachPath, snapshotReachPath))
		if err != nil {
			return
		}

		snapshotInfo = model.SnapshotInfo{
			MetaName:   snapshotMetaName,
			Generation: model.ChangesGeneration(snapshot.CreationGeneration),
			UUID:       snapshot.UUID,
		}
	}

	if p.Report == nil {
		return mayberr.Val(snapshotInfo)
	}

	p.Report.Add(
		report.
			NewDetailSnapshot(s.clock.Now(ctx), "succeeded to make snapshot", ctx).
			WithAddComment("snapshot subvolume: " + stringsext.Stringer(snapshot)).
			WithSnapshot(report.ObjectAttrs{Name: snapshotMetaName.String(), UUID: snapshotInfo.UUID}).
			WithAddTags(report.TagSnapshotCreated),
	)

	return mayberr.Val(snapshotInfo)
}

func (s *impl) deleteSnapshots(
	ctx context.Context,
	snaps model.SnapshotInfoList,
	isReplicas bool,
	subvols subvolpkg.SummaryList,
	rep *report.DetailColl,
	dryRun bool,
) (delErrs []error) {
	if snaps == nil {
		return nil
	}

	subvolLookup := subvols.UUIDLookup()

	snaps = slices.Clone(snaps)
	delErrs = make([]error, len(snaps))

	snaps.SortByGenerationAsc()

	for i, snap := range snaps {
		var logAttrsCtx context.Context

		if isReplicas {
			logAttrsCtx = report.
				NewAttrsContext().
				Obj(attrname.Replica, report.ObjectAttrs{Name: snap.MetaName.String(), UUID: snap.UUID}).
				Context(ctx)
		} else {
			logAttrsCtx = report.
				NewAttrsContext().
				Obj(attrname.Snapshot, report.ObjectAttrs{Name: snap.MetaName.String(), UUID: snap.UUID}).
				Context(ctx)
		}

		foundSubvols, ok := subvolLookup[snap.UUID]
		if !ok || len(foundSubvols) == 0 {
			delErrs[i] = fmt.Errorf("no BTRFS subvolume found by UUID '%s'", snap.UUID)

			s.Log().Err(logAttrsCtx, delErrs[i]).Send()

			if rep == nil {
				continue
			}

			rep.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx), "", logAttrsCtx).WithErr(delErrs[i]))

			continue
		} else if len(foundSubvols) != 1 {
			delErrs[i] = fmt.Errorf("'%d' BTRFS subvolumes found by UUID '%s' whereas only one expected", len(foundSubvols), snap.UUID)

			s.Log().Err(logAttrsCtx, delErrs[i]).Send()

			if rep == nil {
				continue
			}

			rep.Add(report.NewDetailRetention(s.clock.Now(logAttrsCtx), "", logAttrsCtx).WithErr(delErrs[i]))

			continue
		}

		subvol := foundSubvols[0]

		var delErr error

		if !dryRun {
			delErr = s.subvol.DeleteByID(logAttrsCtx, subvol.ID, subvol.ReachPath, subvolpkg.SubvolDelNoChanges|subvolpkg.SubvolDelReadOnly)
		}

		if delErr != nil {
			delErrs[i] = delErr

			s.Log().Err(logAttrsCtx, delErr).Msg("failed to delete BTRFS subvolume")

			if rep == nil {
				continue
			}

			rep.Add(
				report.
					NewDetailRetention(s.clock.Now(logAttrsCtx), "failed to delete BTRFS subvolume '"+subvol.ShortString()+"'", logAttrsCtx).
					WithAddComment("subvolume: " + subvol.String()).
					WithErr(delErr))

			continue
		}

		s.Log().Trace(logAttrsCtx).Msgf("succeeded to delete BTRFS subvolume '%s'", subvol)

		if rep == nil {
			continue
		}

		if isReplicas {
			rep.Add(
				report.
					NewDetailRetention(s.clock.Now(logAttrsCtx), "deleted '"+subvol.Name()+"'", logAttrsCtx).
					WithAddComment("subvolume: " + subvol.String()).
					WithAddTags(report.TagReplicaDeleted),
			)

			continue
		}

		rep.Add(
			report.
				NewDetailRetention(s.clock.Now(logAttrsCtx), "deleted '"+subvol.Name()+"'", logAttrsCtx).
				WithAddComment("subvolume: " + subvol.String()).
				WithAddTags(report.TagSnapshotDeleted),
		)
	}

	return
}

func (s *impl) makeSnapshots(
	ctx context.Context,
	p driver.MakeSnapshotsParams,
	jobsIn chan<- syncext.Job[mayberr.Of[model.SnapshotInfo]],
	parallelism *syncext.MaxDOP,
) (_ <-chan mayberr.Of[model.SnapshotInfo], err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to start making snapshots of '%s'; %w", p.OriginItems, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to start making snapshots of '%s'", p.OriginItems)
	}()

	if err = p.Validate(); err != nil {
		return nil, err
	}

	switch {
	case parallelism == nil:
		if jobsIn == nil {
			return nil, errors.New("jobs input channel expected to be not nil")
		}
	case jobsIn != nil:
		return nil, errors.New("jobs input channel expected to be nil")
	default:
		if err = parallelism.Validate(); err != nil {
			return nil, err
		}
	}

	type workItem struct {
		context context.Context
		subvol  subvolpkg.Summary
	}

	workItems := make([]workItem, 0, len(p.OriginItems))
	originUUIDUniq := make(map[uuidext.UUID]struct{}, len(p.OriginItems))

	for i, originItem := range p.OriginItems {
		var item workItem

		switch typed := originItem.Obj.(type) {
		case subvolpkg.Summary:
			item.subvol = typed
		case *subvolpkg.Summary:
			if typed == nil {
				return nil, fmt.Errorf("nil item occurred at '%d' position of origins list", i)
			}

			item.subvol = *typed
		case nil:
			return nil, fmt.Errorf("nil item occurred at '%d' position of origins list", i)
		default:
			return nil, fmt.Errorf("type '%s' of item occurred at '%d' position of origin list is not supported", stringsext.TypeStringOfVal(originItem.Obj), i)
		}

		if _, ok := originUUIDUniq[item.subvol.UUID]; ok {
			return nil, fmt.Errorf("duplicated item '%s' occurred at '%d' position of origin list", item.subvol, i)
		}

		originUUIDUniq[item.subvol.UUID] = struct{}{}

		item.context = report.
			NewAttrsContext().
			Obj(attrname.OriginItem, report.ObjectAttrs{Name: originItem.Name, UUID: originItem.UUID}).
			Context(ctx)

		workItems = append(workItems, item)
	}

	if len(workItems) == 0 {
		return nil, errors.New("origin items not point to any BTRFS subvolume")
	}

	destDir, err := s.makeDestinationDir(ctx, p)
	if err != nil {
		return nil, err
	}

	switch {
	case jobsIn != nil:
		jobsEnqueued := 0

		for i := range len(workItems) {
			wi := workItems[i]
			job := syncext.NewJob(
				func() mayberr.Of[model.SnapshotInfo] { return s.makeSnapshot(wi.context, p, wi.subvol, destDir) },
				syncext.JobPartitionKeyAny,
			)

			select {
			case jobsIn <- job:
				jobsEnqueued++
			case <-ctx.Done():
				if jobsEnqueued == 0 {
					return nil, context.Cause(ctx)
				}

				return nil, nil
			}
		}

		return nil, nil
	}

	ownJobsIn := make(chan syncext.Job[mayberr.Of[model.SnapshotInfo]], len(workItems))

	for i := range len(workItems) {
		wi := workItems[i]
		job := syncext.NewJob(
			func() mayberr.Of[model.SnapshotInfo] {
				return s.makeSnapshot(wi.context, p, wi.subvol, destDir)
			},
			syncext.JobPartitionKeyAny,
		)

		ownJobsIn <- job
	}

	close(ownJobsIn)

	return syncext.Sched(ownJobsIn, *parallelism, time.Second, len(ownJobsIn)), nil
}

func New(opts ...OptionFn) (_ AllInOne, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.subvol == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.subvol))
	}

	switch {
	case impl.clock == nil:
		if impl.clock, err = clock.New(clock.Option().Log(impl.Log())); err != nil {
			return nil, err
		}
	}

	return impl, nil
}
