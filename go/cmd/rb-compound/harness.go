// Subcommand `harness` — writes, reads and updates `.harness-state.json` through internal/harness.
//
// Design: features/agent-iteration/drop-roadmap-prepare/drop-roadmap-prepare.design.md
// Requirements: R-DROPROADMAP-25, R-DROPROADMAP-26
//
// Design: features/harness-mechanics/atw-state-file/atw-state-file.design.md
// Requirements: R-ATWSTATEFILE-61, R-ATWSTATEFILE-62, R-ATWSTATEFILE-63
//
// Design: features/harness-mechanics/reintegration-check/reintegration-check.design.md
// Requirements: R-REINTCHECK-01, R-REINTCHECK-02, R-REINTCHECK-03, R-REINTCHECK-04
//
// Design: features/harness-mechanics/boundaries-gate/boundaries-gate.design.md
// Requirements: R-BOUNDARIESGATE-61, R-BOUNDARIESGATE-62, R-BOUNDARIESGATE-63, R-BOUNDARIESGATE-64
//
// Design: features/harness-mechanics/fixman-budgets/fixman-budgets.design.md
// Requirements: R-FIXMANBUDGETS-01, R-FIXMANBUDGETS-02, R-FIXMANBUDGETS-03, R-FIXMANBUDGETS-04, R-FIXMANBUDGETS-05
//
// Design: features/harness-delivery/merge-review/merge-review.design.md
// Requirements: R-MERGEREVIEW-01, R-MERGEREVIEW-07, R-MERGEREVIEW-21, R-MERGEREVIEW-22, R-MERGEREVIEW-23
//
// Design: features/harness-delivery/branch-tidy/branch-tidy.design.md
// Requirements: R-BRANCHTIDY-02, R-BRANCHTIDY-26, R-BRANCHTIDY-43, R-BRANCHTIDY-61
//
// Design: features/harness-delivery/permission-guard/permission-guard.design.md
// Requirements: R-PERMISSIONGUARD-65
//
// Design: features/harness-delivery/merge-gate/merge-gate.design.md
// Requirements: R-MERGEGATE-41, R-MERGEGATE-42
//
// Design: features/harness-delivery/forge-auto-merge/forge-auto-merge.design.md
// Requirements: R-FORGEAUTOMERGE-81, R-FORGEAUTOMERGE-82, R-FORGEAUTOMERGE-83
//
// Design: features/harness-tuning/modes-presets/modes-presets.design.md
// Requirements: R-MODESPRESETS-02, R-MODESPRESETS-04, R-MODESPRESETS-24
//
// Design: features/harness-tuning/harness-replay/harness-replay.design.md
// Requirements: R-HARNESSREPLAY-01, R-HARNESSREPLAY-07, R-HARNESSREPLAY-61, R-HARNESSREPLAY-62
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const (
	exitUsage         = 1
	exitNotRepository = 2
	exitAbsent        = 3
	exitWriteFailure  = 4

	exitCheckFailed = 1
	exitGatePending = 2
	exitCheckUsage  = 5
)

// harnessCommand is the subcommand `harness`; an empty Cwd reads the working directory, an empty PluginRoot or ConfigDir the environment.
type harnessCommand struct {
	Cwd        string
	PluginRoot string           // empty: CLAUDE_PLUGIN_ROOT, else three levels above the executable
	ConfigDir  string           // empty: CLAUDE_CONFIG_DIR, else ~/.claude
	CI         harness.CIReader // nil: the reader of the forge of origin
	Forge      harness.Forge    // nil: the adapter of the forge of origin
}

func (harnessCommand) Name() string { return "harness" }

func (c harnessCommand) Run(args []string, stdio cli.Stdio) int {
	if len(args) == 0 {
		return harnessFail(stdio, exitUsage, "usage: harness write|stop|finish|read|bump|attempt|check|verdict|tidy|forge|replay")
	}
	rest := args[1:]
	switch args[0] {
	case "write":
		return c.write(rest, stdio)
	case "stop":
		return c.stop(rest, stdio)
	case "finish":
		return c.finish(rest, stdio)
	case "read":
		return c.read(rest, stdio)
	case "bump":
		return c.bump(rest, stdio)
	case "attempt":
		return c.attempt(rest, stdio)
	case "check":
		return c.check(rest, stdio)
	case "verdict":
		return c.verdict(rest, stdio)
	case "tidy":
		return c.tidy(rest, stdio)
	case "forge":
		return c.forge(rest, stdio)
	case "replay":
		return c.replay(rest, stdio)
	}
	return harnessFail(stdio, exitUsage, fmt.Sprintf("unknown command %q", args[0]))
}

func harnessFail(stdio cli.Stdio, code int, message string) int {
	message = strings.Join(strings.Fields(message), " ")
	fmt.Fprintf(stdio.Err, "rb-compound harness: %s\n", message)
	return code
}

// harnessFailure maps a library error to its exit code; notRepositoryCode is 3 for read and 2 elsewhere.
func harnessFailure(stdio cli.Stdio, err error, notRepositoryCode int) int {
	var field *harness.FieldError
	var refusal *harness.LaunchRefusal
	switch {
	case errors.Is(err, harness.ErrNotRepository):
		return harnessFail(stdio, notRepositoryCode, err.Error())
	case errors.Is(err, harness.ErrAbsent):
		return harnessFail(stdio, exitAbsent, "no state file: run harness write first")
	case errors.As(err, &field), errors.As(err, &refusal), errors.Is(err, harness.ErrBudgetExhausted):
		return harnessFail(stdio, exitUsage, err.Error())
	}
	return harnessFail(stdio, exitWriteFailure, err.Error())
}

func (c harnessCommand) open(stdio cli.Stdio, notRepositoryCode int) (harness.StateStore, int) {
	dir := c.Cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	store, err := harness.Open(dir)
	if err != nil {
		return nil, harnessFailure(stdio, err, notRepositoryCode)
	}
	return store, 0
}

// flags reads `--name value` and `--name=value` pairs, plus the bare names in switches.
func flags(args []string, valued []string, switches []string) (map[string]string, error) {
	out := map[string]string{}
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case contains(switches, name) && !hasValue:
			out[name] = "true"
		case contains(valued, name):
			if !hasValue {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("missing value for %s", name)
				}
				i++
				value = args[i]
			}
			out[name] = value
		default:
			return nil, fmt.Errorf("unknown argument %q", args[i])
		}
	}
	return out, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (c harnessCommand) write(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--preset", "--batch", "--epic", "--deliver"}, []string{"--reset"})
	if err != nil {
		return harnessFail(stdio, exitUsage, err.Error())
	}
	preset := harness.Preset(f["--preset"])
	switch {
	case f["--preset"] == "":
		return harnessFail(stdio, exitUsage, "missing --preset atw|pmf")
	case preset != harness.ATW && preset != harness.PMF:
		return harnessFail(stdio, exitUsage, fmt.Sprintf("--preset must be atw or pmf, got %q", f["--preset"]))
	case strings.TrimSpace(f["--batch"]) == "":
		return harnessFail(stdio, exitUsage, "missing --batch <batch>")
	}
	deliver, delivering := f["--deliver"]
	if delivering {
		if err := harness.CheckDeliveryBranch(deliver); err != nil {
			return harnessFail(stdio, exitUsage, err.Error())
		}
		if preset == harness.PMF {
			return harnessFail(stdio, exitUsage, "delivery.branch: refused with --preset pmf")
		}
	}
	store, code := c.open(stdio, exitNotRepository)
	if store == nil {
		return code
	}
	launch, err := store.Launch(harness.LaunchRequest{Preset: preset, Batch: f["--batch"], Epic: f["--epic"], Reset: f["--reset"] == "true"})
	if err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	if delivering {
		if err := store.Deliver(deliver); err != nil {
			return harnessFailure(stdio, err, exitNotRepository)
		}
	}
	line := string(launch.Outcome) + " " + f["--batch"]
	if launch.Outcome == harness.Replaced {
		line = fmt.Sprintf("replaced %s by %s", launch.OldBatch, f["--batch"])
	}
	fmt.Fprintln(stdio.Out, line)
	if launch.Switched != "" {
		fmt.Fprintf(stdio.Out, "preset: %s -> %s\n", launch.Switched, preset)
	}
	if launch.Rollback != "" {
		fmt.Fprintf(stdio.Out, "rollback: git reset --hard %s\n", launch.Rollback)
	}
	if launch.Dirty {
		fmt.Fprintln(stdio.Out, "warning: uncommitted changes are outside the rollback")
	}
	return 0
}

func (c harnessCommand) stop(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--motive", "--detail"}, nil)
	if err != nil {
		return harnessFail(stdio, exitUsage, err.Error())
	}
	motive, err := harness.Parse(f["--motive"])
	if err != nil {
		return harnessFail(stdio, exitUsage, fmt.Sprintf("stop.motive: must be one digit from 1 to 7, got %q", f["--motive"]))
	}
	if strings.TrimSpace(f["--detail"]) == "" {
		return harnessFail(stdio, exitUsage, "stop.detail: must not be empty")
	}
	store, code := c.open(stdio, exitNotRepository)
	if store == nil {
		return code
	}
	if err := store.Stop(harness.Stop{Motive: motive, Detail: f["--detail"]}); err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	return 0
}

func (c harnessCommand) finish(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		return harnessFail(stdio, exitUsage, fmt.Sprintf("unknown argument %q", args[0]))
	}
	store, code := c.open(stdio, exitNotRepository)
	if store == nil {
		return code
	}
	if err := store.Finish(); err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	return 0
}

func (c harnessCommand) read(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		return harnessFail(stdio, exitUsage, fmt.Sprintf("unknown argument %q", args[0]))
	}
	store, code := c.open(stdio, exitAbsent)
	if store == nil {
		return code
	}
	state, err := store.Read()
	if err != nil {
		return harnessFailure(stdio, err, exitAbsent)
	}
	out, _ := json.MarshalIndent(state, "", "  ")
	fmt.Fprintf(stdio.Out, "%s\n", out)
	return 0
}

func (c harnessCommand) bump(args []string, stdio cli.Stdio) int {
	switch {
	case len(args) != 1:
		return harnessFail(stdio, exitUsage, "usage: harness bump hookRelaunches")
	case args[0] != string(harness.HookRelaunches):
		return harnessFail(stdio, exitUsage, fmt.Sprintf("counter %q: only hookRelaunches is bumped here", args[0]))
	}
	store, code := c.open(stdio, exitNotRepository)
	if store == nil {
		return code
	}
	remaining, err := store.Bump(harness.HookRelaunches)
	if err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	fmt.Fprintln(stdio.Out, remaining)
	return 0
}

func (c harnessCommand) attempt(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--bug", "--model", "--changed"}, nil)
	if err != nil {
		return harnessFail(stdio, exitUsage, err.Error())
	}
	switch {
	case strings.TrimSpace(f["--bug"]) == "":
		return harnessFail(stdio, exitUsage, "missing --bug <fix key>")
	case strings.TrimSpace(f["--model"]) == "":
		return harnessFail(stdio, exitUsage, "missing --model <id>")
	}
	store, code := c.open(stdio, exitNotRepository)
	if store == nil {
		return code
	}
	remaining, err := store.Attempt(f["--bug"], f["--model"], f["--changed"])
	var refusal *harness.Refusal
	if errors.As(err, &refusal) {
		fmt.Fprintln(stdio.Out, refusal.Error())
		return exitUsage
	}
	if err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	fmt.Fprintln(stdio.Out, remaining)
	return 0
}

const checkUsage = "usage: harness check reintegration <story path> | harness check boundaries [--epic <path>] [--base <ref>] | harness check report [--epic <path>] | harness check verdict | harness check clean | harness check tree --before <commit> --after <commit> | harness check permissions | harness check gate [--epic <path>] [--wait <seconds>] | harness check forge [github|gitlab]"

func (c harnessCommand) check(args []string, stdio cli.Stdio) int {
	switch {
	case len(args) == 0:
		return harnessFail(stdio, exitCheckUsage, checkUsage)
	case args[0] == "boundaries":
		return c.checkBoundaries(args[1:], stdio)
	case args[0] == "report":
		return c.checkReport(args[1:], stdio)
	case args[0] == "verdict":
		return c.checkVerdict(args[1:], stdio)
	case args[0] == "clean":
		return c.checkClean(args[1:], stdio)
	case args[0] == "tree":
		return c.checkTree(args[1:], stdio)
	case args[0] == "permissions":
		return c.checkPermissions(args[1:], stdio)
	case args[0] == "gate":
		return c.checkGate(args[1:], stdio)
	case args[0] == "forge":
		return c.checkForge(args[1:], stdio)
	case args[0] != "reintegration":
		return harnessFail(stdio, exitCheckUsage, fmt.Sprintf("unknown check %q", args[0]))
	case len(args) != 2:
		return harnessFail(stdio, exitCheckUsage, checkUsage)
	}
	given, path := args[1], args[1]
	if c.Cwd != "" && !filepath.IsAbs(path) {
		path = filepath.Join(c.Cwd, path)
	}
	failures, err := harness.CheckReintegration(path)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, f := range failures {
		fmt.Fprintf(stdio.Out, "%s: %s (brainstorm %s)\n", given, f.Reason, harness.BrainstormPath(given))
	}
	if len(failures) > 0 {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) checkBoundaries(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--epic", "--base"}, nil)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	dir := c.Cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	failures, err := harness.CheckBoundaries(harness.BoundariesInput{Dir: dir, Epic: f["--epic"], Base: f["--base"]})
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, failure := range failures {
		fmt.Fprintln(stdio.Out, failure.Line())
	}
	if len(failures) > 0 {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) dir() string {
	if c.Cwd != "" {
		return c.Cwd
	}
	dir, _ := os.Getwd()
	return dir
}

func (c harnessCommand) checkReport(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--epic"}, nil)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	failures, err := harness.CheckReport(harness.ReviewInput{Dir: c.dir(), Epic: f["--epic"]})
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, failure := range failures {
		fmt.Fprintln(stdio.Out, failure.Line())
	}
	if len(failures) > 0 {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) checkVerdict(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		return harnessFail(stdio, exitCheckUsage, fmt.Sprintf("unknown argument %q", args[0]))
	}
	check, err := harness.CheckVerdict(c.dir())
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, line := range check.Lines() {
		fmt.Fprintln(stdio.Out, line)
	}
	if check.State != harness.VerdictPassed {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) verdict(args []string, stdio cli.Stdio) int {
	switch {
	case len(args) == 0 || args[0] != "write":
		return harnessFail(stdio, exitUsage, "usage: harness verdict write (judgements on stdin)")
	case len(args) > 1:
		return harnessFail(stdio, exitUsage, fmt.Sprintf("unknown argument %q", args[1]))
	}
	input := stdio.In
	if input == nil {
		input = strings.NewReader("")
	}
	verdict, err := harness.WriteVerdict(c.dir(), input, time.Now())
	if err != nil {
		return harnessFailure(stdio, err, exitNotRepository)
	}
	fmt.Fprintln(stdio.Out, verdict.Head)
	return 0
}

func (c harnessCommand) checkGate(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--epic", "--wait"}, nil)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	seconds := 0
	if raw, given := f["--wait"]; given {
		if seconds, err = strconv.Atoi(raw); err != nil || seconds < 0 {
			return harnessFail(stdio, exitCheckUsage, fmt.Sprintf("--wait must be a non-negative integer, got %q", raw))
		}
	}
	gate, err := harness.CheckGate(harness.GateInput{Dir: c.dir(), Epic: f["--epic"], CI: c.CI, Wait: time.Duration(seconds) * time.Second})
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, line := range gate.Lines {
		fmt.Fprintln(stdio.Out, line.String())
	}
	switch gate.Result {
	case harness.GateFail:
		return exitCheckFailed
	case harness.GatePending:
		return exitGatePending
	}
	return 0
}

func (c harnessCommand) checkClean(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		return harnessFail(stdio, exitCheckUsage, fmt.Sprintf("unknown argument %q", args[0]))
	}
	paths, err := harness.CheckClean(c.dir())
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, path := range paths {
		fmt.Fprintln(stdio.Out, path)
	}
	if len(paths) > 0 {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) checkTree(args []string, stdio cli.Stdio) int {
	f, err := flags(args, []string{"--before", "--after"}, nil)
	switch {
	case err != nil:
		return harnessFail(stdio, exitCheckUsage, err.Error())
	case f["--before"] == "":
		return harnessFail(stdio, exitCheckUsage, "missing --before <commit>")
	case f["--after"] == "":
		return harnessFail(stdio, exitCheckUsage, "missing --after <commit>")
	}
	paths, err := harness.CheckTree(c.dir(), f["--before"], f["--after"])
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, path := range paths {
		fmt.Fprintln(stdio.Out, path)
	}
	if len(paths) > 0 {
		return exitCheckFailed
	}
	return 0
}

func (c harnessCommand) checkPermissions(args []string, stdio cli.Stdio) int {
	if len(args) > 0 {
		return harnessFail(stdio, exitCheckUsage, fmt.Sprintf("unknown argument %q", args[0]))
	}
	root := c.PluginRoot
	if root == "" {
		var err error
		if root, err = pluginRootOf(); err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
	}
	config := c.ConfigDir
	if config == "" {
		config = os.Getenv("CLAUDE_CONFIG_DIR")
	}
	if config == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
		config = filepath.Join(home, ".claude")
	}
	project := c.dir()
	if top, err := exec.Command("git", "-C", project, "rev-parse", "--show-toplevel").Output(); err == nil {
		project = filepath.FromSlash(strings.TrimRight(string(top), "\r\n"))
	}
	failures, err := harness.CheckPermissions(harness.PermissionsInput{
		Template: filepath.Join(root, "hooks", "permissions.template.json"), ConfigDir: config, Project: project})
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, f := range failures {
		fmt.Fprintln(stdio.Out, f.Line())
	}
	if len(failures) > 0 {
		return exitCheckFailed
	}
	return 0
}

// pluginRootOf is CLAUDE_PLUGIN_ROOT, else three levels above the executable, as `hook` finds skills/.
func pluginRootOf() (string, error) {
	if v := os.Getenv("CLAUDE_PLUGIN_ROOT"); v != "" {
		return v, nil
	}
	path, err := os.Executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return "", fmt.Errorf("cannot locate the plugin folder: %w", err)
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(path))), nil
}

func (c harnessCommand) tidy(args []string, stdio cli.Stdio) int {
	const usage = "usage: harness tidy run | harness tidy push"
	if len(args) != 1 || (args[0] != "run" && args[0] != "push") {
		return harnessFail(stdio, exitCheckUsage, usage)
	}
	var line string
	var err error
	if args[0] == "run" {
		var tidy harness.Tidy
		tidy, err = harness.TidyRun(c.dir())
		line = tidy.Before
	} else {
		var pushed harness.Pushed
		pushed, err = harness.TidyPush(c.dir())
		line = fmt.Sprintf("pushed %s %s %s", pushed.Remote, pushed.Branch, pushed.Head)
	}
	var failure *harness.TidyFailure
	if errors.As(err, &failure) {
		for _, l := range failure.Lines() {
			fmt.Fprintln(stdio.Out, l)
		}
		return exitCheckFailed
	}
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	fmt.Fprintln(stdio.Out, line)
	return 0
}

func (c harnessCommand) checkForge(args []string, stdio cli.Stdio) int {
	in := harness.ForgeInput{Dir: c.dir(), Forge: c.Forge}
	switch {
	case len(args) == 1 && (args[0] == string(harness.ForgeGitHub) || args[0] == string(harness.ForgeGitLab)):
		in.Kind = harness.ForgeKind(args[0])
	case len(args) > 0:
		return harnessFail(stdio, exitCheckUsage, "usage: harness check forge [github|gitlab]")
	}
	settings, err := harness.CheckForge(in)
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	for _, setting := range settings {
		fmt.Fprintln(stdio.Out, setting.Line())
	}
	if len(settings) > 0 {
		return exitCheckFailed
	}
	return 0
}

const forgeUsage = "usage: harness forge open-pr [--epic <path>] | harness forge auto-merge [--cancel]"

func (c harnessCommand) forge(args []string, stdio cli.Stdio) int {
	if len(args) == 0 || (args[0] != "open-pr" && args[0] != "auto-merge") {
		return harnessFail(stdio, exitCheckUsage, forgeUsage)
	}
	in := harness.ForgeInput{Dir: c.dir(), Forge: c.Forge}
	run := harness.RequestAutoMerge
	if args[0] == "open-pr" {
		f, err := flags(args[1:], []string{"--epic"}, nil)
		if err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
		in.Epic, run = f["--epic"], harness.OpenPullRequest
	} else {
		f, err := flags(args[1:], nil, []string{"--cancel"})
		if err != nil {
			return harnessFail(stdio, exitCheckUsage, err.Error())
		}
		if f["--cancel"] == "true" {
			run = harness.CancelAutoMerge
		}
	}
	result, err := run(in)
	var failure *harness.ForgeFailure
	if errors.As(err, &failure) {
		fmt.Fprintln(stdio.Out, failure.Error())
		return exitCheckFailed
	}
	if err != nil {
		return harnessFail(stdio, exitCheckUsage, err.Error())
	}
	fmt.Fprintln(stdio.Out, result.Line())
	return 0
}
