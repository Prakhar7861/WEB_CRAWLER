package crawler

import (
	"context"
	"sync"
	"time"
)

type Limiter struct {
	mu    sync.Mutex
	delay time.Duration
	next  map[string]time.Time
}

func NewLimiter(delay time.Duration) *Limiter {
	return &Limiter{delay: delay, next: make(map[string]time.Time)}
}

// Wait blocks until this host may be hit again, or ctx is cancelled.
func (l *Limiter) Wait(ctx context.Context, host string) error {
	l.mu.Lock()
	now := time.Now()
	slot := l.next[host]
	if slot.Before(now) {
		slot = now
	}
	l.next[host] = slot.Add(l.delay)
	l.mu.Unlock()

	wait := slot.Sub(now)
	if wait <= 0 {
		return nil
	}
	select {
	case <-time.After(wait):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
