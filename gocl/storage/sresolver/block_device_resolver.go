package sresolver

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/lsblk"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/qstring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

type BlockDeviceResolverOptionFn func(*blockDeviceResolver) error

func (o BlockDeviceResolverOptionFn) Log(val logext.Logger) BlockDeviceResolverOptionFn {
	return fopt.WithLogScope(o, val, "gocl_storage_sresolver_block")
}

func (o BlockDeviceResolverOptionFn) Lsblk(val lsblk.Lsblk) BlockDeviceResolverOptionFn {
	return fopt.Chain(o, func(t *blockDeviceResolver) { t.lsblk = val })
}

func BlockDeviceResolverOption() BlockDeviceResolverOptionFn {
	return fopt.Nop[blockDeviceResolver]
}

type blockDeviceResolver struct {
	fopt.LogOpt

	lsblk lsblk.Lsblk
}

func (s *blockDeviceResolver) Resolve(ctx context.Context, downward *ConnBackend, l slocator.Locator) (_ ConnBackend, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to resolve block device; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if err = l.Validate(); err != nil {
		return ConnBackend{}, err
	}

	t, ok := l.Target.Val.(slocator.TargetBlockDevice)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetBlockDevice]())
	}

	if downward != nil {
		return ConnBackend{}, fmt.Errorf("%w; specified downward backend '%s' unexpected and must be nil", errs.ErrNotSupported, downward.String())
	}

	switch t.Selector.Syntax() {
	case qstring.SyntaxPlain:
		realPath, evalErr := filepath.EvalSymlinks(t.Selector.MustPlain())
		if evalErr != nil {
			return ConnBackend{}, evalErr
		}

		return NewConnBackend(
				l,
				TargetBlockDeviceID{
					Devices: extcmd_model.BlockDeviceIDList{extcmd_model.NewBlockDeviceIDV2(extcmd_model.BlockDeviceIDOption().Path(realPath))},
					L:       l,
				},
				func(ctx context.Context) error { return nil }),
			nil
	case qstring.SyntaxLi:
		li := t.Selector.MustList()

		if len(li) == 0 {
			return ConnBackend{}, errors.New("list of locator selector not contains items")
		}

		devs := make(extcmd_model.BlockDeviceIDList, 0, len(li))
		uniq := make(map[string]struct{}, len(li))

		for i := range len(li) {
			if _, ok := uniq[li[i]]; ok {
				continue
			}

			uniq[li[i]] = struct{}{}

			realPath, realPathErr := filepath.EvalSymlinks(li[i])
			if realPathErr != nil {
				return ConnBackend{}, fmt.Errorf("failed to evaluate symbolic links for item '%s' at '%d' position of locator selector list", li[i], i)
			}

			if _, ok := uniq[realPath]; ok {
				continue
			}

			uniq[realPath] = struct{}{}

			devs = append(devs, extcmd_model.NewBlockDeviceIDV2(extcmd_model.BlockDeviceIDOption().Path(realPath)))
		}

		return NewConnBackend(l, TargetBlockDeviceID{Devices: devs, L: l}, func(ctx context.Context) error { return nil }), nil
	case qstring.SyntaxKV:
		li, resolveErr := s.resolveUsingKV(ctx, t.Selector.MustKVOpts())
		if resolveErr != nil {
			return ConnBackend{}, resolveErr
		}

		return NewConnBackend(l, TargetBlockDeviceID{Devices: li, L: l}, func(ctx context.Context) error { return nil }), nil
	case qstring.SyntaxRE:
		li, resolveErr := s.resolveUsingRE(ctx, t.Selector.MustRegexp())
		if resolveErr != nil {
			return ConnBackend{}, resolveErr
		}

		return NewConnBackend(l, TargetBlockDeviceID{Devices: li, L: l}, func(ctx context.Context) error { return nil }), nil
	default:
		return ConnBackend{}, fmt.Errorf("%w; unknown/unsupported path syntax '%s'", errs.ErrNotSupported, t.Selector.Syntax())
	}
}

func (s *blockDeviceResolver) resolveUsingKV(ctx context.Context, kv stringsext.KVOpts) (extcmd_model.BlockDeviceIDList, error) {
	var path, partLabel, partUUID, fsUUID, fsType, fsLabel, devType map[string]struct{}

	for k, opts := range kv.All() {
		switch k {
		case slocator.SelectorKeyPath:
			path = opts.Set()
		case slocator.SelectorKeyDeviceType:
			devType = opts.Set()
		case slocator.SelectorKeyFileSystemType:
			fsType = opts.Set()
		case slocator.SelectorKeyUUID:
			fsUUID = opts.Set()
		case slocator.SelectorKeyPartitionUUID:
			partUUID = opts.Set()
		case slocator.SelectorKeyPartitionLabel:
			partLabel = opts.Set()
		case slocator.SelectorKeyLabel:
			fsLabel = opts.Set()
		default:
			return nil, fmt.Errorf("%w; unknown/unsupported selector key '%s'", errs.ErrNotSupported, k)
		}
	}

	match := func(i extcmd_model.BlockDeviceInfo) bool {
		if _, ok := path[i.Path]; ok {
			return true
		}

		if _, ok := devType[i.Type.String()]; ok {
			return true
		}

		if i.FileSystemUUIDString != nil {
			if _, ok := fsUUID[*i.FileSystemUUIDString]; ok {
				return true
			}
		}

		if i.PartitionUUIDString != nil {
			if _, ok := partUUID[*i.PartitionUUIDString]; ok {
				return true
			}
		}

		if i.FileSystemType != nil {
			if _, ok := fsType[i.FileSystemType.String()]; ok {
				return true
			}
		}

		if i.PartitionLabel != nil {
			if _, ok := partLabel[*i.PartitionLabel]; ok {
				return true
			}
		}

		if i.FileSystemLabel != nil {
			if _, ok := fsLabel[*i.FileSystemLabel]; ok {
				return true
			}
		}

		return false
	}

	li, err := s.lsblk.List(ctx, lsblk.Filter{})
	if err != nil {
		return nil, err
	}

	i := 0
	for i < len(li) {
		if match(li[i]) {
			i++

			continue
		}

		li = li[i+1:]
	}

	if len(li) == 0 {
		return nil, fmt.Errorf("%w; no matched items found by specified options '%s'", errs.ErrNotFound, kv)
	}

	return li.ID(), nil
}

func (s *blockDeviceResolver) resolveUsingRE(ctx context.Context, re *regexp.Regexp) (extcmd_model.BlockDeviceIDList, error) {
	li, err := s.lsblk.List(ctx, lsblk.Filter{})
	if err != nil {
		return nil, err
	}

	i := 0
	for i < len(li) {
		if re.MatchString(li[i].Path) {
			i++

			continue
		}

		li = li[i+1:]
	}

	if len(li) == 0 {
		return nil, fmt.Errorf("%w; no matched items found by specified expression '%s'", errs.ErrNotFound, re)
	}

	return li.ID(), nil
}

func NewBlockDeviceResolver(opts ...BlockDeviceResolverOptionFn) (_ Resolver, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[blockDeviceResolver](), err)
		}
	}()

	impl := &blockDeviceResolver{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.lsblk == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.lsblk))
	}

	return impl, nil
}
