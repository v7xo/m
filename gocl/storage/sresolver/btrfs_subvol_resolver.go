package sresolver

import (
	"context"
	"errors"
	"fmt"
	"slices"

	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	subvolpkg "rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/misc/qstring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
)

// nolint:gocognit
func BtrfsSubvolResolver(subvol subvolpkg.Subvol) ResolverFn {
	return func(ctx context.Context, downward *ConnBackend, l slocator.Locator) (_ ConnBackend, err error) {
		defer func() {
			if err != nil {
				err = fmt.Errorf("failed to resolve BTRFS subvolume(s) using locator '%s'; %w", l, err)
			}
		}()

		if err = l.Validate(); err != nil {
			return ConnBackend{}, err
		}

		t, ok := l.Target.Val.(slocator.TargetBtrfsSubvol)
		if !ok {
			return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetBtrfsSubvol]())
		}

		if downward == nil {
			return ConnBackend{}, errors.New("backend is nil, whereas it required")
		}

		var (
			mi                  extcmd_model.MountInfo
			nilBackendTargetErr = fmt.Errorf("backend '%s' contains nil target", stringsext.Stringer(downward))
		)

		switch typed := downward.Target().(type) {
		case nil:
			return ConnBackend{}, nilBackendTargetErr
		case TargetMountInfo:
			mi = typed.Info
		case *TargetMountInfo:
			if typed == nil {
				return ConnBackend{}, nilBackendTargetErr
			}

			mi = typed.Info
		default:
			return ConnBackend{}, fmt.Errorf("type '%s' of specified backend target is not supported", stringsext.TypeStringOfVal(downward.Target()))
		}

		if !mi.FileSystemType.IsBtrfs() {
			return ConnBackend{}, fmt.Errorf("mount '%s' not represents BTRFS file system", mi)
		}

		var listFilt subvolpkg.ListFilter

		if !t.IncludeSnapshot {
			listFilt.IsSnapshot = new(false)
		}

		sumuries, err := subvol.ListV2(ctx, mi, listFilt)
		if err != nil {
			return ConnBackend{}, err
		}

		var resultFilt func(s subvolpkg.Summary) bool

		switch t.Selector.Syntax() {
		case qstring.SyntaxPlain:
			resultFilt = func(s subvolpkg.Summary) bool { return s.Path == t.Selector.MustPlain() }
		case qstring.SyntaxLi:
			li := t.Selector.MustList()

			slices.Sort(li)

			resultFilt = func(s subvolpkg.Summary) bool { _, ok := slices.BinarySearch(li, s.Path); return ok }
		case qstring.SyntaxRE:
			re := t.Selector.MustRegexp()

			resultFilt = func(s subvolpkg.Summary) bool { return re.MatchString(s.Path) }
		case qstring.SyntaxKV:
			var (
				subvolID, parentID, cgen []int64
				parentUUID, subvolUUID   uuidext.List
				path                     stringsext.ListString
				kvopts                   = t.Selector.MustKVOpts()
			)

			for k, v := range kvopts.All() {
				var parseErr error

				switch k {
				case slocator.SelectorKeyCreateGeneration:
					cgen, parseErr = v.ParseInt[int64]()
				case slocator.SelectorKeyID:
					subvolID, parseErr = v.ParseInt[int64]()
				case slocator.SelectorKeyParentID:
					parentID, parseErr = v.ParseInt[int64]()
				case slocator.SelectorKeyParentUUID:
					parseErr = parentUUID.FromString(v)
				case slocator.SelectorKeyPath:
					path = v
				case slocator.SelectorKeyUUID:
					parseErr = subvolUUID.FromString(v)
				default:
					return ConnBackend{}, fmt.Errorf("unknown selector key '%s' occurred in locator", k)
				}

				if parseErr != nil {
					return ConnBackend{}, fmt.Errorf("failed to parse values of selector key '%s' in locator; %w", k, parseErr)
				}
			}

			parentUUID.Sort(false)
			subvolUUID.Sort(false)
			slices.Sort(cgen)
			slices.Sort(parentID)
			slices.Sort(path)
			slices.Sort(subvolID)

			resultFilt = func(s subvolpkg.Summary) bool {
				ok := false

				if _, ok = slices.BinarySearch(subvolID, s.ID); ok {
					return true
				}

				if _, ok = slices.BinarySearch(cgen, s.CreationGeneration); ok {
					return true
				}

				if _, ok = slices.BinarySearch(parentID, s.ParentID); ok {
					return true
				}

				if _, ok = slices.BinarySearch(path, s.Path); ok {
					return true
				}

				if _, ok = parentUUID.BinarySearch(s.ParentUUID, false); ok {
					return true
				}

				if _, ok = subvolUUID.BinarySearch(s.UUID, false); ok {
					return true
				}

				return false
			}
		}

		i := 0
		for i < len(sumuries) {
			if resultFilt(sumuries[i]) {
				i++

				continue
			}

			sumuries = slices.Delete(sumuries, i, i+1)
		}

		if len(sumuries) == 0 {
			return ConnBackend{}, fmt.Errorf("%w; no matched BTRFS subvolumes found on mount '%s'", errs.ErrNotFound, mi)
		}

		return NewConnBackend(
				l,
				TargetBtrfsSubvols{Subvols: sumuries, L: l, B: downward.Target()},
				func(ctx context.Context) error { return nil }),
			nil
	}
}
