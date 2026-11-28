package main

import (
	"math/rand/v2"
	"os"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/hook"
)

type hookCommand struct{}

func (hookCommand) Name() string { return "hook" }

// Run is the SessionStart hook; arguments after `hook` are ignored.
func (hookCommand) Run(_ []string, stdio cli.Stdio) int {
	return hook.Run(stdio, os.LookupEnv, os.Executable, rand.Float64)
}
