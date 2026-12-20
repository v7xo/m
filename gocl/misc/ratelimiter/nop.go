package ratelimiter

import (
	"context"
	"time"
)

type nop struct{}

func (*nop) WaitNext(context.Context) (time.Time, error)          { return time.Now(), nil }
func (*nop) TryWaitNext(context.Context) (bool, time.Time, error) { return true, time.Now(), nil }
func (*nop) String() string                                       { return "(nop rate limiter)" }

func Nop() Limiter { return &nop{} }
