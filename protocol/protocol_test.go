package protocol

import (
	"bytes"
	"testing"
)

func TestMarshalUnmarshal_StringBuffer(t *testing.T) {
	original := &Base{
		MsgId:   1001,
		ErrCode: 0,
		Seq:     42,
		Buffer:  []byte("login:uid=123"),
	}

	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	decoded, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !original.Equals(decoded) {
		t.Fatalf("decoded mismatch: got %+v, want %+v", decoded, original)
	}

	if decoded.BufferString() != "login:uid=123" {
		t.Fatalf("BufferString mismatch: got %q", decoded.BufferString())
	}
}

func TestMarshalUnmarshal_EmptyBuffer(t *testing.T) {
	original := &Base{
		MsgId:   1,
		ErrCode: 0,
		Seq:     0,
		Buffer:  nil,
	}

	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	decoded, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !original.Equals(decoded) {
		t.Fatalf("decoded mismatch")
	}

	if !decoded.IsEmpty() {
		t.Fatal("expected IsEmpty to be true")
	}
}

func TestMarshalUnmarshal_BinaryBuffer(t *testing.T) {
	original := &Base{
		MsgId:   2001,
		ErrCode: 3,
		Seq:     9999999999,
		Buffer:  []byte{0x00, 0x01, 0x02, 0x03, 0xFF},
	}

	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	decoded, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !original.Equals(decoded) {
		t.Fatalf("decoded mismatch")
	}

	if !bytes.Equal(decoded.Buffer, original.Buffer) {
		t.Fatalf("Buffer mismatch")
	}
}

func TestUnmarshal_DataTooShort(t *testing.T) {
	_, err := Unmarshal([]byte{0x00, 0x00, 0x00})
	if err == nil {
		t.Fatal("expected error for short data")
	}
}

func TestUnmarshal_LengthMismatch(t *testing.T) {
	data := make([]byte, 20)
	data[16] = 0x00
	data[17] = 0x00
	data[18] = 0x00
	data[19] = 0xFF // claims 255 bytes buffer

	_, err := Unmarshal(data)
	if err == nil {
		t.Fatal("expected error for length mismatch")
	}
}

func TestPackString(t *testing.T) {
	data, err := PackString(1001, 42, "hello")
	if err != nil {
		t.Fatalf("PackString failed: %v", err)
	}

	base, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if base.MsgId != 1001 || base.Seq != 42 || base.BufferString() != "hello" {
		t.Fatalf("PackString result mismatch: %+v", base)
	}
}

func TestSplitPackets(t *testing.T) {
	p1, _ := PackString(1, 1, "first")
	p2, _ := PackString(2, 2, "second")
	p3, _ := PackString(3, 3, "third")

	combined := append(p1, p2...)
	combined = append(combined, p3...)

	packets, remaining, err := SplitPackets(combined)
	if err != nil {
		t.Fatalf("SplitPackets failed: %v", err)
	}
	if len(packets) != 3 {
		t.Fatalf("expected 3 packets, got %d", len(packets))
	}
	if len(remaining) != 0 {
		t.Fatalf("expected 0 remaining, got %d", len(remaining))
	}

	if packets[0].MsgId != 1 || packets[0].BufferString() != "first" {
		t.Fatalf("packet 0 mismatch")
	}
	if packets[1].MsgId != 2 || packets[1].BufferString() != "second" {
		t.Fatalf("packet 1 mismatch")
	}
	if packets[2].MsgId != 3 || packets[2].BufferString() != "third" {
		t.Fatalf("packet 2 mismatch")
	}
}

func TestSplitPackets_Partial(t *testing.T) {
	p1, _ := PackString(1, 1, "complete")
	p2, _ := PackString(2, 2, "incomplete")

	combined := append(p1, p2[:10]...) // truncate second packet

	packets, remaining, err := SplitPackets(combined)
	if err != nil {
		t.Fatalf("SplitPackets failed: %v", err)
	}
	if len(packets) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(packets))
	}
	if len(remaining) == 0 {
		t.Fatal("expected some remaining bytes")
	}
}

func TestBaseString(t *testing.T) {
	b := &Base{MsgId: 1, ErrCode: 2, Seq: 3, Buffer: []byte("test")}
	s := b.String()
	expected := `Base{MsgId:1 ErrCode:2 Seq:3 Buffer:"test"}`
	if s != expected {
		t.Fatalf("String() mismatch:\ngot:      %s\nexpected: %s", s, expected)
	}
}
