# LanTransfer

LanTransfer copies files directly between computers on the same local network — encrypted, authenticated, and without any internet connection or central server. It's a from-scratch Go rewrite of [HomeShare](https://github.com/alandau/HomeShare), a C++/Win32 app with the same goal; LanTransfer keeps HomeShare's discovery mechanism and cryptographic design while adding cross-platform (Windows + Linux) support and a modern UI.

**Status: early scaffold.** The module, package layout, and docs are in place; discovery, transport, transfer, and storage logic have not been implemented yet (see [docs/architecture.md](docs/architecture.md) for the current package breakdown and [docs/requirements.md](docs/requirements.md) for what's done vs. outstanding).

## Prerequisites

| Tool | Needed for | Status on this machine |
|---|---|---|
| Go 1.23+ | Everything | required now |
| Wails CLI | GUI (Phase 2+) | not needed yet |
| Node.js + npm | GUI frontend build (Phase 2+) | not needed yet |

The headless core (discovery/transport/transfer/storage) only needs Go. Wails and Node/npm become required once GUI work starts — install them then, not before.

## Building & Running

```sh
go build ./...
go run ./cmd/lantransfer
```

## Documentation

- [docs/usecases-report.md](docs/usecases-report.md) — how the original HomeShare handles its core use cases (discovery, secure connection, contacts, sending, receiving)
- [docs/upgrade-plan.md](docs/upgrade-plan.md) — the migration plan: why Go, feature scope, cross-platform design, packaging
- [docs/requirements.md](docs/requirements.md) — concrete functional/non-functional requirements checklist for this rewrite
- [docs/architecture.md](docs/architecture.md) — package layout and the mapping from HomeShare's C++ files to LanTransfer's Go packages
- [docs/protocol.md](docs/protocol.md) — wire format and handshake specification
- [docs/technical-and-security-review.md](docs/technical-and-security-review.md) — technical/security review and proposed nice-to-have features

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for build/test instructions and conventions. Found a security issue? See [SECURITY.md](SECURITY.md) instead of opening a public issue.

## License

MIT
