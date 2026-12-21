// Package hook — the hook command: SessionStart context and reminder, the ATW guards of Stop, SubagentStop and PreToolUse, the run report guards of SubagentStart, SubagentStop and PreToolUse, the push guard of PreToolUse on Bash and PowerShell, the refusal journal of PermissionDenied, and the trace of each event after its verdict.
//
// Design: features/frontmatter/frontmatter-hook/frontmatter-hook.design.md
// Requirements: R-FRONTHOOK-02, R-FRONTHOOK-21, R-FRONTHOOK-22, R-FRONTHOOK-23, R-FRONTHOOK-24, R-FRONTHOOK-41, R-FRONTHOOK-42, R-FRONTHOOK-43, R-FRONTHOOK-44, R-FRONTHOOK-45, R-FRONTHOOK-46, R-FRONTHOOK-61
//
// Design: features/harness-mechanics/__done/atw-stop-hook/atw-stop-hook.design.md
// Requirements: R-ATWSTOPHOOK-01, R-ATWSTOPHOOK-02, R-ATWSTOPHOOK-03, R-ATWSTOPHOOK-04, R-ATWSTOPHOOK-05, R-ATWSTOPHOOK-06, R-ATWSTOPHOOK-21, R-ATWSTOPHOOK-22, R-ATWSTOPHOOK-23, R-ATWSTOPHOOK-24, R-ATWSTOPHOOK-25, R-ATWSTOPHOOK-26, R-ATWSTOPHOOK-41, R-ATWSTOPHOOK-42, R-ATWSTOPHOOK-61, R-ATWSTOPHOOK-62, R-ATWSTOPHOOK-63, R-ATWSTOPHOOK-82, R-ATWSTOPHOOK-83
//
// Design: features/harness-mechanics/__done/run-report/run-report.design.md
// Requirements: R-RUNREPORT-01, R-RUNREPORT-02, R-RUNREPORT-03, R-RUNREPORT-04, R-RUNREPORT-05, R-RUNREPORT-06, R-RUNREPORT-41, R-RUNREPORT-44, R-RUNREPORT-61, R-RUNREPORT-62, R-RUNREPORT-63, R-RUNREPORT-64
//
// Design: features/harness-delivery/permission-guard/permission-guard.design.md
// Requirements: R-PERMISSIONGUARD-01, R-PERMISSIONGUARD-02, R-PERMISSIONGUARD-03, R-PERMISSIONGUARD-04, R-PERMISSIONGUARD-21, R-PERMISSIONGUARD-22, R-PERMISSIONGUARD-23, R-PERMISSIONGUARD-24, R-PERMISSIONGUARD-25, R-PERMISSIONGUARD-26, R-PERMISSIONGUARD-27, R-PERMISSIONGUARD-28, R-PERMISSIONGUARD-29, R-PERMISSIONGUARD-30, R-PERMISSIONGUARD-41, R-PERMISSIONGUARD-81
//
// Design: features/__done/harness-tuning/__done/modes-presets/modes-presets.design.md
// Requirements: R-MODESPRESETS-41
//
// Design: features/agent-iteration/drop-batches/drop-batches.design.md
// Requirements: R-DROPBATCHES-23
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-61, R-PROJECTCONFIG-62, R-PROJECTCONFIG-63
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-01, R-AUDITJOURNAL-02, R-AUDITJOURNAL-03, R-AUDITJOURNAL-04, R-AUDITJOURNAL-24, R-AUDITJOURNAL-26, R-AUDITJOURNAL-41, R-AUDITJOURNAL-42, R-AUDITJOURNAL-43, R-AUDITJOURNAL-44, R-AUDITJOURNAL-45, R-AUDITJOURNAL-46, R-AUDITJOURNAL-47, R-AUDITJOURNAL-48, R-AUDITJOURNAL-61
//
// Design: features/agent-iteration-3/run-trace/run-trace.design.md
// Requirements: R-RUNTRACE-21, R-RUNTRACE-22, R-RUNTRACE-23, R-RUNTRACE-41, R-RUNTRACE-42, R-RUNTRACE-63, R-RUNTRACE-82, R-RUNTRACE-83
package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/robusta-build/rb-compound/go/internal/audit"
	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/config"
	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

const (
	contextCap    = 10000
	rootToken     = "${CLAUDE_PLUGIN_ROOT}"
	header        = "rbc:compound-routine is loaded below; do not load it again with the Skill tool."
	skillPath     = "skills/compound-routine/SKILL.md"
	reminderOneIn = 40
)

// Env looks up one environment variable; ok is false when it is unset. os.LookupEnv satisfies it.
type Env func(key string) (value string, ok bool)

// Draw returns a number in [0, 1). rand.Float64 of math/rand/v2 satisfies it.
type Draw func() float64

type output struct {
	SystemMessage      string             `json:"systemMessage,omitempty"`
	HookSpecificOutput hookSpecificOutput `json:"hookSpecificOutput"`
}

type hookSpecificOutput struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

// Deps are the outside effects of Run; production values in cmd/rbc.
type Deps struct {
	Env         Env
	Executable  func() (string, error)
	Draw        Draw
	Open        func(dir string) (harness.StateStore, error)
	Reports     func(dir string) (harness.ReportStore, error)
	Journal     func(dir string) (harness.RefusalJournal, error) // nil: nothing journaled
	Now         func() time.Time
	Config      func(cwd string) (config.Config, error)     // config.Load(config.Root(cwd)); nil: no table, no warning
	Audit       func(dataDir, version string) audit.Journal // nil: nothing journaled
	AuditConfig func(dir string) (config.Config, error)     // config.Load of the project root of the event (nearest .git ancestor, else cwd), no git call; errors on an invalid rbc.yaml
	Version     string                                      // the RB Compound version written in each audit line
	Trace       trace.Tracer                                // nil: nothing traced; NewTracer(deps) in production
}

// Run reads stdin once and dispatches on hook_event_name: the push guard, the refusal journal, the ATW guards, else the SessionStart hook.
func Run(stdio cli.Stdio, deps Deps) int {
	ev := parseEvent(readStdin(stdio.In))
	switch {
	case ev.HookEventName == "PreToolUse" && (ev.ToolName == "Bash" || ev.ToolName == "PowerShell"):
		return runPushGuard(stdio, deps, ev)
	case ev.HookEventName == "PermissionDenied":
		return runPermissionDenied(stdio, deps, ev)
	}
	if _, ok := guards[ev.HookEventName]; ok {
		return runGuards(stdio, deps, ev)
	}
	return sessionStart(stdio, deps, ev)
}

// sessionStart prints the JSON on stdio.Out and returns 0, or writes one line on stdio.Err, nothing on stdio.Out, and returns 1.
func sessionStart(stdio cli.Stdio, deps Deps, ev Event) int {
	env := deps.Env
	root, err := pluginRoot(env, deps.Executable)
	if err == nil {
		var context string
		if context, err = sessionContext(root); err == nil {
			table, warning := levels(deps, ev.Cwd)
			context, warning = withTable(context, table, warning)
			out := output{
				SystemMessage:      joinLines(welcomeOf(ev.Source, env), reminderOf(ev.Source, env, deps.Draw), warning),
				HookSpecificOutput: hookSpecificOutput{"SessionStart", context},
			}
			enc := json.NewEncoder(stdio.Out)
			enc.SetEscapeHTML(false)
			if err = enc.Encode(out); err == nil {
				return 0
			}
		}
	}
	fmt.Fprintf(stdio.Err, "rbc hook: %s\n", err)
	return 1
}

// withTable appends the levels table to the routine context; a table that would pass the cap is dropped with a warning.
func withTable(context, table, warning string) (string, string) {
	if table == "" {
		return context, warning
	}
	if utf8.RuneCountInString(context+"\n"+table) > contextCap {
		return context, joinLines(warning, fmt.Sprintf("rbc.yaml: levels table over the %d characters of the context; agent levels not injected", contextCap))
	}
	return context + "\n" + table, warning
}

func pluginRoot(env Env, executable func() (string, error)) (string, error) {
	if v, ok := env("CLAUDE_PLUGIN_ROOT"); ok && v != "" {
		return v, nil
	}
	path, err := executable()
	if err == nil {
		path, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return "", fmt.Errorf("cannot locate the plugin folder: %w", err)
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(path))), nil
}

func sessionContext(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(skillPath)))
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return "", fmt.Errorf("cannot read %s: %w", skillPath, err)
	}
	body, err := bodyOf(string(raw))
	if err != nil {
		return "", err
	}
	context := header + "\n" + strings.ReplaceAll(body, rootToken, root)
	if n := utf8.RuneCountInString(context); n > contextCap {
		return "", fmt.Errorf("context of %d characters exceeds %d; compound-routine loads by its description", n, contextCap)
	}
	return context, nil
}

// bodyOf drops the header only when line 1 is exactly "---", then the leading lines of spaces and tabs.
func bodyOf(text string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	start := 0
	if lines[0] == "---" {
		close := -1
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				close = i
				break
			}
		}
		if close == -1 {
			return "", fmt.Errorf("the front matter of %s is never closed", skillPath)
		}
		start = close + 1
	}
	body := strings.Join(lines[start:], "\n")
	for {
		nl := strings.IndexByte(body, '\n')
		if nl < 0 || strings.Trim(body[:nl], " \t") != "" {
			return body, nil
		}
		body = body[nl+1:]
	}
}

// reminderOf is the systemMessage of this start, or empty; it never fails and never panics.
func reminderOf(source string, env Env, draw Draw) (message string) {
	defer func() {
		if recover() != nil {
			message = ""
		}
	}()
	if source != "startup" || !interactive(env) {
		return ""
	}
	raw, _ := env("CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER")
	state := readLicense(raw)
	if state.kind == "valid" || !(draw() < 1.0/reminderOneIn) {
		return ""
	}
	return reminderText(state)
}

func readStdin(in io.Reader) string {
	if in == nil {
		return ""
	}
	if f, ok := in.(*os.File); ok {
		if info, err := f.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
			return ""
		}
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return ""
	}
	return string(b)
}
