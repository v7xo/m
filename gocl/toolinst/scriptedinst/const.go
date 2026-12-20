package scriptedinst

import (
	"rn.m.vo7.io/vo7io/m/gocl/diag/attrname"
)

const (
	LogScope = "gocl_toolinst_scriptedinst"

	ContextKeyStdout = attrname.ContextKey("toolinst_scriptedinst_stdout")
	ContextKeyStderr = attrname.ContextKey("toolinst_scriptedinst_stderr")
	ContextKeyStdin  = attrname.ContextKey("toolinst_scriptedinst_stdin")
)
