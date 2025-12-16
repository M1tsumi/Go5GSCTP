package go5gsctp

import "testing"

func TestNextIndex(t *testing.T) {
	if got := nextIndex(0, 0); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := nextIndex(0, 1); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := nextIndex(0, 2); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if got := nextIndex(1, 2); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}
