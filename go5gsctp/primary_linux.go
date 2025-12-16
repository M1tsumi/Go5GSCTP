//go:build linux

package go5gsctp

import (
	"fmt"
	"net"
	"unsafe"

	"github.com/ishidawataru/sctp"
)

type sctpSetPrim struct {
	AssocID int32
	Addrs   [128]byte
}

func buildSetPrimaryParam(addr *sctp.SCTPAddr) (*sctpSetPrim, uintptr, error) {
	if addr == nil {
		return nil, 0, fmt.Errorf("nil addr")
	}
	buf := addr.ToRawSockAddrBuf()
	if len(buf) == 0 {
		return nil, 0, fmt.Errorf("empty sockaddr")
	}
	if len(buf) > len((sctpSetPrim{}).Addrs) {
		return nil, 0, fmt.Errorf("sockaddr too large: %d", len(buf))
	}
	p := &sctpSetPrim{AssocID: 0}
	copy(p.Addrs[:], buf)
	optlen := unsafe.Sizeof(*p)
	return p, optlen, nil
}

func (a *Association) SetPrimaryPeerAddr(addr *sctp.SCTPAddr) error {
	a.mu.RLock()
	c := a.conn
	a.mu.RUnlock()
	if c == nil {
		return ErrNotConnected
	}
	param, optlen, err := buildSetPrimaryParam(addr)
	if err != nil {
		return err
	}
	_, _, err = c.Setsockopt(uintptr(sctp.SCTP_SET_PEER_PRIMARY_ADDR), uintptr(unsafe.Pointer(param)), optlen)
	return err
}

func (a *Association) SetPrimaryPeerIP(ip string) error {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return fmt.Errorf("invalid ip: %q", ip)
	}
	a.mu.RLock()
	port := a.cfg.Port
	a.mu.RUnlock()
	addr := &sctp.SCTPAddr{IPAddrs: []net.IPAddr{{IP: parsed}}, Port: port}
	return a.SetPrimaryPeerAddr(addr)
}
