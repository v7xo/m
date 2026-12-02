package run

import (
	"context"
	"os"

	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/stash/servicestub"
)

func exec(ctx context.Context, conf confset.Set, l logext.Logger) error {
	ctrl, err := servicestub.MakeCLIController(conf, l)
	if err != nil {
		return err
	}

	return ctrl.Run(ctx, os.Stdin, os.Stdout, os.Stderr)
}
