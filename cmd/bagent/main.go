package main

import (
	"os"

	"github.com/Hassan-ach/bagent/internal/bootstrap"
	"github.com/Hassan-ach/bagent/internal/cli"
)

func main() { os.Exit(cli.Main(bootstrap.Adapters()...)) }
