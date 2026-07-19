package protocol

import (
	"bytes"
	"io"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	cases := [][]byte{
		{0},
		{1, 2, 3, 4, 5},
		bytes.Repeat([]byte{0xAB}, 1000),
	}
	for _, payload := range cases {
		var buf bytes.Buffer
		if err := WriteFrame(&buf, payload); err != nil {
			t.Fatalf("WriteFrame: %v", err)
		}
		got, err := ReadFrame(&buf, 1<<20)
		if err != nil {
			t.Fatalf("ReadFrame: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("round trip mismatch: got %v, want %v", got, payload)
		}
	}
}

func TestReadFrameRejectsEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteFrame(&buf, nil); err != nil {
		t.Fatalf("WriteFrame: %v", err)
	}
	_, err := ReadFrame(&buf, 1<<20)
	if err != ErrFrameEmpty {
		t.Fatalf("got err=%v, want ErrFrameEmpty", err)
	}
}

func TestReadFrameRejectsOversized(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteFrame(&buf, make([]byte, 100)); err != nil {
		t.Fatalf("WriteFrame: %v", err)
	}
	_, err := ReadFrame(&buf, 50)
	if err != ErrFrameTooLarge {
		t.Fatalf("got err=%v, want ErrFrameTooLarge", err)
	}
}

func TestReadFrameTruncatedInput(t *testing.T) {
	// A length prefix claiming 10 bytes but only 2 are actually present.
	buf := bytes.NewReader([]byte{10, 0, 0, 0, 0xAA, 0xBB})
	_, err := ReadFrame(buf, 1<<20)
	if err == nil {
		t.Fatal("expected an error for truncated frame, got nil")
	}
	if err != io.ErrUnexpectedEOF && err != io.EOF {
		t.Logf("got err=%v (acceptable, just not nil)", err)
	}
}

func TestReadFrameTooShortForLengthPrefix(t *testing.T) {
	buf := bytes.NewReader([]byte{1, 2})
	_, err := ReadFrame(buf, 1<<20)
	if err == nil {
		t.Fatal("expected an error when fewer than 4 bytes are available, got nil")
	}
}

func FuzzReadFrame(f *testing.F) {
	var valid bytes.Buffer
	_ = WriteFrame(&valid, []byte("hello"))
	f.Add(valid.Bytes())
	f.Add([]byte{})
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF})
	f.Add([]byte{0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ReadFrame(bytes.NewReader(data), 1<<16) // must not panic; error is fine
	})
}
