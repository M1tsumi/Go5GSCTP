//go:build linux

package go5gsctp

import (
	"net"
	"testing"

	"github.com/ishidawataru/sctp"
)

func TestBuildSetPrimaryParam(t *testing.T) {
	addr := &sctp.SCTPAddr{IPAddrs: []net.IPAddr{{IP: net.IPv4(127, 0, 0, 1)}}, Port: 38412}
	p, optlen, err := buildSetPrimaryParam(addr)
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if p == nil {
		t.Fatalf("expected param")
	}
	if optlen == 0 {
		t.Fatalf("expected optlen")
	}
}
