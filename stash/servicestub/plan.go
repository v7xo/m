package servicestub

import (
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/btrfs/subvol"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/cryptsetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/findmnt"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/losetup"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/lsblk"
	"rn.m.vo7.io/vo7io/m/gocl/extcmd/service/mount"
	"rn.m.vo7.io/vo7io/m/gocl/storage/slocator"
	"rn.m.vo7.io/vo7io/m/gocl/storage/sresolver"
	"rn.m.vo7.io/vo7io/m/stash/driver/btrfs"
	"rn.m.vo7.io/vo7io/m/stash/model"
	"rn.m.vo7.io/vo7io/m/stash/service/planmngr"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner"
	"rn.m.vo7.io/vo7io/m/stash/service/planrunner/beta"
	"rn.m.vo7.io/vo7io/m/stash/service/replic"
	"rn.m.vo7.io/vo7io/m/stash/service/replicalc"
	"rn.m.vo7.io/vo7io/m/stash/service/retencalc"
	"rn.m.vo7.io/vo7io/m/stash/service/rotator"
)

func MakePlanManager(c confset.Set, l logext.Logger) (planmngr.PlanManager, error) {
	storage, err := MakeStorageFactory(c, l)
	if err != nil {
		return nil, err
	}

	planRunner, err := MakePlanRunner(c, l)
	if err != nil {
		return nil, err
	}

	return planmngr.New(
		planmngr.Option().
			Storage(storage).
			Runner[model.PlanBlueprintBeta](planRunner).
			Log(l))
}

func MakePlanRunner(c confset.Set, l logext.Logger) (planrunner.Runner, error) {
	replicator, err := MakeReplicator(c, l)
	if err != nil {
		return nil, err
	}

	rotator, err := MakeRotator(c, l)
	if err != nil {
		return nil, err
	}

	connector, err := MakeStorageConnector(c, l)
	if err != nil {
		return nil, err
	}

	btrfsAllInOne, err := MakeBtrfsAllInOneDriver(c, l)
	if err != nil {
		return nil, err
	}

	return beta.New(
		beta.Option().
			DriverAppend(btrfsAllInOne).
			Replicator(replicator).
			Rotator(rotator).
			StorageConnector(connector).
			Log(l))
}

func MakeRetentionCalc(_ confset.Set, l logext.Logger) (retencalc.Calc, error) {
	return retencalc.New(retencalc.Option().Log(l))
}

func MakeReplicationCalc(_ confset.Set, l logext.Logger) (replicalc.Calc, error) {
	return replicalc.New(replicalc.Option().Log(l))
}

func MakeReplicator(c confset.Set, l logext.Logger) (replic.Replicator, error) {
	calc, err := MakeReplicationCalc(c, l)
	if err != nil {
		return nil, err
	}

	return replic.New(
		replic.Option().
			Calc(calc).
			Log(l))
}

func MakeRotator(c confset.Set, l logext.Logger) (rotator.Rotator, error) {
	calc, err := MakeRetentionCalc(c, l)
	if err != nil {
		return nil, err
	}

	return rotator.New(
		rotator.Option().
			Calc(calc).
			Log(l))
}

func MakeFindmnt(_ confset.Set, l logext.Logger) (findmnt.Findmnt, error) {
	return findmnt.New(findmnt.Option().Log(l))
}

func MakeBtrfsSubvol(c confset.Set, l logext.Logger) (subvol.Subvol, error) {
	f, err := MakeFindmnt(c, l)
	if err != nil {
		return nil, err
	}

	return subvol.New(
		subvol.Option().
			Findmnt(f).
			Log(l))
}

func MakeLosetup(_ confset.Set, l logext.Logger) (losetup.Losetup, error) {
	return losetup.New(losetup.Option().Log(l))
}

func MakeMount(c confset.Set, l logext.Logger) (mount.Mount, error) {
	findmnt, err := MakeFindmnt(c, l)
	if err != nil {
		return nil, err
	}

	return mount.New(
		mount.Option().
			Findmnt(findmnt).
			Log(l))
}

func MakeCryptsetup(_ confset.Set, l logext.Logger) (cryptsetup.Cryptsetup, error) {
	return cryptsetup.New(cryptsetup.Option().Log(l))
}

func MakeCryptResolver(c confset.Set, l logext.Logger) (sresolver.Resolver, error) {
	cs, err := MakeCryptsetup(c, l)
	if err != nil {
		return nil, err
	}

	return sresolver.NewCryptResolver(
		sresolver.CryptResolverOption().
			Cryptsetup(cs).
			Log(l))
}

func MakeLsblk(_ confset.Set, l logext.Logger) (lsblk.Lsblk, error) {
	return lsblk.New(lsblk.Option().Log(l))
}

func MakeBlockDeviceResolver(c confset.Set, l logext.Logger) (sresolver.Resolver, error) {
	lsblk, err := MakeLsblk(c, l)
	if err != nil {
		return nil, err
	}

	return sresolver.NewBlockDeviceResolver(
		sresolver.BlockDeviceResolverOption().
			Lsblk(lsblk).
			Log(l))
}

func MakeStorageConnector(c confset.Set, l logext.Logger) (sresolver.Connector, error) {
	btrfsSubvol, err := MakeBtrfsSubvol(c, l)
	if err != nil {
		return nil, err
	}

	findmnt, err := MakeFindmnt(c, l)
	if err != nil {
		return nil, err
	}

	losetup, err := MakeLosetup(c, l)
	if err != nil {
		return nil, err
	}

	mount, err := MakeMount(c, l)
	if err != nil {
		return nil, err
	}

	cryptResolver, err := MakeCryptResolver(c, l)
	if err != nil {
		return nil, err
	}

	bdevResolver, err := MakeBlockDeviceResolver(c, l)
	if err != nil {
		return nil, err
	}

	return sresolver.New(
		sresolver.Option().
			BtrfsSubvol(btrfsSubvol).
			Findmnt(findmnt).
			Losetup(losetup).
			Mount(mount).
			Resolver[slocator.TargetCrypt](cryptResolver).
			Resolver[slocator.TargetBlockDevice](bdevResolver).
			Log(l))
}

func MakeBtrfsAllInOneDriver(c confset.Set, l logext.Logger) (btrfs.AllInOne, error) {
	btrfsSubvol, err := MakeBtrfsSubvol(c, l)
	if err != nil {
		return nil, err
	}

	return btrfs.New(
		btrfs.Option().
			Subvol(btrfsSubvol).
			Log(l))
}
