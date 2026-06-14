package codec

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

// Codec encodes and decodes messages for custom transports (TCP / KCP / UDS).
// Implementations are responsible for framing, checksums, encryption, etc.
type Codec interface {
	Encode(data []byte) ([]byte, error)
	Decode(reader io.Reader) ([]byte, error)
}

// LengthPrefixCodec frames messages with a 4-byte big-endian length header.
// It is the default choice for TCP/KCP-based game protocols.
type LengthPrefixCodec struct {
	MaxSize int
}

// NewLengthPrefixCodec creates a codec with the given max message size.
// If maxSize <= 0, it defaults to 64MB.
func NewLengthPrefixCodec(maxSize int) *LengthPrefixCodec {
	if maxSize <= 0 {
		maxSize = 64 * 1024 * 1024
	}
	return &LengthPrefixCodec{MaxSize: maxSize}
}

// Encode prepends a 4-byte length header to data.
func (c *LengthPrefixCodec) Encode(data []byte) ([]byte, error) {
	if len(data) > c.MaxSize {
		return nil, fmt.Errorf("codec: message size %d exceeds max %d", len(data), c.MaxSize)
	}
	buf := make([]byte, 4+len(data))
	binary.BigEndian.PutUint32(buf, uint32(len(data)))
	copy(buf[4:], data)
	return buf, nil
}

// Decode reads a 4-byte length header followed by the payload.
func (c *LengthPrefixCodec) Decode(reader io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, err
	}
	length := int(binary.BigEndian.Uint32(header[:]))
	if length > c.MaxSize {
		return nil, fmt.Errorf("codec: received message size %d exceeds max %d", length, c.MaxSize)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// PacketConn wraps a net.Conn with a Codec to provide message-oriented reads and writes.
type PacketConn struct {
	conn  net.Conn
	codec Codec
}

// NewPacketConn wraps an existing connection.
func NewPacketConn(conn net.Conn, codec Codec) *PacketConn {
	return &PacketConn{conn: conn, codec: codec}
}

// ReadPacket decodes the next message from the connection.
func (pc *PacketConn) ReadPacket() ([]byte, error) {
	return pc.codec.Decode(pc.conn)
}

// WritePacket encodes and sends a message.
func (pc *PacketConn) WritePacket(data []byte) error {
	encoded, err := pc.codec.Encode(data)
	if err != nil {
		return err
	}
	_, err = pc.conn.Write(encoded)
	return err
}

// Close closes the underlying connection.
func (pc *PacketConn) Close() error {
	return pc.conn.Close()
}

// Conn returns the underlying net.Conn.
func (pc *PacketConn) Conn() net.Conn {
	return pc.conn
}
