package go5gsctp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadAssociationConfigJSON(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.json")

	data := []byte(`{
  "mode": "client",
  "network": "sctp",
  "remote_addrs": ["127.0.0.1"],
  "port": 38412,
  "num_ostreams": 10,
  "num_istreams": 10,
  "ngap_ppid": 60,
  "partial_reliability": {"enabled": false, "ttl": "0s"}
}`)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	cfg, err := ReadAssociationConfigJSON(p)
	if err != nil {
		t.Fatalf("ReadAssociationConfigJSON: %v", err)
	}
	if cfg.Mode != ModeClient {
		t.Fatalf("expected mode client, got %q", cfg.Mode)
	}
	if cfg.Port != 38412 {
		t.Fatalf("expected port 38412, got %d", cfg.Port)
	}
	if len(cfg.RemoteAddrs) != 1 {
		t.Fatalf("expected 1 remote addr, got %d", len(cfg.RemoteAddrs))
	}
}
