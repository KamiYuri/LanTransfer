# Changelog

All notable changes to this project are documented here. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); this project doesn't yet follow strict semantic versioning since it hasn't reached a first working release.

## [Unreleased]

### Added
- Initial project scaffold: Go module, `cmd/lantransfer` entrypoint, and stub packages for `internal/{protocol,discovery,transport,transfer,store,logging}`
- Planning and design docs: use-case analysis of the HomeShare predecessor, the Go migration plan, requirements checklist, architecture/package mapping, wire protocol specification, and a technical & security review
- Project hygiene: `LICENSE` (MIT), `SECURITY.md`, `CONTRIBUTING.md`, CI workflow
- `internal/protocol`: wire message types and framing per [docs/protocol.md](docs/protocol.md) — TCP length-prefix framing, discovery request/response, the 3-message handshake (`ClientHello`/`ServerHelloFinished`/`ClientFinished`/`SignatureMessage`), and file-transfer messages (`SendFileListHeader`/`SendFileHeader`/`SendFileTrailer`). Covered by round-trip unit tests and fuzz tests for every decoder (no crashers found after ~7M executions per target)

No use case is wired up end-to-end yet — this only makes the wire-format layer real. Discovery (`internal/discovery`), the actual crypto handshake (`internal/transport`), and file I/O (`internal/transfer`) are next; see [docs/requirements.md](docs/requirements.md) for the acceptance checklist this project is building toward.

[Unreleased]: https://github.com/kamiyuri/lantransfer/compare/main...HEAD
