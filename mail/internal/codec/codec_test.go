package codec

import (
	"testing"
)

func TestCodecRoundTrip(t *testing.T) {
	type item struct {
		ID   string
		Name string
	}

	original := item{ID: "123", Name: "test"}
	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded item
	if err := Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded != original {
		t.Fatalf("decoded mismatch: got %+v, want %+v", decoded, original)
	}
}

func TestUnmarshalEmpty(t *testing.T) {
	var s string
	if err := Unmarshal(nil, &s); err != nil {
		t.Fatalf("unmarshal nil failed: %v", err)
	}
	if s != "" {
		t.Fatalf("expected empty string, got %q", s)
	}
}
