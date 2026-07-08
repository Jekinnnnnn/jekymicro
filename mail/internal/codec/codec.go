package codec

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

// Marshal encodes v into a gob byte slice.
func Marshal(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("mailcodec: marshal failed: %w", err)
	}
	return buf.Bytes(), nil
}

// Unmarshal decodes a gob byte slice into v.
func Unmarshal(data []byte, v interface{}) error {
	if len(data) == 0 {
		return nil
	}
	dec := gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("mailcodec: unmarshal failed: %w", err)
	}
	return nil
}
