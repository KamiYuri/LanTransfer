package protocol

import (
	"encoding/binary"
	"errors"
)

// maxFieldSize bounds any single length-prefixed field (a string or byte
// slice) so a malformed or malicious length prefix can't force an
// unbounded allocation while decoding untrusted network input.
const maxFieldSize = 10 << 20 // 10 MiB

var (
	errShortBuffer   = errors.New("protocol: buffer too short")
	errFieldTooLarge = errors.New("protocol: length-prefixed field exceeds maximum size")
	errTrailingData  = errors.New("protocol: unexpected trailing data after message")
)

// writer accumulates a message's little-endian binary encoding.
type writer struct {
	buf []byte
}

func (w *writer) writeUint16(v uint16) {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], v)
	w.buf = append(w.buf, b[:]...)
}

func (w *writer) writeUint32(v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	w.buf = append(w.buf, b[:]...)
}

func (w *writer) writeUint64(v uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], v)
	w.buf = append(w.buf, b[:]...)
}

// writeBytes writes b as a uint32 length prefix followed by the raw bytes.
func (w *writer) writeBytes(b []byte) {
	w.writeUint32(uint32(len(b)))
	w.buf = append(w.buf, b...)
}

func (w *writer) writeString(s string) {
	w.writeBytes([]byte(s))
}

func (w *writer) bytes() []byte {
	return w.buf
}

// reader decodes a little-endian binary encoding produced by writer. Every
// method fails safely with an error on truncated or otherwise malformed
// input rather than panicking — this type only ever sees untrusted bytes.
type reader struct {
	buf []byte
}

func (r *reader) readUint16() (uint16, error) {
	if len(r.buf) < 2 {
		return 0, errShortBuffer
	}
	v := binary.LittleEndian.Uint16(r.buf)
	r.buf = r.buf[2:]
	return v, nil
}

func (r *reader) readUint32() (uint32, error) {
	if len(r.buf) < 4 {
		return 0, errShortBuffer
	}
	v := binary.LittleEndian.Uint32(r.buf)
	r.buf = r.buf[4:]
	return v, nil
}

func (r *reader) readUint64() (uint64, error) {
	if len(r.buf) < 8 {
		return 0, errShortBuffer
	}
	v := binary.LittleEndian.Uint64(r.buf)
	r.buf = r.buf[8:]
	return v, nil
}

func (r *reader) readBytes() ([]byte, error) {
	n, err := r.readUint32()
	if err != nil {
		return nil, err
	}
	if n > maxFieldSize {
		return nil, errFieldTooLarge
	}
	if uint32(len(r.buf)) < n {
		return nil, errShortBuffer
	}
	b := make([]byte, n)
	copy(b, r.buf[:n])
	r.buf = r.buf[n:]
	return b, nil
}

func (r *reader) readString() (string, error) {
	b, err := r.readBytes()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// done reports whether all bytes have been consumed. Callers use this to
// reject trailing garbage after a message's known fields, since this is a
// fixed-field-order format with no forward-compatibility requirement.
func (r *reader) done() bool {
	return len(r.buf) == 0
}
