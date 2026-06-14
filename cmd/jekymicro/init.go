package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func initServiceCmd() {
	var (
		name = flag.String("name", "", "service name (required)")
		env  = flag.String("env", "dev", "default environment")
	)
	flag.Parse()

	if *name == "" {
		fmt.Fprintln(os.Stderr, "Error: -name is required")
		flag.Usage()
		os.Exit(1)
	}

	serviceDir := *name
	if err := os.MkdirAll(serviceDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "create service dir failed: %v\n", err)
		os.Exit(1)
	}

	dirs := []string{
		"cmd",
		"config",
		"internal/micro_handler/grpc",
		"const",
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(serviceDir, d), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "create dir %s failed: %v\n", d, err)
			os.Exit(1)
		}
	}

	// Generate main.go
	mainGo := fmt.Sprintf(mainGoTemplate, *name)
	if err := os.WriteFile(filepath.Join(serviceDir, "cmd", "main.go"), []byte(mainGo), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write main.go failed: %v\n", err)
		os.Exit(1)
	}

	// Generate config yaml
	yamlContent := fmt.Sprintf(yamlTemplate, *name, *env, *name)
	if err := os.WriteFile(filepath.Join(serviceDir, "config", fmt.Sprintf("%s@%s.yaml", *name, *env)), []byte(yamlContent), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write yaml failed: %v\n", err)
		os.Exit(1)
	}

	// Generate const.go
	constContent := strings.ReplaceAll(constTemplate, "{{NAME}}", *name)
	if err := os.WriteFile(filepath.Join(serviceDir, "const", "const.go"), []byte(constContent), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write const.go failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Service '%s' initialized.\n", *name)
}

var mainGoTemplate = `package main

import (
	"log"

	"github.com/jekymicro/jekymicro"
)

func main() {
	app, err := jekymicro.New("%s",
		jekymicro.WithVersion("1.0.0"),
		jekymicro.WithBeforeStart(func() error {
			log.Println("service starting...")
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
`

var yamlTemplate = `---
BinName: "%s"
Version: "1.0.0"
GRPCListenAddr: ":0"
PPROFAddr: ":0"
Log:
  Level: "debug"
  FilePath: "./zaplog/"
Nacos:
  %s:
    Addr: ["127.0.0.1:8848"]
    Group: "yaml"
    NamespaceId: "%s_dev"
    DataId: "%s.yaml"
Service: {}
`

var constTemplate = `package const

const (
	ServiceName = "{{NAME}}"
)
`
