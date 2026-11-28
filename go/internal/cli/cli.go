// Package cli — subcommand dispatch shared by the executable and its later subcommands.
//
// Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-41, R-GOFOUNDATION-43
package cli

import (
	"fmt"
	"io"
	"strings"
)

type Stdio struct {
	In       io.Reader
	Out, Err io.Writer
}

type Command interface {
	Name() string
	// Run returns the process exit code; it never calls os.Exit.
	Run(args []string, stdio Stdio) int
}

// Dispatch runs the command named by args[0]; usage on stderr and 1 when absent or unknown.
func Dispatch(commands []Command, args []string, stdio Stdio) int {
	if len(args) > 0 {
		for _, c := range commands {
			if c.Name() == args[0] {
				return c.Run(args[1:], stdio)
			}
		}
		fmt.Fprintf(stdio.Err, "rb-compound: unknown subcommand %q\n", args[0])
	}
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.Name()
	}
	fmt.Fprintf(stdio.Err, "usage: rb-compound <subcommand> [args]\nsubcommands: %s\n", strings.Join(names, ", "))
	return 1
}
