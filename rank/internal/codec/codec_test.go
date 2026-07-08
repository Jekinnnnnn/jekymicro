package rankcodec

import (
	"testing"

	"github.com/jekymicro/jekymicro/rank/internal/model"
	"github.com/stretchr/testify/require"
)

func TestRankItemRoundTrip(t *testing.T) {
	in := rankmodel.RankItem{ID: "u1", Score: 100, ScoreTime: 1.5, Timestamp: 1234567890}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.RankItem
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestDBSaveRankRoundTrip(t *testing.T) {
	in := rankmodel.DBSaveRank{
		Period: 1,
		LastList: []rankmodel.RankItem{
			{ID: "u1", Score: 100, ScoreTime: 1.5, Timestamp: 1234567890},
		},
		List: []rankmodel.RankItem{
			{ID: "u2", Score: 200, ScoreTime: 2.5, Timestamp: 1234567891},
		},
	}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.DBSaveRank
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestRankListReqRoundTrip(t *testing.T) {
	in := rankmodel.RankListReq{RankID: "r1", RankConfigID: "c1", From: 1, To: 10, Period: 0}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.RankListReq
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestRankListRespRoundTrip(t *testing.T) {
	in := rankmodel.RankListResp{
		Status:   1,
		Period:   2,
		LeftTime: 3600,
		Items: []rankmodel.RankItem{
			{ID: "u1", Score: 100, ScoreTime: 1.5, Timestamp: 1234567890},
		},
	}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.RankListResp
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestGetMyRankReqRoundTrip(t *testing.T) {
	in := rankmodel.GetMyRankReq{RankID: "r1", RankConfigID: "c1", ID: "u1"}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.GetMyRankReq
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestGetMyRankRespRoundTrip(t *testing.T) {
	in := rankmodel.GetMyRankResp{Rank: 1, Score: 100}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.GetMyRankResp
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestScoreReqRoundTrip(t *testing.T) {
	in := rankmodel.ScoreReq{RankID: "r1", RankConfigID: "c1", ID: "u1", Score: 100, ScoreTime: 1.5}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.ScoreReq
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestScoreRespRoundTrip(t *testing.T) {
	in := rankmodel.ScoreResp{Rank: 1, Score: 100}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.ScoreResp
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}

func TestUnmarshalSizeLimit(t *testing.T) {
	bigID := make([]byte, maxDecodeSize+1)
	for i := range bigID {
		bigID[i] = 'x'
	}
	in := rankmodel.RankItem{ID: string(bigID), Score: 1}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.RankItem
	require.Error(t, Unmarshal(b, &out))
}

func TestStatusRespRoundTrip(t *testing.T) {
	in := rankmodel.StatusResp{Status: 1, Period: 2, LeftTime: 3600}
	b, err := Marshal(in)
	require.NoError(t, err)
	var out rankmodel.StatusResp
	require.NoError(t, Unmarshal(b, &out))
	require.Equal(t, in, out)
}
