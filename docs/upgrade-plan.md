# HomeShare Upgrade Plan — Summary

## Recommendation

**Migrate from C++/Win32 to Go.** The current crypto (X25519, Ed25519, ChaCha20-Poly1305, BLAKE2b) and protocol design are sound and map 1:1 onto Go stdlib/`x/crypto` — the rewrite ports *logic*, it doesn't reinvent it. Go also removes the biggest liabilities of the current codebase: manual memory/buffer handling in network-facing C++, and hard lock-in to Win32 (no Linux support possible today).

**Trade-off accepted:** dropping Windows XP support (Go/modern toolchains require Win10+). Reasonable for a 2026 modernization.

---

## Tech Stack

| Concern | Choice |
|---|---|
| Language | Go |
| GUI | **Wails** (Go backend + OS-provided WebView) |
| Crypto | stdlib `crypto/ed25519`, `crypto/ecdh`, `x/crypto/chacha20poly1305`, `x/crypto/blake2b` |
| Storage | `modernc.org/sqlite` (pure Go) — reuses the existing `HomeShare.db` file with no migration |
| Wire format | Port the existing lightweight custom framing rather than adopting protobuf |

---

## Feature Plan

**Keep (explicitly requested to persist):**
- Tx/Rx measurement — files/bytes done-vs-total, live speed, per contact
- Checksum-verified, staged (`.part`-file) receive with non-destructive collision handling
- Authenticated + encrypted transfer, contact list backed by SQLite

**New (explicitly requested):**
- User-selectable destination folder (persisted setting, with per-transfer override)
- Determinate progress bars (per-file + aggregate), plus Windows taskbar progress

**Proposed additions (prioritized):**
1. High value / low risk: persisted transfer history, pause/cancel individual transfers, multi-recipient drag-and-drop, system tray + notifications
2. Medium value: resume interrupted transfers, bandwidth throttling, IPv6, out-of-band pairing verification (SAS/QR) to strengthen first-contact trust
3. Stretch: mobile companion protocol compatibility, auto-update

---

## Cross-Platform (Windows + Linux)

- **GUI:** Wails works on both; Linux depends on `webkit2gtk` (present on GNOME/KDE-based desktops — flagged as a known gap on minimal WMs).
- **Discovery:** keep the existing per-adapter-IP-bind broadcast design (avoids needing root/`CAP_NET_RAW`). Linux firewalls don't auto-prompt like Windows does — document `ufw`/`firewalld` rules for ports 8890/8891.
- **Filesystem:** always serialize relative paths with forward slashes on the wire; sanitize filenames against Windows' stricter rules regardless of sender/receiver OS; config/data paths follow `%APPDATA%` (Windows) vs XDG (`~/.config/homeshare`) on Linux.
- **Tray/autostart/notifications:** implement per-OS (registry `Run` key + `Shell_NotifyIcon` on Windows; `~/.config/autostart/*.desktop` + D-Bus notifications on Linux), but treat as best-effort on Linux since tray support varies by desktop environment (e.g., GNOME needs an extension).
- **Testing:** add a cross-OS interop test (Windows instance ↔ Linux instance discovering and transferring files with mixed-case/special-char filenames) to the release checklist.

---

## Packaging — Single Binary, No Installer

| Platform | Artifact |
|---|---|
| Windows | `HomeShare.exe` — single statically-linked binary, assets embedded via `go:embed` |
| Linux | `HomeShare.AppImage` — single self-mounting executable |

No installer, no `.deb`/`.rpm`, no companion asset folder — matches today's "download and run" model. OS-provided WebView (WebView2 / webkit2gtk) is assumed present, the same category of assumption the current app already makes about Win32 shell DLLs. CI builds natively per-OS (`windows-latest` + `ubuntu-latest` matrix) rather than cross-compiling, since Wails needs cgo on Linux.

---

## Roadmap

1. **Phase 0:** Protocol port spike, validate crypto handshake in Go
2. **Phase 1:** Core (discovery, handshake, transfer) as headless Go, tested on both OSes from day one
3. **Phase 2:** Wails GUI, feature parity with current app, on Windows *and* Linux
4. **Phase 3:** Requested features — destination folder picker, progress bars, Tx/Rx panel
5. **Phase 4:** Prioritized extras — history/cancel first, then tray/notifications, then resume/throttling/pairing
6. **Phase 5:** Finalize single-binary packaging (exe + AppImage), CI, docs

---

## Key Risks

| Risk | Mitigation |
|---|---|
| Rewrite regresses a subtle security property (nonce/transcript handling) | Port handshake against the existing C++ as reference; explicit replay/tamper/wrong-pubkey tests before UI work |
| Missing WebView2/webkit2gtk on a locked-down or minimal system | Fail fast with a clear named-dependency error, not a silent crash |
| Path-separator/filename bugs break cross-OS transfers | Unit tests + real Windows↔Linux interop test per release |
| Linux tray/autostart inconsistency across desktop environments | Scope as best-effort; app fully usable without it |
| Scope creep from the extras backlog | Only Phase 3 items are committed scope; everything in Phase 4 is sequenced and optional |
