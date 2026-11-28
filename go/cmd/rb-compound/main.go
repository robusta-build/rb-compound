// Command rb-compound — the executable of the plugin; it registers `version` and `frontmatter`.
//
// Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-41, R-GOFOUNDATION-42, R-GOFOUNDATION-43
//
// Design: features/frontmatter/frontmatter-parser/frontmatter-parser.design.md
// Requirements: R-FRONTPARSER-81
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

type frontmatterCommand struct{}

func (frontmatterCommand) Name() string { return "frontmatter" }

// Run prints the usage on stderr and returns 1: no command is delivered yet.
func (frontmatterCommand) Run(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		fmt.Fprintf(stdio.Err, "rb-compound frontmatter: unknown command %q\n", args[0])
	}
	fmt.Fprint(stdio.Err, "usage: rb-compound frontmatter <command>\nno command in this version\n")
	return 1
}

func commands() []cli.Command {
	return []cli.Command{versionCommand{}, frontmatterCommand{}}
}

func main() {
	stdio := cli.Stdio{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	os.Exit(cli.Dispatch(commands(), os.Args[1:], stdio))
}
