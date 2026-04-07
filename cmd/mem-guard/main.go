// Command mem-guard is the CLI for github.com/ProfHercules/mem-guard.
package main

import (
	"os"

	"github.com/ProfHercules/mem-guard/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
