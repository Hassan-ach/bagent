package main

import (
	"fmt"
	"os"

	"github.com/Hassan-ach/bagent/internal/bootstrap"
	"github.com/Hassan-ach/bagent/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, os.Stderr, bootstrap.Adapters()...); err != nil {
		fmt.Fprintln(os.Stderr, "bagent:", err)
		os.Exit(1)
	}
}
