# Contributing to LanTransfer

## Prerequisites

| Tool | Needed for |
|---|---|
| Go 1.23+ | everything |
| Wails CLI + Node.js/npm | only once GUI (`frontend/`) work begins — not required for the headless core |

## Building & Testing

```sh
go build ./...
go vet ./...
go test ./...
```

All three must pass before opening a PR — this is also what CI enforces (`.github/workflows/ci.yml`), on both a Windows and a Linux runner.

## Where Things Go

See [docs/architecture.md](docs/architecture.md) for the package layout and the mapping from the original HomeShare (C++) files to LanTransfer's Go packages. In short: protocol/wire types in `internal/protocol`, discovery in `internal/discovery`, connection/handshake/encryption in `internal/transport`, file I/O and transfer queues in `internal/transfer`, persistence in `internal/store`, logging in `internal/logging`.

Before implementing a use case, check [docs/requirements.md](docs/requirements.md) — it's the acceptance checklist this project is building toward, including security-hardening items that go beyond what the original HomeShare did (see [docs/technical-and-security-review.md](docs/technical-and-security-review.md) for why).

## Protocol Changes

The wire format is specified in [docs/protocol.md](docs/protocol.md). If a change affects message framing, the handshake, or key derivation, update that doc in the same PR — it's the source of truth an implementation is checked against, not the other way around. Bump `protocolVersion` in the handshake for any wire-incompatible change.

## Security-Sensitive Changes

Anything touching `internal/transport` (handshake/crypto), `internal/transfer`'s filename handling, or `internal/store`'s key storage should be reviewed against [docs/technical-and-security-review.md](docs/technical-and-security-review.md) before merging. Found an actual vulnerability rather than a design question? See [SECURITY.md](SECURITY.md) instead of opening a public PR/issue about it.

## Commit / PR Conventions

- Keep commits focused; explain *why* in the message, not just *what* changed
- Update [CHANGELOG.md](CHANGELOG.md)'s `[Unreleased]` section for user-facing changes
- No fixed style guide beyond `gofmt`/`go vet` passing — run `gofmt -l .` and fix anything it flags before committing
