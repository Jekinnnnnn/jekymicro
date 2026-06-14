package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
)

// marshalBufPool holds temporary buffers used while encoding a Base.
// The returned slice is always copied, so the pooled buffer can be reused.
var marshalBufPool = sync.Pool{
	New: func() interface{} {
		b := make([]byte, 0, 1024)
		return &b
	},
}

func growBuf(b []byte, n int) []byte {
	if cap(b) >= n {
		return b[:n]
	}
	return make([]byte, n)
}

// Base is the universal protocol envelope.
// During the test phase Buffer carries plain string bytes (e.g. []byte("login:uid=123")).
// In the future Marshal/Unmarshal can be swapped to protobuf without changing this struct.
type Base struct {
	MsgId   uint32
	ErrCode uint32
	Seq     uint64
	Buffer  []byte
}

const headerSize = 16 // 4 + 4 + 8

// Marshal serializes Base into []byte.
// Layout: [MsgId:4][ErrCode:4][Seq:8][BufferLen:4][Buffer:N]
func Marshal(base *Base) ([]byte, error) {
	bufLen := len(base.Buffer)
	total := headerSize + 4 + bufLen

	pooled := marshalBufPool.Get().(*[]byte)
	*pooled = growBuf((*pooled)[:0], total)
	data := *pooled

	binary.BigEndian.PutUint32(data[0:4], base.MsgId)
	binary.BigEndian.PutUint32(data[4:8], base.ErrCode)
	binary.BigEndian.PutUint64(data[8:16], base.Seq)
	binary.BigEndian.PutUint32(data[16:20], uint32(bufLen))
	copy(data[20:], base.Buffer)

	// Copy so the caller owns the returned slice; return the working buffer to the pool.
	result := make([]byte, total)
	copy(result, data)
	marshalBufPool.Put(pooled)

	return result, nil
}

// Unmarshal deserializes []byte into Base.
func Unmarshal(data []byte) (*Base, error) {
	if len(data) < headerSize+4 {
		return nil, fmt.Errorf("protocol: data too short, need at least %d bytes, got %d", headerSize+4, len(data))
	}

	bufLen := binary.BigEndian.Uint32(data[16:20])
	if uint32(len(data)) < uint32(headerSize)+4+bufLen {
		return nil, fmt.Errorf("protocol: data length mismatch, header says buffer=%d but total=%d", bufLen, len(data))
	}

	base := &Base{
		MsgId:   binary.BigEndian.Uint32(data[0:4]),
		ErrCode: binary.BigEndian.Uint32(data[4:8]),
		Seq:     binary.BigEndian.Uint64(data[8:16]),
		Buffer:  make([]byte, bufLen),
	}
	copy(base.Buffer, data[20:20+bufLen])
	return base, nil
}

// String returns a human-readable representation for debugging.
func (b *Base) String() string {
	return fmt.Sprintf("Base{MsgId:%d ErrCode:%d Seq:%d Buffer:%q}", b.MsgId, b.ErrCode, b.Seq, string(b.Buffer))
}

// SplitPackets splits a concatenated byte stream into individual protocol packets.
// Useful when reading from a TCP stream where multiple packets arrive in one read.
func SplitPackets(data []byte) ([]*Base, []byte, error) {
	var packets []*Base
	for len(data) >= headerSize+4 {
		bufLen := binary.BigEndian.Uint32(data[16:20])
		packetLen := uint32(headerSize) + 4 + bufLen
		if uint32(len(data)) < packetLen {
			break
		}
		base, err := Unmarshal(data[:packetLen])
		if err != nil {
			return nil, nil, err
		}
		packets = append(packets, base)
		data = data[packetLen:]
	}
	return packets, data, nil
}

// PackString is a test-phase helper that builds a Base with a string Buffer.
func PackString(msgId uint32, seq uint64, s string) ([]byte, error) {
	return Marshal(&Base{
		MsgId:  msgId,
		Seq:    seq,
		Buffer: []byte(s),
	})
}

// BufferString returns the Buffer content as a string for easy inspection in tests.
func (b *Base) BufferString() string {
	return string(b.Buffer)
}

// IsEmpty reports whether the Buffer is nil or empty.
func (b *Base) IsEmpty() bool {
	return len(b.Buffer) == 0
}

// Equals compares two Base structs for equality (useful in tests).
func (b *Base) Equals(other *Base) bool {
	if b == nil || other == nil {
		return b == other
	}
	return b.MsgId == other.MsgId &&
		b.ErrCode == other.ErrCode &&
		b.Seq == other.Seq &&
		bytes.Equal(b.Buffer, other.Buffer)
}
