package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const replayUsage = "usage: harness replay run --epic <path> --ref <git ref> [--budget <usd>] | harness replay report --dir <replay dir> [--transcript <file>] | harness replay compare <before.json> <after.json>"

var decimal = regexp.MustCompile(`^\d+(\.\d+)?$`)

func (c harnessCommand) replay(args []string, stdio cli.Stdio) int {
	if len(args) == 0 {
		return harnessFail(stdio, exitCheckUsage, replayUsage)
	}
	switch args[0] {
	case "run":
		return c.replayRun(args[1:], stdio)
	case "report":
		return c.replayReport(args[1:], stdio)
	case "compare":
		return c.replayCompare(args[1:], stdio)
	}
	return harnessFail(stdio, exitCheckUsage, replayUsage)
}

func (c harnessCommand) replayRun(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--epic", "--ref", "--budget"}, nil)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	if f["--epic"] == "" || f["--ref"] == "" {
		return harnessFail(stdio, exitCheckUsage, "missing --epic or --ref: "+replayUsage)
	}
	budget := 0.0
	if text, given := f["--budget"]; given {
		if budget, err = strconv.ParseFloat(text, 64); err != nil || !decimal.MatchString(text) || budget <= 0 {
			return harnessFail(stdio, exitCheckUsage, "--budget must be a decimal greater than 0")
		}
	}
	root := c.PluginRoot
	if root == "" {
		if root, err = pluginRootOf(); err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
	}
	epic := f["--epic"]
	if !filepath.IsAbs(epic) {
		epic = filepath.Join(c.dir(), epic)
	}
	rep, err := harness.PrepareReplay(harness.ReplayInput{Epic: epic, Ref: f["--ref"], PluginRoot: root, Budget: budget})
	var refusal *harness.ReplayRefusal
	if errors.As(err, &refusal) {
		fmt.Fprintln(stdio.Out, refusal.Error())
		return exitCheckFailed
	}
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	fmt.Fprintf(stdio.Out, "replay: %s\nclone: %s\ntranscript: %s\ncommand: %s\nreport: %s\nremove: rm -rf %s\n",
		rep.Dir, rep.Clone, rep.Transcript, rep.Command, rep.ReportCommand, rep.Dir)
	return 0
}

func (c harnessCommand) replayReport(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--dir", "--transcript"}, nil)
	if err != nil || f["--dir"] == "" {
		return harnessFail(stdio, exitCheckUsage, "usage: harness replay report --dir <replay dir> [--transcript <file>]")
	}
	transcript := f["--transcript"]
	if transcript == "" {
		transcript = filepath.Join(f["--dir"], "transcript.jsonl")
	}
	if _, err := os.Stat(f["--dir"]); err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	r, err := harness.BuildReplayReport(f["--dir"], transcript, time.Now())
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	path, err := harness.WriteReplayReport(f["--dir"], r)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	fmt.Fprintln(stdio.Out, path)
	return 0
}

func (c harnessCommand) replayCompare(args []string, stdio cli.Stdio) int {
	if len(args) != 2 {
		return harnessFail(stdio, exitCheckUsage, "usage: harness replay compare <before.json> <after.json>")
	}
	var reports [2]harness.ReplayReport
	for i, path := range args {
		var err error
		if reports[i], err = harness.ReadReplayReport(path); err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
	}
	cmp, err := harness.CompareReplay(reports[0], reports[1])
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, line := range cmp.Lines {
		fmt.Fprintln(stdio.Out, line)
	}
	for _, fail := range cmp.Fails {
		fmt.Fprintln(stdio.Out, "fail: "+fail)
	}
	if len(cmp.Fails) > 0 {
		return exitCheckFailed
	}
	return 0
}
