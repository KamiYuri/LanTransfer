// Package discovery implements UDP-broadcast peer discovery on the local
// network.
//
// It succeeds HomeShare's DiscoveryThread.cpp/h: broadcasting a request on
// every active network interface, preferring the lowest-metric (typically
// wired) interface when a peer is reachable over more than one, and
// re-scanning when the OS reports a network interface/address change.
// See docs/usecases-report.md, Use Case 1, for the full behavior this ports.
package discovery
