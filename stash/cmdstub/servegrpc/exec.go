package servegrpc

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/app/appmodule"
	"rn.m.vo7.io/vo7io/m/gocl/conf/confset"
	"rn.m.vo7.io/vo7io/m/gocl/diag/logext"
	"rn.m.vo7.io/vo7io/m/gocl/diag/readiness"
	"rn.m.vo7.io/vo7io/m/stash/servicestub"
)

func exec(ctx context.Context, c confset.Set, l logext.Logger) error {
	srv, err := servicestub.MakeGRPCServer(c, l)
	if err != nil {
		return err
	}

	if err := readiness.Registry().Register(srv); err != nil {
		return err
	}

	return appmodule.Run(ctx, l, srv)
}
