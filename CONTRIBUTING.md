# Contributing

Thanks for your interest in contributing to Go5GSCTP.

## Development setup

- Install Go 1.22+
- Run:

```bash
go fmt ./...
go test ./...
go vet ./...
```

## Pull requests

- Keep PRs focused and small.
- Add/adjust tests when changing behavior.
- Run `go test ./...` and `go vet ./...` locally.

## Reporting issues

When opening an issue, please include:

- Go version (`go version`)
- OS/kernel version
- Whether SCTP kernel module is available/loaded
- Reproduction steps and expected vs actual behavior
- Logs and relevant config (redact sensitive details)
