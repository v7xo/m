package model

import "rn.m.vo7.io/vo7io/m/gocl/misc/syncext"

const (
	BtrfsPathMaxLen                       = 4096
	BtrfsSubvolDestinationDirectoryMaxLen = 1024
	BtrfsSubvolSourceSubvolMaxLen         = BtrfsPathMaxLen
	BtrfsSubvolSourceSubvolRegexpMaxLen   = 512

	MaxDOPAuto = syncext.MaxDOPAuto
)
