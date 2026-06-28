package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/jekymicro/jekymicro"
	"github.com/jekymicro/jekymicro/data"
	"github.com/jekymicro/jekymicro/rank"
	rankdata "github.com/jekymicro/jekymicro/rank/data"
	"github.com/jekymicro/jekymicro/rank/internal/dispatch"
	rankstore "github.com/jekymicro/jekymicro/rank/store"
)

func main() {
	var rankJSONPath string
	var rankDataPath string
	flag.StringVar(&rankJSONPath, "rank-json", "./config/dev/rank.json", "path to rank.json config")
	flag.StringVar(&rankDataPath, "rank-data", "./rank_data", "path to rank data directory")

	st, err := rankstore.NewFileStore(rankDataPath)
	if err != nil {
		log.Fatal(err)
	}

	svc := rank.NewRankService(st)

	app, err := jekymicro.New("rank",
		jekymicro.WithVersion("1.0.0"),
		jekymicro.WithGRPCAddr(":9094"),
		jekymicro.WithDataHandlers(rankdata.NewData()),
		jekymicro.WithHandler(rank.RegisterRankService, svc),
		jekymicro.WithAfterStart(func() error {
			// Manual load of rank.json because app.New does not auto-apply DataHandlers.
			// TODO: migrate to framework-level DataLoader/DataHandlers auto-apply once available.
			raw, err := os.ReadFile(rankJSONPath)
			if err != nil {
				return fmt.Errorf("rank.json read failed at %s: %w", rankJSONPath, err)
			}
			dm := data.GetDataManager()
			handler, ok := dm.Get("rank.json")
			if !ok {
				return fmt.Errorf("rank.json data handler not registered")
			}
			validated, err := handler.Validate(raw)
			if err != nil {
				return err
			}
			if err := handler.Apply(validated); err != nil {
				return err
			}
			return dispatch.InitAllRank(st)
		}),
		jekymicro.WithBeforeStop(func() error {
			dispatch.CloseAllRank()
			if closer, ok := st.(io.Closer); ok {
				return closer.Close()
			}
			return nil
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
