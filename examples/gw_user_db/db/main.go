package main

import (
	"log"

	"github.com/jekymicro/jekymicro"
	"github.com/jekymicro/jekymicro/db"
)

func main() {
	fs, router, err := db.NewFileStoreRouter("./db_data")
	if err != nil {
		log.Fatalf("[db] init filestore router failed: %v", err)
	}
	defer fs.Close()

	app, err := jekymicro.New("gw-user-db-db",
		jekymicro.WithVersion("1.0.0"),
		jekymicro.WithGRPCAddr(":9093"),
		jekymicro.WithDBService(router),
	)
	if err != nil {
		log.Fatalf("[db] init failed: %v", err)
	}

	log.Println("[db] starting on gRPC :9093")
	if err := app.Run(); err != nil {
		log.Fatalf("[db] run failed: %v", err)
	}
}
