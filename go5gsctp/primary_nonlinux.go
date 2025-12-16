//go:build !linux

package go5gsctp

import (
	"fmt"

	"github.com/ishidawataru/sctp"
)

func (a *Association) SetPrimaryPeerAddr(addr *sctp.SCTPAddr) error {
	return fmt.Errorf("primary path switching is supported only on linux")
}

func (a *Association) SetPrimaryPeerIP(ip string) error {
	return fmt.Errorf("primary path switching is supported only on linux")
}
