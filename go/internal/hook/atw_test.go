package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

const testRoot = "/opt/rb compound"

type ev map[string]any

func atwRepo(t *testing.T) (string, harness.StateStore) {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git: %v %s", err, out)
	}
	store, err := harness.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, store
}

// writeStory writes features/e/<slug>/<slug>.story.md; the epic file is written once.
func writeStory(t *testing.T, dir, slug, status, dependsOn string) {
	t.Helper()
	folder := filepath.Join(dir, "features", "e", slug)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nlastUpdate: 2026-12-01\nfeature: " + slug + "\ninfix: X\nstatus: " + status + "\n"
	if dependsOn != "" {
		text += "dependsOn: " + dependsOn + "\n"
	}
	if err := os.WriteFile(filepath.Join(folder, slug+".story.md"), []byte(text+"---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "features", "e", "e.epic.md"), []byte("---\nlastUpdate: 2026-12-01\nepic: e\ninfix: E\nversion: MVP\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// launchOn starts an ATW run on target in a repository whose story files are already written.
func launchOn(t *testing.T, store harness.StateStore, target string) {
	t.Helper()
	if _, err := store.Launch(harness.LaunchRequest{Preset: harness.ATW, Target: target}); err != nil {
		t.Fatal(err)
	}
}

// enforcedRepo is a run on the story s1, still running.
func enforcedRepo(t *testing.T) (string, harness.StateStore) {
	t.Helper()
	dir, store := atwRepo(t)
	writeStory(t, dir, "s1", "ACTIVE", "")
	launchOn(t, store, "s1")
	return dir, store
}

// epicRepo is a run on the epic e: the stories a and b run, c waits on a.
func epicRepo(t *testing.T) (string, harness.StateStore) {
	t.Helper()
	dir, store := atwRepo(t)
	writeStory(t, dir, "a", "ACTIVE", "")
	writeStory(t, dir, "b", "ACTIVE", "")
	writeStory(t, dir, "c", "ACTIVE", "a")
	launchOn(t, store, "e")
	return dir, store
}

func run(t *testing.T, dir string, e ev) (int, string, string) {
	t.Helper()
	if _, ok := e["cwd"]; !ok {
		e["cwd"] = dir
	}
	raw, _ := json.Marshal(e)
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	d := Deps{Env: envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": testRoot}), Executable: noExecutable, Draw: fixedDraw(0.5), Open: harness.Open}
	code := Run(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	return code, out.String(), errOut.String()
}

func turnEnd(extra ev) ev {
	e := ev{"hook_event_name": "Stop"}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

func boss(e ev) ev {
	e["agent_id"], e["agent_type"] = "a1", "rbc:boss"
	return e
}

func compound(e ev) ev {
	e["agent_id"], e["agent_type"] = "a2", "rbc:tddman"
	return e
}

func tool(name string, input ev) ev {
	return ev{"hook_event_name": "PreToolUse", "tool_name": name, "tool_input": input}
}

func blocked(t *testing.T, out string) string {
	t.Helper()
	var o struct{ Decision, Reason string }
	if err := json.Unmarshal([]byte(out), &o); err != nil || o.Decision != "block" {
		t.Fatalf("not a block: %q (%v)", out, err)
	}
	return o.Reason
}

func denied(t *testing.T, out string) string {
	t.Helper()
	var o struct {
		H struct {
			HookEventName      string `json:"hookEventName"`
			PermissionDecision string `json:"permissionDecision"`
			Why                string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &o); err != nil || o.H.PermissionDecision != "deny" || o.H.HookEventName != "PreToolUse" {
		t.Fatalf("not a deny: %q (%v)", out, err)
	}
	if strings.Contains(out, `"decision"`) {
		t.Errorf("deprecated top-level decision written: %q", out)
	}
	return o.H.Why
}

func silent(t *testing.T, code int, out, errOut string) {
	t.Helper()
	if code != 0 || out != "" || errOut != "" {
		t.Errorf("want silence, got code %d out %q err %q", code, out, errOut)
	}
}

func relaunches(t *testing.T, store harness.StateStore) int {
	t.Helper()
	st, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	return st.Counters.HookRelaunches
}

func writeStop(t *testing.T, store harness.StateStore, motive harness.StopMotive) {
	t.Helper()
	if err := store.Stop(harness.Stop{Motive: motive, Detail: "why"}); err != nil {
		t.Fatal(err)
	}
}

func TestNoStateFileLetsThroughAndWritesNothing(t *testing.T) {
	dir, _ := atwRepo(t)
	for _, e := range []ev{turnEnd(nil), boss(turnEnd(ev{"hook_event_name": "SubagentStop"})), tool("AskUserQuestion", ev{})} {
		assertSilent(t, dir, e)
	}
	entries, _ := os.ReadDir(dir)
	for _, f := range entries {
		if f.Name() != ".git" {
			t.Errorf("file written: %s", f.Name())
		}
	}
}

func assertSilent(t *testing.T, dir string, e ev) {
	t.Helper()
	code, out, errOut := run(t, dir, e)
	silent(t, code, out, errOut)
}

func TestOutsideAGitRepositoryLetsThrough(t *testing.T) {
	assertSilent(t, t.TempDir(), turnEnd(nil))
}

func TestMainSessionTurnEndWithoutStopIsBlockedAndCounted(t *testing.T) {
	dir, store := enforcedRepo(t)
	code, out, errOut := run(t, dir, turnEnd(nil))
	if code != 0 || errOut != "" {
		t.Fatalf("code %d err %q", code, errOut)
	}
	reason := blocked(t, out)
	for _, want := range []string{"agents/boss.md", testRoot + "/go/bin/rbc", "harness stop --motive", "Relaunches left: 2"} {
		if !strings.Contains(reason, want) {
			t.Errorf("reason lacks %q: %q", want, reason)
		}
	}
	if n := relaunches(t, store); n != 1 {
		t.Errorf("counter %d, want 1", n)
	}
}

func TestAValidStopLetsTheTurnEndWithoutCounting(t *testing.T) {
	dir, store := enforcedRepo(t)
	writeStop(t, store, harness.BrokenPlan)
	assertSilent(t, dir, turnEnd(nil))
	assertSilent(t, dir, boss(turnEnd(ev{"hook_event_name": "SubagentStop"})))
	if n := relaunches(t, store); n != 0 {
		t.Errorf("counter %d", n)
	}
}

func TestTheTurnEndsWhenNoStoryRunsAndNotBefore(t *testing.T) {
	dir, store := epicRepo(t)
	if err := store.StopStory("a", harness.Stop{Motive: harness.BrokenPlan, Detail: "plan"}); err != nil {
		t.Fatal(err)
	}
	_, out, _ := run(t, dir, turnEnd(nil))
	reason := blocked(t, out)
	if !strings.Contains(reason, "running: b.") {
		t.Errorf("reason %q", reason)
	}
	if err := store.StopStory("b", harness.Stop{Motive: harness.EscalationBudgetExhausted, Detail: "review RLOQ OQ-B-1"}); err != nil {
		t.Fatal(err)
	}
	before := relaunches(t, store)
	assertSilent(t, dir, turnEnd(nil))
	assertSilent(t, dir, boss(turnEnd(ev{"hook_event_name": "SubagentStop"})))
	assertSilent(t, dir, boss(tool("SubagentHandback", ev{"message": "done"})))
	if relaunches(t, store) > before {
		t.Error("counted")
	}
}

func TestTheRelaunchReasonNamesTheRunningStoriesAndBothStopCommands(t *testing.T) {
	dir, _ := epicRepo(t)
	_, out, _ := run(t, dir, turnEnd(nil))
	reason := blocked(t, out)
	for _, want := range []string{"a, b, c", "harness stop --story <story> --motive <n>", "harness stop --motive <n> --detail"} {
		if !strings.Contains(reason, want) {
			t.Errorf("reason lacks %q: %q", want, reason)
		}
	}
}

func TestTheHookSyncsTheStoriesFromTheFiles(t *testing.T) {
	dir, store := epicRepo(t)
	writeStory(t, dir, "a", "SUBMITTED", "")
	writeStory(t, dir, "b", "DONE", "")
	writeStory(t, dir, "c", "SUBMITTED", "a")
	assertSilent(t, dir, turnEnd(nil))
	st, _ := store.Read()
	for _, r := range st.Stories {
		if r.Status != harness.StorySubmitted {
			t.Errorf("%s: %s", r.Story, r.Status)
		}
	}
	assertSilent(t, dir, tool("AskUserQuestion", ev{}))
}

func TestOtherToolEventsNeverSync(t *testing.T) {
	dir, store := epicRepo(t)
	before, _ := store.Read()
	writeStory(t, dir, "a", "SUBMITTED", "")
	assertSilent(t, dir, tool("Bash", ev{"command": "ls"}))
	assertSilent(t, dir, compound(tool("Read", ev{})))
	if after, _ := store.Read(); after.Stories[0].Status != before.Stories[0].Status {
		t.Errorf("synced on a tool use: %+v", after.Stories)
	}
}

func TestBossSubagentStopIsBlocked(t *testing.T) {
	dir, store := enforcedRepo(t)
	_, out, _ := run(t, dir, boss(turnEnd(ev{"hook_event_name": "SubagentStop"})))
	blocked(t, out)
	if relaunches(t, store) != 1 {
		t.Error("not counted")
	}
}

func TestBudgetExhaustionWritesStopSevenThenFreesTheSession(t *testing.T) {
	dir, store := enforcedRepo(t)
	for i := 0; i < 3; i++ {
		_, out, _ := run(t, dir, turnEnd(ev{"stop_hook_active": true}))
		blocked(t, out)
	}
	assertSilent(t, dir, turnEnd(ev{"stop_hook_active": true}))
	st, _ := store.Read()
	if st.Stop == nil || st.Stop.Motive != harness.EscalationBudgetExhausted || st.Stop.Detail != "budget de relances épuisé" {
		t.Fatalf("stop %+v", st.Stop)
	}
	assertSilent(t, dir, turnEnd(ev{"stop_hook_active": true}))
	assertSilent(t, dir, tool("AskUserQuestion", ev{}))
}

func TestACounterIsResetWhenTheTurnOpensWithoutStopHookActive(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, turnEnd(ev{"stop_hook_active": true}))
	run(t, dir, turnEnd(ev{"stop_hook_active": true}))
	if relaunches(t, store) != 2 {
		t.Fatal("setup")
	}
	_, out, _ := run(t, dir, turnEnd(nil))
	if !strings.Contains(blocked(t, out), "Relaunches left: 2") || relaunches(t, store) != 1 {
		t.Errorf("counter %d, out %q", relaunches(t, store), out)
	}
}

func TestBackgroundTasksLetThroughWithoutCounting(t *testing.T) {
	dir, store := enforcedRepo(t)
	assertSilent(t, dir, turnEnd(ev{"background_tasks": []any{ev{"id": "t1"}}}))
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestAStateThatIsNotEnforcedActivatesNoGuard(t *testing.T) {
	dir, store := enforcedRepo(t)
	if err := store.Update(func(s *harness.State) error {
		s.Settings.StopRight = "free"
		s.Presets = []string{"atw", "pmf"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	probes := []ev{turnEnd(nil), boss(turnEnd(nil)), compound(turnEnd(ev{"hook_event_name": "SubagentStop", "last_assistant_message": "no status"})), tool("AskUserQuestion", ev{}), compound(tool("SubagentHandback", ev{"message": "x"}))}
	for _, p := range probes {
		assertSilent(t, dir, p)
	}
	if err := store.Update(func(s *harness.State) error { s.Settings.StopRight = "stop-list"; s.Finished = true; return nil }); err != nil {
		t.Fatal(err)
	}
	for _, p := range probes {
		assertSilent(t, dir, p)
	}
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestBossHandbackIsHeldLikeATurnEndWithoutReset(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, turnEnd(ev{"stop_hook_active": true}))
	_, out, _ := run(t, dir, boss(tool("SubagentHandback", ev{"message": "done"})))
	if !strings.Contains(denied(t, out), "Relaunches left: 1") || relaunches(t, store) != 2 {
		t.Errorf("counter %d, out %q", relaunches(t, store), out)
	}
	writeStop(t, store, harness.UnmetEpicDependency)
	assertSilent(t, dir, boss(tool("SubagentHandback", ev{"message": "done"})))
}

func TestQuestionToolIsDeniedUntilAValidStopExists(t *testing.T) {
	dir, store := enforcedRepo(t)
	for _, e := range []ev{tool("AskUserQuestion", ev{}), boss(tool("AskUserQuestion", ev{}))} {
		_, out, _ := run(t, dir, e)
		reason := denied(t, out)
		if !strings.Contains(reason, "register") || !strings.Contains(reason, "harness stop") {
			t.Errorf("reason %q", reason)
		}
	}
	writeStop(t, store, harness.IrreversibleOperation)
	assertSilent(t, dir, tool("AskUserQuestion", ev{}))
	if err := store.Update(func(s *harness.State) error { s.Stop = nil; return nil }); err != nil {
		t.Fatal(err)
	}
	_, out, _ := run(t, dir, tool("AskUserQuestion", ev{}))
	denied(t, out)
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestQuestionToolOfOtherAgentsPasses(t *testing.T) {
	dir, _ := enforcedRepo(t)
	assertSilent(t, dir, compound(tool("AskUserQuestion", ev{})))
	other := tool("AskUserQuestion", ev{})
	other["agent_id"], other["agent_type"] = "x", "Explore"
	assertSilent(t, dir, other)
}

func TestCompoundHandbackNeedsAStatusBlock(t *testing.T) {
	dir, store := enforcedRepo(t)
	refused := []string{
		"report\nWhat now?",
		"report\nStatus: done",
		"report\n\nStatus: DONE\nmore",
		"Status: DONE\nShould I go on?",
		"",
	}
	for _, msg := range refused {
		_, out, _ := run(t, dir, compound(tool("SubagentHandback", ev{"message": msg})))
		if reason := denied(t, out); !strings.Contains(reason, "Status:") {
			t.Errorf("reason %q", reason)
		}
	}
	accepted := []string{
		"report\nStatus: DONE",
		"Is it fine?\nbody quotes a question?\nStatus: NEEDS_CONTEXT\n\n",
		"x\r\nStatus: BLOCKED  \r\n",
		"x\nStatus: DONE_WITH_CONCERNS\nConcerns: key-1, key-2",
		"x\nStatus: DONE_WITH_CONCERNS",
	}
	for _, msg := range accepted {
		assertSilent(t, dir, compound(tool("SubagentHandback", ev{"message": msg})))
	}
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestOtherAgentsPassWithoutStatus(t *testing.T) {
	dir, _ := enforcedRepo(t)
	explore := ev{"hook_event_name": "SubagentStop", "agent_id": "x", "agent_type": "Explore", "last_assistant_message": "no status"}
	assertSilent(t, dir, explore)
	handback := tool("SubagentHandback", ev{"message": "no status"})
	handback["agent_id"], handback["agent_type"] = "x", "Explore"
	assertSilent(t, dir, handback)
}

func TestCompoundSubagentStopBlocksOnceOnLastAssistantMessage(t *testing.T) {
	dir, store := enforcedRepo(t)
	stop := ev{"hook_event_name": "SubagentStop", "last_assistant_message": "I am done."}
	_, out, _ := run(t, dir, compound(stop))
	if !strings.Contains(blocked(t, out), "Status:") {
		t.Error("reason lacks the status")
	}
	stop["stop_hook_active"] = true
	assertSilent(t, dir, compound(stop))
	good := ev{"hook_event_name": "SubagentStop", "last_assistant_message": "ok\nStatus: DONE"}
	assertSilent(t, dir, compound(good))
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func transcript(t *testing.T, messages ...string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(`{"type":"user","message":{"role":"user","content":"hello"}}` + "\n")
	for _, m := range messages {
		line, _ := json.Marshal(ev{"type": "assistant", "message": ev{"role": "assistant", "content": []ev{
			{"type": "text", "text": "working"},
			{"type": "tool_use", "name": "SubagentHandback", "input": ev{"message": m}},
		}}})
		b.Write(line)
		b.WriteString("\nnot json\n")
	}
	path := filepath.Join(t.TempDir(), "agent.jsonl")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCompoundSubagentStopReadsTheLastHandbackOfTheTranscript(t *testing.T) {
	dir, _ := enforcedRepo(t)
	valid := transcript(t, "no status", "ok\nStatus: DONE")
	assertSilent(t, dir, compound(ev{"hook_event_name": "SubagentStop", "agent_transcript_path": valid, "last_assistant_message": "no status here"}))
	denied := transcript(t, "ok\nStatus: DONE", "refused\nWhat now?")
	_, out, _ := run(t, dir, compound(ev{"hook_event_name": "SubagentStop", "agent_transcript_path": denied, "last_assistant_message": "ok\nStatus: DONE"}))
	blocked(t, out)
	missing := filepath.Join(t.TempDir(), "absent.jsonl")
	assertSilent(t, dir, compound(ev{"hook_event_name": "SubagentStop", "agent_transcript_path": missing, "last_assistant_message": "ok\nStatus: BLOCKED"}))
}

func TestACorruptStateLetsThroughWithOneStderrLine(t *testing.T) {
	dir, store := enforcedRepo(t)
	path := filepath.Join(dir, harness.StateFile)
	raw, _ := os.ReadFile(path)
	bad := strings.Replace(string(raw), `"stop": null`, `"stop": {"motive": 9, "detail": "x"}`, 1)
	if bad == string(raw) {
		t.Fatal("fixture: stop key not found")
	}
	os.WriteFile(path, []byte(bad), 0o644)
	for _, e := range []ev{turnEnd(nil), tool("AskUserQuestion", ev{})} {
		code, out, errOut := run(t, dir, e)
		if code != 0 || out != "" || !strings.HasPrefix(errOut, "rbc hook: ") || strings.Count(errOut, "\n") != 1 {
			t.Errorf("code %d out %q err %q", code, out, errOut)
		}
	}
	os.WriteFile(path, raw, 0o644)
	if relaunches(t, store) != 0 {
		t.Error("counted")
	}
}

func TestAStoreFailureFailsOpen(t *testing.T) {
	dir, _ := enforcedRepo(t)
	d := Deps{Env: envOf(nil), Executable: noExecutable, Draw: fixedDraw(0.5), Open: func(string) (harness.StateStore, error) { return nil, errors.New("boom") }}
	raw, _ := json.Marshal(turnEnd(ev{"cwd": dir}))
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := Run(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	if code != 0 || out.Len() != 0 || errOut.String() != "rbc hook: boom\n" {
		t.Errorf("code %d out %q err %q", code, out, errOut)
	}
}

func TestTwoSimultaneousTurnEndsLoseNoRelaunch(t *testing.T) {
	dir, store := enforcedRepo(t)
	var wg sync.WaitGroup
	outs := make([]string, 2)
	for i := range outs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, outs[i], _ = run(t, dir, turnEnd(ev{"stop_hook_active": true}))
		}()
	}
	wg.Wait()
	if n := relaunches(t, store); n != 2 {
		t.Errorf("counter %d, outs %q", n, outs)
	}
}

func TestADifferentEventNameFallsBackToSessionStart(t *testing.T) {
	root := pluginWith(t, []byte("x\n"))
	code, out, _ := runHook(root, `{"hook_event_name":"UserPromptSubmit"}`, nil, fixedDraw(0.5))
	if code != 0 || !strings.Contains(out, "additionalContext") {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestStatusBlockGrammar(t *testing.T) {
	cases := map[string]bool{
		"Status: DONE":                              true,
		"a\nStatus: NEEDS_CONTEXT\n\n\n":            true,
		"Status: BLOCKED":                           true,
		"a\r\nStatus: DONE\r\n":                     true,
		" Status: DONE":                             false,
		"Status: DONE.":                             false,
		"Status:DONE":                               false,
		"Status: DONE_WITH_CONCERNS\nConcerns: a":   true,
		"Status: DONE\nConcerns: a":                 false,
		"Status: DONE_WITH_CONCERNS\n\nConcerns: a": false,
		"Status: DONE_WITH_CONCERNS\nConcerns:":     false,
		"Status: DONE\nthen a question?":            false,
		"":                                          false,
	}
	for text, want := range cases {
		if got := validStatus(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

func TestTheCommandFormFollowsTheOperatingSystem(t *testing.T) {
	if got := stopCommand("/r", "linux"); got != "/r/go/bin/rbc harness stop --motive <n> --detail \"<text>\"" {
		t.Errorf("got %q", got)
	}
	if got := stopCommand(`C:\r`, "windows"); got != "& C:/r/go/bin/rbc.exe harness stop --motive <n> --detail \"<text>\"" {
		t.Errorf("got %q", got)
	}
}

func TestQuestionReasonCitesBossSections(t *testing.T) {
	got := questionReason("/r")
	for _, want := range []string{"agents/boss.md", "## ATW instructions", "## Decision register"} {
		if !strings.Contains(got, want) {
			t.Errorf("questionReason lacks %q: %s", want, got)
		}
	}
	if strings.Contains(got, "references/atw.md") || strings.Contains(got, "references/decision-register.md") {
		t.Errorf("questionReason cites the old references: %s", got)
	}
}

func owned(e ev, session string) ev {
	e["session_id"] = session
	return e
}

func ownerOf(t *testing.T, store harness.StateStore) string {
	t.Helper()
	st, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	return st.Owner
}

// Scenario: session A launches the run, session B (a fork) works in the same worktree on another epic.
func TestOnlyTheSessionThatActsFirstAfterTheLaunchIsBound(t *testing.T) {
	dir, store := enforcedRepo(t)
	_, out, _ := run(t, dir, owned(turnEnd(nil), "A"))
	blocked(t, out)
	if got := ownerOf(t, store); got != "A" {
		t.Fatalf("owner %q, want A", got)
	}
	for i := 0; i < 5; i++ {
		assertSilent(t, dir, owned(turnEnd(nil), "B"))
	}
	assertSilent(t, dir, owned(tool("AskUserQuestion", ev{}), "B"))
	if n := relaunches(t, store); n != 1 {
		t.Errorf("counter %d, want 1: B must not touch it", n)
	}
	if got := ownerOf(t, store); got != "A" {
		t.Errorf("owner %q, want A", got)
	}
}

func TestTheOwnerSessionStaysBoundOnItsQuestionAndItsBoss(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, owned(turnEnd(nil), "A"))
	_, out, _ := run(t, dir, owned(tool("AskUserQuestion", ev{}), "A"))
	denied(t, out)
	_, out, _ = run(t, dir, owned(boss(turnEnd(ev{"hook_event_name": "SubagentStop", "stop_hook_active": true})), "A"))
	blocked(t, out)
	if n := relaunches(t, store); n != 2 {
		t.Errorf("counter %d, want 2", n)
	}
}

func TestAnotherSessionNormalStopDoesNotResetTheOwnerCounter(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, owned(turnEnd(nil), "A"))
	assertSilent(t, dir, owned(turnEnd(ev{"stop_hook_active": false}), "B"))
	if n := relaunches(t, store); n != 1 {
		t.Errorf("counter %d, want 1", n)
	}
}

func TestARunLaunchedAgainIsClaimedAgain(t *testing.T) {
	dir, store := enforcedRepo(t)
	run(t, dir, owned(turnEnd(nil), "A"))
	launchOn(t, store, "s1")
	if got := ownerOf(t, store); got != "" {
		t.Fatalf("owner %q after relaunch, want empty", got)
	}
	run(t, dir, owned(turnEnd(nil), "C"))
	if got := ownerOf(t, store); got != "C" {
		t.Errorf("owner %q, want C", got)
	}
}

func TestAnEventWithoutSessionIdClaimsNothingAndBindsAsBefore(t *testing.T) {
	dir, store := enforcedRepo(t)
	_, out, _ := run(t, dir, turnEnd(nil))
	blocked(t, out)
	if got := ownerOf(t, store); got != "" {
		t.Errorf("owner %q, want empty", got)
	}
}
