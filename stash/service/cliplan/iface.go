package cliplan

import (
	"context"
	"io"
)

type CLIPlan interface {
	List(ctx context.Context, in io.Reader, out io.Writer) error
	Run(ctx context.Context, in io.Reader, out, errOut io.Writer) error
}
