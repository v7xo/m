package servicestub

import (
	"fmt"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/status/errs"
	"rn.m.vo7.io/vo7io/m/stash/storage"
	"rn.m.vo7.io/vo7io/m/stash/storage/fs"
)

// MakeStorageFactory creates and configures a storage factory based on configuration.
//
// This function initializes a storage factory by:
// 1. Reading storage configuration from the configuration set
// 2. Validating the connection URL scheme
// 3. Creating and returning an appropriate storage factory for the configured scheme
//
// Parameters:
//   - c: Configuration set containing storage configuration
//   - l: Logger for diagnostic messages
//
// Returns:
//   - A configured [storage.Factory] instance ready for use
//   - An error if configuration is invalid or scheme is not supported
//
// Supported schemes:
//   - "file" or empty: Creates a filesystem-based storage factory
func MakeStorageFactory(c confset.Set, l logext.Logger) (storage.Factory, error) {
	conf, err := c.Confs().Get[*storage.Conf]()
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
