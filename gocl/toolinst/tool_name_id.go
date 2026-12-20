package toolinst

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

var toolNameIDBaseScript = MustParseToolNameID("gocl.toolinst.base-script")

type (
	toolNameIDObjID = objectid.ID
	ToolNameID      struct{ toolNameIDObjID }
)

func (v *ToolNameID) From[In interface{ string | objectid.ID }](in In) (err error) {
	defer func() {
		if err = errs.Join(err, errs.PanicErr(recover())); err != nil {
			err = errs.DataMappingExpr(v, in, err)
		}
	}()

	switch inVal := any(in).(type) {
	case string:
		objid, err := objectid.Parse(inVal)
		if err != nil {
			return err
		}

		*v = ToolNameID{toolNameIDObjID: objid}
	case objectid.ID:
		*v = ToolNameID{toolNameIDObjID: inVal}
	default:
		return fmt.Errorf("%w; type '%s' not supported", errs.ErrNotSupported, typestring.TypeStringForExpr(in))
	}

	return nil
}

func ParseToolNameID(val string) (ToolNameID, error) {
	ret := ToolNameID{}
	if err := ret.From(val); err != nil {
		return ToolNameID{}, err
	}

	return ret, nil
}

func MustParseToolNameID(val string) ToolNameID {
	ret, err := ParseToolNameID(val)
	if err != nil {
		panic(err)
	}

	return ret
}

func ToolNameIDBaseScript() ToolNameID { return toolNameIDBaseScript }
