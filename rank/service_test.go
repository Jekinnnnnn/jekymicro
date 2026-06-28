package rank

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/asim/go-micro/v3"
	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/data"
	"github.com/jekymicro/jekymicro/pool"
	"github.com/jekymicro/jekymicro/rank/internal/dispatch"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	rankstore "github.com/jekymicro/jekymicro/rank/store"
	"github.com/stretchr/testify/require"
)

func TestRankServiceIntegration(t *testing.T) {
	ctx := context.Background()

	// 0. Load a test rank config so that score updates can resolve the config.
	require.NoError(t, data.GetDataManager().BatchApplyData(map[string][]byte{
		"rank.json": []byte(`{"test-rank-1":{"rankCnt":100,"showCnt":100,"lowest":0,"start":"2026-01-01 00:00:00","stop":"2026-12-31 23:59:59","cycleInterval":86400,"args":{"start":"00:00:00","end":"23:59:59"}}}`),
	}))

	// 1. Init goroutine pool (required by AsyncQuery / dispatch internals).
	require.NoError(t, pool.Init(10))
	defer pool.Release()

	// 2. Create a temporary FileStore for persistence.
	tmpDir, err := os.MkdirTemp("", "rank-service-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	store, err := rankstore.NewFileStore(tmpDir)
	require.NoError(t, err)
	defer func() {
		if c, ok := store.(interface{ Close() error }); ok {
			_ = c.Close()
		}
	}()

	// 3. Bootstrap dispatch layer with the store.
	require.NoError(t, dispatch.InitAllRank(store))
	defer dispatch.CloseAllRank()

	// 4. Create a local go-micro service.
	srv := micro.NewService(
		micro.Name("rank-test-service"),
		micro.Address("127.0.0.1:0"), // random port
		micro.Metadata(map[string]string{"content-type": "application/json"}),
	)
	srv.Init()

	// 5. Register RankService.
	rankSvc := NewRankService(store)
	require.NoError(t, RegisterRankService(srv.Server(), rankSvc))

	// 6. Start server in background.
	go func() {
		_ = srv.Run()
	}()
	defer srv.Server().Stop()

	// Wait for server to be ready.
	time.Sleep(200 * time.Millisecond)

	// 7. Create client.
	cli := micro.NewService(micro.Name("rank-test-client"))
	cli.Init()
	require.NoError(t, cli.Client().Init(client.ContentType("application/json")))

	// Use direct addressing since we have no registry.
	rankClient := NewRankClient(cli.Client(), "rank-test-service")
	opts := []client.CallOption{client.WithAddress(srv.Server().Options().Address)}

	// 8. Set a score and verify.
	scoreReq := rankmodel.ScoreReq{
		RankID:       "test-rank-1",
		RankConfigID: "test-rank-1",
		ID:           "user-1",
		Score:        100,
	}

	scoreResp, err := rankClient.SetScore(ctx, scoreReq, opts...)
	require.NoError(t, err)
	require.NotNil(t, scoreResp)
	require.Equal(t, uint64(100), scoreResp.Score)

	// 9. Query rank list and verify the score is present.
	listReq := rankmodel.RankListReq{
		RankID:       "test-rank-1",
		RankConfigID: "test-rank-1",
		From:         1,
		To:           10,
	}

	listResp, err := rankClient.RankList(ctx, listReq, opts...)
	require.NoError(t, err)
	require.NotNil(t, listResp)
	require.Len(t, listResp.Items, 1)
	require.Equal(t, "user-1", listResp.Items[0].ID)
	require.Equal(t, uint64(100), listResp.Items[0].Score)
}
