package go5gsctp

import (
	"testing"
	"time"

	"github.com/ishidawataru/sctp"
)

func TestBuildSndRcvInfoDefaults(t *testing.T) {
	cfg := AssociationConfig{NGAPPpid: 60}
	stream := uint16(3)
	info := buildSndRcvInfo(cfg, SendOptions{Stream: &stream})
	if info.PPID != 60 {
		t.Fatalf("expected PPID 60, got %d", info.PPID)
	}
	if info.Stream != 3 {
		t.Fatalf("expected stream 3, got %d", info.Stream)
	}
	if info.TTL != 0 {
		t.Fatalf("expected TTL 0, got %d", info.TTL)
	}
	if info.Flags != 0 {
		t.Fatalf("expected flags 0, got %d", info.Flags)
	}
}

func TestBuildSndRcvInfoOverrides(t *testing.T) {
	cfg := AssociationConfig{NGAPPpid: 60, PR: PartialReliability{Enabled: true, TTL: Duration(10 * time.Second)}}
	ppid := uint32(123)
	stream := uint16(5)
	ttl := 1500 * time.Millisecond
	info := buildSndRcvInfo(cfg, SendOptions{PPID: &ppid, Stream: &stream, TTL: &ttl, Unordered: true})
	if info.PPID != 123 {
		t.Fatalf("expected PPID 123, got %d", info.PPID)
	}
	if info.Stream != 5 {
		t.Fatalf("expected stream 5, got %d", info.Stream)
	}
	if info.TTL != 1500 {
		t.Fatalf("expected TTL 1500ms, got %d", info.TTL)
	}
	if info.Flags&sctp.SCTP_UNORDERED == 0 {
		t.Fatalf("expected unordered flag set")
	}
}
