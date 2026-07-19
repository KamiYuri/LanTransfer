# LanTransfer — Requirements

Concrete functional and non-functional requirements for the rewrite, derived from [usecases-report.md](usecases-report.md) (what HomeShare does today) and [upgrade-plan.md](upgrade-plan.md) (what changes). Each item is checked off as it's implemented — this doc is the acceptance checklist for the port, not aspirational design.

## Functional Requirements

### Peer discovery
- [ ] Broadcast a discovery request over UDP on every active network interface
- [ ] Respond to discovery requests from other peers with pubkey + IP + port
- [ ] Prefer the lowest-metric (typically wired) interface when a peer is reachable over more than one
- [ ] Re-scan automatically on network interface/address change
- [ ] Ignore/drop malformed or unrecognized discovery packets without crashing

### Secure connection
- [ ] X25519 ephemeral key exchange to derive per-session encryption keys
- [ ] Ed25519 signature-based mutual identity proof over a running transcript hash
- [ ] ChaCha20-Poly1305 AEAD encryption of all post-handshake traffic, nonce incrementing per direction
- [ ] Client verifies the server's long-term pubkey matches the expected contact before completing
- [ ] Reject/close on any malformed handshake message, signature failure, or out-of-sequence message (fail-closed, no unencrypted fallback)
- [ ] Prompt for explicit user approval before accepting a connection from an unknown pubkey

### Contact management
- [ ] Persist contacts (pubkey, display name, last-known host) locally
- [ ] Persist the local identity keypair, generated once on first run
- [ ] Distinguish known contacts from session-only discovered peers in the UI
- [ ] Support renaming a known contact

### Sending files/folders
- [ ] Send one or more individually-selected files
- [ ] Send a folder recursively, preserving relative sub-paths
- [ ] Support drag-and-drop send
- [ ] Enforce a single common root when sending multiple items together
- [ ] Chunk file data during send (avoid loading whole files into memory)
- [ ] Apply backpressure so an in-progress send doesn't unboundedly buffer data when the network is slower than disk read

### Receiving files
- [ ] Write incoming file data to a staging location first; only place the final file once fully verified
- [ ] Verify received byte count and checksum (BLAKE2b, matching the original) before finalizing a file
- [ ] Never overwrite an existing file of the same name on successful receive — leave the completed data in staging and surface an error instead
- [ ] Reject any relative-path component equal to `.`, `..`, or empty before joining an incoming filename to the receive directory — not merely a leading-separator/colon check (HomeShare's original check missed `..` segments entirely; see [technical-and-security-review.md](technical-and-security-review.md) §1.1)
- [ ] Let the user choose the destination folder (**new** — HomeShare hardcodes Desktop)

### Progress & measurement
- [ ] Track files-done/total and bytes-done/total per contact, per direction (send/receive) — **carried forward, must not regress**
- [ ] Compute and display instantaneous transfer speed
- [ ] Show a determinate progress bar per active transfer (**new**)
- [ ] Reflect progress in the OS taskbar/dock where supported (**new**, stretch)

### Cross-platform
- [ ] Discovery, handshake, and transfer work identically on Windows and Linux
- [ ] File paths sent on the wire use a normalized separator regardless of sender/receiver OS
- [ ] Outgoing filenames are sanitized against the stricter (Windows) filename rules regardless of platform
- [ ] Config/data storage location follows platform convention (`%APPDATA%` on Windows, XDG on Linux)

## Non-Functional Requirements

- [ ] **Single-binary distribution**: one file per platform (`.exe` on Windows, AppImage on Linux), no installer, no companion asset folder
- [ ] **No install step for the core**: only Go is required to build/run the headless core; Wails/Node are only needed once GUI work begins
- [ ] **Existing data compatibility**: able to open an existing HomeShare `.db` file without a migration step
- [ ] **Fail-safe error handling**: malformed network input, oversized messages, and unexpected disconnects are logged and handled without crashing the process
- [ ] **Leveled logging** surfaced to the user, with a distinct fatal path for unrecoverable startup errors

## Security Hardening (added after review — see [technical-and-security-review.md](technical-and-security-review.md))

- [ ] Out-of-band pairing verification (short authentication string or QR) on first contact — **promoted from stretch to baseline**: pubkey-only accept prompts are the entire trust anchor of the protocol and are phishable as-is
- [ ] Handshake completion timeout and per-connection idle/no-progress timeout for stalled transfers, plus a max-concurrent-connections cap
- [ ] Identity private key wrapped with OS credential storage (Windows DPAPI / Linux Secret Service) rather than stored as plaintext in the SQLite DB
- [ ] Configurable max-transfer-size and a free-space check before accepting a transfer
- [ ] Recursive folder send does not follow symlinks that resolve outside the folder's root
- [ ] Rate limit on responding to discovery requests from the same source; cap on the number of not-yet-added discovered peers shown in the UI
- [ ] All user-controlled strings (contact names, filenames, log lines) are escaped before rendering in the future Wails webview

## Technical Foundations (added after review — see [technical-and-security-review.md](technical-and-security-review.md))

- [ ] `context.Context`-based cancellation/shutdown across discovery, transport, and transfer goroutines
- [ ] Fuzz tests (`go test -fuzz`) for every wire-message decoder in `internal/protocol` and for the filename-sanitization function
- [ ] Explicit `schema_version` + migration mechanism in `internal/store` (successor to HomeShare's `upgradeDb`)
- [ ] Explicit protocol version field in the handshake (see `protocol.md`)
- [ ] Startup/periodic sweep for orphaned `.part` files and incomplete receive-batch directories
- [ ] CI runs `go build ./...`, `go vet ./...`, and `go test ./...` on both the Windows and Linux runners for every push

## Explicitly Out of Scope (for now)

Tracked in [upgrade-plan.md](upgrade-plan.md) as proposed/prioritized extras, not required for an initial working rewrite: transfer history persistence, pause/cancel of in-flight transfers, resume of interrupted transfers, bandwidth throttling, IPv6, system tray/autostart, mobile companion support.
