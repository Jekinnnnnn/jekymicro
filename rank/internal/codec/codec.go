package rankcodec

import (
	"bytes"
	"encoding/gob"

	"github.com/jekymicro/jekymicro/rank/internal/model"
)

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
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func Unmarshal(data []byte, v interface{}) error {
	return gob.NewDecoder(bytes.NewReader(data)).Decode(v)
}
