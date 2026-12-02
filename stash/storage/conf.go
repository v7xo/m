package storage

import (
	"fmt"
	urlpkg "net/url"

	"github.com/spf13/pflag"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confacet"
	"rn.m.vo7.io/vo7io/m/gocl/conf/flenv"
	"rn.m.vo7.io/vo7io/m/gocl/validation"
)

type Conf struct {
	parsedURL *urlpkg.URL
	url       string `validate:"gt=0"`
}

var (
	_ flenv.Conf                       = &Conf{}
	_ flenv.FlagSetBinderPrefixDefault = &Conf{}
	_ flenv.UsePreparer                = &Conf{}
)

func (c *Conf) BindFlagSetPrefixDefault(prefix string, flset *pflag.FlagSet, def confacet.Set) error {
	prefix = flenv.NormalizeSelfPrefix(prefix, ConfFlenvSelfFlagPrefix)

	flset.StringVar(
		&c.url,
		prefix+"url",
		"file://"+DefaultFileSystemStorageDir,
		"specifies connection string for storage"+
			"\n\t* use scheme 'file://' for file system storage"+
			"\n\t* use scheme 'postgres://' for PostgreSQL storage")

	return nil
}

func (c *Conf) URL() *urlpkg.URL {
	if c.parsedURL == nil {
		return nil
	}

	return c.parsedURL.Clone()
}

func (c *Conf) PrepareUse() error {
	parsedURL, err := urlpkg.Parse(c.url)
	if err != nil {
		return fmt.Errorf("failed to parse connection string '%s' as URL; %w", c.url, err)
	}

	c.parsedURL = parsedURL

	return nil
}

func (c *Conf) Validate(v validation.Validator) error { return v.Struct(c) }
