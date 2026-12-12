package trace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
)

type rig struct {
	t       *testing.T
	dir     string
	tracer  Tracer
	now     time.Time
	load    *float64
	loads   int
	runs    int
	enabled bool
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, dir: t.TempDir(), now: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), enabled: true}
	v := 2.41
	r.load = &v
	run := "20261212T100000Z-3f9a"
	r.tracer = New(Deps{
		DataDir: r.dir,
		Journal: func(string) (audit.Journal, bool) { return audit.Open(r.dir, "v"), r.enabled },
		Run:     func(string) *string { r.runs++; return &run },
		Load:    func() *float64 { r.loads++; return r.load },
		Now:     func() time.Time { return r.now },
	})
	return r
}

func (r *rig) advance(seconds int) { r.now = r.now.Add(time.Duration(seconds) * time.Second) }

func (r *rig) lines() []map[string]any {
	r.t.Helper()
	raw, err := os.ReadFile(filepath.Join(r.dir, "rbc-audit", "2026-12.jsonl"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		r.t.Fatal(err)
	}
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		m := map[string]any{}
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			r.t.Fatalf("%q: %v", l, err)
		}
		out = append(out, m)
	}
	return out
}

func (r *rig) last() map[string]any {
	r.t.Helper()
	ls := r.lines()
	if len(ls) == 0 {
		r.t.Fatal("no line written")
	}
	return ls[len(ls)-1]
}

func (r *rig) record(ev Event, d *Decision) {
	if ev.Session == "" {
		ev.Session = "s1"
	}
	if ev.Cwd == "" {
		ev.Cwd = "/p"
	}
	if ev.Launcher == "" {
		ev.Launcher = "main agent"
	}
	r.tracer.Record(ev, d)
}

func launch(r *rig, launcher, toolUseID, agentType string) {
	r.record(Event{Name: "PreToolUse", ToolName: "Agent", AgentID: launcher, ToolUseID: toolUseID, ToolInput: raw(map[string]any{"subagent_type": agentType, "prompt": "SECRET-PROMPT"})}, nil)
}

func raw(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func start(r *rig, id, agentType string) {
	r.record(Event{Name: "SubagentStart", AgentID: id, AgentType: agentType}, nil)
}

func TestAnAgentStartCarriesTheLauncherAndTheOriginOfTheLaunch(t *testing.T) {
	r := newRig(t)
	launch(r, "", "toolu_01", "rbc:tddman")
	if len(r.lines()) != 0 {
		t.Fatal("a launch writes no line")
	}
	start(r, "a1", "rbc:tddman")
	l := r.last()
	if l["kind"] != "agent" || l["verb"] != "start" || l["agent"] != "rbc:tddman" || l["agentId"] != "a1" ||
		l["parent"] != "" || l["origin"] != "Agent" || l["toolUseId"] != "toolu_01" || l["load"] != 2.41 || l["run"] != "20261212T100000Z-3f9a" || l["session"] != "s1" {
		t.Fatalf("got %v", l)
	}
}

func TestASubAgentLaunchedByASubAgentHasItAsParent(t *testing.T) {
	r := newRig(t)
	launch(r, "a1", "toolu_02", "rbc:checkbot")
	start(r, "b1", "rbc:checkbot")
	if l := r.last(); l["parent"] != "a1" {
		t.Fatalf("got %v", l)
	}
}

func TestWithoutAMatchingLaunchParentAndOriginAreAbsent(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	l := r.last()
	if _, ok := l["parent"]; ok {
		t.Fatalf("got %v", l)
	}
	if _, ok := l["origin"]; ok {
		t.Fatalf("got %v", l)
	}
}

func TestTwoLaunchesOfOneTypeAreMatchedOldestFirst(t *testing.T) {
	r := newRig(t)
	launch(r, "a1", "toolu_01", "rbc:checkbot")
	r.advance(1)
	launch(r, "a2", "toolu_02", "rbc:checkbot")
	start(r, "c1", "rbc:checkbot")
	if l := r.last(); l["parent"] != "a1" || l["toolUseId"] != "toolu_01" {
		t.Fatalf("got %v", l)
	}
	start(r, "c2", "rbc:checkbot")
	if l := r.last(); l["parent"] != "a2" || l["toolUseId"] != "toolu_02" {
		t.Fatalf("got %v", l)
	}
}

func TestAResumedAgentWritesAnotherStartWithTheSameAgentID(t *testing.T) {
	r := newRig(t)
	launch(r, "", "toolu_01", "rbc:tddman")
	start(r, "a1", "rbc:tddman")
	r.record(Event{Name: "PreToolUse", ToolName: "SendMessage", ToolUseID: "toolu_09", ToolInput: raw(map[string]any{"to": "a1", "message": "SECRET-MESSAGE"})}, nil)
	start(r, "a1", "rbc:tddman")
	ls := r.lines()
	if len(ls) != 2 || ls[1]["agentId"] != "a1" || ls[1]["origin"] != "SendMessage" || ls[1]["parent"] != "" || ls[1]["toolUseId"] != "toolu_09" {
		t.Fatalf("got %v", ls)
	}
}

func TestPendingLaunchesOlderThanTenMinutesAreDropped(t *testing.T) {
	r := newRig(t)
	launch(r, "a1", "toolu_01", "rbc:tddman")
	r.advance(601)
	start(r, "x", "rbc:tddman")
	if _, ok := r.last()["parent"]; ok {
		t.Fatalf("got %v", r.last())
	}
}

func TestAnAgentEndCarriesTheStatusOfTheLastLineAndTheSecondsSinceItsStart(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	r.advance(312)
	r.record(Event{Name: "SubagentStop", AgentID: "a1", AgentType: "rbc:tddman", LastMessage: "IMPLEMENTATION SECRET-MESSAGE\n\nStatus: DONE"}, nil)
	ls := r.lines()
	end := ls[1]
	if end["kind"] != "agent" || end["verb"] != "end" || end["status"] != "DONE" || end["seconds"] != 312.0 {
		t.Fatalf("got %v", end)
	}
	if strings.Contains(joined(ls), "SECRET-MESSAGE") {
		t.Fatal("the message is kept")
	}
}

func TestAnAgentEndWithoutStatusTokenOrStartHasNeitherStatusNorSeconds(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "SubagentStop", AgentID: "a9", AgentType: "x", LastMessage: "Status: MAYBE"}, nil)
	l := r.last()
	if _, ok := l["status"]; ok {
		t.Fatalf("got %v", l)
	}
	if _, ok := l["seconds"]; ok {
		t.Fatalf("got %v", l)
	}
}

func TestASubagentStopBlockedByAGuardWritesItsDecisionOnly(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	r.record(Event{Name: "SubagentStop", AgentID: "a1", AgentType: "rbc:tddman"}, &Decision{Guard: RunReport, Reason: ReportLate, Blocked: true})
	ls := r.lines()
	for _, l := range ls {
		if l["verb"] == "end" {
			t.Fatalf("a blocked stop writes no end: %v", l)
		}
	}
	if len(ls) != 3 || ls[1]["kind"] != "decision" || ls[1]["event"] != "SubagentStop" || ls[1]["guard"] != "run-report" ||
		ls[1]["reason"] != "report-late" || ls[1]["blocked"] != true || ls[1]["agentId"] != "a1" || ls[1]["agent"] != "rbc:tddman" {
		t.Fatalf("got %v", ls)
	}
}

func TestADecisionThatBlocksNothingAlsoWritesTheEnd(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	r.record(Event{Name: "SubagentStop", AgentID: "a1", AgentType: "rbc:tddman"}, &Decision{Guard: RunReport, Reason: ReportMissing})
	ls := r.lines()
	if len(ls) < 3 || ls[1]["reason"] != "report-missing" || ls[1]["blocked"] != false || ls[2]["verb"] != "end" {
		t.Fatalf("got %v", ls)
	}
}

func TestAStopWritesItsDecisionThenARunningLineWithTheActiveAgentsAndTheKeptTaskFields(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	start(r, "b1", "rbc:checkbot")
	r.record(Event{Name: "SubagentStop", AgentID: "b1", AgentType: "rbc:checkbot"}, nil)
	tasks := []json.RawMessage{raw(map[string]any{"id": "t1", "type": "local_agent", "status": "running", "agentType": "rbc:checkbot", "description": "SECRET-DESC", "command": "SECRET-CMD"})}
	r.record(Event{Name: "Stop", BackgroundTasks: tasks}, &Decision{Guard: AtwTurnEnd, Reason: TurnEnd, Blocked: true})
	ls := r.lines()
	dec, running := ls[len(ls)-2], ls[len(ls)-1]
	if dec["kind"] != "decision" || dec["event"] != "Stop" || dec["reason"] != "turn-end" {
		t.Fatalf("got %v", dec)
	}
	if running["kind"] != "running" || running["event"] != "Stop" {
		t.Fatalf("got %v", running)
	}
	active := running["active"].([]any)
	if len(active) != 1 || active[0].(map[string]any)["agentId"] != "a1" || active[0].(map[string]any)["agent"] != "rbc:tddman" {
		t.Fatalf("active %v", active)
	}
	task := running["tasks"].([]any)[0].(map[string]any)
	if len(task) != 4 || task["id"] != "t1" || task["agentType"] != "rbc:checkbot" {
		t.Fatalf("task %v", task)
	}
	if strings.Contains(joined(ls), "SECRET") {
		t.Fatal("a secret reached the journal")
	}
}

func TestARunningLineWithoutBackgroundTasksHasAnEmptyList(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "Stop"}, nil)
	l := r.last()
	if tasks, ok := l["tasks"].([]any); !ok || len(tasks) != 0 {
		t.Fatalf("got %v", l)
	}
	if active, ok := l["active"].([]any); !ok || len(active) != 0 {
		t.Fatalf("got %v", l)
	}
}

func TestAHandbackWritesARunningLineAndItsRefusal(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "PreToolUse", ToolName: "SubagentHandback", AgentID: "a1", AgentType: "rbc:tddman"}, &Decision{Guard: RunReport, Reason: ReportRefused, Blocked: true})
	ls := r.lines()
	if len(ls) != 2 || ls[0]["reason"] != "report-refused" || ls[0]["agentId"] != "a1" || ls[1]["kind"] != "running" {
		t.Fatalf("got %v", ls)
	}
}

func TestAnActiveAgentsListNeverReadsAnotherSession(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "SubagentStart", Session: "other", AgentID: "z", AgentType: "t"}, nil)
	r.record(Event{Name: "Stop"}, nil)
	if active := r.last()["active"].([]any); len(active) != 0 {
		t.Fatalf("got %v", active)
	}
}

func TestAnAgentWithoutALaterEndIsNeverStatedRunningOutsideTheSessionList(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	if _, ok := r.last()["active"]; ok {
		t.Fatalf("a start line holds no active list: %v", r.last())
	}
}

func shellPre(r *rig, id, command string) {
	r.record(Event{Name: "PreToolUse", ToolName: "Bash", ToolUseID: id, AgentID: "a1", ToolInput: raw(map[string]any{"command": command})}, nil)
}

func shellPost(r *rig, name, id, command, category string, extra ...func(*Event)) {
	ev := Event{Name: name, ToolName: "Bash", ToolUseID: id, AgentID: "a1", Category: category, ToolInput: raw(map[string]any{"command": command})}
	for _, f := range extra {
		f(&ev)
	}
	r.record(ev, nil)
}

func TestAShellCallWritesOneDoneLineWithCategoryHashSecondsAndExit(t *testing.T) {
	r := newRig(t)
	shellPre(r, "toolu_07", "git commit -m SECRET-COMMIT")
	if len(r.lines()) != 0 {
		t.Fatal("the start writes no line")
	}
	r.advance(3)
	shellPost(r, "PostToolUse", "toolu_07", "git commit -m SECRET-COMMIT", "git")
	l := r.last()
	if l["kind"] != "shell" || l["verb"] != "done" || l["category"] != "git" || l["seconds"] != 3.0 || l["exit"] != 0.0 || l["toolUseId"] != "toolu_07" || l["load"] != 2.41 {
		t.Fatalf("got %v", l)
	}
	sum, _ := l["sha256"].(string)
	if len(sum) != 64 {
		t.Fatalf("sha256 %q", sum)
	}
	if strings.Contains(joined(r.lines()), "SECRET-COMMIT") {
		t.Fatal("the command text is kept")
	}
}

func TestTheSameCommandHasTheSameHashAndOtherwiseNot(t *testing.T) {
	r := newRig(t)
	for _, c := range []string{"make", "make", "make "} {
		shellPost(r, "PostToolUse", "t", c, "build")
	}
	ls := r.lines()
	if ls[0]["sha256"] != ls[1]["sha256"] || ls[0]["sha256"] == ls[2]["sha256"] {
		t.Fatalf("got %v", ls)
	}
}

func TestAFailureReadsTheExitCodeAndLeavesItAbsentWhenUnreadable(t *testing.T) {
	r := newRig(t)
	shellPost(r, "PostToolUseFailure", "a", "go test", "tests", func(e *Event) { e.Error = "Exit code 143\nSECRET-OUT" })
	if l := r.last(); l["kind"] != "test" || l["exit"] != 143.0 {
		t.Fatalf("got %v", l)
	}
	shellPost(r, "PostToolUseFailure", "b", "go test", "tests", func(e *Event) { e.Error = "boom" })
	l := r.last()
	if _, ok := l["exit"]; ok {
		t.Fatalf("got %v", l)
	}
	if strings.Contains(joined(r.lines()), "SECRET-OUT") {
		t.Fatal("the error text is kept")
	}
}

func TestATestCallWritesKindTestWithTheCountOfActiveAgents(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "x")
	start(r, "a2", "y")
	shellPre(r, "t1", "go test ./...")
	r.advance(95)
	shellPost(r, "PostToolUse", "t1", "go test ./...", "tests")
	l := r.last()
	if l["kind"] != "test" || l["verb"] != "done" || l["category"] != "tests" || l["seconds"] != 95.0 || l["active"] != 2.0 {
		t.Fatalf("got %v", l)
	}
}

func TestATestRunByAResumedAgentCountsTheTestOnly(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "x")
	r.advance(500)
	shellPre(r, "t1", "go test")
	r.advance(7)
	shellPost(r, "PostToolUse", "t1", "go test", "tests")
	if l := r.last(); l["seconds"] != 7.0 {
		t.Fatalf("got %v", l)
	}
}

func TestACallWithoutItsStartHasNoSeconds(t *testing.T) {
	r := newRig(t)
	shellPost(r, "PostToolUse", "t1", "ls", "other")
	if _, ok := r.last()["seconds"]; ok {
		t.Fatalf("got %v", r.last())
	}
}

func TestABackgroundShellStillRunningAfterItsOwnerEndsWritesOneLeftLine(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "rbc:tddman")
	shellPre(r, "t1", "mvn package")
	r.advance(180)
	shellPost(r, "PostToolUse", "t1", "mvn package", "build", func(e *Event) {
		e.ToolInput = raw(map[string]any{"command": "mvn package", "run_in_background": true})
		e.ToolResponse = raw(map[string]any{"backgroundTaskId": "b7"})
	})
	bg := r.last()
	if bg["kind"] != "shell" || bg["verb"] != "background" || bg["taskId"] != "b7" || bg["seconds"] != 180.0 {
		t.Fatalf("got %v", bg)
	}
	tasks := []json.RawMessage{raw(map[string]any{"id": "b7", "type": "local_bash", "status": "running"})}
	r.record(Event{Name: "SubagentStop", AgentID: "a1", AgentType: "rbc:tddman", BackgroundTasks: tasks}, nil)
	r.record(Event{Name: "Stop", BackgroundTasks: tasks}, nil)
	count := 0
	for _, l := range r.lines() {
		if l["verb"] == "left" {
			count++
			if l["kind"] != "shell" || l["taskId"] != "b7" || l["category"] != "build" || l["sha256"] != bg["sha256"] {
				t.Fatalf("got %v", l)
			}
		}
	}
	if count != 1 {
		t.Fatalf("a task is left once, got %d lines", count)
	}
}

func TestNothingIsInferredWithoutBackgroundTasks(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "x")
	shellPost(r, "PostToolUse", "t1", "sleep 1000 &", "other", func(e *Event) {
		e.ToolInput = raw(map[string]any{"command": "sleep 1000 &", "run_in_background": true})
		e.ToolResponse = raw(map[string]any{"backgroundTaskId": "b1"})
	})
	r.record(Event{Name: "SubagentStop", AgentID: "a1", AgentType: "x"}, nil)
	for _, l := range r.lines() {
		if l["verb"] == "left" {
			t.Fatalf("got %v", l)
		}
	}
}

func TestAnUnreadableLoadLeavesTheFieldAbsentAndWritesTheLine(t *testing.T) {
	r := newRig(t)
	r.load = nil
	start(r, "a1", "x")
	l := r.last()
	if _, ok := l["load"]; ok || l["kind"] != "agent" {
		t.Fatalf("got %v", l)
	}
}

func TestAuditOffReadsNothingAndWritesNothing(t *testing.T) {
	r := newRig(t)
	r.enabled = false
	launch(r, "", "toolu_01", "rbc:tddman")
	start(r, "a1", "x")
	r.record(Event{Name: "Stop"}, &Decision{Guard: AtwTurnEnd, Reason: TurnEnd, Blocked: true})
	shellPre(r, "t", "ls")
	shellPost(r, "PostToolUse", "t", "ls", "other")
	if r.loads != 0 || r.runs != 0 {
		t.Fatalf("loads %d runs %d", r.loads, r.runs)
	}
	if entries, _ := os.ReadDir(r.dir); len(entries) != 0 {
		t.Fatalf("files written: %v", entries)
	}
}

func TestEveryLineOfTheFiveKindsCarriesTheLoad(t *testing.T) {
	r := newRig(t)
	start(r, "a1", "x")
	shellPost(r, "PostToolUse", "t", "go test", "tests")
	shellPost(r, "PostToolUse", "u", "ls", "other")
	r.record(Event{Name: "Stop"}, &Decision{Guard: AtwTurnEnd, Reason: TurnEnd, Blocked: true})
	kinds := map[any]bool{}
	for _, l := range r.lines() {
		kinds[l["kind"]] = true
		if l["load"] != 2.41 {
			t.Fatalf("got %v", l)
		}
	}
	if len(kinds) != 5 {
		t.Fatalf("kinds %v", kinds)
	}
}

func TestALockNotObtainedWritesTheLineWithoutItsLiveDerivedFields(t *testing.T) {
	r := newRig(t)
	launch(r, "", "toolu_01", "rbc:tddman")
	lock := filepath.Join(r.dir, "rbc-audit", "live", "s1.json.lock")
	if err := os.WriteFile(lock, []byte("held"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := lockWait
	lockWait = 50 * time.Millisecond
	defer func() { lockWait = old }()
	start(r, "a1", "rbc:tddman")
	l := r.last()
	for _, k := range []string{"parent", "origin", "seconds", "active"} {
		if _, ok := l[k]; ok {
			t.Fatalf("%s present in %v", k, l)
		}
	}
	if l["verb"] != "start" || l["agentId"] != "a1" {
		t.Fatalf("got %v", l)
	}
}

func TestATraceFailureOrPanicNeverEscapes(t *testing.T) {
	tr := New(Deps{DataDir: t.TempDir(), Journal: func(string) (audit.Journal, bool) { panic("boom") }})
	tr.Record(Event{Name: "Stop", Session: "s"}, nil)
	blocked := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(blocked, []byte("x"), 0o644)
	tr = New(Deps{DataDir: blocked, Journal: func(string) (audit.Journal, bool) { return audit.Open(blocked, "v"), true }, Now: time.Now})
	tr.Record(Event{Name: "SubagentStart", Session: "s", AgentID: "a"}, nil)
}

func TestARunningLineOverTheLimitIsNotWritten(t *testing.T) {
	r := newRig(t)
	for i := 0; i < 80; i++ {
		start(r, strings.Repeat("a", 60)+string(rune('A'+i%26))+string(rune('a'+i/26)), "rbc:tddman")
	}
	before := len(r.lines())
	r.record(Event{Name: "Stop"}, nil)
	if len(r.lines()) != before {
		t.Fatalf("a line of 4096 bytes or more was written")
	}
}

func TestALiveFileUntouchedFor30DaysIsDeletedWhenAnotherIsCreated(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "SubagentStart", Session: "old", AgentID: "a", AgentType: "t"}, nil)
	oldFile := filepath.Join(r.dir, "rbc-audit", "live", "old.json")
	past := r.now.Add(-31 * 24 * time.Hour)
	if err := os.Chtimes(oldFile, past, past); err != nil {
		t.Fatal(err)
	}
	r.record(Event{Name: "SubagentStart", Session: "fresh", AgentID: "b", AgentType: "t"}, nil)
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("old live file kept: %v", err)
	}
}

func TestNoSecretReachesTheLiveFile(t *testing.T) {
	r := newRig(t)
	launch(r, "", "toolu_01", "rbc:tddman")
	r.record(Event{Name: "PreToolUse", ToolName: "SendMessage", ToolInput: raw(map[string]any{"to": "a1", "message": "SECRET-MESSAGE"})}, nil)
	shellPre(r, "t1", "echo SECRET-COMMAND")
	shellPost(r, "PostToolUse", "t1", "echo SECRET-COMMAND", "other", func(e *Event) {
		e.ToolInput = raw(map[string]any{"command": "echo SECRET-COMMAND", "run_in_background": true})
		e.ToolResponse = raw(map[string]any{"backgroundTaskId": "b1", "stdout": "SECRET-OUT"})
	})
	live, err := os.ReadFile(filepath.Join(r.dir, "rbc-audit", "live", "s1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(live)+joined(r.lines()), "SECRET") {
		t.Fatalf("secret kept: %s", live)
	}
}

func joined(ls []map[string]any) string {
	b, _ := json.Marshal(ls)
	return string(b)
}

func TestParseProcLoadReadsTheFirstField(t *testing.T) {
	if v := parseProcLoad([]byte("2.41 1.90 1.50 1/300 1234\n")); v == nil || *v != 2.41 {
		t.Fatalf("got %v", v)
	}
	if parseProcLoad([]byte("x")) != nil || parseProcLoad(nil) != nil {
		t.Fatal("unreadable load reads as nil")
	}
}

func TestSystemLoadIsReadableOnMacAndLinux(t *testing.T) {
	v := SystemLoad()
	if runtime.GOOS == "windows" {
		if v != nil {
			t.Fatal("Windows has no load")
		}
		return
	}
	if v == nil || *v < 0 || *v > 10000 {
		t.Fatalf("got %v", v)
	}
}

func TestTheLauncherOfAnAgentLineIsTheTypeOfItsLauncher(t *testing.T) {
	r := newRig(t)
	r.record(Event{Name: "PreToolUse", ToolName: "Agent", AgentID: "a1", AgentType: "rbc:tddman", ToolUseID: "t", ToolInput: raw(map[string]any{"subagent_type": "rbc:checkbot"}), Launcher: "rbc:tddman"}, nil)
	start(r, "c1", "rbc:checkbot")
	if l := r.last(); l["launcher"] != "rbc:tddman" {
		t.Fatalf("got %v", l)
	}
}
