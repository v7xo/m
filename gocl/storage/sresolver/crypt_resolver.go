package sresolver

import (
	"context"
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	extcmd_model "rn.m.vo7.io/vo7io/m/gocl/extcmd/model"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup"
	"rn.m.vo7.io/vo7io/m/gocl/misc/fopt"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/misc/uuidext"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/value/poly"
)

type CryptResolverOptionFn func(*cryptResolver) error

func (o CryptResolverOptionFn) Log(val logext.Logger) CryptResolverOptionFn {
	return fopt.WithLogScope(o, val, "gocl_storage_sresolver_crypt")
}

func (o CryptResolverOptionFn) Cryptsetup(val cryptsetup.Cryptsetup) CryptResolverOptionFn {
	return fopt.Chain(o, func(t *cryptResolver) { t.crypt = val })
}

func CryptResolverOption() CryptResolverOptionFn { return fopt.Nop[cryptResolver] }

type cryptResolver struct {
	fopt.LogOpt

	crypt cryptsetup.Cryptsetup
}

func (s *cryptResolver) Resolve(ctx context.Context, downward *ConnBackend, l slocator.Locator) (_ ConnBackend, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to resolve crypt block device; %w", err)

			s.Log().Err(ctx, err).Send()
		}
	}()

	if err = l.Validate(); err != nil {
		return ConnBackend{}, err
	}

	t, ok := l.Target.Val.(slocator.TargetCrypt)
	if !ok {
		return ConnBackend{}, fmt.Errorf("invalid locator target, target of type '%s' expected", stringsext.TypeStringFor[slocator.TargetCrypt]())
	}

	if downward == nil {
		return ConnBackend{}, fmt.Errorf("unable to resolve target of '%s', resolution requires one backend as at least", l)
	}

	var (
		backDevices extcmd_model.BlockDeviceIDList
		back        = *downward
		nilErr      = errors.New("unable to open LUKS device; backend target is missing (nil)")
	)

	switch backTarget := back.Target().(type) {
	case TargetBlockDeviceID:
		backDevices = backTarget.Devices
	case *TargetBlockDeviceID:
		if backTarget == nil {
			return ConnBackend{}, nilErr
		}

		backDevices = backTarget.Devices
	case nil:
		return ConnBackend{}, nilErr
	default:
		return ConnBackend{}, fmt.Errorf("unable to open LUKS device, backend target type '%s' is not supported", typestring.TypeStringOfVal(back.Target()))
	}

	if len(backDevices) == 0 {
		return ConnBackend{}, errors.New("unable to open LUKS device; backend target not contains block device")
	} else if len(backDevices) != 1 {
		s.Log().Warn(ctx).Msgf("specified backend target contains multiple block devices '%s'; only first will be specified as params to open LUKS device", backDevices)
	}

	mapperName := t.MapperName
	if mapperName == "" {
		mapperName = "v7xo_gocl_" + uuidext.MustRand4BHex()
	}

	openParams := cryptsetup.OpenParams{
		MapperName:    mapperName,
		BackingDevice: poly.Val(backDevices[0]),
		Options:       t.Options,
	}

	openedID, err := s.crypt.Open(ctx, openParams)
	if err != nil {
		return ConnBackend{}, err
	}

	return NewConnBackend(
			l,
			TargetBlockDeviceID{Devices: extcmd_model.BlockDeviceIDList{openedID}, L: l, B: back.Target()},
			func(ctx context.Context) error { return s.crypt.Close(ctx, openedID) },
		),
		nil
}

func NewCryptResolver(opts ...CryptResolverOptionFn) (_ Resolver, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("failed to create a new instance of '%s'; %w", typestring.TypeStringFor[cryptResolver](), err)
		}
	}()

	impl := &cryptResolver{}
	if err = fopt.Apply(impl, opts...); err != nil {
		return nil, err
	}

	if impl.crypt == nil {
		return nil, fmt.Errorf("no service '%s' specified", typestring.TypeStringForExpr(impl.crypt))
	}

	return impl, nil
}
