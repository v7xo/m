package fmtr

import (
	"strings"

	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

type OutputFormatConf struct {
	Args      stringsext.KVDictString
	argsRaw   string
	Code      Code
	code      string
	ArgsOrder []string
}

var (
	_ flenv.Conf                       = &OutputFormatConf{}
	_ flenv.FlagSetBinderPrefixDefault = &OutputFormatConf{}
	_ flenv.UsePreparer                = &OutputFormatConf{}
)

func (c *OutputFormatConf) BindFlagSetPrefixDefault(prefix string, flset *pflag.FlagSet, def confacet.Set) error {
	prefix = flenv.NormalizePrefix(prefix)

	flset.StringVarP(
		&c.code,
		prefix+"out-fmt",
		"o",
		CodeText.String(),
		"output format:"+
			"\n\t"+strings.Join(KnownCodeStringSlice(), "\n\t")+
			"\ncan be omitted",
	)

	flset.StringVarP(
		&c.argsRaw,
		prefix+"out-fmt-args",
		"a",
		"",
		"output format arguments"+
			"\n\texpected to be in a format where keys and values are separated by '=' and pairs are separated by ','"+
			"\n\tvalues can optionally be quoted with double quotes, allowing for special characters such as commas, equals signs, and quotes"+
			"\n\tspecial characters can be escaped with a backslash '\\' to be interpreted literally"+
			"\ncan be omitted",
	)

	return nil
}

func (c *OutputFormatConf) PrepareUse() error {
	c.Code = Code(c.code)

	var err error

	c.Args, c.ArgsOrder, err = stringsext.ParseKVDictString(c.argsRaw)
	if err != nil {
		return err
	}

	return nil
}

func (c *OutputFormatConf) Validate(v validation.Validator) error {
	if err := Code(c.code).Validate(); err != nil {
		return err
	}

	return v.Struct(c)
}
