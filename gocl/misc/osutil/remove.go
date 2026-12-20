package osutil

import (
	"rn.m.vo7.io/vo7io/m/gocl/value/enum"
)

type Remove int8

const (
	RemoveNo  Remove = iota
	RemoveYes        = (1 << (iota - 1))
	RemoveRecursive

	RemoveAll = RemoveYes | RemoveRecursive
)

var _ = enum.MustRegisterFlag(
	map[Remove]string{
		RemoveAll:       "all",
		RemoveNo:        "no",
		RemoveRecursive: "recursive",
		RemoveYes:       "yes",
	},
)

func (v Remove) All() bool       { return v&RemoveAll == RemoveAll }
func (v Remove) Recursive() bool { return v&RemoveRecursive == RemoveRecursive }
func (v Remove) Yes() bool       { return v&RemoveYes == RemoveYes }

func (v Remove) String() string { return enum.String(v) }
