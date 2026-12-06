package errs

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/clerr"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
)

var ErrDataMapping = clerr.ErrStatusf(opstatus.InternalFail, "data mapping error")

func DataMappingFor[To any, From any](reason error) error {
	if reason == nil {
		return JoinIfNot(fmt.Errorf("failed to map model '%s' from '%s'", typestring.TypeStringFor[To](), typestring.TypeStringFor[From]()), ErrDataMapping)
	}

	return JoinIfNot(fmt.Errorf("failed to map model '%s' from '%s'; %w", typestring.TypeStringFor[To](), typestring.TypeStringFor[From](), reason), ErrDataMapping)
}

func DataMappingExpr[To any, From any](_ To, _ From, reason error) error {
	return DataMappingFor[To, From](reason)
}
