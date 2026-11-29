package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const goodReport = `{"version":1,"agent":"rb-compound:tddman","story":"s","status":"BLOCKED","files":[],"commands":[],"tests":{"passed":1,"failed":0},"ruled":[]}`

var clock = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func runAt(t *testing.T, dir string, now time.Time, e ev) (int, string, string) {
	t.Helper()
	if _, ok := e["cwd"]; !ok {
		e["cwd"] = dir
	}
	raw, _ := json.Marshal(e)
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	d := Deps{Env: envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": testRoot}), Executable: noExecutable, Draw: fixedDraw(0.5),
		Open: harness.Open, Reports: harness.OpenReports, Now: func() time.Time { return now }}
	code := Run(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	return code, out.String(), errOut.String()
}

func start() ev { return compound(ev{"hook_event_name": "SubagentStart"}) }

func handback() ev {
	return compound(tool("SubagentHandback", ev{"message": "done\nStatus: DONE"}))
}

func subagentStop(transcriptPath string) ev {
	return compound(ev{"hook_event_name": "SubagentStop", "agent_transcript_path": transcriptPath, "last_assistant_message": "done\nStatus: DONE"})
}

func reportPath(dir string) string { return filepath.Join(dir, ".harness-reports", "a2.json") }

func putReport(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".harness-reports"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reportPath(dir), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readMeasured(t *testing.T, dir string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(reportPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	m, _ := r["measured"].(map[string]any)
	if m == nil {
		t.Fatalf("no measured in %s", raw)
	}
	return m
}

func stateBytes(t *testing.T, dir string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, harness.StateFile))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSubagentStartGivesThePathAndTheFormat(t *testing.T) {
	dir, _ := enforcedRepo(t)
	code, out, errOut := runAt(t, dir, clock, start())
	if code != 0 || errOut != "" {
		t.Fatalf("code %d err %q", code, errOut)
	}
	var o struct {
		H struct{ HookEventName, AdditionalContext string } `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &o); err != nil || o.H.HookEventName != "SubagentStart" {
		t.Fatalf("output %q %v", out, err)
	}
	for _, want := range []string{reportPath(dir), "DONE_WITH_CONCERNS", "NEEDS_CONTEXT", "BLOCKED", "no time field"} {
		if !strings.Contains(o.H.AdditionalContext, want) {
			t.Errorf("context lacks %q: %q", want, o.H.AdditionalContext)
		}
	}
}

func TestNobodyOwesAReportOutsideAnEnforcedCompoundRun(t *testing.T) {
	dir, store := enforcedRepo(t)
	for name, e := range map[string]ev{
		"boss":      boss(ev{"hook_event_name": "SubagentStart"}),
		"explore":   ev{"hook_event_name": "SubagentStart", "agent_id": "a3", "agent_type": "Explore"},
		"empty":     ev{"hook_event_name": "SubagentStart", "agent_id": "a3", "agent_type": ""},
		"main":      ev{"hook_event_name": "SubagentStart"},
		"stop boss": boss(ev{"hook_event_name": "SubagentStop"}),
	} {
		code, out, errOut := runAt(t, dir, clock, e)
		if name != "stop boss" {
			silent(t, code, out, errOut)
		}
	}
	assertNoReportsDir(t, dir)
	if err := store.Finish(); err != nil {
		t.Fatal(err)
	}
	for _, e := range []ev{start(), handback()} {
		code, out, errOut := runAt(t, dir, clock, e)
		silent(t, code, out, errOut)
	}
	assertNoReportsDir(t, dir)
}

func TestFreeStopRightAndNoStateWriteNothing(t *testing.T) {
	dir, store := enforcedRepo(t)
	if err := store.Update(func(s *harness.State) error { s.Settings.StopRight = "free"; return nil }); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runAt(t, dir, clock, start())
	silent(t, code, out, errOut)
	assertNoReportsDir(t, dir)
	bare, _ := atwRepo(t)
	code, out, errOut = runAt(t, bare, clock, start())
	silent(t, code, out, errOut)
	assertNoReportsDir(t, bare)
}

func assertNoReportsDir(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, ".harness-reports")); err == nil {
		t.Error(".harness-reports created")
	}
}

func TestHandbackWithoutReportIsDeniedWithPathFaultAndCount(t *testing.T) {
	dir, store := enforcedRepo(t)
	runAt(t, dir, clock, start())
	before := stateBytes(t, dir)
	_, out, _ := runAt(t, dir, clock, handback())
	reason := denied(t, out)
	for _, want := range []string{reportPath(dir), "no report", "story", "DONE_WITH_CONCERNS", "refusals left: 2"} {
		if !strings.Contains(reason, want) {
			t.Errorf("reason lacks %q: %q", want, reason)
		}
	}
	if !bytes.Equal(before, stateBytes(t, dir)) || relaunches(t, store) != 0 {
		t.Error("state file touched")
	}
}

func TestHandbackWithAMalformedReportNamesTheField(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	putReport(t, dir, strings.Replace(goodReport, `"BLOCKED"`, `"FINE"`, 1))
	_, out, _ := runAt(t, dir, clock, handback())
	if reason := denied(t, out); !strings.Contains(reason, "status: ") {
		t.Errorf("reason %q", reason)
	}
}

func TestValidReportIsCompletedWithTheMeasuredPart(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	putReport(t, dir, strings.Replace(goodReport, `"ruled"`, `"measured":{"start":"fake","end":"fake","seconds":99999},"ruled"`, 1))
	code, out, errOut := runAt(t, dir, clock.Add(95*time.Second), handback())
	silent(t, code, out, errOut)
	m := readMeasured(t, dir)
	if m["start"] != "2026-11-29T10:00:00Z" || m["end"] != "2026-11-29T10:01:35Z" || m["seconds"].(float64) != 95 {
		t.Errorf("measured %v", m)
	}
}

func TestStatusOfTheReportAndOfTheMessageMayDiffer(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	putReport(t, dir, goodReport)
	code, out, errOut := runAt(t, dir, clock, handback())
	silent(t, code, out, errOut)
}

func TestNoRecordedStartGivesTheEndOnly(t *testing.T) {
	dir, _ := enforcedRepo(t)
	putReport(t, dir, goodReport)
	code, out, errOut := runAt(t, dir, clock, handback())
	silent(t, code, out, errOut)
	m := readMeasured(t, dir)
	if _, ok := m["start"]; ok || m["seconds"] != nil || m["end"] != "2026-11-29T10:00:00Z" {
		t.Errorf("measured %v", m)
	}
}

func TestBudgetSpentWritesTheStubAndLetsTheHandbackPass(t *testing.T) {
	dir, store := enforcedRepo(t)
	runAt(t, dir, clock, start())
	before := stateBytes(t, dir)
	for i := 0; i < 3; i++ {
		_, out, _ := runAt(t, dir, clock, handback())
		denied(t, out)
	}
	code, out, errOut := runAt(t, dir, clock.Add(30*time.Second), handback())
	silent(t, code, out, errOut)
	raw, _ := os.ReadFile(reportPath(dir))
	var stub map[string]any
	_ = json.Unmarshal(raw, &stub)
	if stub["missing"] != true || stub["fault"] != "no report" || stub["agent"] != "rb-compound:tddman" {
		t.Errorf("stub %s", raw)
	}
	if readMeasured(t, dir)["seconds"].(float64) != 30 {
		t.Errorf("stub measured %s", raw)
	}
	if !bytes.Equal(before, stateBytes(t, dir)) || relaunches(t, store) != 0 {
		t.Error("state file touched")
	}
	code, out, errOut = runAt(t, dir, clock, subagentStop(transcript(t, "x\nStatus: DONE")))
	silent(t, code, out, errOut)
	again, _ := os.ReadFile(reportPath(dir))
	if !bytes.Equal(raw, again) {
		t.Error("stub rewritten after the end")
	}
}

func TestDeniedHandbacksThenFinalStopWritesTheStubWithoutBlocking(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	for i := 0; i < 2; i++ {
		_, out, _ := runAt(t, dir, clock, handback())
		denied(t, out)
	}
	code, out, errOut := runAt(t, dir, clock, subagentStop(transcript(t, "x\nStatus: DONE")))
	silent(t, code, out, errOut)
	raw, _ := os.ReadFile(reportPath(dir))
	if !strings.Contains(string(raw), `"missing": true`) {
		t.Errorf("no stub: %s", raw)
	}
}

func TestAgentWithoutTheHandbackToolIsBlockedUpToTheBudgetThenStubbed(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	for want := 2; want >= 0; want-- {
		_, out, _ := runAt(t, dir, clock, subagentStop(""))
		if reason := blocked(t, out); !strings.Contains(reason, "refusals left: "+string(rune('0'+want))) {
			t.Errorf("reason %q", reason)
		}
	}
	code, out, errOut := runAt(t, dir, clock, subagentStop(""))
	silent(t, code, out, errOut)
	if raw, _ := os.ReadFile(reportPath(dir)); !strings.Contains(string(raw), `"missing": true`) {
		t.Errorf("no stub: %s", raw)
	}
}

func TestSubagentStopWithAValidReportCompletesIt(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	putReport(t, dir, goodReport)
	code, out, errOut := runAt(t, dir, clock.Add(time.Minute), subagentStop(""))
	silent(t, code, out, errOut)
	if readMeasured(t, dir)["seconds"].(float64) != 60 {
		t.Error("not measured")
	}
}

func TestStopAfterAnAcceptedHandbackChangesNothing(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	putReport(t, dir, goodReport)
	runAt(t, dir, clock.Add(time.Minute), handback())
	before, _ := os.ReadFile(reportPath(dir))
	code, out, errOut := runAt(t, dir, clock.Add(time.Hour), subagentStop(transcript(t, "x\nStatus: DONE")))
	silent(t, code, out, errOut)
	after, _ := os.ReadFile(reportPath(dir))
	if !bytes.Equal(before, after) {
		t.Error("report changed")
	}
}

func TestHandbackRefusedByTheStatusGuardCountsNoReportRefusal(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	_, out, _ := runAt(t, dir, clock, compound(tool("SubagentHandback", ev{"message": "no status block"})))
	if reason := denied(t, out); strings.Contains(reason, "refusals left") {
		t.Errorf("report refusal: %q", reason)
	}
	_, out, _ = runAt(t, dir, clock, handback())
	if reason := denied(t, out); !strings.Contains(reason, "refusals left: 2") {
		t.Errorf("reason %q", reason)
	}
}

func TestRelaunchKeepsTheStartAndAResumeStartsANewRun(t *testing.T) {
	dir, _ := enforcedRepo(t)
	runAt(t, dir, clock, start())
	runAt(t, dir, clock.Add(time.Hour), start())
	putReport(t, dir, goodReport)
	runAt(t, dir, clock.Add(10*time.Second), handback())
	if readMeasured(t, dir)["seconds"].(float64) != 10 {
		t.Error("start not kept")
	}
	runAt(t, dir, clock.Add(2*time.Hour), start())
	if _, err := os.Stat(filepath.Join(dir, ".harness-reports", "a2.1.json")); err != nil {
		t.Errorf("not archived: %v", err)
	}
	if _, err := os.Stat(reportPath(dir)); err == nil {
		t.Error("previous report still current")
	}
}

func TestUnsafeAgentIDLetsThroughWithOneStderrLine(t *testing.T) {
	dir, _ := enforcedRepo(t)
	e := start()
	e["agent_id"] = "../x"
	code, out, errOut := runAt(t, dir, clock, e)
	if code != 0 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.HasPrefix(errOut, "rb-compound hook: ") {
		t.Errorf("code %d out %q err %q", code, out, errOut)
	}
}

func TestNilReportsLetsThrough(t *testing.T) {
	dir, _ := enforcedRepo(t)
	code, out, errOut := run(t, dir, start())
	silent(t, code, out, errOut)
}
