package object

import (
	"context"
	"time"
)

type limiter chan struct{}

func newLimiter(n int) limiter {
	return make(limiter, n)
}

func (l limiter) acquire(ctx context.Context, wait time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()

	select {
	case l <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (l limiter) release() { <-l }
