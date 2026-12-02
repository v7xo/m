package errs

import (
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/clerr"
	"rn.m.vo7.io/vo7io/m/gocl/status/opstatus"
)

var ErrDataMapping = clerr.ErrStatusf(opstatus.InternalFail, "data mapping error")

func DataMappingFor[To any, From any](reason error) error {
	if reason == nil {
		return clerr.Errf("%w; failed to map model '%s' from '%s'", ErrDataMapping, typestring.TypeStringFor[To](), typestring.TypeStringFor[From]())
	}

	return clerr.Errf("%w; failed to map model '%s' from '%s'; %w", ErrDataMapping, typestring.TypeStringFor[To](), typestring.TypeStringFor[From](), reason)
}

func DataMappingExpr[To any, From any](_ To, _ From, reason error) error {
	return DataMappingFor[To, From](reason)
}
