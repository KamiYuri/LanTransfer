// Package transfer reads and writes files for sending/receiving, manages
// per-contact send queues, and tracks transfer progress.
//
// It succeeds HomeShare's DiskThread.cpp/h: chunked file streaming with
// cork/uncork backpressure, staged ".part" file writes with checksum
// verification on receive, and throttled progress reporting (files/bytes
// done vs. total, instantaneous speed). See docs/usecases-report.md, Use
// Cases 4 and 5, for the behavior this ports.
package transfer
