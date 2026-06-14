package gob_pool

import (
	"bytes"
	"encoding/gob"
	"sync"
)

var (
	bufPool = sync.Pool{
		New: func() interface{} {
			return &bytes.Buffer{}
		},
	}
)

func Encode(args interface{}) ([]byte, error) {
	if args == nil {
		args = struct{}{}
	}
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	encoder := gob.NewEncoder(buf)
	err := encoder.Encode(args)
	if err != nil {
		return nil, err
	}
	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())
	bufPool.Put(buf)
	return result, nil
}

func Decode(args []byte, result interface{}) error {
	reader := bytes.NewReader(args)
	decoder := gob.NewDecoder(reader)
	err := decoder.Decode(result)
	return err
}
