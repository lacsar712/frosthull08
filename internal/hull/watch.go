package hull

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	// The hold must honor abort: a cancellation during the window
	// interrupts the wait early and must NOT arm the downstream sample.
	// time.Sleep(d) would ignore ctx and burn through to window end,
	// so select on ctx.Done() instead.
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		fired.Store(true)
		return nil
	}
}
