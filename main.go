package main

import (
	"os"

	"github.com/fecailabs/whoisdiff/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
