# LanTransfer — Technical & Security Review

A critical pass over `docs/requirements.md`, `docs/architecture.md`, and `docs/protocol.md` before implementation starts. Findings are grouped by security issues, non-security technical issues, and proposed nice-to-have features not already tracked in `upgrade-plan.md`.

---

## 1. Security Issues

### 1.1 Path traversal via `..` in transferred filenames — **must-fix, not a nice-to-have**

HomeShare's original receive-side check (`DiskThread::GetReceiveFile` in `DiskThread.cpp`) only rejects incoming filenames containing a drive-letter colon (`:`) or a leading backslash:

```cpp
if (origFilename.empty() || origFilename.find(L':') != std::wstring::npos || origFilename[0] == L'\\') {
    return INVALID_HANDLE_VALUE;
}
```

It never rejects `..` path segments. A malicious or compromised peer can send a `SendFileHeader.name` of `..\..\..\Users\victim\Desktop\evil.exe` and write outside the intended receive directory entirely — the sender-side `TreeWalk` only prevents this for well-behaved senders building a real directory listing; nothing stops a hand-crafted protocol message from claiming any relative path it wants, since the wire format has no path-syntax restriction of its own.

**Fix for the rewrite:** split the incoming relative path on `/` and reject the message outright if any component is empty, `.`, or `..` — not just check for a leading separator or colon. This is stricter than the original and closes the gap completely rather than patching around specific traversal patterns (which is how the original's colon/backslash check ended up incomplete in the first place).

### 1.2 Trust-on-first-use has no out-of-band verification

The entire security model rests on the first-contact accept prompt: "An unknown contact is trying to connect. Add to contact list?" showing only a base64 public key. A user has no realistic way to verify that key belongs to the device they think it does — the prompt is trivially phishable (an attacker just needs the victim to click OK, or to be on the LAN when the victim is expecting a legitimate new device and assumes any prompt is that device).

**Recommendation:** promote the short-authentication-string (SAS) or QR-code pairing idea — currently listed only as a "medium value" stretch feature in `upgrade-plan.md` — to a baseline requirement. Since there's no CA and no prior trust anchor, the first-pairing moment is the *only* place identity can be verified at all; treating it as optional polish undersells how load-bearing it is.

### 1.3 No handshake or transfer idle timeouts

Neither `protocol.md` nor `requirements.md` specifies a timeout for an in-progress handshake or a stalled file transfer. A peer can open a TCP connection and never send `ClientHello`, or send a `SendFileHeader` and then never send data, tying up server-side state (and, without a connection cap, exhausting file descriptors / memory) indefinitely.

**Recommendation:** add explicit timeouts (handshake completion within N seconds; no-progress-within-N-seconds aborts a transfer) and a max-concurrent-connections limit, both as requirements, not implementation details left to chance.

### 1.4 Unauthenticated UDP discovery enables spoofing/reflection nuisance

Discovery requests and responses are unauthenticated by design (real authentication happens at the TCP handshake). This means: (a) an attacker can spoof a discovery request's source address, causing every peer on the LAN to send a `DiscoveryResp` to a spoofed victim address (a mild reflection/amplification pattern), and (b) an attacker can flood fake responses claiming arbitrary pubkeys, cluttering a user's "discovered peers" list with junk entries.

Severity is low precisely because the real trust boundary is the signed TCP handshake, not discovery — a spoofed response just causes a connection attempt that will fail signature verification. Still worth: rate-limiting how often a single source is answered, and capping how many not-yet-added discovered peers are shown in the UI at once.

### 1.5 Identity private key stored unencrypted at rest

`upgrade-plan.md` calls for reusing the existing SQLite schema as-is, which means the long-term Ed25519 private key continues to be stored in plaintext in the database file. Anyone with filesystem access — another user account on a shared machine, malware, a stolen laptop with an unencrypted disk — can lift the key and impersonate the user to every contact who has already trusted that pubkey.

**Recommendation:** wrap the private key using OS-provided credential storage (Windows DPAPI, Linux Secret Service/libsecret) instead of storing it as a plain column, while keeping the rest of the contacts schema unchanged for compatibility.

### 1.6 No disk-space or size ceiling enforcement

Nothing in the current docs caps how large a declared transfer can be, or checks available disk space before accepting one. A malicious peer (or a well-meaning but huge folder) can exhaust the receiver's disk.

**Recommendation:** add a configurable max-transfer-size and a free-space check before writing begins, failing the transfer cleanly rather than filling the disk.

### 1.7 Symlink handling is unspecified for folder sends

Recursive folder walking doesn't yet say what happens when it encounters a symlink. Following a symlink that points outside the folder being sent would leak arbitrary filesystem content the sender didn't intend to share.

**Recommendation:** don't follow symlinks that resolve outside the root folder being sent (or don't follow symlinks at all, as the simplest safe default).

### 1.8 Future Wails GUI: stored-XSS surface

Once the Wails frontend exists, every user-controlled string that reaches the DOM — contact display names, filenames, log lines — must be HTML-escaped before rendering. A stored-XSS in a Wails webview is a more serious bug class than in a normal browser tab, since Wails exposes a Go binding bridge the JS side can call; an unescaped contact name containing a script payload is a realistic path from "cosmetic bug" to "arbitrary Go function invocation." Flagging now so it's a known constraint going into Phase 2 GUI work, not an afterthought.

### 1.9 KDF for session keys is left ambiguous

`docs/protocol.md`'s "Open Questions" section left the exact key-derivation function unresolved ("use BLAKE2b to replicate, or a standard HKDF; either is acceptable"). Leaving this open invites silent implementation drift — if it's ever implemented twice (e.g., a second client), an unspecified KDF is exactly the kind of thing that diverges quietly and breaks interop or, worse, weakens the derived keys. Resolved concretely below (see `protocol.md` edit).

---

## 2. Technical Issues (non-security)

- **No error-propagation/shutdown model.** `architecture.md` describes discovery/transport/transfer as goroutines but doesn't say how they're cancelled or how errors surface to the entrypoint. Recommend standardizing on `context.Context` for cancellation, passed down from `cmd/lantransfer`, so shutdown is a single cancel call rather than ad hoc per-package logic.
- **No fuzz-testing requirement**, despite `internal/protocol` existing specifically to parse untrusted bytes from the network. This is close to an ideal use case for Go's built-in fuzzing (`go test -fuzz`). Recommend adding fuzz targets for every wire-message decoder and for the filename-sanitization function (§1.1) as an explicit testing requirement, not left to "add tests eventually."
- **No schema-versioning/migration mechanism specified** for `internal/store`. HomeShare had `Database::upgradeDb` for exactly this; the port should carry the concept forward explicitly (a `schema_version` table + ordered migration steps) rather than leaving future schema changes undesigned.
- **No protocol version field.** If the wire format ever needs to change post-launch, there's currently no way for two mismatched versions to fail with a clear "incompatible version" error instead of a garbled parse. Added to the handshake in the `protocol.md` edit below.
- **No cleanup story for orphaned partial state.** Stale `.part` files and incomplete timestamped receive-batch directories (left behind by a disconnect mid-transfer) have no defined cleanup path. Recommend a startup sweep (and/or periodic sweep while running) that removes batch directories older than some threshold with no completed files.
- **No CI/testing gate defined for this repo specifically.** `upgrade-plan.md` mentions CI in general terms for the overall migration; this repo's own docs don't yet commit to a concrete gate (e.g., `go build`, `go vet`, `go test ./...` on every push, per the Windows+Linux CI matrix already planned).

---

## 3. Proposed Nice-to-Have Features

Beyond what `upgrade-plan.md` already lists (history, cancel/pause, multi-recipient send, tray, resume, throttling, IPv6, SAS/QR pairing, mobile, auto-update):

- **Delivery receipts** — receiver sends a small ACK after successful checksum verification, so the sender's UI can show "delivered ✓" instead of the outcome being visible only in the receiver's own log.
- **Passphrase-protected identity key** — an optional user-set passphrase wrapping the private key, complementing the OS-credential-storage hardening in §1.5.
- **Send text/clipboard snippets**, not just files — a quick "share this URL/snippet" path without needing to create a temp file first.
- **OS share-sheet integration** — "Send with LanTransfer" from Windows' Share flow and the Linux equivalent, so sending doesn't require opening the app first.
- **Self-diagnostics panel** — a "Test connectivity" button that checks whether the discovery/transport ports are actually reachable, directly surfacing the firewall issues already flagged in `upgrade-plan.md`'s cross-platform section instead of leaving users to guess why discovery silently doesn't work.
- **Search/filter** across the contact list and (future) transfer history.
- **Dark mode / theming** — cheap to add once the Wails web frontend exists.
- **Basic i18n/localization scaffolding** — worth setting up early given cross-platform support broadens the likely audience beyond HomeShare's original.
