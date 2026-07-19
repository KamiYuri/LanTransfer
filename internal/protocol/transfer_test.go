package protocol

import (
	"bytes"
	"testing"
)

func TestSendFileListHeaderRoundTrip(t *testing.T) {
	want := SendFileListHeader{Count: 42, TotalSize: 1 << 40}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got SendFileListHeader
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if got != want {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestSendFileHeaderRoundTrip(t *testing.T) {
	cases := []SendFileHeader{
		{Name: "photo.jpg", Size: 12345},
		{Name: "sub/dir/file.txt", Size: 0},
		{Name: "", Size: 0},
		{Name: "文件.pdf", Size: 999999999999},
	}
	for _, want := range cases {
		data, err := want.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary: %v", err)
		}
		var got SendFileHeader
		if err := got.UnmarshalBinary(data); err != nil {
			t.Fatalf("UnmarshalBinary: %v", err)
		}
		if got != want {
			t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
		}
	}
}

func TestSendFileTrailerRoundTrip(t *testing.T) {
	want := SendFileTrailer{Checksum: bytes.Repeat([]byte{0xAB}, 32)}
	data, err := want.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got SendFileTrailer
	if err := got.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if !bytes.Equal(got.Checksum, want.Checksum) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestTransferMessagesRejectTrailingData(t *testing.T) {
	h := SendFileHeader{Name: "a.txt", Size: 1}
	data, err := h.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	var got SendFileHeader
	if err := got.UnmarshalBinary(append(data, 0xFF)); err != errTrailingData {
		t.Fatalf("got err=%v, want errTrailingData", err)
	}
}

func FuzzSendFileListHeaderUnmarshal(f *testing.F) {
	seed := SendFileListHeader{Count: 1, TotalSize: 100}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m SendFileListHeader
		_ = m.UnmarshalBinary(data)
	})
}

func FuzzSendFileHeaderUnmarshal(f *testing.F) {
	seed := SendFileHeader{Name: "sub/dir/file.txt", Size: 100}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m SendFileHeader
		_ = m.UnmarshalBinary(data)
	})
}

func FuzzSendFileTrailerUnmarshal(f *testing.F) {
	seed := SendFileTrailer{Checksum: bytes.Repeat([]byte{1}, 32)}
	if data, err := seed.MarshalBinary(); err == nil {
		f.Add(data)
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		var m SendFileTrailer
		_ = m.UnmarshalBinary(data)
	})
}
