package go5gsctp

import (
	"encoding/json"
	"testing"
	"time"
)

type durationWrapper struct {
	D Duration `json:"d"`
}

func TestDurationJSONRoundTripString(t *testing.T) {
	in := []byte(`{"d":"250ms"}`)
	var w durationWrapper
	if err := json.Unmarshal(in, &w); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := w.D.Duration(); got != 250*time.Millisecond {
		t.Fatalf("expected 250ms, got %s", got)
	}

	out, err := json.Marshal(w)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var w2 durationWrapper
	if err := json.Unmarshal(out, &w2); err != nil {
		t.Fatalf("unmarshal roundtrip: %v", err)
	}
	if w2.D.Duration() != 250*time.Millisecond {
		t.Fatalf("expected 250ms after roundtrip, got %s", w2.D.Duration())
	}
}

func TestDurationJSONNumber(t *testing.T) {
	in := []byte(`{"d":1000000}`)
	var w durationWrapper
	if err := json.Unmarshal(in, &w); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := w.D.Duration(); got != time.Millisecond {
		t.Fatalf("expected 1ms, got %s", got)
	}
}
