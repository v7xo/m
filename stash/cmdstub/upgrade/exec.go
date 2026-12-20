package upgrade

import (
	"context"
	"os"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/stash/servicestub"
)

func exec(ctx context.Context, conf confset.Set, l logext.Logger) error {
	ctrl, err := servicestub.MakeCLIUpgrade(conf, l)
	if err != nil {
		return err
	}

	return ctrl.Upgrade(ctx, os.Stdin, os.Stdout, os.Stderr)
}
