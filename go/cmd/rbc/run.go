package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const exitRunRefused = 5

// runCommand is the subcommand `run`; an empty Cwd reads the working directory.
type runCommand struct{ Cwd string }

func (runCommand) Name() string { return "run" }

// Run is `rbc run start <target> [--reset]`: it prints `created <id>` or `resumed <id>`; exit 5 when the run of another target is open.
func (c runCommand) Run(args []string, stdio cli.Stdio) int {
	if len(args) == 0 || args[0] != "start" {
		return runFail(stdio, exitUsage, "usage: run start <target> [--reset]")
	}
	target, reset, err := startArguments(args[1:])
	if err != nil {
		return runFail(stdio, exitUsage, err.Error())
	}
	dir := c.Cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	store, err := harness.Open(dir)
	if err != nil {
		return runFail(stdio, exitNotRepository, err.Error())
	}
	started, err := store.StartRun(target, time.Now(), reset)
	var open *harness.RunOpenError
	switch {
	case errors.As(err, &open):
		return runFail(stdio, exitRunRefused, open.Error())
	case err != nil:
		return runFail(stdio, exitWriteFailure, err.Error())
	}
	verb := "created"
	if started.Resumed {
		verb = "resumed"
	}
	fmt.Fprintf(stdio.Out, "%s %s\n", verb, started.ID)
	return 0
}

func startArguments(args []string) (target string, reset bool, err error) {
	for _, a := range args {
		switch {
		case a == "--reset":
			reset = true
		case strings.HasPrefix(a, "-"):
			return "", false, fmt.Errorf("unknown option %q", a)
		case target != "":
			return "", false, fmt.Errorf("unexpected argument %q", a)
		default:
			target = a
		}
	}
	if strings.TrimSpace(target) == "" {
		return "", false, errors.New("usage: run start <target> [--reset]")
	}
	return target, reset, nil
}

func runFail(stdio cli.Stdio, code int, message string) int {
	fmt.Fprintf(stdio.Err, "rbc run: %s\n", strings.Join(strings.Fields(message), " "))
	return code
}
