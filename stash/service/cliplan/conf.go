package cliplan

import (
	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

type Conf struct {
	Context    ContextSpec
	contextRaw string
}

var (
	_ flenv.Conf                       = &Conf{}
	_ flenv.FlagSetBinderPrefixDefault = &Conf{}
	_ flenv.UsePreparer                = &Conf{}
)

func (c *Conf) BindFlagSetPrefixDefault(prefix string, flset *pflag.FlagSet, def confacet.Set) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.StringVarP(
		&c.contextRaw,
		prefix+"context",
		"c",
		string(ContextSpecLocal),
		"context to use"+
			"\n\tcurrently supported:"+
			"\n\t\t'"+string(ContextSpecLocal)+"' - local, all operations (lists, plan runs, etc) run on this host"+
			"\n\t\t'"+string(ContextSpecDaemon)+"' - all operations run by daemon running on some host via gRPC API (see gRPC client configuration flags)"+
			"\n\t\t'"+"grpc://..."+"' - all operations run by daemon running on specified host via gRPC API"+
			"\ncan be omitted",
	)

	return nil
}

func (c *Conf) PrepareUse() error {
	c.Context = ContextSpec(c.contextRaw)

	return nil
}

func (c *Conf) Validate(v validation.Validator) error { return v.Struct(c) }
