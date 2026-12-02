package execext_thelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"rn.m.vo7.io/vo7io/m/gocl/misc/execext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/stringsext"
)

func RunCmdDiscardOut(t *testing.T, ctx context.Context, p execext.CmdDiscardOut) {
	t.Helper()

	err := p.Run(ctx)
	require.NoError(t, err, "unexpected error while executing command '%s'", stringsext.Stringer(p))
}
