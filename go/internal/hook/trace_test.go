package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/config"
	"github.com/robusta-build/rb-compound/go/internal/harness"
	"github.com/robusta-build/rb-compound/go/internal/trace"
)

type tracedRepo struct {
	t    *testing.T
	dir  string
	data string
	tr   func(Deps) trace.Tracer
}

func newTraced(t *testing.T, rbcYaml string) *tracedRepo {
	t.Helper()
	dir, _ := enforcedRepo(t)
	if rbcYaml != "" {
		if err := os.WriteFile(filepath.Join(dir, "rbc.yaml"), []byte(rbcYaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &tracedRepo{t: t, dir: dir, data: filepath.Join(t.TempDir(), "data"), tr: func(d Deps) trace.Tracer { return NewTracer(d) }}
}

func (r *tracedRepo) deps() Deps {
	d := Deps{Env: envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": testRoot, "CLAUDE_PLUGIN_DATA": r.data}), Executable: noExecutable, Draw: fixedDraw(0.5),
		Open: harness.Open, Reports: harness.OpenReports, Audit: audit.Open, AuditConfig: config.Load, Version: "0.1.0",
		Now: func() time.Time { return clock }}
	d.Trace = r.tr(d)
	return d
}

func (r *tracedRepo) fire(e ev) (int, string, string) {
	r.t.Helper()
	if _, ok := e["cwd"]; !ok {
		e["cwd"] = r.dir
	}
	if _, ok := e["session_id"]; !ok {
		e["session_id"] = "s1"
	}
	raw, _ := json.Marshal(e)
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	d := r.deps()
	var code int
	if e["hook_event_name"] == "PostToolUse" || e["hook_event_name"] == "PostToolUseFailure" {
		code = RunAudit(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	} else {
		code = Run(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	}
	return code, out.String(), errOut.String()
}

func (r *tracedRepo) lines() []map[string]any {
	r.t.Helper()
	files, _ := filepath.Glob(filepath.Join(r.data, "rbc-audit", "*.jsonl"))
	var out []map[string]any
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if l == "" {
				continue
			}
			m := map[string]any{}
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				r.t.Fatalf("torn %q", l)
			}
			out = append(out, m)
		}
	}
	return out
}

func (r *tracedRepo) ofKind(kind string) []map[string]any {
	var out []map[string]any
	for _, l := range r.lines() {
		if l["kind"] == kind {
			out = append(out, l)
		}
	}
	return out
}

func TestAnAgentLaunchedByTheMainSessionIsTracedFromStartToEnd(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Agent", "tool_use_id": "toolu_01", "tool_input": ev{"subagent_type": "rbc:tddman", "prompt": "SECRET-PROMPT"}})
	code, out, errOut := r.fire(start())
	if code != 0 || errOut != "" || !strings.Contains(out, "Run report") {
		t.Fatalf("the verdict is unchanged: %d %q %q", code, out, errOut)
	}
	putReport(t, r.dir, goodReport)
	r.fire(subagentStop(filepath.Join(r.dir, "none")))
	agents := r.ofKind("agent")
	if len(agents) != 2 || agents[0]["verb"] != "start" || agents[0]["parent"] != "" || agents[0]["origin"] != "Agent" || agents[0]["toolUseId"] != "toolu_01" ||
		agents[0]["agentId"] != "a2" || agents[0]["launcher"] != "main agent" || agents[1]["verb"] != "end" || agents[1]["status"] != "DONE" {
		t.Fatalf("got %v", agents)
	}
}

func TestAnAgentLaunchDoesNotClaimTheRun(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	code, out, _ := r.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Agent", "tool_use_id": "t", "tool_input": ev{"subagent_type": "x"}})
	if code != 0 || out != "" {
		t.Fatalf("%d %q", code, out)
	}
	store, _ := harness.Open(r.dir)
	if st, _ := store.Read(); st.Owner != "" {
		t.Fatalf("owner %q", st.Owner)
	}
}

func TestABlockedTurnEndWritesItsDecisionAndTheRunningLineAfterTheVerdict(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	code, out, errOut := r.fire(turnEnd(nil))
	if code != 0 || errOut != "" {
		t.Fatalf("%d %q", code, errOut)
	}
	blocked(t, out)
	dec := r.ofKind("decision")
	if len(dec) != 1 || dec[0]["event"] != "Stop" || dec[0]["guard"] != "atw-turn-end" || dec[0]["reason"] != "turn-end" || dec[0]["blocked"] != true {
		t.Fatalf("got %v", dec)
	}
	if len(r.ofKind("running")) != 1 {
		t.Fatalf("got %v", r.lines())
	}
}

func TestTheBudgetStopIsADecisionThatBlocksNothing(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	again := ev{"stop_hook_active": true}
	for i := 0; i < 3; i++ {
		r.fire(turnEnd(again))
	}
	_, out, _ := r.fire(turnEnd(again))
	if out != "" {
		t.Fatalf("the run stops without a block: %q", out)
	}
	dec := r.ofKind("decision")
	last := dec[len(dec)-1]
	if last["reason"] != "budget-exhausted" || last["blocked"] != false {
		t.Fatalf("got %v", dec)
	}
}

func TestAQuestionRefusedInAnAtwRunIsADecision(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	_, out, _ := r.fire(tool("AskUserQuestion", ev{"questions": []any{}}))
	denied(t, out)
	if dec := r.ofKind("decision"); len(dec) != 1 || dec[0]["guard"] != "atw-question" || dec[0]["reason"] != "question" || dec[0]["event"] != "PreToolUse" {
		t.Fatalf("got %v", dec)
	}
}

func TestAReportRefusedAtTheHandbackAndAReportLateAtTheStopAreTold(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(start())
	_, out, _ := r.fire(compound(tool("SubagentHandback", ev{"message": "done\nStatus: DONE"})))
	denied(t, out)
	_, out, _ = r.fire(subagentStop(filepath.Join(r.dir, "none")))
	blocked(t, out)
	dec := r.ofKind("decision")
	if len(dec) != 2 || dec[0]["reason"] != "report-refused" || dec[0]["guard"] != "run-report" || dec[1]["reason"] != "report-late" ||
		dec[0]["agentId"] != "a2" || dec[1]["agentId"] != "a2" || dec[1]["blocked"] != true {
		t.Fatalf("got %v", dec)
	}
	for _, l := range r.ofKind("agent") {
		if l["verb"] == "end" {
			t.Fatalf("a blocked stop writes no end: %v", l)
		}
	}
}

func TestAMissingReportStubIsADecisionThatBlocksNothing(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(start())
	r.fire(subagentStop(transcript(t, "x\nStatus: DONE")))
	var found map[string]any
	for _, d := range r.ofKind("decision") {
		if d["reason"] == "report-missing" {
			found = d
		}
	}
	if found == nil || found["blocked"] != false {
		t.Fatalf("got %v", r.lines())
	}
}

func TestAPushRefusedByTheGuardIsADecision(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	_, out, _ := r.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_use_id": "t1", "tool_input": ev{"command": "git push origin main"}})
	denied(t, out)
	dec := r.ofKind("decision")
	if len(dec) != 1 || dec[0]["guard"] != "push" || dec[0]["reason"] != "push" || dec[0]["blocked"] != true {
		t.Fatalf("got %v", dec)
	}
}

func TestAShellCallIsTimedFromItsPreToolUseToItsPostToolUse(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	secret := "go test ./... -run SECRET-ARG"
	_, out, _ := r.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_use_id": "t1", "tool_input": ev{"command": secret}})
	if out != "" {
		t.Fatalf("a shell start writes nothing on stdout: %q", out)
	}
	r.fire(ev{"hook_event_name": "PostToolUse", "tool_name": "Bash", "tool_use_id": "t1", "tool_input": ev{"command": secret}})
	tests := r.ofKind("test")
	if len(tests) != 1 || tests[0]["category"] != "tests" || tests[0]["verb"] != "done" || tests[0]["exit"] != 0.0 || tests[0]["seconds"] == nil {
		t.Fatalf("got %v", r.lines())
	}
	for _, f := range []string{r.data} {
		_ = filepath.Walk(f, func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				if b, _ := os.ReadFile(p); strings.Contains(string(b), "SECRET") {
					t.Fatalf("secret in %s", p)
				}
			}
			return nil
		})
	}
}

func TestAFailedShellCallIsTracedAndWritesNoAuditJournalLine(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(ev{"hook_event_name": "PostToolUseFailure", "tool_name": "Bash", "tool_use_id": "t1", "error": "Exit code 143", "tool_input": ev{"command": "git status"}})
	ls := r.lines()
	if len(ls) != 1 || ls[0]["kind"] != "shell" || ls[0]["category"] != "git" || ls[0]["exit"] != 143.0 {
		t.Fatalf("got %v", ls)
	}
}

func TestTheGitLineOfAShellCallKeepsItsPlaceBesideTheShellLine(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(ev{"hook_event_name": "PostToolUse", "tool_name": "Bash", "tool_use_id": "t1", "tool_input": ev{"command": "git commit -m x"}})
	if len(r.ofKind("git")) != 1 || len(r.ofKind("shell")) != 1 {
		t.Fatalf("got %v", r.lines())
	}
}

func TestEveryLineCarriesTheRunIDOfTheWorktree(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	store, _ := harness.Open(r.dir)
	started, err := store.StartRun("s1", clock, false)
	if err != nil {
		t.Fatal(err)
	}
	r.fire(ev{"hook_event_name": "PostToolUse", "tool_name": "Bash", "tool_use_id": "t1", "tool_input": ev{"command": "git commit -m x"}})
	r.fire(ev{"hook_event_name": "UserPromptSubmit", "prompt": "lgtm"})
	r.fire(turnEnd(nil))
	ls := r.lines()
	if len(ls) < 4 {
		t.Fatalf("got %v", ls)
	}
	for _, l := range ls {
		if l["run"] != started.ID {
			t.Fatalf("run %v in %v", l["run"], l)
		}
	}
}

func TestOutsideARunTheRunIsNullAndTheBossAgentIDIsNoRunID(t *testing.T) {
	r := newTraced(t, "audit: true\n")
	r.fire(ev{"hook_event_name": "PostToolUse", "tool_name": "Bash", "agent_id": "bossrun1", "agent_type": "rbc:boss", "tool_input": ev{"command": "git commit -m x"}})
	for _, l := range r.lines() {
		if l["run"] != nil {
			t.Fatalf("got %v", l)
		}
	}
}

func TestAuditOffTracesNothingAndLeavesTheVerdictAlone(t *testing.T) {
	r := newTraced(t, "audit: false\n")
	r.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Agent", "tool_use_id": "t", "tool_input": ev{"subagent_type": "x"}})
	_, out, _ := r.fire(turnEnd(nil))
	blocked(t, out)
	if _, err := os.Stat(r.data); err == nil {
		t.Fatal("data folder created")
	}
}

type panicTracer struct{}

func (panicTracer) Record(trace.Event, *trace.Decision) { panic("boom") }

func TestATraceFailureChangesNeitherTheExitCodeNorTheOutput(t *testing.T) {
	plain := newTraced(t, "audit: true\n")
	plain.tr = func(Deps) trace.Tracer { return nil }
	_, want, _ := plain.fire(turnEnd(nil))
	bad := newTraced(t, "audit: true\n")
	bad.tr = func(Deps) trace.Tracer { return panicTracer{} }
	code, got, errOut := bad.fire(turnEnd(nil))
	if code != 0 || got != want || errOut != "" {
		t.Fatalf("%d %q %q vs %q", code, got, errOut, want)
	}
	_, out, errOut := bad.fire(ev{"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": ev{"command": "git push origin main"}})
	denied(t, out)
	if errOut != "" {
		t.Fatalf("stderr %q", errOut)
	}
}

func TestTheCategoryComesFromASimpleCommandOfTheShellReader(t *testing.T) {
	cases := map[string]string{
		"go test ./...":                  "tests",
		"cd go && go test ./internal/x":  "tests",
		"npm test":                       "tests",
		"npx vitest run":                 "tests",
		"npx jest":                       "tests",
		"pytest -q":                      "tests",
		"mvn test":                       "tests",
		"mvn verify -P x":                "tests",
		"gradle test":                    "tests",
		"cargo test":                     "tests",
		"go build ./...":                 "build",
		"go run ./cmd/build && go vet .": "build",
		"mvn package":                    "build",
		"git status":                     "git",
		"gh pr view":                     "git",
		"glab mr list":                   "git",
		"ls -la":                         "other",
		"echo 'unterminated":             "other",
		"go build . && go test .":        "tests",
		"":                               "other",
	}
	for command, want := range cases {
		if got := categoryOf("Bash", command); got != want {
			t.Errorf("%q: got %s want %s", command, got, want)
		}
	}
}
