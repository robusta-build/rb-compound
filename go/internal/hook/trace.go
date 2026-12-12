package hook

import (
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

// NewTracer is the tracer of the deps: it reads the audit key of the project and the run key of the worktree through them; nil without the audit dependencies.
func NewTracer(deps Deps) trace.Tracer {
	if deps.Env == nil || deps.Audit == nil || deps.AuditConfig == nil {
		return nil
	}
	dataDir, _ := deps.Env("CLAUDE_PLUGIN_DATA")
	return trace.New(trace.Deps{
		DataDir: dataDir,
		Journal: func(cwd string) (audit.Journal, bool) { return auditJournal(deps, cwd) },
		Run:     func(cwd string) *string { return runOf(deps, cwd) },
		Load:    trace.SystemLoad,
		Now:     func() time.Time { return nowOf(deps) },
	})
}

// auditJournal is the journal of the data folder when the rbc.yaml of the project of cwd turns the audit on.
func auditJournal(deps Deps, cwd string) (audit.Journal, bool) {
	var none audit.Journal
	if deps.Env == nil || deps.Audit == nil || deps.AuditConfig == nil || cwd == "" {
		return none, false
	}
	dataDir, _ := deps.Env("CLAUDE_PLUGIN_DATA")
	if dataDir == "" {
		return none, false
	}
	root := findProject(cwd)
	if root == "" {
		root = cwd
	}
	cfg, err := deps.AuditConfig(root)
	if err != nil || cfg.Audit == nil || !*cfg.Audit {
		return none, false
	}
	return deps.Audit(dataDir, deps.Version), true
}

// runOf is the id of the run key of the worktree of cwd; nil outside a run.
func runOf(deps Deps, cwd string) *string {
	if deps.Open == nil {
		return nil
	}
	store, err := deps.Open(cwd)
	if err != nil {
		return nil
	}
	return store.Run()
}

// record hands one event to the tracer after the verdict is written; a failure or a panic of the trace is dropped.
func record(deps Deps, ev Event, d *trace.Decision) {
	if deps.Trace == nil {
		return
	}
	defer func() { _ = recover() }()
	deps.Trace.Record(traceEvent(ev), d)
}

func traceEvent(ev Event) trace.Event {
	t := trace.Event{Name: ev.HookEventName, Session: ev.SessionID, Cwd: ev.Cwd, AgentID: ev.AgentID, AgentType: ev.AgentType,
		ToolName: ev.ToolName, ToolUseID: ev.ToolUseID, ToolInput: ev.ToolInput, ToolResponse: ev.ToolResponse, Error: ev.Error,
		BackgroundTasks: ev.BackgroundTasks, LastMessage: ev.LastAssistantMessage, Project: findProject(ev.Cwd), Launcher: launcherOf(ev)}
	if ev.ToolName == "Bash" || ev.ToolName == "PowerShell" {
		t.Category = categoryOf(ev.ToolName, commandField(ev.ToolInput))
	}
	return t
}

// launchesAgent is true for the calls that start or resume an agent: they run no guard.
func launchesAgent(ev Event) bool {
	return ev.HookEventName == "PreToolUse" && (ev.ToolName == "Agent" || ev.ToolName == "SendMessage")
}

var (
	buildCommands = map[string][]string{"go": {"build", "run", "vet", "install", "generate"}, "cargo": {"build", "run", "check", "clippy"}, "npm": {"run", "install", "ci"},
		"pnpm": {"run", "install"}, "yarn": {"run", "install", "build"}}
	buildPrograms = []string{"make", "mvn", "gradle", "tsc", "cmake", "msbuild", "dotnet"}
	gitPrograms   = []string{"git", "gh", "glab"}
)

// categoryOf is tests, build, git or other: the first of these the simple commands of the shell reader hold.
func categoryOf(tool, command string) string {
	d := posix
	if tool == "PowerShell" {
		d = powershell
	}
	segs, err := readCommand(command, d)
	if err != nil {
		return "other"
	}
	best := "other"
	for _, c := range simpleCategories(segs, d, 0) {
		switch {
		case c == "tests":
			return c
		case c == "build" || c == "git" && best == "other":
			best = c
		}
	}
	return best
}

func simpleCategories(segs []shellSegment, d dialect, depth int) []string {
	var out []string
	for _, s := range segs {
		for _, sub := range s.subs {
			out = append(out, simpleCategories(sub, d, depth)...)
		}
		out = append(out, wordsCategory(s.words, d, depth)...)
	}
	return out
}

func wordsCategory(words []shellWord, d dialect, depth int) []string {
	for len(words) > 0 && (assignmentRe.MatchString(words[0].text) || programName(words[0].text) == "rtk") {
		words = words[1:]
	}
	if len(words) == 0 {
		return nil
	}
	name, rest := programName(words[0].text), words[1:]
	first := positionals(rest, 1)
	switch {
	case name == "go" && first == "test", name == "npm" && first == "test", name == "pytest", name == "cargo" && first == "test",
		name == "gradle" && first == "test", name == "mvn" && oneOf([]string{"test", "verify"}, positionalsAny(rest, "test", "verify")),
		name == "npx" && oneOf([]string{"vitest", "jest"}, first):
		return []string{"tests"}
	case oneOf(posixShells, name) && depth < maxNesting:
		if command, ok := optionCommand(rest); ok {
			return nested(command, posix, depth)
		}
	case (name == "powershell" || name == "pwsh") && depth < maxNesting:
		if command, ok := powershellCommand(rest); ok {
			return nested(command, powershell, depth)
		}
	case oneOf(gitPrograms, name):
		return []string{"git"}
	case oneOf(buildPrograms, name), oneOf(buildCommands[name], first) && name != "":
		return []string{"build"}
	}
	return nil
}

// positionalsAny is the first positional word among the goals, else the first positional word.
func positionalsAny(words []shellWord, goals ...string) string {
	for _, w := range words {
		if !strings.HasPrefix(w.text, "-") && oneOf(goals, w.text) {
			return w.text
		}
	}
	return positionals(words, 1)
}

func nested(command string, d dialect, depth int) []string {
	segs, err := readCommand(command, d)
	if err != nil {
		return nil
	}
	return simpleCategories(segs, d, depth+1)
}
