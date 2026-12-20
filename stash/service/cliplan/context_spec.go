package cliplan

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
)

type ContextSpec string

func (v ContextSpec) IsLocal() bool  { return stringsext.EqualFold(v, ContextSpecLocal) }
func (v ContextSpec) IsDaemon() bool { return stringsext.EqualFold(v, ContextSpecDaemon) }
