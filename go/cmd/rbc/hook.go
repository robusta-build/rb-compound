package main

import (
	"math/rand/v2"
	"os"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/hook"
)

type hookCommand struct{}

func (hookCommand) Name() string { return "hook" }

// Run is the hook command: SessionStart, the ATW guards, the run report guards, the push guard and the refusal journal; arguments after `hook` are ignored.
func (hookCommand) Run(_ []string, stdio cli.Stdio) int {
	return hook.Run(stdio, hook.Deps{Env: os.LookupEnv, Executable: os.Executable, Draw: rand.Float64,
		Open: harness.Open, Reports: harness.OpenReports, Journal: harness.OpenJournal, Now: time.Now})
}
