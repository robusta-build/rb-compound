// Subcommand `config` — checks, shows and initialises `rbc.yaml` through internal/config.
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-21, R-PROJECTCONFIG-22, R-PROJECTCONFIG-23, R-PROJECTCONFIG-24
//
// Design: features/agent-iteration-3/ticket-key/ticket-key.design.md
// Requirements: R-TICKETKEY-23, R-TICKETKEY-24, R-TICKETKEY-26
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-82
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

const configUsage = "usage: config check|show|init [<project path>] | config get <key> [<project path>]"

// configCommand is the subcommand `config`; an empty Cwd reads the working directory.
type configCommand struct{ Cwd string }

func (configCommand) Name() string { return "config" }

// Run dispatches `config check|show|get|init`: 0 done, 1 invalid or refused, 5 bad usage.
func (c configCommand) Run(args []string, stdio cli.Stdio) int {
	if len(args) > 0 && args[0] == "get" {
		return c.get(args[1:], stdio)
	}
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
	for _, v := range effective(cfg) {
		line := v.Key + " " + string(v.Source)
		if v.Source != config.Session {
			line += " " + v.Value
		}
		lines = append(lines, line)
	}
	fmt.Fprintln(stdio.Out, strings.Join(lines, "\n"))
	return 0
}

func effective(cfg config.Config) []config.Value {
	return append(append(config.AgentValues(cfg), harness.Effective(cfg)...), append(config.StoryValues(cfg), config.AuditValues(cfg))...)
}

// get prints the effective value of one dotted key: 0 printed, 1 invalid rbc.yaml, 5 bad usage.
func (c configCommand) get(args []string, stdio cli.Stdio) int {
	if len(args) == 0 || len(args) > 2 {
		return configUsageError(stdio, "get takes a key and an optional project path")
	}
	root, ok := c.root(args[1:], stdio)
	if !ok {
		return exitCheckUsage
	}
	cfg, err := config.Load(root)
	if err != nil {
		fmt.Fprintln(stdio.Err, config.Line(err))
		return 1
	}
	for _, v := range effective(cfg) {
		if v.Key == args[0] {
			value := v.Value
			if v.Source == config.Session {
				value = string(config.Session)
			}
			fmt.Fprintln(stdio.Out, value)
			return 0
		}
	}
	return configUsageError(stdio, fmt.Sprintf("unknown key %q", args[0]))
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
