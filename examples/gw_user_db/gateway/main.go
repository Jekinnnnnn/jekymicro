package main

import (
	"log"

	"github.com/asim/go-micro/v3/selector"
	"github.com/jekymicro/jekymicro"
	"github.com/jekymicro/jekymicro/gateway"
)

func main() {
	proxy, err := gateway.NewTCPProxy(":8082")
	if err != nil {
		log.Fatalf("[gateway] proxy init failed: %v", err)
	}

	appOpts, _, err := gateway.WithGateway(&gateway.GatewayOptions{
		HTTPAddr:        ":8081",
		UserServiceName: "gw-user-db-user",
		Selector:        selector.NewSelector(),
		Proxy:           proxy,
	})
	if err != nil {
		log.Fatalf("[gateway] init failed: %v", err)
	}

	app, err := jekymicro.New("gw-user-db-gateway",
		append(appOpts,
			jekymicro.WithVersion("1.0.0"),
			jekymicro.WithGRPCAddr(":9090"),
		)...,
	)
	if err != nil {
		log.Fatalf("[gateway] app init failed: %v", err)
	}

	log.Println("[gateway] starting on HTTP :8081, gRPC :9090, TCP proxy :8082")
	if err := app.Run(); err != nil {
		log.Fatalf("[gateway] run failed: %v", err)
	}
}
