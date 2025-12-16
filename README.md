# Go5GSCTP
Go5GSCTP is a high-performance, modern Go library for the Stream Control Transmission Protocol (SCTP), optimized for 5G networks and IMS.

## Status

This repository currently provides:

- **Core library**: `go5gsctp` package for creating SCTP associations and sending/receiving NGAP payloads.
- **Example CLI**: `cmd/n2-sim` to simulate an N2-like NGAP-over-SCTP exchange.

SCTP sockets are implemented for Linux.

## License

This project is licensed under **GPLv3** (see `LICENSE`).

If you plan to use this in a commercial product, review GPLv3 obligations with your legal/compliance team.

## Support and stability

- The API is evolving.
- SCTP behavior depends on kernel support and configuration.
- Issues and PRs are welcome, but there is no guaranteed support SLA.

## Governance

- Contribution guidelines: `CONTRIBUTING.md`
- Security reporting: `SECURITY.md`

## Install

```bash
go get github.com/M1tsumi/Go5GSCTP@latest
```

## Package layout

```text
go5gsctp/        Library package
cmd/n2-sim/      Example server/client CLI
```

## Quickstart (CLI)

### Server

```bash
go run ./cmd/n2-sim -mode server -ip 127.0.0.1 -port 38412
```

### Client

```bash
go run ./cmd/n2-sim -mode client -ip 127.0.0.1 -port 38412
```

## Quickstart (JSON config)

`cmd/n2-sim` supports a JSON config file via `-config`.

```bash
go run ./cmd/n2-sim -config ./cfg.json
```

You can also use the checked-in examples:

```bash
go run ./cmd/n2-sim -config ./examples/n2-server.json
```

```bash
go run ./cmd/n2-sim -config ./examples/n2-client.json
```

Example `cfg.json`:

```json
{
  "mode": "client",
  "network": "sctp",
  "remote_addrs": ["127.0.0.1"],
  "port": 38412,
  "num_ostreams": 10,
  "num_istreams": 10,
  "ngap_ppid": 60,
  "partial_reliability": {"enabled": false, "ttl": "0s"}
}
```

### Config schema (high level)

- **mode**: `"server"` or `"client"`
- **network**: usually `"sctp"`
- **local_addrs**: list of local IPs to bind (server or client)
- **remote_addrs**: list of remote IPs to connect to (client)
- **port**: SCTP port
- **num_ostreams / num_istreams**: SCTP stream counts
- **ngap_ppid**: PPID used when sending NGAP (default commonly used is `60`)
- **partial_reliability.enabled**: enable PR-related TTL field
- **partial_reliability.ttl**: duration string like `"250ms"`, `"2s"` (or numeric nanoseconds)

## Library usage

Create a client association and send an NGAP payload:

```go
cfg := go5gsctp.AssociationConfig{
  Mode:        go5gsctp.ModeClient,
  Network:     "sctp",
  RemoteAddrs: []string{"127.0.0.1"},
  Port:        38412,
}

assoc, err := go5gsctp.NewAssociation(cfg)
if err != nil {
  // handle
}
defer assoc.Close()

_ = assoc.SendNGAPMessage([]byte("hello"), 0)
```

Send with explicit options (unordered + TTL override):

```go
ttl := 500 * time.Millisecond
stream := uint16(0)

_ = assoc.SendNGAPMessageWithOptions([]byte("hello"), go5gsctp.SendOptions{
  Stream:    &stream,
  TTL:       &ttl,
  Unordered: true,
})
```

## Development

```bash
go fmt ./...
go test ./...
```
