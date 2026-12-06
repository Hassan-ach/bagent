// bgt is the short alias for bagent. It shares the exact same entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/bagi/bagent/internal/bootstrap"
	"github.com/bagi/bagent/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, os.Stderr, bootstrap.Adapters()...); err != nil {
		fmt.Fprintln(os.Stderr, "bgt:", err)
		os.Exit(1)
	}
}
