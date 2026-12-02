package sresolver

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"hash/maphash"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"

	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/osutil"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/value/valonce"
)

type impl struct {
	fopt.LogOpt

	losetup     losetup.Losetup
	findmnt     findmnt.Findmnt
	mount       mount.Mount
	subvol      subvol.Subvol
	closing     *atomic.Pointer[valonce.Of[struct{}]]
	pool        *sync.Map
	resolvers   map[reflect.Type]Resolver
	poolKeySeed maphash.Seed
	pooling     bool
}

func (s *impl) Close(ctx context.Context) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("error(s) occurred while closing '%s'; %w", typestring.TypeStringForExpr(s), err)
		}
	}()

	var done, newDone *valonce.Of[struct{}]

	for {
		done = s.closing.Load()
		if done != nil {
			if newDone != nil {
				(*newDone).TryCancel()
			}

			break
		}

		if newDone == nil {
			newDone = new(valonce.New[struct{}](s.clearPool))
		}

		if s.closing.CompareAndSwap(done, newDone) {
			done = newDone

			break
		}
	}

	_, err = (*done).Eval(ctx)

	return err
}

func (s *impl) NewConn(ctx context.Context, l slocator.Locator) (res *Conn, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to build a connection for locator '%s'; %w", l, err)
			s.Log().Err(ctx, err).Send()

			return
		}

		s.Log().Trace(ctx).Msgf("succeeded to build a connection for locator '%s', connection '%s'", l, res.String())
	}()

	if err = l.Validate(); err != nil {
		return nil, err
	}

	var poolK uint64

	switch {
	case s.pooling:
		if poolK, err = s.poolKey(l); err != nil {
			return nil, err
		}

		if fromPool, ok := s.pooled(ctx, poolK); ok {
			return fromPool, nil
		}
	}

	allLocatorsCount := l.AllCount()
	beConns := make([]ConnBackend, 0, allLocatorsCount)

	defer func() {
		if err != nil {
			err = errs.Join(err, s.closeBE(ctx, beConns))
		}
	}()

	_, err = l.VisitEval[ConnBackend](
		func(_ int, l *slocator.Locator, downward []ConnBackend) (ConnBackend, error) {
			trg := l.Target.Val
			trgTyp := reflect.TypeOf(trg)

			resolver, ok := s.resolvers[trgTyp]
			if !ok {
				return ConnBackend{}, fmt.Errorf("%w; locator '%s' specifies unsupported type '%s' of its target", errs.ErrNotSupported, *l, typestring.TypeString(trgTyp))
			}

			var firstDownward *ConnBackend

			if len(downward) != 0 {
				firstDownward = &downward[0]
			}

			beConn, resolveErr := resolver.Resolve(ctx, firstDownward, *l)
			if resolveErr != nil {
				return ConnBackend{}, fmt.Errorf("failed to resolve locator '%s'; %w", *l, resolveErr)
			}

			beConns = append(beConns, beConn)

			return beConn, nil
		})
	if err != nil {
		return nil, err
	}

	if s.closing.Load() != nil {
		return nil, errs.ErrCloseRequested
	}

	conn := &Conn{beConns: beConns, locator: l, initialized: true}
	conn.closer = s.connOutterCloser(conn, poolK)

	return conn, nil
}

func (s *impl) pooled(ctx context.Context, poolK uint64) (*Conn, bool) {
	if !s.pooling {
		return nil, false
	}

	val, ok := s.pool.LoadAndDelete(poolK)
	if !ok {
		return nil, false
	}

	c := val.(*Conn) // nolint

	if s.closing.Load() != nil {
		go s.closeBE(ctx, c.beConns) //nolint:errcheck

		return nil, false
	}

	cN := &Conn{}
	*cN = *c
	cN.closer = s.connOutterCloser(cN, poolK)

	return cN, true
}

func (s *impl) clearPool(ctx context.Context) (struct{}, error) {
	if !s.pooling {
		return struct{}{}, nil
	}

	keys := []any{}
	closeErrs := []error{}

	s.pool.Range(func(k, _ any) bool { keys = append(keys, k); return true })

	for _, key := range keys {
		val, ok := s.pool.LoadAndDelete(key)
		if !ok {
			continue
		}

		if c, ok := val.(*Conn); ok {
			closeErrs = append(closeErrs, s.closeBE(ctx, c.beConns))
		}
	}

	return struct{}{}, errs.Join(closeErrs...)
}

func (s *impl) connOutterCloser(c *Conn, poolK uint64) func(context.Context) error {
	called := &atomic.Bool{}

	return func(ctx context.Context) error {
		if called.Swap(true) {
			return errs.ErrClosed
		}

		if s.pooling {
			if s.closing.Load() != nil {
				return s.closeBE(ctx, c.beConns)
			}

			if _, exists := s.pool.LoadOrStore(poolK, c); exists {
				return s.closeBE(ctx, c.beConns)
			}

			if s.closing.Load() == nil {
				return nil
			}
		}

		return s.closeBE(ctx, c.beConns)
	}
}

func (s *impl) closeBE(ctx context.Context, beConns []ConnBackend) error {
	ctx = contextext.AppGracefulEnd(ctx)

	if s.Log().LogLevel().IsTraceOrDebug() && !s.Log().IsNop() {
		ctx = attrname.DictContext(ctx, attrname.Dict{attrname.LocalCorrelationID: uuidext.MustRand4BHex()})
	}

	var closeErrs error

	for _, beConn := range slices.Backward(beConns) {
		if beConn.closer == nil {
			s.Log().Warn(ctx).Msgf("missing closer function for backend connection '%s'", beConn)

			continue
		}

		if closeErr := beConn.closer(ctx); closeErr != nil {
			if errs.IsClosed(closeErr) {
				continue
			}

			closeErr = fmt.Errorf("failed to close backend connection '%s'; %w", beConn, closeErr)

			s.Log().Err(ctx, closeErr).Send()

			closeErrs = errs.Join(closeErrs, closeErr)

			continue
		}

		s.Log().Trace(ctx).Msgf("succeeded to close backend connection '%s'", beConn)
	}

	return closeErrs
}

func (s *impl) resolveFile(_ context.Context, backend *ConnBackend, l slocator.Locator) (ConnBackend, error) {
	t, ok := l.Target.Val.(slocator.TargetFile)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetFile]())
	}

	var (
		path                string
		backendTarget       Target
		nilBackendTargetErr = fmt.Errorf("backend '%s' contains nil target", stringsext.Stringer(backend))
	)

	if backend != nil {
		backendTarget = backend.Target()

		switch typed := backend.Target().(type) {
		case nil:
			return ConnBackend{}, nilBackendTargetErr
		case TargetMountInfo:
			path = typed.Info.Target
		case *TargetMountInfo:
			if typed == nil {
				return ConnBackend{}, nilBackendTargetErr
			}

			path = typed.Info.Target
		default:
			return ConnBackend{}, fmt.Errorf("backend '%s' contains target of unsupported type", backend.String())
		}

		if !filepath.IsAbs(path) {
			return ConnBackend{}, fmt.Errorf("path '%s' of backend '%s' is not an absolute as it required", path, backend.String())
		}

		if filepath.IsAbs(t.Path) {
			return ConnBackend{}, fmt.Errorf("path '%s' of locator target '%s' is not a relative as it required", t.Path, t.String())
		}
	}

	if path != "" {
		path = filepath.Join(path, t.Path)
	}

	if !filepath.IsAbs(path) {
		var absPathErr error

		if path, absPathErr = filepath.Abs(path); absPathErr != nil {
			return ConnBackend{}, absPathErr
		}
	}

	stat, err := os.Stat(path)
	switch {
	case os.IsNotExist(err):
		if t.IsDir() {
			if !t.MakeDir {
				return ConnBackend{}, err
			}

			if err = os.MkdirAll(path, os.ModePerm); err != nil {
				return ConnBackend{}, fmt.Errorf("failed to make a directory '%s'; %w", path, err)
			}

			break
		}

		parentDir := filepath.Dir(path)

		if exists, parentDirErr := osutil.DirExists(parentDir); parentDirErr != nil {
			return ConnBackend{}, parentDirErr
		} else if exists {
			break
		}

		if !t.MakeDir {
			return ConnBackend{}, fmt.Errorf("directory '%s' not exists; %w", parentDir, os.ErrNotExist)
		}

		if err = os.MkdirAll(parentDir, os.ModePerm); err != nil {
			return ConnBackend{}, fmt.Errorf("failed to make a directory '%s'; %w", parentDir, err)
		}
	case err != nil:
		return ConnBackend{}, err
	case stat.IsDir() != t.IsDir():
		if t.IsDir() {
			return ConnBackend{}, fmt.Errorf("path '%s' (path '%s') points to file whereas directory expected", t.Path, path)
		}

		return ConnBackend{}, fmt.Errorf("path '%s' (real '%s') points to directory whereas file expected", t.Path, path)
	}

	return NewConnBackend(
			l,
			TargetFile{Path: path, IsDir: t.IsDir(), L: l, B: backendTarget},
			func(ctx context.Context) error { return nil },
		),
		nil
}

func (s *impl) resolveBlockLoop(ctx context.Context, backend *ConnBackend, l slocator.Locator) (ConnBackend, error) {
	t, ok := l.Target.Val.(slocator.TargetLoop)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetLoop]())
	}

	var (
		backingFile   string
		backendTarget Target
	)

	switch backend {
	case nil:
		if t.BackingFile == "" {
			return ConnBackend{}, errors.New("unable to attach a loop device, no backing file specified by locator target")
		}

		backingFile = t.BackingFile
	default:
		nilBackendTargetErr := fmt.Errorf("backend '%s' contains nil target", stringsext.Stringer(backend))

		if t.BackingFile != "" {
			return ConnBackend{},
				fmt.Errorf(
					"unable to attach a loop device, backing file specified by locator target conflicts with specified backend '%s'",
					stringsext.Stringer(backend))
		}

		backendTarget = backend.Target()

		switch typed := backend.target.(type) {
		case *TargetFile:
			if typed == nil {
				return ConnBackend{}, nilBackendTargetErr
			}

			if typed.IsDir {
				return ConnBackend{}, fmt.Errorf("unable to attach a loop device, backing file '%s' is a directory", typed.Path)
			}

			backingFile = typed.Path
		case TargetFile:
			if typed.IsDir {
				return ConnBackend{}, fmt.Errorf("unable to attach a loop device, backing file '%s' is a directory", typed.Path)
			}

			backingFile = typed.Path
		case nil:
			return ConnBackend{}, nilBackendTargetErr
		default:
			return ConnBackend{}, fmt.Errorf("backend '%s' contains target of unsupported type", stringsext.Stringer(backend))
		}
	}

	params := losetup.AttachParamsFile{BackingFile: backingFile}

	openedInfo, err := s.losetup.Attach(ctx, params)
	if err != nil {
		return ConnBackend{}, err
	}

	return NewConnBackend(
			l,
			TargetBlockDeviceID{Devices: extcmd_model.BlockDeviceIDList{openedInfo.ToBlockDeviceID()}, L: l, B: backendTarget},
			func(ctx context.Context) error { return s.losetup.Detach(ctx, openedInfo.Name) },
		),
		nil
}

func (s *impl) resolveFileSystem(ctx context.Context, backend *ConnBackend, l slocator.Locator) (ConnBackend, error) {
	t, ok := l.Target.Val.(slocator.TargetFileSystem)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetFileSystem]())
	}

	if t.Mount != nil {
		return s.resolveFileSystemAsMount(ctx, backend, l, *t.Mount)
	}

	return s.resolveFileSystemAsMounted(ctx, backend, l, *t.Mounted)
}

func (s *impl) resolveFileSystemAsMount(ctx context.Context, backend *ConnBackend, l slocator.Locator, t slocator.TargetFileSystemMountParams) (ConnBackend, error) {
	if backend == nil {
		return ConnBackend{}, errors.New("unable to mount file system, no backend specified")
	}

	var (
		backDevices   extcmd_model.BlockDeviceIDList
		nilBackendErr = fmt.Errorf("backend '%s' contains nil target", stringsext.Stringer(backend))
	)

	switch backTarget := backend.Target().(type) {
	case TargetBlockDeviceID:
		backDevices = backTarget.Devices
	case *TargetBlockDeviceID:
		if backTarget == nil {
			return ConnBackend{}, nilBackendErr
		}

		backDevices = backTarget.Devices
	case nil:
		return ConnBackend{}, nilBackendErr
	default:
		return ConnBackend{}, fmt.Errorf("backend '%s' contains target of unsupported type", stringsext.Stringer(backend))
	}

	if len(backDevices) == 0 {
		return ConnBackend{}, errors.New("unable to mount file system; backend target not contains block device")
	} else if len(backDevices) != 1 {
		s.Log().Warn(ctx).Msgf("specified backend target contains multiple block devices '%s'; only first will be specified as params to mount file system", backDevices)
	}

	params := mount.MountParamsDeviceBase{
		Options:             t.Options,
		Source:              backDevices[0],
		TakeTargetOwnership: t.TakeTargetOwnership,
		Target:              t.Target,
		Type:                t.FileSystemTypeCode.Val,
	}

	mi, unmountFn, err := s.mount.MountV2(ctx, params)
	if err != nil {
		return ConnBackend{}, err
	}

	return NewConnBackend(
			l,
			TargetMountInfo{Info: mi, L: l, B: backend.Target()},
			func(ctx context.Context) error { return unmountFn(ctx) },
		),
		nil
}

func (s *impl) resolveFileSystemAsMounted(ctx context.Context, backend *ConnBackend, l slocator.Locator, t extcmd_model.MountInfoFilter) (ConnBackend, error) {
	if backend != nil {
		return ConnBackend{}, fmt.Errorf("locator target declares to use mounted file system, so backend '%s' is unexpected and must be nil", stringsext.Stringer(backend))
	}

	list, err := s.findmnt.List(ctx)
	if err != nil {
		return ConnBackend{}, err
	}

	matched := list.MatchFilter(t)
	if len(matched) == 0 {
		return ConnBackend{}, fmt.Errorf("%w; no mounted file system matched specified cretiria '%s'", errs.ErrNotFound, t)
	} else if len(matched) != 1 {
		return ConnBackend{},
			fmt.Errorf("%w; more than one (exactly '%d') mounted file systems matched specified cretiria '%s':\n\t%s,\n\t%s%s",
				errs.ErrAmbiguousMatch,
				len(matched),
				t,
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

	return NewConnBackend(
			l,
			TargetMountInfo{Info: matched[0], L: l},
			func(ctx context.Context) error { return nil },
		),
		nil
}

func (s *impl) addDefaultResolvers() {
	btrfsSubvolTyp := reflect.TypeFor[slocator.TargetBtrfsSubvol]()
	loopTyp := reflect.TypeFor[slocator.TargetLoop]()
	fsTyp := reflect.TypeFor[slocator.TargetFileSystem]()

	if _, ok := s.resolvers[btrfsSubvolTyp]; !ok && s.subvol != nil {
		s.resolvers[btrfsSubvolTyp] = BtrfsSubvolResolver(s.subvol)
	}

	if _, ok := s.resolvers[loopTyp]; !ok && s.losetup != nil {
		s.resolvers[loopTyp] = ResolverFn(s.resolveBlockLoop)
	}

	if _, ok := s.resolvers[fsTyp]; !ok && s.findmnt != nil && s.mount != nil {
		s.resolvers[fsTyp] = ResolverFn(s.resolveFileSystem)
	}
}

func (s *impl) poolKey(l slocator.Locator) (_ uint64, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to calculate pool key for locator '%s'; %w", l, err)
		}
	}()

	if !s.pooling {
		return 0, errors.New("pooling not enabled")
	}

	const bufSize = 4096

	buf := bytes.NewBuffer(make([]byte, 0, bufSize))

	enc := jsontext.NewEncoder(buf)

	if err = json.MarshalEncode(enc, l, json.Deterministic(true)); err != nil {
		return 0, err
	}

	return maphash.Bytes(s.poolKeySeed, buf.Bytes()), nil
}

func New(opts ...OptionFn) (res Connector, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", stringsext.TypeStringFor[impl](), err)
		}
	}()

	impl := &impl{closing: &atomic.Pointer[valonce.Of[struct{}]]{}}

	impl.resolvers = map[reflect.Type]Resolver{
		reflect.TypeFor[slocator.TargetFile](): ResolverFn(impl.resolveFile),
	}

	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.pooling {
		impl.poolKeySeed = maphash.MakeSeed()
		impl.pool = &sync.Map{}
	}

	locatorTargetTyp := reflect.TypeFor[slocator.Target]()

	for typ, r := range impl.resolvers {
		if typ == nil {
			return nil, errors.New("nil type (key) occurred in resolvers collection")
		} else if !typ.Implements(locatorTargetTyp) {
			return nil,
				fmt.Errorf("invalid type '%s' (key) occurred in resolvers collection, type not implements '%s'",
					stringsext.TypeString(typ),
					stringsext.TypeString(locatorTargetTyp))
		}

		if r == nil {
			return nil, fmt.Errorf("nil resolver specified for '%s' key", stringsext.TypeString(typ))
		}
	}

	impl.addDefaultResolvers()

	return impl, nil
}
