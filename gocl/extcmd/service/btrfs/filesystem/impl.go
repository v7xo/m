package filesystem

import (
	"context"
	"fmt"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/misc/execext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type impl struct {
	fopt.LogOpt

	mount mount.Mount
}

func (s *impl) Mount(ctx context.Context, source extcmd_model.BlockDeviceID, explicitTarget string, opts extcmd_model.MountOptions) (target string, umount func(context.Context) error, err error) {
	mi, umount, err := s.MountV2(ctx, source, explicitTarget, opts, false)
	if err != nil {
		return "", nil, err
	}

	return mi.Target, umount, nil
}

func (s *impl) MountV2(
	ctx context.Context,
	source extcmd_model.BlockDeviceID,
	explicitTarget string,
	opts extcmd_model.MountOptions,
	takeTargetOwnership bool,
) (mi extcmd_model.MountInfo, umount func(context.Context) error, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to mount file system of '%s' as BTRFS file system; %w", source, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to mount BTRFS file system of '%s' on '%s'", source, mi.Target)
	}()

	mountParams := mount.MountParamsDevice{
		Options:             opts,
		Source:              source,
		Target:              explicitTarget,
		Type:                extcmd_model.FileSystemTypeCodeBtrfs,
		TakeTargetOwnership: takeTargetOwnership,
	}

	mi, umount, err = s.mount.MountV2(ctx, mountParams)
	if err != nil {
		return extcmd_model.MountInfo{}, nil, err
	}

	return mi, s.unmount(mi, umount), nil
}

func (s *impl) Make(ctx context.Context, params MakeParams) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to make BTRFS file system using specified params '%s'; %w", params, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("BTRFS file system successfully created on device(s) '%s'", params.BackingDevice)
	}()

	if err = params.Validate(); err != nil {
		return
	}

	var csumString string

	switch params.CSum {
	case extcmd_model.BtrfsCSumBlake2:
		csumString = "blake2"
	case extcmd_model.BtrfsCSumSHA256:
		csumString = "sha256"
	case extcmd_model.BtrfsCSumCRC32C:
		csumString = "crc32c"
	case extcmd_model.BtrfsCSumXXHash:
		csumString = "xxhash"
	case extcmd_model.BtrfsCSumUnspecified:
		fallthrough
	default:
		return fmt.Errorf("check sum algorithm '%s' not supported", params.CSum)
	}

	args := make([]string, 0, 9+len(params.BackingDevice)) //nolint:mnd,revive

	if params.Force {
		args = append(args, "-f")
	}

	args = append(
		args,
		"-U", params.UUID.String(),
		"-L", params.Label,
		"--csum", csumString)

	if params.BlockGroupTree {
		args = append(
			args,
			"--features", "block-group-tree")
	}

	for i := range params.BackingDevice {
		args = append(args, params.BackingDevice[i].Path())
	}

	return execext.CmdDiscardOut{
		Args:              args,
		Log:               s.Log(),
		Name:              "mkfs.btrfs",
		RequiresSuperUser: true,
	}.Run(ctx)
}

func (s *impl) Info(ctx context.Context, d extcmd_model.BlockDeviceID) (res extcmd_model.BtrfsInfo, err error) {
	return res, errs.ErrNotSupported
}

func (s *impl) Sync(ctx context.Context, path string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to sync BTRFS file system (path '%s'); %w", path, err)

			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to sync BTRFS file system (path '%s')", path)
	}()

	subvolSyncErr := execext.CmdDiscardOut{
		Args:              []string{"subvolume", "sync", path},
		Log:               s.Log(),
		Name:              "btrfs",
		RequiresSuperUser: true,
	}.Run(ctx)
	if subvolSyncErr != nil {
		s.Log().
			Warn(ctx).
			Err(fmt.Errorf("failed to wait for completion of BTRFS subvolumes deletion (if any); %w", subvolSyncErr)).
			Send()
	}

	err = execext.CmdDiscardOut{
		Args:              []string{"filesystem", "sync", path},
		Log:               s.Log(),
		Name:              "btrfs",
		RequiresSuperUser: true,
	}.Run(ctx)
	if err != nil {
		err = errs.Join(subvolSyncErr, err)
	}

	return err
}

func (s *impl) unmount(mi extcmd_model.MountInfo, umount func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		syncErr := s.Sync(ctx, mi.Target)

		if err := umount(ctx); err != nil {
			return errs.Join(syncErr, err)
		}

		return nil
	}
}

func New(opts ...OptionFn) (_ FileSystem, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.mount == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.mount))
	}

	return impl, nil
}
