package btrfs

import "rn.m.vo7.io/vo7io/m/stash/driver"

type AllInOne interface {
	driver.Replicator
	driver.Snapshotter
	driver.SnapshotDiscoverer
	driver.RetentionApplier
	driver.OriginDiscoverer
}
