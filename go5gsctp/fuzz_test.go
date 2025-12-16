package go5gsctp

import (
	"encoding/json"
	"testing"
	"time"
)

func FuzzReadAssociationConfigJSON(f *testing.F) {
	f.Add([]byte(`{"mode":"client","remote_addrs":["127.0.0.1"],"port":38412}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		cfg := &AssociationConfig{}
		if err := json.Unmarshal(b, cfg); err != nil {
			return
		}
		_ = cfg.Validate()
	})
}

func FuzzBuildSndRcvInfo(f *testing.F) {
	f.Add(uint32(60), uint32(0), uint16(0), int64(0), false)
	f.Fuzz(func(t *testing.T, basePPID uint32, overridePPID uint32, stream uint16, ttlMillis int64, unordered bool) {
		cfg := AssociationConfig{NGAPPpid: basePPID}
		var ppidPtr *uint32
		if overridePPID != 0 {
			ppidPtr = &overridePPID
		}
		var streamPtr *uint16
		streamPtr = &stream
		var ttlPtr *time.Duration
		if ttlMillis > 0 {
			d := time.Duration(ttlMillis) * time.Millisecond
			ttlPtr = &d
		}
		_ = buildSndRcvInfo(cfg, SendOptions{PPID: ppidPtr, Stream: streamPtr, TTL: ttlPtr, Unordered: unordered})
	})
}
