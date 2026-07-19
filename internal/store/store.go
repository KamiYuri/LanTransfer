// Package store persists contacts and the local identity keypair.
//
// It succeeds HomeShare's Database.h/cpp (SQLite-backed), using
// modernc.org/sqlite (pure Go, no cgo) per docs/upgrade-plan.md. It is
// expected to be able to open an existing HomeShare.db file without
// migration, since the schema is being carried forward unchanged.
package store
