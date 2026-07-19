package protocol

import (
	"bytes"
	"testing"
)

func TestClientHelloRoundTrip(t *testing.T) {
	want := ClientHello{
		ProtocolVersion: CurrentProtocolVersion,
		Random:          bytes.Repeat([]byte{1}, 32),
		KexKeyShare:     bytes.Repeat([]byte{2}, 32),
		Nonce:           bytes.Repeat([]byte{3}, 12),
	}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got ClientHello
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if got.ProtocolVersion != want.ProtocolVersion ||
		!bytes.Equal(got.Random, want.Random) ||
		!bytes.Equal(got.KexKeyShare, want.KexKeyShare) ||
		!bytes.Equal(got.Nonce, want.Nonce) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestServerHelloFinishedRoundTrip(t *testing.T) {
	want := ServerHelloFinished{
		Random:                    bytes.Repeat([]byte{4}, 32),
		KexKeyShare:               bytes.Repeat([]byte{5}, 32),
		Nonce:                     bytes.Repeat([]byte{6}, 12),
		EncryptedSignatureMessage: bytes.Repeat([]byte{7}, 112), // 32+64 sig msg + AEAD tag, arbitrary here
	}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got ServerHelloFinished
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if !bytes.Equal(got.Random, want.Random) ||
		!bytes.Equal(got.KexKeyShare, want.KexKeyShare) ||
		!bytes.Equal(got.Nonce, want.Nonce) ||
		!bytes.Equal(got.EncryptedSignatureMessage, want.EncryptedSignatureMessage) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestClientFinishedRoundTrip(t *testing.T) {
	want := ClientFinished{EncryptedSignatureMessage: bytes.Repeat([]byte{8}, 112)}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got ClientFinished
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if !bytes.Equal(got.EncryptedSignatureMessage, want.EncryptedSignatureMessage) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestSignatureMessageRoundTrip(t *testing.T) {
	want := SignatureMessage{
		Pubkey:    bytes.Repeat([]byte{9}, 32),
		Signature: bytes.Repeat([]byte{10}, 64),
	}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got SignatureMessage
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if !bytes.Equal(got.Pubkey, want.Pubkey) || !bytes.Equal(got.Signature, want.Signature) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestHandshakeMessagesRejectTrailingData(t *testing.T) {
	ch := ClientHello{ProtocolVersion: 1, Random: []byte{1}, KexKeyShare: []byte{2}, Nonce: []byte{3}}
	data, err := ch.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got ClientHello
	if err := got.UnmarshalBinary(append(data, 0xFF)); err != errTrailingData {
		t.Fatalf("got err=%v, want errTrailingData", err)
	}
}

func FuzzClientHelloUnmarshal(f *testing.F) {
	seed := ClientHello{ProtocolVersion: 1, Random: bytes.Repeat([]byte{1}, 32), KexKeyShare: bytes.Repeat([]byte{2}, 32), Nonce: bytes.Repeat([]byte{3}, 12)}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m ClientHello
		_ = m.UnmarshalBinary(data)
	})
}

func FuzzServerHelloFinishedUnmarshal(f *testing.F) {
	seed := ServerHelloFinished{Random: bytes.Repeat([]byte{4}, 32), KexKeyShare: bytes.Repeat([]byte{5}, 32), Nonce: bytes.Repeat([]byte{6}, 12), EncryptedSignatureMessage: bytes.Repeat([]byte{7}, 20)}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m ServerHelloFinished
		_ = m.UnmarshalBinary(data)
	})
}

func FuzzClientFinishedUnmarshal(f *testing.F) {
	seed := ClientFinished{EncryptedSignatureMessage: bytes.Repeat([]byte{8}, 20)}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m ClientFinished
		_ = m.UnmarshalBinary(data)
	})
}

func FuzzSignatureMessageUnmarshal(f *testing.F) {
	seed := SignatureMessage{Pubkey: bytes.Repeat([]byte{9}, 32), Signature: bytes.Repeat([]byte{10}, 64)}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m SignatureMessage
		_ = m.UnmarshalBinary(data)
	})
}
