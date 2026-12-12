package hook

import (
	"errors"
	"fmt"

	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

const reportFormat = "Fields of the JSON file: version (1), agent (your agent type), story (the story slug; the epic slug or the target of your prompt when you work on no story), " +
	"status (DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT or BLOCKED), files (array), commands (array), tests ({passed, failed}), " +
	"ruled (array of {decided, why, costIfWrong: reversible-in-story, reversible-in-epic or touches-outside, origin}). " +
	"files, commands and ruled may be empty arrays, never absent."

// owesReport is true for a Compound sub-agent, Boss excepted, in an enforced run with a report store.
func owesReport(scope Scope) bool {
	return scope.State.Enforced() && scope.Caller == CompoundAgent && scope.Reports != nil
}

// runReportStart records the start of the run and tells the sub-agent where its report goes.
func runReportStart(ev Event, scope Scope) (Verdict, error) {
	if !owesReport(scope) {
		return Verdict{}, nil
	}
	reports, err := scope.Reports()
	if err != nil {
		return Verdict{}, err
	}
	run := ""
	if id := scope.Store.Run(); id != nil {
		run = *id
	}
	path, err := reports.Begin(ev.AgentID, scope.Now, run)
	if err != nil {
		return Verdict{}, err
	}
	return Verdict{Context: startContext(path)}, nil
}

func startContext(path string) string {
	return "Run report: before you hand back, write your report to " + path + " with the Write tool. " +
		"If the hand-back is refused, fix the file and hand back again. " + reportFormat +
		" Write no time field: the harness measures start, end and duration."
}

// runReportEnd checks the report at the hand-back or at the end of a sub-agent, and writes its measured part or the stub.
func runReportEnd(ev Event, scope Scope) (Verdict, error) {
	if !owesReport(scope) {
		return Verdict{}, nil
	}
	finalEnd := false
	switch {
	case ev.HookEventName == "PreToolUse" && ev.ToolName == handbackTool:
	case ev.HookEventName == "SubagentStop":
		_, finalEnd = lastHandback(ev.AgentTranscriptPath)
	default:
		return Verdict{}, nil
	}
	reports, err := scope.Reports()
	if err != nil {
		return Verdict{}, err
	}
	if ended, err := reports.Ended(ev.AgentID); ended || err != nil {
		return Verdict{}, err
	}
	fault := reports.Check(ev.AgentID)
	var fieldFault *harness.FieldError
	switch {
	case fault == nil:
		return Verdict{}, reports.Complete(ev.AgentID, scope.Now)
	case !errors.Is(fault, harness.ErrNoReport) && !errors.As(fault, &fieldFault):
		return Verdict{}, fault
	case finalEnd:
		return missingReport(reports, ev, scope, fault)
	}
	left, err := reports.Refuse(ev.AgentID, scope.State.Budgets.HookRelaunches)
	if errors.Is(err, harness.ErrBudgetExhausted) {
		return missingReport(reports, ev, scope, fault)
	}
	if err != nil {
		return Verdict{}, err
	}
	path, err := reports.Path(ev.AgentID)
	if err != nil {
		return Verdict{}, err
	}
	reason := trace.ReportRefused
	if ev.HookEventName == "SubagentStop" {
		reason = trace.ReportLate
	}
	return Verdict{Block: true, Reason: reportReason(path, fault, left), Decision: &trace.Decision{Guard: trace.RunReport, Reason: reason, Blocked: true}}, nil
}

// missingReport writes the stub of a report that never came; it blocks nothing.
func missingReport(reports harness.ReportStore, ev Event, scope Scope, fault error) (Verdict, error) {
	if err := reports.Missing(ev.AgentID, ev.AgentType, scope.Now, fault.Error()); err != nil {
		return Verdict{}, err
	}
	return Verdict{Decision: &trace.Decision{Guard: trace.RunReport, Reason: trace.ReportMissing}}, nil
}

func reportReason(path string, fault error, left int) string {
	return fmt.Sprintf("Your run report is refused: %s. Write it to %s with the Write tool, then hand back again. %s "+
		"Write no time field. Report refusals left: %d.", fault, path, reportFormat, left)
}
