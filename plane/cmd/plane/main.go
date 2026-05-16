package main

import (
	"fmt"
	"os"

	"github.com/makeplane/plane-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "plane: %v\n", err)
		os.Exit(1)
	}
}
