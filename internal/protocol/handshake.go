package protocol

// CurrentProtocolVersion is sent as ClientHello.ProtocolVersion. A server
// that doesn't support the value it receives must close the connection
// immediately rather than attempt to parse the rest of the message. See
// docs/protocol.md §3.
const CurrentProtocolVersion uint16 = 1

// ClientHello is the first handshake message, sent by the connecting client
// in plaintext. See docs/protocol.md §3, Step 1.
type ClientHello struct {
	ProtocolVersion uint16
	Random          []byte // 32 bytes
	KexKeyShare     []byte // 32 bytes, X25519 ephemeral public key
	Nonce           []byte // 12 bytes, initial AEAD nonce for client->server
}

func (m *ClientHello) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeUint16(m.ProtocolVersion)
	w.writeBytes(m.Random)
	w.writeBytes(m.KexKeyShare)
	w.writeBytes(m.Nonce)
	return w.bytes(), nil
}

func (m *ClientHello) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	version, err := r.readUint16()
	if err != nil {
		return err
	}
	random, err := r.readBytes()
	if err != nil {
		return err
	}
	kexKeyShare, err := r.readBytes()
	if err != nil {
		return err
	}
	nonce, err := r.readBytes()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.ProtocolVersion = version
	m.Random = random
	m.KexKeyShare = kexKeyShare
	m.Nonce = nonce
	return nil
}

// ServerHelloFinished is the server's handshake response. EncryptedSignatureMessage
// is a SignatureMessage, AEAD-sealed with the server's just-derived tx key.
// See docs/protocol.md §3, Step 2.
type ServerHelloFinished struct {
	Random                    []byte // 32 bytes
	KexKeyShare               []byte // 32 bytes, X25519 ephemeral public key
	Nonce                     []byte // 12 bytes, initial AEAD nonce for server->client
	EncryptedSignatureMessage []byte
}

func (m *ServerHelloFinished) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeBytes(m.Random)
	w.writeBytes(m.KexKeyShare)
	w.writeBytes(m.Nonce)
	w.writeBytes(m.EncryptedSignatureMessage)
	return w.bytes(), nil
}

func (m *ServerHelloFinished) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	random, err := r.readBytes()
	if err != nil {
		return err
	}
	kexKeyShare, err := r.readBytes()
	if err != nil {
		return err
	}
	nonce, err := r.readBytes()
	if err != nil {
		return err
	}
	encSig, err := r.readBytes()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Random = random
	m.KexKeyShare = kexKeyShare
	m.Nonce = nonce
	m.EncryptedSignatureMessage = encSig
	return nil
}

// ClientFinished is the client's closing handshake message.
// EncryptedSignatureMessage is a SignatureMessage, AEAD-sealed with the
// client's just-derived tx key. See docs/protocol.md §3, Step 3.
type ClientFinished struct {
	EncryptedSignatureMessage []byte
}

func (m *ClientFinished) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeBytes(m.EncryptedSignatureMessage)
	return w.bytes(), nil
}

func (m *ClientFinished) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	encSig, err := r.readBytes()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.EncryptedSignatureMessage = encSig
	return nil
}

// SignatureMessage proves a peer's long-term identity: it carries the
// peer's Ed25519 public key and a signature over the running transcript
// hash. It is always sent AEAD-sealed inside ServerHelloFinished's or
// ClientFinished's EncryptedSignatureMessage field, never on its own frame.
// See docs/protocol.md §3.
type SignatureMessage struct {
	Pubkey    []byte // 32 bytes, Ed25519 public key
	Signature []byte // 64 bytes, Ed25519 signature
}

func (m *SignatureMessage) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeBytes(m.Pubkey)
	w.writeBytes(m.Signature)
	return w.bytes(), nil
}

func (m *SignatureMessage) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	pubkey, err := r.readBytes()
	if err != nil {
		return err
	}
	signature, err := r.readBytes()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Pubkey = pubkey
	m.Signature = signature
	return nil
}
