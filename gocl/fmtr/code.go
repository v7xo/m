package fmtr

import (
	"errors"
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext/typestring"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
)

type Code string

const (
	CodeUnspecified = Code("")
	CodeYAML        = Code("yaml")
	CodeJSON        = Code("json")
	CodeText        = Code("text")
	// Deprecated: will be removed.
	CodeLinuxAddIPRoute = Code("add-ip-route")
	// Deprecated: will be removed.
	CodeWGAllowedIP = Code("wg-allowed-ip")
	// Deprecated: will be removed.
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
	return []string{string(CodeYAML), string(CodeJSON), string(CodeText)}
}
