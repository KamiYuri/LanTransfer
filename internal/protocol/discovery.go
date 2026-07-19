package protocol

// Discovery request/response magic values, sent as the first 4 bytes of a
// UDP discovery packet. See docs/protocol.md §1.
const (
	DiscoveryRequestMagic  uint32 = 0x4C545241 // "LTRA"
	DiscoveryResponseMagic uint32 = 0x4C545242 // "LTRB"
)

// DiscoveryResponse is sent directly to the requester by a peer replying to
// a discovery request, identifying itself by long-term public key, IP
// address, and TCP listen port. A discovery request carries no payload
// beyond DiscoveryRequestMagic, so it has no corresponding struct.
type DiscoveryResponse struct {
	Pubkey []byte
	IP     string
	Port   uint16
}

func (m *DiscoveryResponse) MarshalBinary() ([]byte, error) {
	var w writer
	w.writeBytes(m.Pubkey)
	w.writeString(m.IP)
	w.writeUint16(m.Port)
	return w.bytes(), nil
}

func (m *DiscoveryResponse) UnmarshalBinary(data []byte) error {
	r := reader{buf: data}

	pubkey, err := r.readBytes()
	if err != nil {
		return err
	}
	ip, err := r.readString()
	if err != nil {
		return err
	}
	port, err := r.readUint16()
	if err != nil {
		return err
	}
	if !r.done() {
		return errTrailingData
	}

	m.Pubkey = pubkey
	m.IP = ip
	m.Port = port
	return nil
}
