package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const (
	bossType         = "rb-compound:boss"
	compoundPrefix   = "rb-compound:"
	handbackTool     = "SubagentHandback"
	questionTool     = "AskUserQuestion"
	budgetStopDetail = "budget de relances épuisé"
)

// Caller is the class of the agent that raised the event.
type Caller int

const (
	MainSession Caller = iota
	Boss
	CompoundAgent
	Other
)

// Verdict is the decision of one guard; the zero value lets through.
type Verdict struct {
	Block  bool
	Reason string
}

// Scope is what a guard sees: the store, the state read, the caller class, the plugin root.
type Scope struct {
	Store  harness.StateStore
	State  harness.State
	Caller Caller
	Root   string
}

// guard decides one event for one state; an error lets through with one stderr line.
type guard func(ev Event, scope Scope) (Verdict, error)

// guards is the dispatch point: the first Block wins and the rest are skipped.
var guards = map[string][]guard{
	"Stop":         {atwTurnEnd},
	"SubagentStop": {atwTurnEnd, atwStatus},
	"PreToolUse":   {atwQuestion, atwStatus, atwTurnEnd},
}

func classify(ev Event) Caller {
	switch {
	case ev.AgentID == "":
		return MainSession
	case ev.AgentType == bossType:
		return Boss
	case strings.HasPrefix(ev.AgentType, compoundPrefix):
		return CompoundAgent
	}
	return Other
}

func runGuards(stdio cli.Stdio, deps Deps, ev Event) int {
	verdict, err := decide(deps, ev)
	if err != nil {
		fmt.Fprintf(stdio.Err, "rb-compound hook: %s\n", strings.Join(strings.Fields(err.Error()), " "))
		return 0
	}
	if verdict.Block {
		enc := json.NewEncoder(stdio.Out)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(outputOf(ev.HookEventName, verdict.Reason))
	}
	return 0
}

func decide(deps Deps, ev Event) (Verdict, error) {
	if deps.Open == nil {
		return Verdict{}, nil
	}
	store, err := deps.Open(ev.Cwd)
	if errors.Is(err, harness.ErrNotRepository) {
		return Verdict{}, nil
	}
	if err != nil {
		return Verdict{}, err
	}
	state, err := store.Read()
	if errors.Is(err, harness.ErrAbsent) {
		return Verdict{}, nil
	}
	if err != nil {
		return Verdict{}, err
	}
	scope := Scope{Store: store, State: state, Caller: classify(ev), Root: rootOf(deps)}
	for _, g := range guards[ev.HookEventName] {
		verdict, err := g(ev, scope)
		if err != nil {
			return Verdict{}, err
		}
		if verdict.Block {
			return verdict, nil
		}
	}
	return Verdict{}, nil
}

// rootOf is the plugin root, empty when it cannot be found.
func rootOf(deps Deps) string {
	if deps.Env == nil || deps.Executable == nil {
		return ""
	}
	root, _ := pluginRoot(deps.Env, deps.Executable)
	return root
}

func outputOf(event, reason string) any {
	if event == "PreToolUse" {
		return map[string]any{"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		}}
	}
	return map[string]string{"decision": "block", "reason": reason}
}

func hasValidStop(state harness.State) bool {
	stop := state.Stop
	return stop != nil && harness.IsValid(stop.Motive) && strings.TrimSpace(stop.Detail) != ""
}

func isBound(scope Scope) bool {
	return scope.State.Enforced() && (scope.Caller == MainSession || scope.Caller == Boss)
}

// atwTurnEnd sends the main session and the Boss back to work until a valid stop is written.
func atwTurnEnd(ev Event, scope Scope) (Verdict, error) {
	if !isBound(scope) {
		return Verdict{}, nil
	}
	handback := ev.HookEventName == "PreToolUse"
	if handback && (ev.ToolName != handbackTool || scope.Caller != Boss) {
		return Verdict{}, nil
	}
	state := scope.State
	if !handback && !ev.StopHookActive && state.Counters.HookRelaunches > 0 {
		reset := func(s *harness.State) error { s.Counters.HookRelaunches = 0; return nil }
		if err := scope.Store.Update(reset); err != nil {
			return Verdict{}, err
		}
	}
	if len(ev.BackgroundTasks) > 0 || hasValidStop(state) {
		return Verdict{}, nil
	}
	remaining, err := scope.Store.Bump(harness.HookRelaunches)
	if errors.Is(err, harness.ErrBudgetExhausted) {
		return Verdict{}, scope.Store.Stop(harness.Stop{Motive: harness.EscalationBudgetExhausted, Detail: budgetStopDetail})
	}
	if err != nil {
		return Verdict{}, err
	}
	return Verdict{Block: true, Reason: turnEndReason(scope.Root, remaining)}, nil
}

// atwQuestion refuses the question tool until a valid stop is written.
func atwQuestion(ev Event, scope Scope) (Verdict, error) {
	if ev.HookEventName != "PreToolUse" || ev.ToolName != questionTool || !isBound(scope) || hasValidStop(scope.State) {
		return Verdict{}, nil
	}
	return Verdict{Block: true, Reason: questionReason(scope.Root)}, nil
}

// atwStatus refuses the report of a Compound sub-agent that does not end with a status block.
func atwStatus(ev Event, scope Scope) (Verdict, error) {
	if !scope.State.Enforced() || scope.Caller != CompoundAgent {
		return Verdict{}, nil
	}
	var report string
	switch {
	case ev.HookEventName == "PreToolUse" && ev.ToolName == handbackTool:
		report = handbackMessage(ev.ToolInput)
	case ev.HookEventName == "SubagentStop" && !ev.StopHookActive:
		report = reportOf(ev)
	default:
		return Verdict{}, nil
	}
	if validStatus(report) {
		return Verdict{}, nil
	}
	return Verdict{Block: true, Reason: statusReason}, nil
}

const statusReason = "The report must end with the status block: a last line `Status: DONE`, `Status: DONE_WITH_CONCERNS`, `Status: NEEDS_CONTEXT` or `Status: BLOCKED` (exactly, at column 0), " +
	"preceded for DONE_WITH_CONCERNS by an optional last `Concerns: <key>, <key>` line, and no question left to the reader. Rewrite the report with that ending."

// stopCommand is the command that writes a stop, in the form of the Boss's allowed-tools.
func stopCommand(root, goos string) string {
	base := strings.ReplaceAll(root, `\`, "/") + "/go/bin/rb-compound"
	if goos == "windows" {
		return "& " + base + ".exe harness stop --motive <n> --detail \"<text>\""
	}
	return base + " harness stop --motive <n> --detail \"<text>\""
}

func turnEndReason(root string, remaining int) string {
	return fmt.Sprintf("An ATW run binds this turn: the stop list is closed, seven motives numbered 1 to 7 in skills/boss-method/references/stop-list.md. "+
		"If no motive applies, decide, log the decision in the register, and go on with the work. "+
		"If one applies, run `%s`, then end the turn. Relaunches left: %d.", stopCommand(root, runtime.GOOS), remaining)
}

func questionReason(root string) string {
	return "In ATW the Boss decides and logs the decision in the register (references/atw.md, Decision protocol; references/decision-register.md). " +
		"The question tool opens only after a valid stop is written with `" + stopCommand(root, runtime.GOOS) + "`."
}
