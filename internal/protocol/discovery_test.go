package protocol

import (
	"bytes"
	"testing"
)

func TestDiscoveryResponseRoundTrip(t *testing.T) {
	cases := []DiscoveryResponse{
		{Pubkey: bytes.Repeat([]byte{0x11}, 32), IP: "192.168.1.42", Port: 8890},
		{Pubkey: []byte{}, IP: "", Port: 0},
		{Pubkey: bytes.Repeat([]byte{0xFF}, 32), IP: "::1", Port: 65535},
	}
	for _, want := range cases {
		data, err := want.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary: %v", err)
		}
		var got DiscoveryResponse
		if err := got.UnmarshalBinary(data); err != nil {
			t.Fatalf("UnmarshalBinary: %v", err)
		}
		if !bytes.Equal(got.Pubkey, want.Pubkey) || got.IP != want.IP || got.Port != want.Port {
			t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
		}
	}
}

func TestDiscoveryResponseRejectsTrailingData(t *testing.T) {
	want := DiscoveryResponse{Pubkey: []byte{1, 2, 3}, IP: "10.0.0.1", Port: 1234}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	data = append(data, 0xFF) // extra trailing byte
	var got DiscoveryResponse
	if err := got.UnmarshalBinary(data); err != errTrailingData {
		t.Fatalf("got err=%v, want errTrailingData", err)
	}
}

func TestDiscoveryResponseRejectsTruncated(t *testing.T) {
	want := DiscoveryResponse{Pubkey: bytes.Repeat([]byte{1}, 32), IP: "10.0.0.1", Port: 1234}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got DiscoveryResponse
	for n := 0; n < len(data); n++ {
		if err := got.UnmarshalBinary(data[:n]); err == nil {
			t.Fatalf("UnmarshalBinary accepted truncated input of length %d", n)
		}
	}
}

func FuzzDiscoveryResponseUnmarshal(f *testing.F) {
	seed := DiscoveryResponse{Pubkey: bytes.Repeat([]byte{7}, 32), IP: "192.168.0.1", Port: 8890}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF})

	f.Fuzz(func(t *testing.T, data []byte) {
		var m DiscoveryResponse
		_ = m.UnmarshalBinary(data) // must not panic; error is fine
	})
}
