package clicontroller

import (
	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/misc/objectid"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

var contextDaemon = objectid.MustParse("daemon")

type Conf struct {
	Context    objectid.ID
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
		"",
		"name ID of context to use"+
			"\n\tcurrently supported:"+
			"\n\t\t'' - local, all operations (lists, plan runs, etc) run on this host"+
			"\n\t\t"+contextDaemon.AsString()+" - all operations run by daemon running on some host via gRPC API"+
			"\ncan be omitted",
	)

	return nil
}

func (c *Conf) PrepareUse() error {
	if err := c.Context.FromString(c.contextRaw); err != nil {
		return err
	}

	return nil
}

func (c *Conf) Validate(v validation.Validator) error { return v.Struct(c) }

func ContextDaemon() objectid.ID { return contextDaemon }
