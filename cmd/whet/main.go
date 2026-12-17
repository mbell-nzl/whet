package main

import (
	"fmt"
	"io"
	"os"
	_ "time/tzdata"

	"github.com/mbell-nzl/whet/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	err := cli.ExecuteArgs(args, stdout, stderr)
	if err == nil {
		return 0
	}
	if !cli.IsRenderedError(err) {
		_, _ = fmt.Fprintln(stderr, err)
	}
	return 1
}
