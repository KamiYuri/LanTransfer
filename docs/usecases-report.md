# HomeShare — Use Case Report

## Overview

HomeShare is a native Windows desktop application (C++17, raw Win32 API — no MFC/WinForms/WPF/Electron) that lets two computers on the same home LAN discover each other and copy files directly between them, encrypted and authenticated, without any internet connection or central server. It targets Windows XP SP3 through Windows 10 (32/64-bit).

Third-party code is vendored under `lib/`: **libsodium** (crypto), **fmt** (string formatting), **sqlite3** (local storage).

Architecture is one UI thread plus three background worker threads, all communicating via callbacks marshalled through a Win32 message loop (`MessageThread` base class):

| Component | File(s) | Responsibility |
|---|---|---|
| `RootWindow` | [HomeShare.cpp](../HomeShare.cpp) | Main window, contact list view, log view, menus, drag-and-drop, file/folder pickers |
| `DiscoveryThread` | [DiscoveryThread.cpp](../DiscoveryThread.cpp) / [.h](../DiscoveryThread.h) | UDP broadcast peer discovery |
| `SocketThread` | [SocketThread.cpp](../SocketThread.cpp) / [.h](../SocketThread.h) | TCP connections, handshake/authentication, encryption |
| `DiskThread` | [DiskThread.cpp](../DiskThread.cpp) / [.h](../DiskThread.h) | Reading/writing files, transfer queues, progress stats |
| `Database` | [Database.h](../Database.h) | SQLite-backed contact list and local identity keypair |
| `Logger` | [Logger.h](../Logger.h) | Leveled logging (Fatal/Error/Warning/Info/Debug) surfaced in the UI |

---

## Use Case 1: Discovering Other Computers on the LAN

**Flow:** On startup (and whenever the user picks *Discover* from the menu), `DiscoveryThread::StartDiscovery` broadcasts a small UDP packet tagged with a magic number to port **8891** on every active network interface. Peers that receive a request packet reply directly to the sender with their public key, IP, and TCP port (8890). After a 500ms collection window, results are delivered to the UI as the current contact list.

**Interface handling** (`DiscoveryThread::CreateSockets`):
- Enumerates adapters via `GetAdaptersAddresses`, skipping any that are not `IfOperStatusUp`.
- Groups addresses by subnet (network address + prefix length) and keeps only the lowest-metric interface per subnet — this is how a direct Ethernet cable connection is preferred over Wi-Fi when both reach the same peer.
- Re-scans automatically when the OS reports an address list change (`FD_ADDRESS_LIST_CHANGE`), e.g. plugging in a cable or connecting to a new Wi-Fi network.

**Windows XP compatibility quirk:** on XP, `IP_ADAPTER_ADDRESSES::FirstPrefix` is sometimes `NULL` (the prefix-list API is Vista+). The code detects this and falls back to treating the adapter's unicast address as its own address with `prefixLen = 0`, which means no interfaces get incorrectly filtered out — just less optimal de-duplication. (Introduced in commit `2cf3a93`, "Fix bug on XP".)

**Malformed input handling:** discovery packets shorter than 4 bytes or with an unrecognized magic number are logged at debug level and dropped; nothing further is parsed from them.

---

## Use Case 2: Establishing a Secure Connection

**Flow:** Connecting to a discovered or previously-known contact opens a plain TCP socket to port 8890, then runs a custom mutual-authentication handshake modeled on TLS 1.3's design, implemented in `SocketThread`:

1. **ClientHello** — client generates an ephemeral X25519 keypair (`crypto_kx_keypair`) and a random nonce, sends its public share.
2. **ServerHelloFinished** — server generates its own ephemeral keypair, derives session keys via `crypto_kx_server_session_keys`, then sends back its share plus an **encrypted, Ed25519-signed** message proving its long-term public key over a running transcript hash (BLAKE2b via `GenericHash`).
3. **ClientFinished** — client derives session keys via `crypto_kx_client_session_keys`, verifies the server's signature and that the server's long-term pubkey matches the *expected* contact (prevents connecting to an impostor), then sends its own signed proof of identity.
4. Server verifies the client's signature and calls back into the UI layer (`isKnownContact_`) to check whether the connecting pubkey is a known contact.

**All traffic after the handshake** is encrypted with ChaCha20-Poly1305 IETF AEAD, using a nonce that increments after every message in each direction — so replay or reordering causes decryption to fail (message dropped, connection closed) rather than being silently accepted.

**Unknown incoming connections:** if a peer connects whose public key isn't in the local contact database, the server shows a blocking `MessageBox`: *"An unknown contact is trying to connect. Add this contact to contact list?"* Only on explicit user approval is the connection accepted and the contact persisted; otherwise the socket is closed.

**Fail-closed error handling:** any handshake message that's the wrong size, fails to deserialize, fails signature verification, or arrives out of the expected state sequence immediately closes the socket — there's no fallback to an unauthenticated/unencrypted mode.

---

## Use Case 3: Managing Contacts

Contacts are persisted in a local SQLite database (path defaults to `%APPDATA%\HomeShare.db`, or can be overridden via a command-line argument), alongside the app's own long-term identity keypair generated on first run.

- **Known contacts** (from the DB) always appear in the list, merged with live discovery/connection data.
- **Unknown discovered peers** appear too, but only for the current session, and are visually distinguished (red text) until added.
- The contact list list-view color-codes rows live: green background = connected; red text = unknown/not-yet-added; dark green text = known contact with a reachable host.
- Right-click context menu: **Connect**, **Disconnect**, **Send File(s)**, **Send Folder**, and either **Add to contacts** (for unknown peers) or **Properties** (rename a known contact) — each item is enabled/disabled based on current connection state.

---

## Use Case 4: Sending Files and Folders

Three entry points all funnel into `DiskThread::Enqueue`:

1. **Send File(s)** menu item — Win32 `GetOpenFileName` with `OFN_ALLOWMULTISELECT`, supporting single or multiple file selection from one directory.
2. **Send Folder** menu item — uses the modern Vista+ folder picker (`IFileOpenDialog` via `VistaSelectFolder`) when available, falling back to the legacy `SHBrowseForFolder` dialog on older Windows versions (e.g. XP). The selected folder is walked **recursively** (`RootWindow::TreeWalk`), preserving relative sub-paths, and skipping `.`/`..` entries.
3. **Drag-and-drop** — `WM_DROPFILES` is only accepted while *exactly one* contact is connected (`DragAcceptFiles` is toggled dynamically as connections change, and drop is rejected with a logged error otherwise). Dropping a single folder makes it its own root; dropping multiple items requires them to share a common parent directory, enforced by `TreeWalk`.

**Wire behavior:** for a batch of files, a `SendFileListHeader` (count + total size) is sent first so the receiver can show accurate totals immediately, then each file is sent as a header (relative name + size), followed by data chunked at 64KB, followed by a trailer carrying a BLAKE2b checksum of the whole file.

**Backpressure:** each contact has a per-connection send queue that can be *uncorked* (actively sending), *corked* (TCP write would block, waiting for socket buffer to drain), or *paused*. A high/low watermark (100/10 queued buffers) throttles how fast `DiskThread` reads from disk relative to how fast the network can absorb it, so sending a huge folder doesn't unboundedly buffer file data in memory.

---

## Use Case 5: Receiving Files and Tracking Progress

**Directory placement:** received files land on the Desktop by default (`GetDesktopPath`, from `CSIDL_DESKTOPDIRECTORY`). For a multi-file/folder transfer, `DiskThread::makeReceiveDir` creates a timestamped subfolder (e.g. `2026-07-19 14-32-05`), retrying with a `-1`, `-2`, … suffix if a folder with that name already exists (up to 20 attempts).

**Write safety:**
- Each incoming file is first written to a `<name>.part` file (created with `FILE_FLAG_DELETE_ON_CLOSE`, so an aborted transfer cleans itself up automatically).
- On successful completion, the received byte count and BLAKE2b checksum are compared against the sender's trailer; only if both match is the `.part` file moved to its final name via `MoveFile` — which **does not overwrite an existing file of that name**, so a naming collision leaves the completed data safely in the `.part` file rather than clobbering something already there, and is logged as an error to the user.
- If the size or checksum don't match, the corruption is logged and the `.part` file is left in place rather than deleted, rather than silently accepting bad data.

**Path-traversal protection** (`DiskThread::GetReceiveFile`): incoming relative filenames containing a drive-letter colon (`:`) or a leading backslash are rejected outright — a malicious/buggy peer cannot make the receiver write outside the intended receive directory.

**Progress reporting:** both send and receive sides maintain running totals (files done/total, bytes done/total) and derive an instantaneous transfer speed from the delta between consecutive updates. Updates are throttled to at most once per 500ms to avoid flooding the UI thread, and rendered live in the contact list view's Tx/Rx Files/Bytes/Speed columns.

---

## Cross-Cutting Concerns

- **Logging:** a leveled logger (Fatal/Error/Warning/Info/Debug) writes to an on-screen list view with color-coded icons; double-clicking a log row copies its message to the clipboard. A `Fatal` log immediately shows a blocking error dialog and terminates the process — used only for unrecoverable startup failures (e.g. libsodium failing to initialize).
- **Protocol robustness:** message length is validated against a hard cap (`MAX_MESSAGE_SIZE` = 100,000 bytes) before allocating a receive buffer, and partial reads of both the 4-byte length prefix and the message body are handled by resuming across multiple socket-readable events rather than assuming a full message arrives in one `recv()` call.
- **About/versioning:** a simple static About dialog shows the current version string (`HOMESHARE_VERSION_STRING`, currently `v0.3`) — a lightweight recent addition with no other use-case interaction.

---

## Summary Table

| Use Case | Key Entry Point | Key Implementation |
|---|---|---|
| Peer discovery | `DiscoveryThread::StartDiscovery` | UDP broadcast, port 8891, per-interface metric preference |
| Secure connect | `SocketThread::Connect` | X25519 + Ed25519 + ChaCha20-Poly1305 handshake |
| Unknown-contact prompt | `SocketThreadApi::setIsKnownContact` | Blocking confirmation `MessageBox` |
| Contact persistence | `Database` (sqlite) | Contacts table + identity keypair, schema upgrades |
| Send file(s) | `RootWindow::SelectAndSendFile` | `GetOpenFileName` (multi-select) → `DiskThread::Enqueue` |
| Send folder | `RootWindow::SelectAndSendDirectory` + `TreeWalk` | Recursive walk, relative paths preserved |
| Drag & drop | `RootWindow::HandleDroppedFiles` | Single-connected-peer restriction, common-root enforcement |
| File streaming | `DiskThread::DoWriteLoopImpl` | 64KB chunks, per-contact cork/uncork backpressure |
| Receive & verify | `DiskThread::OnMessageReceived` | `.part` staging, size+BLAKE2b check, non-overwriting move |
| Progress UI | `ProgressUpdate` / `MaybeSendProgressUpdate` | Throttled (500ms) live Tx/Rx stats |
