package subvol

import "rn.m.vo7.io/vo7io/m/gocl/value/enum"

type SubvolDel int8

const (
	SubvolDelUnspecified = SubvolDel(iota)
	SubvolDelReadOnly    = SubvolDel(1 << (iota - 1))
	SubvolDelNoChanges
)

var _ = enum.MustRegisterFlag(
	map[SubvolDel]string{
		SubvolDelNoChanges:   "no_changes",
		SubvolDelReadOnly:    "read_only",
		SubvolDelUnspecified: "",
	})

func (v SubvolDel) String() string { return enum.String(v) }
