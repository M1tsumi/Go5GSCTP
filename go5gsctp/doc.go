// Package go5gsctp provides a pragmatic SCTP association wrapper focused on 5G/IMS signaling use-cases.
//
// Goals:
//   - Provide a small, stable API for setting up SCTP associations (including multi-homing address lists).
//   - Provide NGAP convenience helpers (NGAP payloads over SCTP, with PPID and stream selection).
//   - Offer simple failover behavior suitable for lab simulations and higher-level orchestration.
//
// Notes:
//   - SCTP socket operations are currently implemented for Linux.
//   - NGAP encoding/decoding is intentionally out-of-scope: this library transports opaque NGAP payload bytes.
package go5gsctp
