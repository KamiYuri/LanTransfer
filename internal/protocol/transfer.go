package protocol

// MessageType identifies the payload of a post-handshake, AEAD-sealed
// message. It is the first field of every such message's envelope. See
// docs/protocol.md §4.
type MessageType uint16

const (
	SendFileListHeaderType MessageType = 1
	SendFileHeaderType     MessageType = 2
	SendFileDataType       MessageType = 3
	SendFileTrailerType    MessageType = 4
)

// SendFileListHeader is sent once per batch, before any files, so the
// receiver can show accurate totals immediately.
type SendFileListHeader struct {
	Count     uint32
	TotalSize uint64
}

func (m *SendFileListHeader) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeUint32(m.Count)
	w.writeUint64(m.TotalSize)
	return w.bytes(), nil
}

func (m *SendFileListHeader) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	count, err := r.readUint32()
	if err != nil {
		return err
	}
	totalSize, err := r.readUint64()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Count = count
	m.TotalSize = totalSize
	return nil
}

// SendFileHeader is sent once per file, before its data chunks.
//
// Name is attacker-controlled wire input: it is NOT validated by this
// package. The caller (internal/transfer) MUST reject any path component
// equal to "", ".", or ".." before joining Name to a receive directory —
// see docs/technical-and-security-review.md §1.1 for why HomeShare's
// original leading-separator/colon-only check was insufficient.
type SendFileHeader struct {
	Name string // relative path, forward-slash separated
	Size uint64
}

func (m *SendFileHeader) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeString(m.Name)
	w.writeUint64(m.Size)
	return w.bytes(), nil
}

func (m *SendFileHeader) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	name, err := r.readString()
	if err != nil {
		return err
	}
	size, err := r.readUint64()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Name = name
	m.Size = size
	return nil
}

// SendFileTrailer is sent once per file, after all of its data chunks,
// carrying a checksum of the complete file for the receiver to verify.
type SendFileTrailer struct {
	Checksum []byte // 32 bytes, BLAKE2b-256 of the complete file's data
}

func (m *SendFileTrailer) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeBytes(m.Checksum)
	return w.bytes(), nil
}

func (m *SendFileTrailer) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	checksum, err := r.readBytes()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Checksum = checksum
	return nil
}
