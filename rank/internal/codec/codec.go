package rankcodec

import (
	"bytes"
	"encoding/gob"
	"io"
	"sync"

	"github.com/jekymicro/jekymicro/rank/internal/model"
)

const maxDecodeSize = 8 << 20 // 8 MiB

var marshalBufferPool = sync.Pool{
	New: func() interface{} { return new(bytes.Buffer) },
}

func init() {
	gob.Register(rankmodel.RankItem{})
	gob.Register(rankmodel.DBSaveRank{})
	gob.Register(rankmodel.RankListReq{})
	gob.Register(rankmodel.RankListResp{})
	gob.Register(rankmodel.GetMyRankReq{})
	gob.Register(rankmodel.GetMyRankResp{})
	gob.Register(rankmodel.ScoreReq{})
	gob.Register(rankmodel.ScoreResp{})
	gob.Register(rankmodel.StatusResp{})
}

func Marshal(v interface{}) ([]byte, error) {
	buf := marshalBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer marshalBufferPool.Put(buf)
	enc := gob.NewEncoder(buf)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return append([]byte(nil), buf.Bytes()...), nil
}

func Unmarshal(data []byte, v interface{}) error {
	r := io.LimitReader(bytes.NewReader(data), maxDecodeSize)
	return gob.NewDecoder(r).Decode(v)
}
