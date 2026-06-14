package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: jekymicro <command> [options]")
		fmt.Println("")
		fmt.Println("Commands:")
		fmt.Println("  init-service    Initialize a new microservice skeleton")
		fmt.Println("  gen-data        Generate Go data handlers from JSON datasrc")
		fmt.Println("")
		os.Exit(1)
	}

	cmd := os.Args[1]
	os.Args = append([]string{os.Args[0]}, os.Args[2:]...)

	switch cmd {
	case "init-service":
		initServiceCmd()
	case "gen-data":
		genDataCmd()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		os.Exit(1)
	}
}
