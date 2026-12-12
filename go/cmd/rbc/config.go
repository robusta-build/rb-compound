// Subcommand `config` — checks, shows and initialises `rbc.yaml` through internal/config.
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-21, R-PROJECTCONFIG-22, R-PROJECTCONFIG-23, R-PROJECTCONFIG-24
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/config"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const configUsage = "usage: config check|show|init [<project path>]"

// configCommand is the subcommand `config`; an empty Cwd reads the working directory.
type configCommand struct{ Cwd string }

func (configCommand) Name() string { return "config" }

// Run dispatches `config check|show|init`: 0 done, 1 invalid or refused, 5 bad usage.
func (c configCommand) Run(args []string, stdio cli.Stdio) int {
	if len(args) == 0 || len(args) > 2 {
		return configUsageError(stdio, configUsage)
	}
	root, ok := c.root(args[1:], stdio)
	if !ok {
		return exitCheckUsage
	}
	switch args[0] {
	case "check":
		return configCheck(root, stdio)
	case "show":
		return configShow(root, stdio)
	case "init":
		return configInit(root, stdio)
	}
	return configUsageError(stdio, configUsage)
}

func configUsageError(stdio cli.Stdio, message string) int {
	fmt.Fprintf(stdio.Err, "rbc config: %s\n", message)
	return exitCheckUsage
}

func (c configCommand) root(rest []string, stdio cli.Stdio) (string, bool) {
	dir := c.Cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if len(rest) == 1 {
		dir = rest[0]
		if strings.HasPrefix(dir, "-") {
			configUsageError(stdio, fmt.Sprintf("unknown argument %q", dir))
			return "", false
		}
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		configUsageError(stdio, fmt.Sprintf("not a directory: %s", dir))
		return "", false
	}
	return config.Root(dir), true
}

func configCheck(root string, stdio cli.Stdio) int {
	if _, err := config.Load(root); err != nil {
		fmt.Fprintln(stdio.Out, config.Line(err))
		return 1
	}
	return 0
}

func configShow(root string, stdio cli.Stdio) int {
	cfg, err := config.Load(root)
	if err != nil {
		fmt.Fprintln(stdio.Out, config.Line(err))
		return 1
	}
	var lines []string
	for _, v := range append(config.AgentValues(cfg), harness.Effective(cfg)...) {
		line := v.Key + " " + string(v.Source)
		if v.Source != config.Session {
			line += " " + v.Value
		}
		lines = append(lines, line)
	}
	fmt.Fprintln(stdio.Out, strings.Join(lines, "\n"))
	return 0
}

func configInit(root string, stdio cli.Stdio) int {
	path, err := config.Init(root, config.Template(harness.Effective(config.Config{})))
	if errors.Is(err, config.ErrExists) {
		fmt.Fprintf(stdio.Err, "rbc.yaml exists: %s\n", path)
		return 1
	}
	if err != nil {
		fmt.Fprintf(stdio.Err, "rbc config: %s\n", err)
		return 1
	}
	fmt.Fprintln(stdio.Out, path)
	return 0
}
