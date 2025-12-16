package go5gsctp

import "testing"

func TestAssociationConfigValidate(t *testing.T) {
	cfg := AssociationConfig{
		Mode:        ModeClient,
		Network:     "sctp",
		RemoteAddrs: []string{"127.0.0.1"},
		Port:        38412,
		NumOStreams: 1,
		NumIStreams: 1,
		NGAPPpid:    60,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got err: %v", err)
	}

	cfg.Port = -1
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected invalid port")
	}
}
