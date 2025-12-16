package go5gsctp

import (
	"context"
	"fmt"
	"time"
)

func (a *Association) HandleFailover() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return a.HandleFailoverContext(ctx, FailoverOptions{})
}

type FailoverOptions struct {
	Attempts       int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
}

func (o FailoverOptions) withDefaults() FailoverOptions {
	if o.Attempts <= 0 {
		o.Attempts = 5
	}
	if o.InitialBackoff <= 0 {
		o.InitialBackoff = 100 * time.Millisecond
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = 2 * time.Second
	}
	if o.MaxBackoff < o.InitialBackoff {
		o.MaxBackoff = o.InitialBackoff
	}
	return o
}

func (a *Association) HandleFailoverContext(ctx context.Context, opts FailoverOptions) error {
	opts = opts.withDefaults()

	a.mu.Lock()
	if a.cfg.Mode != ModeClient {
		a.mu.Unlock()
		return fmt.Errorf("failover supported only for client associations")
	}
	if len(a.cfg.RemoteAddrs) <= 1 {
		a.mu.Unlock()
		return fmt.Errorf("no alternate remote addresses configured")
	}

	next := nextIndex(a.activeRemoteIdx, len(a.cfg.RemoteAddrs))
	remote := a.cfg.RemoteAddrs[next]
	// Prefer in-association primary path switch when possible.
	if a.conn != nil {
		a.mu.Unlock()
		if err := a.SetPrimaryPeerIP(remote); err == nil {
			a.mu.Lock()
			a.activeRemoteIdx = next
			a.mu.Unlock()
			return nil
		}
		a.mu.Lock()
	}
	a.activeRemoteIdx = next

	if a.conn != nil {
		_ = a.conn.Close()
		a.conn = nil
	}

	cfg := a.cfg
	cfg.RemoteAddrs = []string{remote}
	a.mu.Unlock()

	backoff := opts.InitialBackoff
	var lastErr error
	for i := 0; i < opts.Attempts; i++ {
		na := &Association{cfg: cfg}
		if err := na.connect(); err == nil {
			a.mu.Lock()
			a.conn = na.conn
			a.mu.Unlock()
			return nil
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > opts.MaxBackoff {
			backoff = opts.MaxBackoff
		}
	}
	return lastErr
}

func nextIndex(cur, n int) int {
	if n <= 0 {
		return 0
	}
	return (cur + 1) % n
}
