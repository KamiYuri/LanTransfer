# Security Policy

LanTransfer handles encryption, authentication, and untrusted network input by design (see [docs/protocol.md](docs/protocol.md) and [docs/technical-and-security-review.md](docs/technical-and-security-review.md)), so vulnerability reports are taken seriously even at this early, pre-release stage.

## Reporting a Vulnerability

**Do not open a public GitHub issue for a security vulnerability.**

Please report it privately via [GitHub Security Advisories](https://github.com/kamiyuri/lantransfer/security/advisories/new) for this repository. This creates a private discussion with maintainers until a fix is ready.

Include, if possible:
- A description of the vulnerability and its potential impact
- Steps to reproduce, or a minimal proof of concept
- Which component is affected (discovery, handshake/transport, transfer, storage, or the future GUI)

## Scope

Currently in scope: the wire protocol and its implementation (`internal/protocol`, `internal/transport`, `internal/discovery`, `internal/transfer`), local data storage (`internal/store`), and — once implemented — the Wails-based GUI. Known, already-tracked hardening gaps are listed in [docs/technical-and-security-review.md](docs/technical-and-security-review.md) and the "Security Hardening" checklist in [docs/requirements.md](docs/requirements.md); reporting one of those isn't necessary, but a report on how one is exploitable in practice still is.

## Response

This is a young, small project — there's no formal SLA yet. A reporter can expect an acknowledgment and an honest assessment of severity and timeline once triaged.
