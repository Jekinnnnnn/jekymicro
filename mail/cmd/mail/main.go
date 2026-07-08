package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/asim/go-micro/v3/selector"
	"github.com/jekymicro/jekymicro"
	"github.com/jekymicro/jekymicro/mail"
	mailconfig "github.com/jekymicro/jekymicro/mail/config"
	"github.com/jekymicro/jekymicro/registry/nacos"
)

func main() {
	// Parse flags early so we can read -config before creating the router.
	// jekymicro.New checks flag.Parsed() and skips its own parse if already done.
	if !flag.Parsed() {
		flag.Parse()
	}

	cfg, err := mailconfig.LoadMailConfig(configPath())
	if err != nil {
		log.Fatalf("mail: load config failed: %v", err)
	}

	router, err := mail.NewMailRouter(cfg)
	if err != nil {
		log.Fatalf("mail: init router failed: %v", err)
	}

	reg, err := nacos.NewRegistry(nacos.RegistryArgs{
		Addrs:     cfg.Nacos["mail"].Addr,
		Namespace: cfg.Nacos["mail"].NamespaceId,
		Group:     cfg.Nacos["mail"].Group,
		Weight:    cfg.Weight,
	})
	if err != nil {
		log.Fatalf("mail: init registry failed: %v", err)
	}

	app, err := jekymicro.New("mail",
		jekymicro.WithGRPCAddr(cfg.GRPCListenAddr),
		jekymicro.WithRegistry(reg),
		jekymicro.WithSelector(selector.NewSelector(selector.Registry(reg))),
		jekymicro.WithDBService(router),
		jekymicro.WithBeforeStop(func() error {
			return router.Close()
		}),
	)
	if err != nil {
		log.Fatalf("mail: init app failed: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("mail: run failed: %v", err)
	}
}

// configPath returns the value of the -config flag if set,
// otherwise the framework-style default path.
func configPath() string {
	if f := flag.Lookup("config"); f != nil {
		if v := f.Value.String(); v != "" {
			return v
		}
	}
	return defaultConfigPath()
}

func defaultConfigPath() string {
	exePath, err := os.Executable()
	if err != nil {
		return "./config/dev/mail@dev.yaml"
	}
	return filepath.Join(filepath.Dir(exePath), "..", "config", "dev", "mail@dev.yaml")
}
