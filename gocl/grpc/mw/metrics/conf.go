package metrics

import (
	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

type Conf struct {
	Enabled bool
}

var (
	_ flenv.Conf                       = &Conf{}
	_ flenv.FlagSetBinderPrefixDefault = &Conf{}
	_ flenv.FlagSetBinderPrefix        = &Conf{}
	_ flenv.UsePreparer                = &Conf{}
)

func (c *Conf) BindFlagSetPrefix(prefix string, flset *pflag.FlagSet) error {
	return c.BindFlagSetPrefixDefault(prefix, flset, confacet.Empty())
}

func (c *Conf) BindFlagSetPrefixDefault(prefix string, flset *pflag.FlagSet, def confacet.Set) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.BoolVar(
		&c.Enabled,
		prefix+"enabled",
		true,
		"enables/disables metrics middleware",
	)

	return nil
}

func (c *Conf) Validate(v validation.Validator) error { return v.Struct(c) }

func (c *Conf) PrepareUse() error { return nil }

// [FlenvRootConf] returns metrics gRPC middleware configuration as it would be the root configuration object.
//
// Configuration forms from values of application flags and environment variables (latter used as fallback source of configuration, if no flag value specified).
func FlenvRootConf() (Conf, error) {
	return FlenvMemberConf(ConfFlenvRootFlagPrefix)
}

// [FlenvMemberConf] returns metrics gRPC middleware configuration as it would be the member of parent configuration object.
//
// Configuration forms from values of application flags and environment variables (latter used as fallback source of configuration, if no flag value specified).
func FlenvMemberConf(memberPrefix string) (conf Conf, err error) {
	err = flenv.PopulatePrefix(memberPrefix, &conf)

	return
}
