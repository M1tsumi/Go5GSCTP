//go:build !linux

package go5gsctp

import (
	"fmt"

	"github.com/ishidawataru/sctp"
)

func (a *Association) listen() (*sctp.SCTPListener, error) {
	return nil, fmt.Errorf("sctp listen is supported only on linux")
}

func (a *Association) connect() error {
	return fmt.Errorf("sctp dial is supported only on linux")
}
