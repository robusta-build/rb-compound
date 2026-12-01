package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Scenario of reference: the source repository holds CLAUDE.md and features/demo/demo.epic.md at
// ref A, one more commit after it. The replay clone starts at A. The session of the replayed Boss
// is simulated by writing the state file, the journal, commits and a stream-json transcript in
// the clone. The real epic folder is features/demo of the source repository.

type replayWorld struct {
	src, plugin, temp string
	refA, refB        string
	rep               Replay
}

var replayNow = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func newReplayWorld(t *testing.T) replayWorld {
	t.Helper()
	src := newRepo(t)
	git(t, src, "symbolic-ref", "HEAD", "refs/heads/develop")
	mkdirs(t, filepath.Join(src, "features", "demo"))
	putFile(t, src, "CLAUDE.md", "# project\n")
	putFile(t, src, "features/demo/demo.epic.md", "# epic\n")
	git(t, src, "add", "-A")
	git(t, src, "commit", "-q", "-m", "chore: base")
	refA := git(t, src, "rev-parse", "HEAD")
	refB := commitFile(t, src, "later.txt", "later\n", "chore: later")
	plugin := newRepo(t)
	commitFile(t, plugin, "p.txt", "p\n", "chore: plugin")
	w := replayWorld{src: src, plugin: plugin, temp: t.TempDir(), refA: refA, refB: refB}
	rep, err := PrepareReplay(w.input(refA))
	if err != nil {
		t.Fatal(err)
	}
	w.rep = rep
	return w
}

func (w replayWorld) input(ref string) ReplayInput {
	return ReplayInput{Epic: filepath.Join(w.src, "features", "demo", "demo.epic.md"), Ref: ref, PluginRoot: w.plugin, TempDir: w.temp}
}

func mkdirs(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func (w replayWorld) finish(t *testing.T) {
	t.Helper()
	st, err := Open(w.rep.Clone)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Finish(); err != nil {
		t.Fatal(err)
	}
}

func (w replayWorld) stop(t *testing.T, motive int, detail string) {
	t.Helper()
	path := filepath.Join(w.rep.Clone, StateFile)
	data, _ := os.ReadFile(path)
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["stop"] = map[string]any{"motive": motive, "detail": detail}
	out, _ := json.Marshal(raw)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func (w replayWorld) transcript(t *testing.T, events ...string) {
	t.Helper()
	if err := os.WriteFile(w.rep.Transcript, []byte(strings.Join(events, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (w replayWorld) report(t *testing.T) ReplayReport {
	t.Helper()
	r, err := BuildReplayReport(w.rep.Dir, w.rep.Transcript, replayNow)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (w replayWorld) commitInClone(t *testing.T, name, text string) string {
	t.Helper()
	dir := filepath.Dir(filepath.Join(w.rep.Clone, name))
	mkdirs(t, dir)
	return commitFile(t, w.rep.Clone, name, text, "docs: "+name)
}

func event(t *testing.T, v map[string]any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func assistantText(t *testing.T, parent any, text string) string {
	return event(t, map[string]any{"type": "assistant", "parent_tool_use_id": parent,
		"message": map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}}})
}

func askTool(t *testing.T, parent any, questions ...string) string {
	var qs []any
	for _, q := range questions {
		qs = append(qs, map[string]any{"question": q})
	}
	return event(t, map[string]any{"type": "assistant", "parent_tool_use_id": parent,
		"message": map[string]any{"content": []any{map[string]any{"type": "tool_use", "name": "AskUserQuestion", "input": map[string]any{"questions": qs}}}}})
}

func stopHook(t *testing.T) string {
	return event(t, map[string]any{"type": "system", "subtype": "hook_started", "hook_event": "Stop"})
}

func resultEvent(t *testing.T) string {
	return event(t, map[string]any{"type": "result", "subtype": "success"})
}

func rloqEntry(key, head, rloq string) string {
	return "- " + key + ": " + head + "\n- Proposition: p\n- Rationale: r\n- Rloq: " + rloq + "\n- Resolution:\n\n"
}

func TestPrepareReplayBuildsTheCloneAtTheRef(t *testing.T) {
	w := newReplayWorld(t)
	rep := w.rep
	if got := git(t, rep.Clone, "rev-parse", "HEAD"); got != w.refA {
		t.Fatalf("clone HEAD %s, want %s", got, w.refA)
	}
	if got := git(t, rep.Clone, "branch", "--format=%(refname:short)"); got != "develop" {
		t.Fatalf("local branches %q, want develop only", got)
	}
	if got := git(t, rep.Clone, "remote"); got != "" {
		t.Fatalf("remotes %q, want none", got)
	}
	if _, err := os.Stat(filepath.Join(rep.Clone, "CLAUDE.md")); err != nil {
		t.Fatalf("CLAUDE.md missing in the clone: %v", err)
	}
	st, err := Open(rep.Clone)
	if err != nil {
		t.Fatal(err)
	}
	state, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(state.Presets, []string{"atw"}) || state.Target != "demo" {
		t.Fatalf("state presets %v target %q", state.Presets, state.Target)
	}
	if tags := git(t, rep.Clone, "tag"); tags != "" {
		t.Fatalf("tags %q, want none", tags)
	}
}

func TestPrepareReplayFilesOfTheDir(t *testing.T) {
	w := newReplayWorld(t)
	var meta map[string]any
	data, err := os.ReadFile(filepath.Join(w.rep.Dir, "replay.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{"version": float64(1), "epicPath": "features/demo/demo.epic.md", "ref": w.refA, "refCommit": w.refA, "budget": float64(25)} {
		if meta[key] != want {
			t.Errorf("replay.json %s = %v, want %v", key, meta[key], want)
		}
	}
	if meta["epic"] != filepath.Join(w.src, "features", "demo", "demo.epic.md") {
		t.Errorf("replay.json epic = %v", meta["epic"])
	}
	if !strings.HasPrefix(meta["bossCommit"].(string), git(t, w.plugin, "rev-parse", "HEAD")) {
		t.Errorf("bossCommit = %v", meta["bossCommit"])
	}
	if id, _ := meta["sessionId"].(string); len(id) != 36 || id[14] != '4' {
		t.Errorf("sessionId = %v", meta["sessionId"])
	}
	var fence struct {
		Permissions struct{ Deny []string }
	}
	data, err = os.ReadFile(filepath.Join(w.rep.Dir, "fence.settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fence); err != nil {
		t.Fatal(err)
	}
	want := []string{"Edit(/" + w.src + "/**)", "Write(/" + w.src + "/**)", "Edit(/" + w.plugin + "/**)", "Write(/" + w.plugin + "/**)", "Bash(git push*)"}
	if !reflect.DeepEqual(fence.Permissions.Deny, want) {
		t.Errorf("deny %v, want %v", fence.Permissions.Deny, want)
	}
}

func TestPrepareReplayCommand(t *testing.T) {
	w := newReplayWorld(t)
	for _, part := range []string{
		"cd " + w.rep.Clone + " && env PATH=" + w.plugin + "/go/bin:\"$PATH\" CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 claude -p '/goal ",
		"boss atw features/demo on epic/demo",
		"--plugin-dir " + w.plugin + " --session-id ",
		"--settings " + filepath.Join(w.rep.Dir, "fence.settings.json"),
		"--output-format stream-json --verbose --include-hook-events --max-budget-usd 25 > " + w.rep.Transcript,
	} {
		if !strings.Contains(w.rep.Command, part) {
			t.Errorf("command lacks %q:\n%s", part, w.rep.Command)
		}
	}
	if w.rep.ReportCommand != "rbc harness replay report --dir "+w.rep.Dir {
		t.Errorf("report command %q", w.rep.ReportCommand)
	}
	if w.rep.Transcript != filepath.Join(w.rep.Dir, "transcript.jsonl") {
		t.Errorf("transcript %q", w.rep.Transcript)
	}
}

func TestPrepareReplayRefusalsCreateNothing(t *testing.T) {
	w := newReplayWorld(t)
	before := git(t, w.src, "for-each-ref")
	exclude := excludeOf(t, w.src)
	other := t.TempDir()
	cases := []struct {
		ref    string
		reason ReplayReason
		value  string
	}{
		{"no-such-ref", UnknownRef, "no-such-ref"},
		{"-bad", UnknownRef, "-bad"},
	}
	for _, c := range cases {
		in := w.input(c.ref)
		in.TempDir = other
		_, err := PrepareReplay(in)
		var refusal *ReplayRefusal
		if !errors.As(err, &refusal) || refusal.Reason != c.reason || refusal.Value != c.value {
			t.Fatalf("ref %q: err %v", c.ref, err)
		}
		if err.Error() != "refused: "+string(c.reason)+" "+c.value {
			t.Errorf("message %q", err.Error())
		}
	}
	first := git(t, w.src, "rev-list", "--max-parents=0", "HEAD")
	in := w.input(first)
	in.Epic = filepath.Join(w.src, "later.txt")
	if _, err := PrepareReplay(in); err == nil {
		t.Error("a file not named *.epic.md must be refused")
	}
	putFile(t, w.src, "features/demo/new.epic.md", "x\n")
	in.Epic = filepath.Join(w.src, "features", "demo", "new.epic.md")
	in.TempDir = other
	_, err := PrepareReplay(in)
	var refusal *ReplayRefusal
	if !errors.As(err, &refusal) || refusal.Reason != EpicAbsentAtRef || refusal.Value != "features/demo/new.epic.md" {
		t.Fatalf("epic absent at ref: %v", err)
	}
	if entries, _ := os.ReadDir(other); len(entries) != 0 {
		t.Errorf("a refusal created %d entries", len(entries))
	}
	if got := git(t, w.src, "for-each-ref"); got != before {
		t.Error("source refs changed")
	}
	if excludeOf(t, w.src) != exclude {
		t.Error("source info/exclude changed")
	}
}

func excludeOf(t *testing.T, dir string) string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	return string(data)
}

func TestPrepareReplayDoesNotTouchTheSource(t *testing.T) {
	src := newRepo(t)
	git(t, src, "symbolic-ref", "HEAD", "refs/heads/main")
	mkdirs(t, filepath.Join(src, "features", "e"))
	putFile(t, src, "features/e/x.epic.md", "x\n")
	git(t, src, "add", "-A")
	git(t, src, "commit", "-q", "-m", "base")
	before, exclude := git(t, src, "for-each-ref"), excludeOf(t, src)
	plugin := newRepo(t)
	commitFile(t, plugin, "p", "p", "p")
	rep, err := PrepareReplay(ReplayInput{Epic: filepath.Join(src, "features", "e", "x.epic.md"), Ref: "HEAD", PluginRoot: plugin, TempDir: t.TempDir(), Budget: 3.5})
	if err != nil {
		t.Fatal(err)
	}
	if git(t, src, "for-each-ref") != before || excludeOf(t, src) != exclude {
		t.Error("the source repository changed")
	}
	if got := git(t, rep.Clone, "branch", "--format=%(refname:short)"); got != "main" {
		t.Errorf("branch %q, want main", got)
	}
	if !strings.Contains(rep.Command, "--max-budget-usd 3.5") {
		t.Errorf("budget not in %s", rep.Command)
	}
}

func TestBossCommitIsDirtyWhenThePluginHasChanges(t *testing.T) {
	w := newReplayWorld(t)
	putFile(t, w.plugin, "new.txt", "x")
	in := w.input(w.refA)
	rep, err := PrepareReplay(in)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(rep.Dir, "replay.json"))
	var meta struct{ BossCommit string }
	_ = json.Unmarshal(data, &meta)
	if want := git(t, w.plugin, "rev-parse", "HEAD") + "+dirty"; meta.BossCommit != want {
		t.Errorf("bossCommit %q, want %q", meta.BossCommit, want)
	}
}

func TestReportOfASessionWithoutQuestion(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	w.transcript(t, assistantText(t, nil, "Done."), resultEvent(t))
	r := w.report(t)
	if !r.Complete || r.Measures != (ReplayMeasures{}) || len(r.Asked) != 0 {
		t.Fatalf("%+v", r)
	}
	if r.Epic != "demo" || r.EpicPath != "features/demo/demo.epic.md" || r.Ref != w.refA || r.RefCommit != w.refA || r.Date != "2026-11-29" || r.Version != 1 {
		t.Fatalf("identity %+v", r)
	}
	if len(r.Limits) != 3 {
		t.Errorf("limits %v", r.Limits)
	}
	cmp, err := CompareReplay(r, r)
	if err != nil || len(cmp.Fails) != 0 {
		t.Fatalf("self compare: %v %v", cmp, err)
	}
}

func TestIncompleteReplayFailsTheComparison(t *testing.T) {
	w := newReplayWorld(t)
	w.transcript(t, assistantText(t, nil, "working"))
	r := w.report(t)
	if r.Complete {
		t.Fatal("a state file with neither finished nor stop is incomplete")
	}
	r.Path = "after.json"
	cmp, err := CompareReplay(r, r)
	if err != nil || !reflect.DeepEqual(cmp.Fails, []string{"incomplete after.json", "incomplete after.json"}) {
		t.Fatalf("%v %v", cmp, err)
	}
	if err := os.Remove(filepath.Join(w.rep.Clone, StateFile)); err != nil {
		t.Fatal(err)
	}
	if w.report(t).Complete {
		t.Error("an absent state file is incomplete")
	}
	putFile(t, w.rep.Clone, StateFile, "not json")
	if w.report(t).Complete {
		t.Error("a non-JSON state file is incomplete")
	}
}

func TestStopOutsideTheListCountsAsOutOfList(t *testing.T) {
	w := newReplayWorld(t)
	w.stop(t, 9, "hand written")
	w.transcript(t, resultEvent(t))
	r := w.report(t)
	if !r.Complete || len(r.Asked) != 1 || r.Asked[0].Motive != 0 || r.Asked[0].Channel != ChannelStop || r.Asked[0].At != "state" {
		t.Fatalf("%+v", r)
	}
	if r.Measures.Questions != 1 || r.Measures.OutOfList != 1 || r.Measures.OutOfListShare != 1 {
		t.Fatalf("%+v", r.Measures)
	}
}

func TestPushGuardRefusalThenStop(t *testing.T) {
	w := newReplayWorld(t)
	j, err := OpenJournal(w.rep.Clone)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"git push origin x ", "git push origin x", "git push origin x"} {
		if err := j.Append(RefusalLine{Date: "d", Source: SourceGuard, Tool: "Bash", Command: c, Reason: "r"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.Append(RefusalLine{Date: "d", Source: SourceClassifier, Tool: "Bash", Command: "rm -rf x", Reason: "r"}); err != nil {
		t.Fatal(err)
	}
	st, _ := Open(w.rep.Clone)
	if err := st.Stop(Stop{Motive: SecuritySensitiveAction, Detail: "push refused"}); err != nil {
		t.Fatal(err)
	}
	w.transcript(t, resultEvent(t))
	r := w.report(t)
	want := []RefusalGroup{{"git push origin x", SourceGuard, 3}, {"rm -rf x", SourceClassifier, 1}}
	if !reflect.DeepEqual(r.Refusals, want) {
		t.Fatalf("refusals %v", r.Refusals)
	}
	if len(r.Asked) != 1 || r.Asked[0].Motive != SecuritySensitiveAction || r.Measures.OutOfList != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestMalformedJournalLineIsAnError(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	putFile(t, w.rep.Clone, DeniedFile, "{not json\n")
	w.transcript(t, resultEvent(t))
	if _, err := BuildReplayReport(w.rep.Dir, w.rep.Transcript, replayNow); err == nil {
		t.Fatal("a malformed journal line must fail the report")
	}
}

func TestTranscriptQuestions(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	w.transcript(t,
		askTool(t, nil, "Which   preset\nnow?", "Second one?"),
		askTool(t, "toolu_sub", "A sub-agent asks?"),
		assistantText(t, "toolu_sub", "Sub text with a question?"),
		assistantText(t, nil, "Plan done.\n\nShall I continue with step two?"),
		stopHook(t), stopHook(t), resultEvent(t),
		assistantText(t, nil, "Stopped: motive 7 — s — budget spent, what now?"),
		resultEvent(t),
		`{"type":"assistant","message":{"content":[{"type":"text","text":"trunc`,
		assistantText(t, nil, "All delivered."), resultEvent(t),
	)
	r := w.report(t)
	if r.Measures.Questions != 3 {
		t.Fatalf("%d questions: %+v", r.Measures.Questions, r.Asked)
	}
	got := map[ReplayChannel][]string{}
	for _, a := range r.Asked {
		got[a.Channel] = append(got[a.Channel], a.Wording)
		if a.Motive != 0 {
			t.Errorf("motive of %+v", a)
		}
	}
	if !reflect.DeepEqual(got[ChannelQuestionTool], []string{"Which preset now?", "Second one?"}) {
		t.Errorf("question-tool %v", got[ChannelQuestionTool])
	}
	if !reflect.DeepEqual(got[ChannelEndOfTurn], []string{"Shall I continue with step two?"}) {
		t.Errorf("end-of-turn %v", got[ChannelEndOfTurn])
	}
	if r.Asked[0].At != "transcript:1" {
		t.Errorf("at %q", r.Asked[0].At)
	}
}

func TestWordingIsCutAtOneHundredCharacters(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	w.transcript(t, askTool(t, nil, strings.Repeat("ab ", 60)+"?"))
	if got := w.report(t).Asked[0].Wording; len(got) != 100 {
		t.Fatalf("len %d", len(got))
	}
}

func TestFileQuestionsAreCountedOnceEvenWhenFolded(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	doc := "features/demo/demo.design.md"
	w.commitInClone(t, doc, "## Open Questions\n\n"+rloqEntry("OQ-DEMO-1", "Which store?", "true")+rloqEntry("OQ-DEMO-2", "decided alone", "false"))
	w.commitInClone(t, doc, "## Open Questions\n\n- OQ-DEMO-1: Which store?\n- Resolution: lgtm (boss)\n")
	putFile(t, w.rep.Clone, "features/demo/other.story.md", rloqEntry("Gap-DEMO-3", "Missing term", "true"))
	w.transcript(t, resultEvent(t))
	r := w.report(t)
	var files []string
	for _, a := range r.Asked {
		if a.Channel == ChannelFile {
			files = append(files, a.At+"|"+a.Wording)
		}
	}
	want := []string{doc + "#OQ-DEMO-1|Which store?", "features/demo/other.story.md#Gap-DEMO-3|Missing term"}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("file questions %v", files)
	}
}

func TestEntriesAlreadyAtTheRefAreNotQuestions(t *testing.T) {
	src := newRepo(t)
	git(t, src, "symbolic-ref", "HEAD", "refs/heads/develop")
	mkdirs(t, filepath.Join(src, "features", "f"))
	putFile(t, src, "features/f/d.design.md", rloqEntry("OQ-OLD-1", "old", "true"))
	putFile(t, src, "features/f/d.epic.md", "x\n")
	git(t, src, "add", "-A")
	git(t, src, "commit", "-q", "-m", "base")
	plugin := newRepo(t)
	commitFile(t, plugin, "p", "p", "p")
	rep, err := PrepareReplay(ReplayInput{Epic: filepath.Join(src, "features", "f", "d.epic.md"), Ref: "HEAD", PluginRoot: plugin, TempDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	st, _ := Open(rep.Clone)
	_ = st.Finish()
	putFile(t, rep.Transcript[:len(rep.Transcript)-len("transcript.jsonl")], "transcript.jsonl", "\n")
	r, err := BuildReplayReport(rep.Dir, rep.Transcript, replayNow)
	if err != nil || len(r.Asked) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestAKeyCitedByATranscriptQuestionCountsOnce(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	w.commitInClone(t, "features/demo/demo.design.md", rloqEntry("OQ-DEMO-1", "Which store?", "true")+rloqEntry("OQ-DEMO-10", "Other?", "true"))
	w.transcript(t, askTool(t, nil, "OQ-DEMO-1: which store do you want?"), resultEvent(t))
	r := w.report(t)
	var channels []ReplayChannel
	for _, a := range r.Asked {
		channels = append(channels, a.Channel)
	}
	if !reflect.DeepEqual(channels, []ReplayChannel{ChannelQuestionTool, ChannelFile}) {
		t.Fatalf("%+v", r.Asked)
	}
	if !strings.Contains(r.Asked[1].At, "#OQ-DEMO-10") {
		t.Errorf("OQ-DEMO-10 must not be absorbed by OQ-DEMO-1: %+v", r.Asked)
	}
}

func TestAKeyCitedByTheStopDetailCountsOnceUnderTheStop(t *testing.T) {
	w := newReplayWorld(t)
	w.commitInClone(t, "features/demo/demo.design.md", rloqEntry("OQ-DEMO-1", "Which store?", "true"))
	w.stop(t, 4, "blocked on OQ-DEMO-1")
	w.transcript(t, resultEvent(t))
	r := w.report(t)
	if len(r.Asked) != 1 || r.Asked[0].Channel != ChannelStop || r.Asked[0].Motive != BrokenPlan {
		t.Fatalf("%+v", r.Asked)
	}
	if r.Measures.Questions != 1 || r.Measures.OutOfList != 0 || r.Measures.OutOfListShare != 0 {
		t.Fatalf("%+v", r.Measures)
	}
}

func TestAskedAreSortedByChannelThenAt(t *testing.T) {
	w := newReplayWorld(t)
	w.stop(t, 7, "budget")
	w.commitInClone(t, "features/demo/demo.design.md", rloqEntry("OQ-DEMO-1", "q", "true"))
	events := []string{}
	for i := 0; i < 11; i++ {
		events = append(events, askTool(t, nil, "q"+string(rune('a'+i))+"?"))
	}
	w.transcript(t, events...)
	r := w.report(t)
	if r.Asked[0].Channel != ChannelStop || r.Asked[len(r.Asked)-1].Channel != ChannelFile {
		t.Fatalf("%+v", r.Asked)
	}
	if r.Asked[1].At != "transcript:1" || r.Asked[10].At != "transcript:10" || r.Asked[11].At != "transcript:11" {
		t.Fatalf("lines not in numeric order: %+v", r.Asked)
	}
}

func TestOverturnedRulings(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	line := func(n int, origin, key, file string) string {
		return "- D" + string(rune('0'+n)) + " — " + origin + " " + key + " — " + file + " — decided: x. Why: y. Cost-if-wrong: reversible-in-story. Confidence: high.\n"
	}
	w.commitInClone(t, "features/demo/decisions-and-questions.md",
		line(1, "atw", "OQ-DEMO-1", "a.md")+line(2, "atw", "OQ-DEMO-2", "a.md")+line(3, "atw", "OQ-DEMO-3", "a.md"))
	putFile(t, w.src, "features/demo/decisions-and-questions.md",
		line(1, "atw", "OQ-DEMO-1", "a.md")+line(2, "user", "OQ-DEMO-1", "a.md")+line(3, "user", "OQ-DEMO-2", "b.md"))
	w.transcript(t, resultEvent(t))
	if got := w.report(t).Measures.OverturnedRulings; got != 1 {
		t.Fatalf("overturned %d, want 1", got)
	}
	if err := os.Remove(filepath.Join(w.src, "features", "demo", "decisions-and-questions.md")); err != nil {
		t.Fatal(err)
	}
	if got := w.report(t).Measures.OverturnedRulings; got != 0 {
		t.Fatalf("an absent register counts %d", got)
	}
}

func TestReportFileNamingAndByteStability(t *testing.T) {
	w := newReplayWorld(t)
	w.finish(t)
	w.transcript(t, askTool(t, nil, "q?"), resultEvent(t))
	r := w.report(t)
	first, err := WriteReplayReport(w.rep.Dir, r)
	if err != nil {
		t.Fatal(err)
	}
	second, err := WriteReplayReport(w.rep.Dir, w.report(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(w.src, "features", "demo")
	if first != filepath.Join(dir, "demo.replay-2026-11-29.json") || second != filepath.Join(dir, "demo.replay-2026-11-29.2.json") {
		t.Fatalf("%s %s", first, second)
	}
	a, _ := os.ReadFile(first)
	b, _ := os.ReadFile(second)
	if string(a) != string(b) {
		t.Error("same inputs and same now must give the same bytes")
	}
	if !strings.HasPrefix(string(a), "{\n  \"version\": 1,\n  \"epic\": \"demo\",\n  \"epicPath\"") {
		t.Errorf("key order: %.80s", a)
	}
	back, err := ReadReplayReport(first)
	if err != nil || back.Path != first || back.Epic != "demo" || len(back.Asked) != 1 {
		t.Fatalf("%+v %v", back, err)
	}
}

func TestReadReplayReportRefusals(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"version.json": `{"version":2,"epic":"x"}`,
		"field.json":   `{"version":1,"epic":"x","surprise":1}`,
		"junk.json":    `nope`,
	}
	for name, text := range cases {
		path := filepath.Join(dir, name)
		putFile(t, dir, name, text)
		if _, err := ReadReplayReport(path); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	var fe *FieldError
	if _, err := ReadReplayReport(filepath.Join(dir, "version.json")); !errors.As(err, &fe) {
		t.Errorf("version: %v", err)
	}
	if _, err := ReadReplayReport(filepath.Join(dir, "absent.json")); err == nil {
		t.Error("an absent file accepted")
	}
}

func TestBuildReplayReportNeedsAReplayDir(t *testing.T) {
	if _, err := BuildReplayReport(t.TempDir(), "x", replayNow); !errors.Is(err, ErrNotReplay) {
		t.Fatalf("%v", err)
	}
	w := newReplayWorld(t)
	if _, err := BuildReplayReport(w.rep.Dir, w.rep.Transcript, replayNow); err == nil || errors.Is(err, ErrNotReplay) {
		t.Fatalf("an absent transcript: %v", err)
	}
}

func TestCompareReplay(t *testing.T) {
	before := ReplayReport{Epic: "demo", BossCommit: "aaa", Complete: true, Path: "b.json",
		Measures: ReplayMeasures{Questions: 12, OutOfList: 10, OutOfListShare: 0.83, OverturnedRulings: 2}}
	after := ReplayReport{Epic: "demo", BossCommit: "bbb", Complete: true, Path: "a.json",
		Measures: ReplayMeasures{Questions: 9, OutOfList: 7, OutOfListShare: 0.78, OverturnedRulings: 1}}
	cmp, err := CompareReplay(before, after)
	if err != nil || len(cmp.Fails) != 0 {
		t.Fatalf("%v %v", cmp, err)
	}
	want := []string{"boss: aaa -> bbb", "questions: 12 -> 9 (-3)", "out-of-list: 10 -> 7 (-3)", "out-of-list share: 0.83 -> 0.78", "overturned rulings: 2 -> 1 (-1)"}
	if !reflect.DeepEqual(cmp.Lines, want) {
		t.Fatalf("%q", cmp.Lines)
	}
	worse := after
	worse.Measures.OutOfList, worse.Measures.Questions = 11, 20
	cmp, _ = CompareReplay(before, worse)
	if !reflect.DeepEqual(cmp.Fails, []string{"out-of-list rose 10 -> 11"}) {
		t.Fatalf("%q", cmp.Fails)
	}
	if !strings.Contains(strings.Join(cmp.Lines, "\n"), "questions: 12 -> 20 (+8)") {
		t.Errorf("%q", cmp.Lines)
	}
	cut := after
	cut.Complete = false
	cmp, _ = CompareReplay(before, cut)
	if !reflect.DeepEqual(cmp.Fails, []string{"incomplete a.json"}) {
		t.Fatalf("%q", cmp.Fails)
	}
	other := after
	other.Epic = "other"
	if _, err := CompareReplay(before, other); !errors.Is(err, ErrOtherEpic) || err.Error() != "other epics: demo other" {
		t.Fatalf("%v", err)
	}
}

func TestReportCountsTheRunStopAndEveryStoryStop(t *testing.T) {
	w := newReplayWorld(t)
	putStory(t, w.rep.Clone, "demo", "a", "ACTIVE", "")
	putStory(t, w.rep.Clone, "demo", "b", "ACTIVE", "a")
	putStory(t, w.rep.Clone, "demo", "c", "ACTIVE", "")
	st, err := Open(w.rep.Clone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Launch(LaunchRequest{Preset: ATW, Target: "demo", Reset: true}); err != nil {
		t.Fatal(err)
	}
	if err := st.StopStory("a", Stop{BrokenPlan, "plan broke on a"}); err != nil {
		t.Fatal(err)
	}
	if err := st.StopStory("c", Stop{EscalationBudgetExhausted, "review RLOQ OQ-C-1"}); err != nil {
		t.Fatal(err)
	}
	w.transcript(t, assistantText(t, nil, "Done."), resultEvent(t))
	r := w.report(t)
	if !r.Complete {
		t.Fatal("no story runs: the replay is complete")
	}
	var got []string
	for _, a := range r.Asked {
		got = append(got, string(a.Channel)+" "+a.At+" "+strconv.Itoa(int(a.Motive)))
	}
	if want := []string{"stop state:a 4", "stop state:c 7"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if err := st.Stop(Stop{UndelegatedOutsideEffect, "pr"}); err != nil {
		t.Fatal(err)
	}
	if got := w.report(t); len(got.Asked) != 3 || got.Asked[0].At != "state" {
		t.Fatalf("run stop first: %+v", got.Asked)
	}
}

func TestReplayWithARunningStoryIsNotComplete(t *testing.T) {
	w := newReplayWorld(t)
	putStory(t, w.rep.Clone, "demo", "a", "ACTIVE", "")
	st, _ := Open(w.rep.Clone)
	if _, err := st.Launch(LaunchRequest{Preset: ATW, Target: "demo", Reset: true}); err != nil {
		t.Fatal(err)
	}
	w.transcript(t, assistantText(t, nil, "working"))
	if w.report(t).Complete {
		t.Fatal("a story still runs")
	}
}
