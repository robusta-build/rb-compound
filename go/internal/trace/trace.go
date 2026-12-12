// Package trace — the five kinds of the audit journal that follow a `boss` run: agent start and end, hook decisions, running sub-agents, shell calls and test runs.
//
// Design: features/agent-iteration-3/run-trace/run-trace.design.md
// Requirements: R-RUNTRACE-01, R-RUNTRACE-02, R-RUNTRACE-03, R-RUNTRACE-04, R-RUNTRACE-21, R-RUNTRACE-22, R-RUNTRACE-23, R-RUNTRACE-41, R-RUNTRACE-43, R-RUNTRACE-44, R-RUNTRACE-45, R-RUNTRACE-81, R-RUNTRACE-82, R-RUNTRACE-83
package trace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
)

// Guard names the guard that wrote a verdict.
type Guard string

const (
	AtwTurnEnd  Guard = "atw-turn-end"
	AtwQuestion Guard = "atw-question"
	AtwStatus   Guard = "atw-status"
	RunReport   Guard = "run-report"
	Push        Guard = "push"
)

// Reason names why a guard blocked, denied, stopped or wrote a stub.
type Reason string

const (
	TurnEnd         Reason = "turn-end"
	BudgetExhausted Reason = "budget-exhausted"
	Question        Reason = "question"
	Status          Reason = "status"
	ReportRefused   Reason = "report-refused"
	ReportLate      Reason = "report-late"
	ReportMissing   Reason = "report-missing"
	PushRefused     Reason = "push"
)

// Decision is the verdict a guard hands to the trace with its output.
type Decision struct {
	Guard   Guard
	Reason  Reason
	Blocked bool
}

// Event is the part of a hook event the trace reads; Project, Launcher and Category are set by the caller.
type Event struct {
	Name            string
	Session         string
	Cwd             string
	AgentID         string // "" in the main session
	AgentType       string
	ToolName        string
	ToolUseID       string
	ToolInput       json.RawMessage
	ToolResponse    json.RawMessage
	Error           string
	BackgroundTasks []json.RawMessage
	LastMessage     string
	Project         string
	Launcher        string
	Category        string // tests, build, git or other, for Bash and PowerShell
}

// Tracer appends the lines of one hook event.
type Tracer interface {
	// Record never fails and never panics; it returns nothing.
	Record(ev Event, d *Decision)
}

// Deps are the outside effects of a Tracer.
type Deps struct {
	DataDir string
	Journal func(cwd string) (audit.Journal, bool) // false: audit off, rbc.yaml invalid or no data folder
	Run     func(cwd string) *string               // run id of the worktree of cwd
	Load    func() *float64                        // 1-minute load average; nil: unreadable or Windows
	Now     func() time.Time
}

// New is the Tracer of the deps; audit off, it returns before any file, state or load read.
func New(deps Deps) Tracer { return tracer{deps} }

type tracer struct{ deps Deps }

const (
	handbackTool = "SubagentHandback"
	startVerb    = "start"
)

var (
	statusLine = regexp.MustCompile(`^Status: (DONE|DONE_WITH_CONCERNS|NEEDS_CONTEXT|BLOCKED)$`)
	exitCode   = regexp.MustCompile(`[Ee]xit code (\d+)`)
)

func (t tracer) Record(ev Event, d *Decision) {
	defer func() { _ = recover() }()
	if t.deps.Journal == nil {
		return
	}
	journal, ok := t.deps.Journal(ev.Cwd)
	if !ok {
		return
	}
	rec := &recorder{t: t, journal: journal, ev: ev, d: d, now: t.now()}
	rec.base = audit.Line{At: rec.now, Project: ev.Project, Session: ev.Session, Launcher: ev.Launcher,
		Agent: nilIfEmpty(ev.AgentType), AgentID: nilIfEmpty(ev.AgentID)}
	if t.deps.Run != nil {
		rec.base.Run = t.deps.Run(ev.Cwd)
	}
	if t.deps.Load != nil {
		if l := t.deps.Load(); l != nil {
			v := math.Round(*l*100) / 100
			rec.base.Load = &v
		}
	}
	rec.dispatch()
}

func (t tracer) now() time.Time {
	if t.deps.Now == nil {
		return time.Now()
	}
	return t.deps.Now()
}

type recorder struct {
	t       tracer
	journal audit.Journal
	ev      Event
	d       *Decision
	now     time.Time
	base    audit.Line
}

func (r *recorder) append(l audit.Line) { _ = r.journal.Append(l) }

func (r *recorder) dispatch() {
	switch r.ev.Name {
	case "PreToolUse":
		r.preToolUse()
	case "Stop":
		r.decision()
		r.running(true)
	case "SubagentStart":
		r.agentStart()
	case "SubagentStop":
		r.agentStop()
	case "PostToolUse", "PostToolUseFailure":
		r.shellDone()
	}
}

func (r *recorder) preToolUse() {
	switch r.ev.ToolName {
	case "Agent", "SendMessage":
		r.pending()
	case "Bash", "PowerShell":
		r.decision()
		r.shellStart()
	case handbackTool:
		r.decision()
		r.running(false)
	default:
		r.decision()
	}
}

func (r *recorder) decision() {
	if r.d == nil {
		return
	}
	l := r.base
	blocked := r.d.Blocked
	l.Kind, l.Event, l.Guard, l.Reason, l.Blocked = audit.KindDecision, r.ev.Name, string(r.d.Guard), string(r.d.Reason), &blocked
	r.append(l)
}

func (r *recorder) pending() {
	var in struct {
		SubagentType string `json:"subagent_type"`
		To           string `json:"to"`
	}
	_ = json.Unmarshal(r.ev.ToolInput, &in)
	p := pendingCall{Origin: r.ev.ToolName, Launcher: r.ev.AgentID, LauncherType: r.ev.AgentType, ToolUseID: r.ev.ToolUseID, At: r.now}
	if r.ev.ToolName == "Agent" {
		p.Type = in.SubagentType
	} else {
		p.Target = in.To
	}
	r.t.withLive(r.ev.Session, func(lf *liveFile) { lf.Pending = append(lf.Pending, p) })
}

func (r *recorder) agentStart() {
	l := r.base
	l.Kind, l.Verb = audit.KindAgent, ptr(startVerb)
	r.t.withLive(r.ev.Session, func(lf *liveFile) {
		lf.dropOldPending(r.now)
		if p, ok := lf.takePending(r.ev.AgentID, r.ev.AgentType); ok {
			launcher := p.Launcher
			l.Parent, l.Origin, l.ToolUseID = &launcher, p.Origin, p.ToolUseID
			l.Launcher = "main agent"
			if p.LauncherType != "" && p.Launcher != "" {
				l.Launcher = p.LauncherType
			}
		}
		lf.Agents[r.ev.AgentID] = &agentState{Type: r.ev.AgentType, Start: r.now}
	})
	r.append(l)
}

func (r *recorder) agentStop() {
	r.decision()
	if r.d == nil || !r.d.Blocked {
		l := r.base
		l.Kind, l.Verb, l.Status = audit.KindAgent, ptr("end"), statusOf(r.ev.LastMessage)
		r.t.withLive(r.ev.Session, func(lf *liveFile) {
			if a, ok := lf.Agents[r.ev.AgentID]; ok {
				if !a.Ended {
					s := seconds(r.now.Sub(a.Start))
					l.Seconds = &s
				}
				a.Ended = true
			}
		})
		r.append(l)
	}
	r.running(true)
}

// running writes the running line, then the left lines when withLeft.
func (r *recorder) running(withLeft bool) {
	l := r.base
	l.Kind, l.Event, l.WithTasks, l.Tasks = audit.KindRunning, r.ev.Name, true, tasksOf(r.ev.BackgroundTasks)
	var left []audit.Line
	r.t.withLive(r.ev.Session, func(lf *liveFile) {
		l.Active = lf.active()
		if withLeft {
			left = r.leftLines(lf)
		}
	})
	r.append(l)
	for _, ll := range left {
		r.append(ll)
	}
}

func (r *recorder) leftLines(lf *liveFile) []audit.Line {
	var out []audit.Line
	for _, task := range tasksOf(r.ev.BackgroundTasks) {
		bg, ok := lf.Background[task.ID]
		if !ok || bg.Left || task.Status != "running" {
			continue
		}
		if owner, known := lf.Agents[bg.Owner]; bg.Owner == "" || !known || !owner.Ended {
			continue
		}
		bg.Left = true
		l := r.base
		l.Kind, l.Verb, l.Category, l.SHA256, l.TaskID = audit.KindShell, ptr("left"), bg.Category, bg.SHA256, task.ID
		l.AgentID, l.Agent = nilIfEmpty(bg.Owner), nilIfEmpty(owner(lf, bg.Owner))
		out = append(out, l)
	}
	return out
}

func owner(lf *liveFile, id string) string {
	if a, ok := lf.Agents[id]; ok {
		return a.Type
	}
	return ""
}

func (r *recorder) shellStart() {
	if r.ev.ToolUseID == "" {
		return
	}
	r.t.withLive(r.ev.Session, func(lf *liveFile) { lf.Shells[r.ev.ToolUseID] = r.now })
}

func (r *recorder) shellDone() {
	if r.ev.ToolName != "Bash" && r.ev.ToolName != "PowerShell" {
		return
	}
	command, background := commandOf(r.ev.ToolInput)
	taskID := taskIDOf(r.ev.ToolResponse)
	l := r.base
	l.Kind, l.Category, l.SHA256, l.ToolUseID = audit.KindShell, categoryOf(r.ev.Category), digest(command), r.ev.ToolUseID
	l.Verb = ptr("done")
	if background || taskID != "" {
		l.Verb, l.TaskID = ptr("background"), taskID
	}
	l.Exit = exitOf(r.ev)
	r.t.withLive(r.ev.Session, func(lf *liveFile) {
		if at, ok := lf.Shells[r.ev.ToolUseID]; ok {
			s := seconds(r.now.Sub(at))
			l.Seconds = &s
			delete(lf.Shells, r.ev.ToolUseID)
		}
		if l.Category == "tests" {
			count := len(lf.active())
			l.Active = count
		}
		if taskID != "" {
			lf.Background[taskID] = &bgShell{Owner: r.ev.AgentID, Category: l.Category, SHA256: l.SHA256}
		}
	})
	if l.Category == "tests" {
		l.Kind = audit.KindTest
	}
	r.append(l)
}

func exitOf(ev Event) *int {
	if ev.Name == "PostToolUse" {
		zero := 0
		return &zero
	}
	if m := exitCode.FindStringSubmatch(ev.Error); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return &n
		}
	}
	return nil
}

func categoryOf(c string) string {
	switch c {
	case "tests", "build", "git":
		return c
	}
	return "other"
}

func commandOf(input json.RawMessage) (command string, background bool) {
	var in struct {
		Command    string `json:"command"`
		Background bool   `json:"run_in_background"`
	}
	_ = json.Unmarshal(input, &in)
	return in.Command, in.Background
}

// TODO: read the key of the background task id recorded by the probe run (OQ-RUNTRACE-1)
func taskIDOf(response json.RawMessage) string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(response, &fields) != nil {
		return ""
	}
	for _, key := range []string{"backgroundTaskId", "background_task_id", "shellId", "shell_id", "bash_id", "taskId", "task_id"} {
		var v string
		if json.Unmarshal(fields[key], &v) == nil && v != "" {
			return v
		}
	}
	return ""
}

func digest(command string) string {
	sum := sha256.Sum256([]byte(command))
	return hex.EncodeToString(sum[:])
}

func statusOf(message string) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(message, "\r\n", "\n"), "\n "), "\n")
	if m := statusLine.FindStringSubmatch(lines[len(lines)-1]); m != nil {
		return m[1]
	}
	return ""
}

func tasksOf(raw []json.RawMessage) []audit.Task {
	var out []audit.Task
	for _, r := range raw {
		var f map[string]json.RawMessage
		if json.Unmarshal(r, &f) != nil {
			continue
		}
		text := func(keys ...string) string {
			for _, k := range keys {
				var v string
				if json.Unmarshal(f[k], &v) == nil && v != "" {
					return v
				}
			}
			return ""
		}
		out = append(out, audit.Task{ID: text("id"), Type: text("type"), Status: text("status"), AgentType: text("agentType", "agent_type")})
	}
	return out
}

func seconds(d time.Duration) int { return max(0, int(d.Seconds())) }

func ptr(s string) *string { return &s }

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func sortedActive(agents map[string]*agentState) []audit.ActiveAgent {
	out := []audit.ActiveAgent{}
	for id, a := range agents {
		if !a.Ended {
			out = append(out, audit.ActiveAgent{AgentID: id, Agent: a.Type})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AgentID < out[j].AgentID })
	return out
}
