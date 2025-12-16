package go5gsctp

import (
	"context"
	"fmt"
	"time"

	"github.com/ishidawataru/sctp"
)

type NGAPMessage struct {
	PPID    uint32
	Stream  uint16
	Payload []byte
}

type SendOptions struct {
	PPID      *uint32
	Stream    *uint16
	TTL       *time.Duration
	Unordered bool
}

func (a *Association) SendNGAPMessage(payload []byte, stream uint16) error {
	opts := SendOptions{Stream: &stream}
	return a.SendNGAPMessageWithOptions(payload, opts)
}

func (a *Association) SendNGAPMessageWithOptions(payload []byte, opts SendOptions) error {
	if len(payload) == 0 {
		return fmt.Errorf("empty NGAP payload")
	}
	a.mu.RLock()
	c := a.conn
	cfg := a.cfg
	a.mu.RUnlock()
	if c == nil {
		return ErrNotConnected
	}

	info := buildSndRcvInfo(cfg, opts)
	_, err := c.SCTPWrite(payload, info)
	return err
}

func buildSndRcvInfo(cfg AssociationConfig, opts SendOptions) *sctp.SndRcvInfo {
	ppid := cfg.NGAPPpid
	if opts.PPID != nil {
		ppid = *opts.PPID
	}

	stream := uint16(0)
	if opts.Stream != nil {
		stream = *opts.Stream
	}

	ttl := time.Duration(0)
	if cfg.PR.Enabled {
		ttl = cfg.PR.TTL.Duration()
	}
	if opts.TTL != nil {
		ttl = *opts.TTL
	}

	info := &sctp.SndRcvInfo{
		PPID:   ppid,
		Stream: stream,
	}
	if ttl > 0 {
		info.TTL = uint32(ttl.Milliseconds())
	}
	if opts.Unordered {
		info.Flags |= sctp.SCTP_UNORDERED
	}
	return info
}

func (a *Association) ReceiveNGAPMessage(buf []byte) (*NGAPMessage, int, error) {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return nil, 0, ErrNotConnected
	}

	n, info, err := c.SCTPRead(buf)
	if err != nil {
		return nil, n, err
	}
	if n < 0 {
		n = 0
	}
	msg := &NGAPMessage{
		PPID:    info.PPID,
		Stream:  info.Stream,
		Payload: append([]byte(nil), buf[:n]...),
	}
	return msg, n, nil
}

func (a *Association) ReceiveNGAPMessageContext(ctx context.Context, buf []byte) (*NGAPMessage, int, error) {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return nil, 0, ErrNotConnected
	}

	type result struct {
		msg *NGAPMessage
		n   int
		err error
	}
	ch := make(chan result, 1)
	go func() {
		msg, n, err := a.ReceiveNGAPMessage(buf)
		ch <- result{msg: msg, n: n, err: err}
	}()

	select {
	case <-ctx.Done():
		_ = c.Close()
		return nil, 0, ctx.Err()
	case r := <-ch:
		return r.msg, r.n, r.err
	}
}
