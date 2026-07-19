package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

// ErrFrameEmpty is returned by ReadFrame when a frame declares a zero-length
// payload.
var ErrFrameEmpty = errors.New("protocol: frame length is zero")

// ErrFrameTooLarge is returned by ReadFrame when a frame's declared length
// exceeds the caller-supplied maxSize.
var ErrFrameTooLarge = errors.New("protocol: frame length exceeds maximum")

// WriteFrame writes payload to w, prefixed with its length as a 4-byte
// little-endian uint32. See docs/protocol.md §2.
func WriteFrame(w io.Writer, payload []byte) error {
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(payload)))
	if _, err := w.Write(lenBuf[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// ReadFrame reads one length-prefixed frame from r. maxSize bounds the
// accepted payload length so a corrupt or malicious length prefix can't
// force an unbounded allocation; a declared length of 0 or greater than
// maxSize is rejected before any payload bytes are read.
func ReadFrame(r io.Reader, maxSize uint32) ([]byte, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(lenBuf[:])
	if n == 0 {
		return nil, ErrFrameEmpty
	}
	if n > maxSize {
		return nil, ErrFrameTooLarge
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}
