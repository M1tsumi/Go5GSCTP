package go5gsctp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/ishidawataru/sctp"
)

type Association struct {
	mu sync.RWMutex

	cfg AssociationConfig

	conn     *sctp.SCTPConn
	listener *sctp.SCTPListener

	activeRemoteIdx int
}

var ErrNotConnected = errors.New("association not connected")

func NewAssociation(cfg AssociationConfig) (*Association, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.NumOStreams == 0 {
		cfg.NumOStreams = 10
	}
	if cfg.NumIStreams == 0 {
		cfg.NumIStreams = 10
	}
	if cfg.NGAPPpid == 0 {
		cfg.NGAPPpid = 60
	}

	a := &Association{cfg: cfg}
	if cfg.Mode == ModeServer {
		ln, err := a.listen()
		if err != nil {
			return nil, err
		}
		a.listener = ln
		return a, nil
	}

	if err := a.connect(); err != nil {
		return nil, err
	}
	return a, nil
}

func NewAssociationFromJSON(path string) (*Association, error) {
	cfg, err := ReadAssociationConfigJSON(path)
	if err != nil {
		return nil, err
	}
	return NewAssociation(*cfg)
}

func (a *Association) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	var (
		firstErr error
		haveErr  bool
	)
	if a.conn != nil {
		if err := a.conn.Close(); err != nil {
			if !haveErr {
				firstErr = err
				haveErr = true
			}
		}
		a.conn = nil
	}
	if a.listener != nil {
		if err := a.listener.Close(); err != nil {
			if !haveErr {
				firstErr = err
				haveErr = true
			}
		}
		a.listener = nil
	}
	return firstErr
}

func (a *Association) LocalAddr() net.Addr {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.conn != nil {
		return a.conn.LocalAddr()
	}
	if a.listener != nil {
		return a.listener.Addr()
	}
	return nil
}

func (a *Association) RemoteAddr() net.Addr {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.conn != nil {
		return a.conn.RemoteAddr()
	}
	return nil
}

func (a *Association) Accept(ctx context.Context) (*sctp.SCTPConn, error) {
	a.mu.RLock()
	ln := a.listener
	a.mu.RUnlock()
	if ln == nil {
		return nil, fmt.Errorf("not a server association")
	}

	type result struct {
		c   *sctp.SCTPConn
		err error
	}
	ch := make(chan result, 1)
	go func() {
		c, err := ln.AcceptSCTP()
		ch <- result{c: c, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		a.mu.Lock()
		a.conn = r.c
		a.mu.Unlock()
		return r.c, nil
	}
}

func (a *Association) WaitConnected(ctx context.Context, poll time.Duration) error {
	if poll <= 0 {
		poll = 50 * time.Millisecond
	}
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		if a.IsConnected() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

func (a *Association) IsConnected() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.conn != nil
}

func (a *Association) ActiveRemoteIndex() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.activeRemoteIdx
}

func (a *Association) ActiveRemoteAddr() (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.cfg.Mode != ModeClient {
		return "", false
	}
	if len(a.cfg.RemoteAddrs) == 0 {
		return "", false
	}
	idx := a.activeRemoteIdx
	if idx < 0 || idx >= len(a.cfg.RemoteAddrs) {
		idx = 0
	}
	return a.cfg.RemoteAddrs[idx], true
}

func (a *Association) PrimaryPeerAddr() (*sctp.SCTPAddr, error) {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return nil, ErrNotConnected
	}
	return c.SCTPGetPrimaryPeerAddr()
}

func (a *Association) LocalAddrs() (*sctp.SCTPAddr, error) {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return nil, ErrNotConnected
	}
	return c.SCTPLocalAddr(0)
}

func (a *Association) RemoteAddrs() (*sctp.SCTPAddr, error) {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return nil, ErrNotConnected
	}
	return c.SCTPRemoteAddr(0)
}
