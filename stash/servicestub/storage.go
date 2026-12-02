package servicestub

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
)

func MakeStorageFactory(c confset.Set, l logext.Logger) (storage.Factory, error) {
	conf, err := c.Confs().Require[*storage.Conf]()
	if err != nil {
		return nil, err
	}

	connURL := conf.URL()

	switch connURL.Scheme {
	case "file", "":
		return fs.NewFactory(fs.FactoryOption().URL(connURL).Log(l))
	default:
		return nil, fmt.Errorf("%w; storage connection URL scheme '%s' not supported", errs.ErrNotSupported, connURL.Scheme)
	}
}
