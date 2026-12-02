package fmtr

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Code string

const (
	CodeUnspecified     = Code("")
	CodeYAML            = Code("yaml")
	CodeJSON            = Code("json")
	CodeString          = Code("string")
	CodeLinuxAddIPRoute = Code("add-ip-route")
	CodeWGAllowedIP     = Code("wg-allowed-ip")
	CodeWGConfAllowedIP = Code("wg-conf-allowed-ip")
)

func (v Code) String() string { return string(v) }

func (v Code) Validate() (err error) {
	defer func() {
		if err != nil {
			err = errs.JoinIfNot(fmt.Errorf("not valid '%s'; %w", typestring.TypeStringForExpr(v), err), errs.ErrBadArgs)
		}
	}()

	if v == CodeUnspecified {
		return errors.New("format code unspecified")
	}

	return nil
}

func KnownCodeStringSlice() []string {
	return []string{
		"yaml",
		"json",
		"string",
		"add-ip-route",
		"wg-allowed-ip",
		"wg-conf-allowed-ip",
	}
}
