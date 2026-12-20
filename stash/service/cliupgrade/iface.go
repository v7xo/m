package cliupgrade

import (
	"context"
	"io"
)

type CLIUpgrade interface {
	Upgrade(ctx context.Context, in io.Reader, out, errOut io.Writer) error
}
