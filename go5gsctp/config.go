package go5gsctp

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Duration time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error {
	if len(b) == 0 {
		*d = 0
		return nil
	}
	if string(b) == "null" {
		*d = 0
		return nil
	}
	if len(b) >= 2 && b[0] == '"' && b[len(b)-1] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s == "" {
			*d = 0
			return nil
		}
		v, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		*d = Duration(v)
		return nil
	}
	var ns int64
	if err := json.Unmarshal(b, &ns); err != nil {
		return err
	}
	*d = Duration(time.Duration(ns))
	return nil
}

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

func (d Duration) String() string {
	return time.Duration(d).String()
}

func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

type Mode string

const (
	ModeClient Mode = "client"
	ModeServer Mode = "server"
)

type PartialReliability struct {
	Enabled bool     `json:"enabled"`
	TTL     Duration `json:"ttl"`
}

type AssociationConfig struct {
	Mode        Mode     `json:"mode"`
	Network     string   `json:"network"`
	LocalAddrs  []string `json:"local_addrs"`
	RemoteAddrs []string `json:"remote_addrs"`
	Port        int      `json:"port"`

	NumOStreams int `json:"num_ostreams"`
	NumIStreams int `json:"num_istreams"`

	NGAPPpid uint32             `json:"ngap_ppid"`
	PR       PartialReliability `json:"partial_reliability"`
}

func (c *AssociationConfig) Validate() error {
	if c.Network == "" {
		c.Network = "sctp"
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.Port)
	}
	if c.Mode != ModeClient && c.Mode != ModeServer {
		return fmt.Errorf("invalid mode: %q", c.Mode)
	}
	if c.Mode == ModeClient && len(c.RemoteAddrs) == 0 {
		return fmt.Errorf("client mode requires remote_addrs")
	}
	if c.NumOStreams < 0 || c.NumIStreams < 0 {
		return fmt.Errorf("num streams must be >= 0")
	}
	return nil
}

func ReadAssociationConfigJSON(path string) (*AssociationConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &AssociationConfig{}
	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func parseIPAddrs(addrs []string) ([]net.IPAddr, error) {
	out := make([]net.IPAddr, 0, len(addrs))
	for _, a := range addrs {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		ip := net.ParseIP(a)
		if ip == nil {
			return nil, fmt.Errorf("invalid IP: %q", a)
		}
		out = append(out, net.IPAddr{IP: ip})
	}
	return out, nil
}
