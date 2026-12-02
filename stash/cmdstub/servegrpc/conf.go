package servegrpc

import (
	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

type Conf struct {
	ServeExportedStorage bool
	ServePlan            bool
}

var (
	_ flenv.Conf                = &Conf{}
	_ flenv.FlagSetBinderPrefix = &Conf{}
	_ flenv.UsePreparer         = &Conf{}
)

func (c *Conf) BindFlagSetPrefix(prefix string, flset *pflag.FlagSet) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.BoolVar(
		&c.ServeExportedStorage,
		prefix+"serve-exported-storage",
		true,
		"indicates whether to serve Exported storage gRPC API")

	flset.BoolVar(
		&c.ServePlan,
		prefix+"serve-plan",
		true,
		"indicates whether to serve Plan gRPC API")

	return nil
}

func (c *Conf) PrepareUse() error { return nil }

func (c *Conf) Validate(validator validation.Validator) error { return validator.Struct(c) }
