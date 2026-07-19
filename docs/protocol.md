# LanTransfer — Wire Protocol Specification

This is a from-scratch protocol version (not required to be byte-compatible with HomeShare — see [upgrade-plan.md](upgrade-plan.md)), but it preserves HomeShare's message sequence, algorithms, and semantics exactly. Read alongside `docs/usecases-report.md` Use Cases 1 and 2 for narrative context.

**Byte order:** all fixed-width integers are **little-endian**, explicit (via `encoding/binary.LittleEndian`), regardless of host platform. HomeShare's C++ implementation got this "for free" via `memcpy` of native ints on x86; Go has no such implicit guarantee, so it must be explicit — this is a correctness improvement, not just a port.

**Encoding style:** rather than porting HomeShare's reflective TLV scheme (`proto/Serializer.h`, tagged fields with an id-skip mechanism), each message type gets a straightforward, explicit fixed-field-order encoding: no field IDs, no optional-skip logic. This is simpler to implement correctly and there's no forward-compatibility requirement to preserve (this is a new protocol version).

**Common primitives:**
- `string` on the wire = `uint32` length prefix (byte count) + raw UTF-8 bytes
- `bytes` = same as `string`, just raw bytes instead of UTF-8 text

---

## 1. Discovery (UDP, port 8891)

| Field | Type | Notes |
|---|---|---|
| magic | `uint32` | `0x4C545241` (`"LTRA"`) for a request, `0x4C545242` (`"LTRB"`) for a response |
| *(response only)* pubkey | `bytes` (32 bytes, Ed25519 public key) | |
| *(response only)* ip | `string` | responder's IP, as text |
| *(response only)* port | `uint16` | responder's TCP listen port |

**Sequence:** requester broadcasts the 4-byte request packet on every active interface (one UDP socket per interface, bound to that interface's local IP — not `SO_BINDTODEVICE`, to avoid requiring root/`CAP_NET_RAW` on Linux). Any peer receiving a request replies **directly to the sender** (not broadcast) with a response packet. Requester collects responses for a fixed window (500ms) before surfacing results.

Packets shorter than 4 bytes, or with an unrecognized magic, are dropped silently (logged at debug level only).

---

## 2. Transport Framing (TCP, port 8890)

Every message on the wire — handshake or post-handshake — is:

```
[4 bytes: uint32 length of payload, little-endian] [payload bytes]
```

Before the handshake completes, `payload` is the plaintext message bytes. After the handshake completes, `payload` is `ChaCha20-Poly1305(plaintext) || 16-byte auth tag`, i.e. AEAD-sealed with no additional authenticated data, using the session key and a nonce that increments after every message sent in that direction.

A message length of 0 or greater than a fixed cap (start with the original's 100,000 bytes) causes the connection to be closed — this bounds memory allocation for a single incoming message.

---

## 3. Handshake (mutual authentication + key exchange)

Modeled on TLS 1.3's handshake shape. All hashing is BLAKE2b (`crypto/blake2b`, 256-bit) accumulated into a running **transcript hash** that both sides update in lockstep — this binds the final signatures to everything exchanged so far, preventing tampering with earlier messages.

### Step 1 — ClientHello (client → server, plaintext)

| Field | Type |
|---|---|
| protocolVersion | `uint16` — currently `1` |
| random | `bytes` (32 bytes) |
| kexKeyShare | `bytes` (32 bytes, X25519 ephemeral public key) |
| nonce | `bytes` (12 bytes, initial AEAD nonce for client→server direction) |

Client generates a fresh X25519 keypair (`crypto/ecdh`) and 32 random bytes, sends this message, then updates its transcript hash with `protocolVersion || random || kexKeyShare || nonce`. If the server doesn't support `protocolVersion`, it closes the connection immediately rather than attempting to parse the rest of the message — this turns a future incompatible protocol change into a clear "unsupported version" failure instead of a garbled parse of fields that no longer line up.

### Step 2 — ServerHelloFinished (server → client)

Server receives ClientHello, updates its transcript hash the same way with the client's values, then:

| Field | Type |
|---|---|
| random | `bytes` (32 bytes) |
| kexKeyShare | `bytes` (32 bytes, X25519 ephemeral public key) |
| nonce | `bytes` (12 bytes, initial AEAD nonce for server→client direction) |
| encryptedSignatureMessage | `bytes` (AEAD-sealed `SignatureMessage`, see below) |

Server generates its own X25519 ephemeral keypair and computes the shared secret `q = ECDH(serverPriv, clientPub)`. Session keys are derived concretely (see "Key Derivation" below), then the server updates the transcript with its own `random || kexKeyShare || nonce` plus its long-term Ed25519 public key, signs the current transcript hash with its long-term Ed25519 private key, and sends `SignatureMessage{pubkey, signature}` (see below), AEAD-sealed with the just-derived tx key.

### SignatureMessage (sent AEAD-sealed inside step 2 and step 3)

| Field | Type |
|---|---|
| pubkey | `bytes` (32 bytes, Ed25519 public key) |
| signature | `bytes` (64 bytes, Ed25519 signature over the current transcript hash) |

### Step 3 — ClientFinished (client → server)

Client receives ServerHelloFinished, derives its session keys, updates its transcript with the server's `random || kexKeyShare || nonce`, decrypts and verifies the server's `SignatureMessage` against the transcript hash **up to that point**, and **checks the server's pubkey matches the expected contact** (this is what prevents connecting to an impostor — fail closed if it doesn't match). Client then updates the transcript with its own long-term pubkey, signs the resulting hash, and sends its own AEAD-sealed `SignatureMessage`:

| Field | Type |
|---|---|
| encryptedSignatureMessage | `bytes` |

Server receives this, verifies the client's signature, and checks whether the client's pubkey is a known contact — if not, the connecting user is prompted for approval before the connection is accepted (see `docs/usecases-report.md` Use Case 2).

**Any failure at any step — bad size, failed deserialization, failed decryption, failed signature, wrong pubkey, wrong state — closes the connection immediately.** There is no unauthenticated/unencrypted fallback mode.

---

## 4. File Transfer Messages (post-handshake, AEAD-sealed)

Each message is prefixed with a small envelope:

| Field | Type |
|---|---|
| type | `uint16` — one of the message types below |

### `SendFileListHeader` (type = 1) — sent once per batch, before any files

| Field | Type |
|---|---|
| count | `uint32` — number of files in this batch |
| totalSize | `uint64` — total bytes across all files |

Lets the receiver show accurate totals immediately, rather than only learning them as each file streams in.

### `SendFileHeader` (type = 2) — sent once per file

| Field | Type |
|---|---|
| name | `string` — relative path, **forward-slash separated regardless of sender OS** |
| size | `uint64` |

### `SendFileData` (type = 3) — one or more per file

Raw file bytes, chunked (start with 64KB chunks, matching the original). No additional fields — the envelope `type` alone identifies it.

### `SendFileTrailer` (type = 4) — sent once per file, after all its data

| Field | Type |
|---|---|
| checksum | `bytes` (32 bytes, BLAKE2b-256 of the complete file's data) |

Receiver compares this against the hash it accumulated while writing the file; a mismatch (or a byte-count mismatch) means the file is treated as corrupt — not deleted, but not moved into place either (see `docs/usecases-report.md` Use Case 5 for the exact `.part`-file staging behavior this preserves).

---

## Key Derivation

Resolved concretely (this was previously left as an open question — see `docs/technical-and-security-review.md` §1.9 for why that's a problem worth closing before implementation, not after):

Given the X25519 shared secret `q = ECDH(myPriv, peerPub)` (computed identically by both sides via `crypto/ecdh`), compute:

```
digest = BLAKE2b-512(key = q, data = clientKexKeyShare || serverKexKeyShare)
clientToServerKey = digest[0:32]
serverToClientKey = digest[32:64]
```

using `golang.org/x/crypto/blake2b`'s keyed-hash mode (`q` as the BLAKE2b key, not hashed as plain input) — the two ephemeral public shares are concatenated in a fixed, unambiguous order (client's share first) so both sides compute the same `digest` regardless of which side is client or server. Each side then assigns:

- **Client:** `tx = clientToServerKey`, `rx = serverToClientKey`
- **Server:** `rx = clientToServerKey`, `tx = serverToClientKey`

This mirrors the shape of libsodium's `crypto_kx_*` (shared secret + both public keys, hashed to produce two directional keys) without requiring bit-for-bit compatibility, which isn't needed since this is a new protocol version.

## Other Implementation Notes

- The post-handshake envelope does **not** carry a `streamId` sanity-check field (HomeShare hardcodes a magic constant here) — dropped as redundant, since the AEAD tag already authenticates every message. Revisit only if multiplexing multiple logical streams over one connection becomes a requirement.
