package main

import (
	"log"
	"net"

	"github.com/jekymicro/jekymicro"
	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/user"
	usernet "github.com/jekymicro/jekymicro/user/net"
)

func main() {
	wp := usernet.InitAllWriteWorker()

	svc := user.New(user.WithWriterPool(wp))
	svc.RegisterModule(&demoModule{})

	ln, err := net.Listen("tcp", ":9091")
	if err != nil {
		log.Fatalf("[user] listen failed: %v", err)
	}

	var application jekymicro.Application
	application, err = jekymicro.New("gw-user-db-user",
		jekymicro.WithVersion("1.0.0"),
		jekymicro.WithGRPCAddr(":9092"),
		jekymicro.WithCustomListener(ln),
		jekymicro.WithPacketHandler(svc),
		jekymicro.WithAfterStart(func() error {
			user.SetDBClient(db.NewDBClient(application.Client()), "gw-user-db-db")
			log.Println("[user] DB client configured via service discovery")
			return nil
		}),
	)
	if err != nil {
		log.Fatalf("[user] init failed: %v", err)
	}

	log.Println("[user] starting on TCP :9091, gRPC :9092")
	if err := application.Run(); err != nil {
		log.Fatalf("[user] run failed: %v", err)
	}
}
