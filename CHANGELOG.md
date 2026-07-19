# Changelog

All notable changes to this project are documented here. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); this project doesn't yet follow strict semantic versioning since it hasn't reached a first working release.

## [Unreleased]

### Added
- Initial project scaffold: Go module, `cmd/lantransfer` entrypoint, and stub packages for `internal/{protocol,discovery,transport,transfer,store,logging}`
- Planning and design docs: use-case analysis of the HomeShare predecessor, the Go migration plan, requirements checklist, architecture/package mapping, wire protocol specification, and a technical & security review
- Project hygiene: `LICENSE` (MIT), `SECURITY.md`, `CONTRIBUTING.md`, CI workflow

No transfer functionality (discovery, handshake, file transfer) is implemented yet — see [docs/requirements.md](docs/requirements.md) for the acceptance checklist this project is building toward.

[Unreleased]: https://github.com/kamiyuri/lantransfer/compare/main...HEAD
