// Package logging provides a leveled logger interface (Fatal/Error/Warning/
// Info/Debug) for use across all LanTransfer packages.
//
// It succeeds HomeShare's Logger.h. The concrete sink (stderr for the
// headless core; a GUI-backed sink once the Wails UI exists) is provided by
// callers, mirroring the original's decoupling of logging from its
// list-view presentation.
package logging
