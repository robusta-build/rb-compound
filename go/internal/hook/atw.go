package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

const (
	bossType         = "rbc:boss"
	compoundPrefix   = "rbc:"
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
	Block   bool
	Reason  string
	Context string // additionalContext, SubagentStart only
	// Decision is what the trace records of the verdict; set by the guards that block, deny, stop on the budget or write a stub.
	Decision *trace.Decision
}

// Scope is what a guard sees: the store, the state read, the caller class, the plugin root, the report store and the clock.
type Scope struct {
	Store   harness.StateStore
	State   harness.State
	Caller  Caller
	Session string // session_id of the event, empty when the payload has none
	Root    string
	Reports func() (harness.ReportStore, error) // opened on Event.Cwd on first use; nil lets the report guards through
	Now     time.Time
}

// guard decides one event for one state; an error lets through with one stderr line.
type guard func(ev Event, scope Scope) (Verdict, error)

// guards is the dispatch point: the first verdict with Block or Context wins and the rest are skipped.
var guards = map[string][]guard{
	"Stop":          {atwTurnEnd},
	"SubagentStart": {runReportStart},
	"SubagentStop":  {atwTurnEnd, atwStatus, runReportEnd},
	"PreToolUse":    {atwQuestion, atwStatus, atwTurnEnd, runReportEnd},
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
		fmt.Fprintf(stdio.Err, "rbc hook: %s\n", strings.Join(strings.Fields(err.Error()), " "))
		verdict = Verdict{}
	}
	var warning string
	if ev.HookEventName == "SubagentStart" && !verdict.Block {
		var table string
		table, warning = levels(deps, ev.Cwd)
		verdict.Context = joinBlocks(verdict.Context, table)
	}
	if verdict.Block || verdict.Context != "" || warning != "" {
		out := outputOf(ev.HookEventName, verdict)
		if m, ok := out.(map[string]any); ok && warning != "" {
			m["systemMessage"] = warning
		}
		enc := json.NewEncoder(stdio.Out)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(out)
	}
	record(deps, ev, verdict.Decision)
	return 0
}

func joinBlocks(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + "\n" + b
}

func decide(deps Deps, ev Event) (Verdict, error) {
	if deps.Open == nil || launchesAgent(ev) {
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
	if _, watched := guards[ev.HookEventName]; watched {
		if state, err = claimRun(store, state, ev.SessionID); err != nil {
			return Verdict{}, err
		}
	}
	scope := Scope{Store: store, State: state, Caller: classify(ev), Session: ev.SessionID, Root: rootOf(deps), Reports: reportsOf(deps, ev.Cwd), Now: nowOf(deps)}
	for _, g := range guards[ev.HookEventName] {
		verdict, err := g(ev, scope)
		if err != nil {
			return Verdict{}, err
		}
		if verdict.Block || verdict.Context != "" || verdict.Decision != nil {
			return verdict, nil
		}
	}
	return Verdict{}, nil
}

func nowOf(deps Deps) time.Time {
	if deps.Now == nil {
		return time.Now()
	}
	return deps.Now()
}

// reportsOf opens the report store on first use; nil when the dependency is absent.
func reportsOf(deps Deps, cwd string) func() (harness.ReportStore, error) {
	if deps.Reports == nil {
		return nil
	}
	var store harness.ReportStore
	return func() (harness.ReportStore, error) {
		if store != nil {
			return store, nil
		}
		var err error
		store, err = deps.Reports(cwd)
		return store, err
	}
}

// rootOf is the plugin root, empty when it cannot be found.
func rootOf(deps Deps) string {
	if deps.Env == nil || deps.Executable == nil {
		return ""
	}
	root, _ := pluginRoot(deps.Env, deps.Executable)
	return root
}

func outputOf(event string, verdict Verdict) any {
	reason := verdict.Reason
	if !verdict.Block {
		return map[string]any{"hookSpecificOutput": map[string]string{
			"hookEventName":     event,
			"additionalContext": verdict.Context,
		}}
	}
	if event == "PreToolUse" {
		return map[string]any{"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		}}
	}
	return map[string]string{"decision": "block", "reason": reason}
}

// claimRun gives an ownerless enforced run to the session of the event, the first to act after the launch.
func claimRun(store harness.StateStore, state harness.State, session string) (harness.State, error) {
	if session == "" || !state.Enforced() || state.Owner != "" {
		return state, nil
	}
	err := store.Update(func(s *harness.State) error {
		if s.Owner == "" {
			s.Owner = session
		}
		state = *s
		return nil
	})
	return state, err
}

// isBound is true for the main session and the Boss of the session that owns the run; an ownerless run, or an event without session_id, binds as before.
func isBound(scope Scope) bool {
	if !scope.State.Enforced() || (scope.Caller != MainSession && scope.Caller != Boss) {
		return false
	}
	return scope.State.Owner == "" || scope.Session == "" || scope.State.Owner == scope.Session
}

// atwTurnEnd sends the main session and the Boss back to work until the run is over: finished, a run stop, or no story left running.
func atwTurnEnd(ev Event, scope Scope) (Verdict, error) {
	if !isBound(scope) {
		return Verdict{}, nil
	}
	handback := ev.HookEventName == "PreToolUse"
	if handback && (ev.ToolName != handbackTool || scope.Caller != Boss) {
		return Verdict{}, nil
	}
	if !handback && !ev.StopHookActive && scope.State.Counters.HookRelaunches > 0 {
		reset := func(s *harness.State) error { s.Counters.HookRelaunches = 0; return nil }
		if err := scope.Store.Update(reset); err != nil {
			return Verdict{}, err
		}
	}
	state, err := scope.Store.Sync()
	if err != nil {
		return Verdict{}, err
	}
	if len(ev.BackgroundTasks) > 0 || harness.RunOver(state) {
		return Verdict{}, nil
	}
	remaining, err := scope.Store.Bump(harness.HookRelaunches)
	if errors.Is(err, harness.ErrBudgetExhausted) {
		if err := scope.Store.Stop(harness.Stop{Motive: harness.EscalationBudgetExhausted, Detail: budgetStopDetail}); err != nil {
			return Verdict{}, err
		}
		return Verdict{Decision: &trace.Decision{Guard: trace.AtwTurnEnd, Reason: trace.BudgetExhausted}}, nil
	}
	if err != nil {
		return Verdict{}, err
	}
	return Verdict{Block: true, Reason: turnEndReason(scope.Root, remaining, state.Running()),
		Decision: &trace.Decision{Guard: trace.AtwTurnEnd, Reason: trace.TurnEnd, Blocked: true}}, nil
}

// atwQuestion refuses the question tool until the run is over.
func atwQuestion(ev Event, scope Scope) (Verdict, error) {
	if ev.HookEventName != "PreToolUse" || ev.ToolName != questionTool || !isBound(scope) {
		return Verdict{}, nil
	}
	state, err := scope.Store.Sync()
	if err != nil {
		return Verdict{}, err
	}
	if harness.RunOver(state) {
		return Verdict{}, nil
	}
	return Verdict{Block: true, Reason: questionReason(scope.Root), Decision: &trace.Decision{Guard: trace.AtwQuestion, Reason: trace.Question, Blocked: true}}, nil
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
	return Verdict{Block: true, Reason: statusReason, Decision: &trace.Decision{Guard: trace.AtwStatus, Reason: trace.Status, Blocked: true}}, nil
}

const statusReason = "The report must end with the status block: a last line `Status: DONE`, `Status: DONE_WITH_CONCERNS`, `Status: NEEDS_CONTEXT` or `Status: BLOCKED` (exactly, at column 0), " +
	"preceded for DONE_WITH_CONCERNS by an optional last `Concerns: <key>, <key>` line, and no question left to the reader. Rewrite the report with that ending."

// stopCommand is the command that writes the run stop, in the form of the Boss's allowed-tools.
func stopCommand(root, goos string) string { return harnessStop(root, goos, "") }

// storyStopCommand is the command that writes the stop of one story.
func storyStopCommand(root, goos string) string { return harnessStop(root, goos, "--story <story> ") }

func harnessStop(root, goos, story string) string {
	base := strings.ReplaceAll(root, `\`, "/") + "/go/bin/rbc"
	if goos == "windows" {
		return "& " + base + ".exe harness stop " + story + "--motive <n> --detail \"<text>\""
	}
	return base + " harness stop " + story + "--motive <n> --detail \"<text>\""
}

func turnEndReason(root string, remaining int, running []string) string {
	return fmt.Sprintf("An ATW run binds this turn: the stop list is closed, seven motives numbered 1 to 7 in the Stop list section of agents/boss.md. "+
		"Stories still running: %s. Go on with them. "+
		"If no motive applies, decide, log the decision in the register, and go on with the work. "+
		"If a motive concerns one story (motive 4 on that story, or 7), run `%s`; the run goes on with the other stories. "+
		"If a motive concerns the whole run, run `%s`, then end the turn. Relaunches left: %d.",
		strings.Join(running, ", "), storyStopCommand(root, runtime.GOOS), stopCommand(root, runtime.GOOS), remaining)
}

func questionReason(root string) string {
	return "In ATW the Boss decides and logs the decision in the register (agents/boss.md, sections `## ATW instructions` and `## Decision register`). " +
		"The question tool opens only once the run is over: a run stop written with `" + stopCommand(root, runtime.GOOS) + "`, or every story submitted, stopped or skipped."
}
