// Package transport manages TCP connections between peers, including the
// mutual-authentication handshake and encrypted message transport.
//
// It succeeds HomeShare's SocketThread.cpp/h: an X25519 key exchange,
// Ed25519 signatures over a running transcript hash for identity proof, and
// ChaCha20-Poly1305 AEAD encryption for all post-handshake traffic. See
// docs/protocol.md for the exact handshake message sequence and
// docs/usecases-report.md, Use Case 2, for the behavior this ports.
package transport
