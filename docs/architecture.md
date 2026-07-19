# LanTransfer — Architecture

## Package Layout

```
cmd/lantransfer/     entrypoint (main.go) — wires everything together, eventually starts the GUI
internal/protocol/   wire message types & framing
internal/discovery/  UDP broadcast peer discovery
internal/transport/  TCP connections, handshake/authentication, encryption
internal/transfer/   file read/write queues, send/receive state machine, progress tracking
internal/store/      SQLite-backed contacts + identity keypair
internal/logging/    leveled logger interface
```

All packages are currently stubs (a package-doc comment only) — this lays out where implementation work lands as each piece is ported, without a name/layout decision needed later.

A `frontend/` directory and Wails-specific wiring in `cmd/lantransfer/` will be added starting Phase 2 (GUI), once Wails and Node/npm are installed — see [upgrade-plan.md](upgrade-plan.md)'s roadmap.

## Mapping from HomeShare (C++) to LanTransfer (Go)

| HomeShare file | LanTransfer package | Responsibility |
|---|---|---|
| `HomeShare.cpp` (`RootWindow`) | `cmd/lantransfer/` + future `frontend/` | Main window/UI, menus, drag-and-drop, file/folder pickers — becomes the Wails app + web frontend instead of a Win32 `RootWindow` |
| `DiscoveryThread.cpp/h` | `internal/discovery` | UDP broadcast discovery, per-interface metric preference |
| `SocketThread.cpp/h` | `internal/transport` | TCP connection lifecycle, handshake, encryption |
| `proto/auth.h`, `proto/discovery.h`, `proto/file.h`, `proto/Serializer.h` | `internal/protocol` | Wire message definitions and (de)serialization |
| `DiskThread.cpp/h` | `internal/transfer` | File I/O, send/receive queues, checksums, progress stats |
| `Database.h/cpp` | `internal/store` | Contacts + identity keypair persistence (SQLite) |
| `Logger.h` | `internal/logging` | Leveled logging |

## Threading / Concurrency Model

HomeShare uses one UI thread plus three Win32-message-pump worker threads (`DiscoveryThread`, `SocketThread`, `DiskThread`), communicating via callbacks marshalled through `PostMessage`. LanTransfer replaces this with goroutines and channels:

- `internal/discovery`, `internal/transport`, and `internal/transfer` each run as their own goroutine(s) internally, communicating results back via channels or callback functions — no message-pump plumbing needed.
- The entrypoint (and later, the Wails-bound Go struct) owns wiring these together, analogous to how `RootWindow::OnCreate` wires up `socketThread_`, `diskThread_`, and `discoveryThread_` today.

## Data Compatibility

`internal/store` is expected to open an existing HomeShare `HomeShare.db` SQLite file without a schema migration — same tables (contacts: pubkey, name, host; identity keypair), just accessed via `modernc.org/sqlite` instead of the C `sqlite3` amalgamation. See [upgrade-plan.md](upgrade-plan.md).
