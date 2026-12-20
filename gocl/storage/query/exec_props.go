package query

import (
	"context"

	"rn.m.vo7.io/vo7io/m/gocl/misc/contextext"
	"rn.m.vo7.io/vo7io/m/gocl/misc/timeout"
)

type ExecProps struct {
	name    string
	timeout timeout.Timeout
}

func (qp ExecProps) Name() string             { return qp.name }
func (qp ExecProps) Timeout() timeout.Timeout { return qp.timeout }

func ExecPropsContext(p context.Context, name string, timeout timeout.Timeout) context.Context {
	return context.WithValue(p, contextext.KeyStorageQueryExecProps, ExecProps{name: name, timeout: timeout})
}

func ExecPropsFromContext(ctx context.Context) (res ExecProps, ok bool, err error) {
	return contextext.Val[ExecProps](ctx, contextext.KeyStorageQueryExecProps)
}
