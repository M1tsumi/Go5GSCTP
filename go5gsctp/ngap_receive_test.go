package go5gsctp

import (
	"context"
	"testing"
)

func TestReceiveNGAPMessageContextNotConnected(t *testing.T) {
	a := &Association{}
	buf := make([]byte, 16)
	_, _, err := a.ReceiveNGAPMessageContext(context.Background(), buf)
	if err != ErrNotConnected {
		t.Fatalf("expected ErrNotConnected, got %v", err)
	}
}
