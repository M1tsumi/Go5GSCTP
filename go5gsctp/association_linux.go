//go:build linux

package go5gsctp

import (
	"fmt"

	"github.com/ishidawataru/sctp"
)

func (a *Association) listen() (*sctp.SCTPListener, error) {
	lips, err := parseIPAddrs(a.cfg.LocalAddrs)
	if err != nil {
		return nil, err
	}
	laddr := &sctp.SCTPAddr{IPAddrs: lips, Port: a.cfg.Port}
	ln, err := sctp.ListenSCTPExt(a.cfg.Network, laddr, sctp.InitMsg{
		NumOstreams:  uint16(a.cfg.NumOStreams),
		MaxInstreams: uint16(a.cfg.NumIStreams),
	})
	if err != nil {
		return nil, err
	}
	return ln, nil
}

func (a *Association) connect() error {
	lips, err := parseIPAddrs(a.cfg.LocalAddrs)
	if err != nil {
		return err
	}
	rips, err := parseIPAddrs(a.cfg.RemoteAddrs)
	if err != nil {
		return err
	}
	if len(rips) == 0 {
		return fmt.Errorf("remote_addrs required")
	}

	laddr := &sctp.SCTPAddr{IPAddrs: lips, Port: a.cfg.Port}
	raddr := &sctp.SCTPAddr{IPAddrs: rips, Port: a.cfg.Port}
	c, err := sctp.DialSCTPExt(a.cfg.Network, laddr, raddr, sctp.InitMsg{
		NumOstreams:  uint16(a.cfg.NumOStreams),
		MaxInstreams: uint16(a.cfg.NumIStreams),
	})
	if err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.conn = c
	a.activeRemoteIdx = 0
	return nil
}
