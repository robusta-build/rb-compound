// Command rb-compound — the executable of the plugin; this story registers `version` only.
//
// Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-41, R-GOFOUNDATION-42, R-GOFOUNDATION-43
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

// sources is set at link time by cmd/build.
var sources = "dev"

type versionCommand struct{}

func (versionCommand) Name() string { return "version" }

func (versionCommand) Run(_ []string, stdio cli.Stdio) int {
	prefix := sources
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	fmt.Fprintf(stdio.Out, "rb-compound %s/%s %s\n", runtime.GOOS, runtime.GOARCH, prefix)
	return 0
}

func main() {
	stdio := cli.Stdio{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	os.Exit(cli.Dispatch([]cli.Command{versionCommand{}}, os.Args[1:], stdio))
}
