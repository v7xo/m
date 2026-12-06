package sresolver

import (
	"context"
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	btrfs "rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/filesystem"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type FileSystemResolverOptionFn func(*fileSystemResolver) error

func (o FileSystemResolverOptionFn) Log(val logext.Logger) FileSystemResolverOptionFn {
	return fopt.WithLogScope(o, val, "gocl_storage_sresolver_block")
}

func (o FileSystemResolverOptionFn) Mount(val mount.Mount) FileSystemResolverOptionFn {
	return fopt.Chain(o, func(t *fileSystemResolver) { t.mount = val })
}

func (o FileSystemResolverOptionFn) BTRFSFileSystem(val btrfs.FileSystem) FileSystemResolverOptionFn {
	return fopt.Chain(o, func(t *fileSystemResolver) { t.btrfsFs = val })
}

func (o FileSystemResolverOptionFn) Findmnt(val findmnt.Findmnt) FileSystemResolverOptionFn {
	return fopt.Chain(o, func(t *fileSystemResolver) { t.findmnt = val })
}

func FileSystemResolverOption() FileSystemResolverOptionFn {
	return fopt.Nop[fileSystemResolver]
}

type fileSystemResolver struct {
	fopt.LogOpt

	mount   mount.Mount
	findmnt findmnt.Findmnt
	btrfsFs btrfs.FileSystem
}

func (s *fileSystemResolver) Resolve(ctx context.Context, downward *ConnBackend, l slocator.Locator) (_ ConnBackend, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to resolve file system locator; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if err = l.Validate(); err != nil {
		return ConnBackend{}, err
	}

	var t slocator.TargetFileSystem

	t, ok := l.Target.Val.(slocator.TargetFileSystem)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringForExpr(t))
	}

	if t.Mount == nil {
		return s.asMounted(ctx, downward, l, *t.Mounted)
	}

	return s.asToMount(ctx, downward, l, *t.Mount)
}

func (s *fileSystemResolver) asMounted(ctx context.Context, downward *ConnBackend, l slocator.Locator, filt extcmd_model.MountInfoFilter) (_ ConnBackend, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to search mounted file system; %w", err)
		}
	}()

	if downward != nil {
		return ConnBackend{}, fmt.Errorf("downward backend '%s' is unexpected and must be nil", stringsext.Stringer(downward))
	}

	list, err := s.findmnt.List(ctx)
	if err != nil {
		return ConnBackend{}, err
	}

	matched := list.MatchFilter(filt)
	if len(matched) == 0 {
		return ConnBackend{}, fmt.Errorf("%w; no file system matched specified cretiria '%s'", errs.ErrNotFound, filt)
	} else if len(matched) != 1 {
		return ConnBackend{},
			fmt.Errorf("%w; more than one (exactly '%d') file systems matched specified cretiria '%s':\n\t%s,\n\t%s%s",
				errs.ErrAmbiguousMatch,
				len(matched),
				filt,
				matched[0],
				matched[1],
				func() string {
					// nolint:mnd,revive
					if len(matched) > 2 {
						return ",\n\t..."
					}

					return ""
				}())
	}

	return NewConnBackend(l, TargetMountInfo{Info: matched[0], L: l}, func(context.Context) error { return nil }), nil
}

func (s *fileSystemResolver) asToMount(ctx context.Context, downward *ConnBackend, l slocator.Locator, params slocator.TargetFileSystemMountParams) (_ ConnBackend, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to mount file system; %w", err)
		}
	}()

	if downward == nil {
		return ConnBackend{}, errors.New("no downward backend specified (nil)")
	}

	var (
		beDevs   extcmd_model.BlockDeviceIDList
		nilBEErr = fmt.Errorf("downward backend '%s' contains a nil target", stringsext.Stringer(downward))
	)

	switch beTarget := downward.Target().(type) {
	case TargetBlockDeviceID:
		beDevs = beTarget.Devices
	case *TargetBlockDeviceID:
		if beTarget == nil {
			return ConnBackend{}, nilBEErr
		}

		beDevs = beTarget.Devices
	case nil:
		return ConnBackend{}, nilBEErr
	default:
		return ConnBackend{}, fmt.Errorf("backend '%s' contains target of unsupported type", stringsext.Stringer(downward))
	}

	if len(beDevs) == 0 {
		return ConnBackend{}, errors.New("downward backend not contains block device")
	} else if len(beDevs) != 1 {
		s.Log().Warn(ctx).Msgf("downward backend target contains multiple block devices '%s'; only first will be used as param to mount file system", beDevs)
	}

	callParams := mount.MountParamsDevice{
		Options:             params.Options,
		Source:              beDevs[0],
		TakeTargetOwnership: params.TakeTargetOwnership,
		Target:              params.Target,
		Type:                params.FileSystemTypeCode.Val,
	}

	var (
		mi     extcmd_model.MountInfo
		umount func(context.Context) error
	)

	if params.FileSystemTypeCode.Val.IsBtrfs() {
		mi, umount, err = s.btrfsFs.MountV2(ctx, beDevs[0], params.Target, params.Options, params.TakeTargetOwnership)
	} else {
		mi, umount, err = s.mount.MountV2(ctx, callParams)
	}

	if err != nil {
		return ConnBackend{}, err
	}

	return NewConnBackend(l, TargetMountInfo{Info: mi, L: l, B: downward.Target()}, func(ctx context.Context) error { return umount(ctx) }), nil
}

func NewFileSystemResolver(opts ...FileSystemResolverOptionFn) (_ Resolver, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[fileSystemResolver](), err)
		}
	}()

	impl := &fileSystemResolver{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.mount == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.mount))
	}

	if impl.btrfsFs == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.btrfsFs))
	}

	if impl.findmnt == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.findmnt))
	}

	return impl, nil
}
