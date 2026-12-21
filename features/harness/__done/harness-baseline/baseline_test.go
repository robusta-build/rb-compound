package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: the Boss run of epic alpha is launched from session s1; the calling
// session relays three questions to Nicolas (one end-of-turn text, a two-question tool call)
// while the Boss handback and a sub-agent text, both ending with "?", must stay uncounted.

func copyTree(t *testing.T, src, dst, repo string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, []byte(strings.ReplaceAll(string(b), "@REPO@", repo)), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

type env struct{ root, story, claude string }

// stage copies testdata/<name> into a temp tree: claude/ for transcripts, story/ for the story folder.
func stage(t *testing.T, name, repo string) env {
	t.Helper()
	root := t.TempDir()
	e := env{root: root, story: filepath.Join(root, "features", "harness", "harness-baseline"), claude: filepath.Join(root, "claude")}
	os.MkdirAll(e.story, 0o755)
	src := filepath.Join("testdata", name)
	if _, err := os.Stat(filepath.Join(src, "claude")); err == nil {
		copyTree(t, filepath.Join(src, "claude"), e.claude, repo)
	}
	for _, f := range []string{"harness-baseline.questions.json", "harness-baseline.judgement.json"} {
		if b, err := os.ReadFile(filepath.Join(src, f)); err == nil {
			os.WriteFile(filepath.Join(e.story, f), b, 0o644)
		}
	}
	b, _ := os.ReadFile(filepath.Join("testdata", "harness.epic.md"))
	os.WriteFile(filepath.Join(root, "features", "harness", "harness.epic.md"), b, 0o644)
	return e
}

func run(args []string, dir string) (int, string, string) {
	var out, errb bytes.Buffer
	code := cli(args, dir, &out, &errb)
	return code, out.String(), errb.String()
}

func extract(t *testing.T, e env) (int, string, string) {
	return run([]string{"extract", "--claude-dir", e.claude}, e.story)
}

func snapshotOf(t *testing.T, e env) Snapshot {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.story, "harness-baseline.questions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func questionsOf(s Snapshot, epic string) []Question {
	var out []Question
	for _, q := range s.Questions {
		if q.Epic == epic {
			out = append(out, q)
		}
	}
	return out
}

func candidateOf(t *testing.T, s Snapshot, epic string) Candidate {
	t.Helper()
	for _, c := range s.Candidates {
		if c.Epic == epic {
			return c
		}
	}
	t.Fatalf("no candidate %q", epic)
	return Candidate{}
}

func mustExtract(t *testing.T, name string) (env, Snapshot) {
	t.Helper()
	e := stage(t, name, "/unused")
	if code, _, errs := extract(t, e); code != 0 {
		t.Fatalf("extract exit %d: %s", code, errs)
	}
	return e, snapshotOf(t, e)
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"nope"}, {"extract", "--bogus"}, {"report", "x"}} {
		if code, _, _ := run(args, t.TempDir()); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestNormalizeEpic(t *testing.T) {
	cases := map[string]string{
		"epic/harness": "harness", "features/alpha-epic/some-story": "alpha-epic",
		"harness": "harness", "": "", "/Users/x/code/mm": "", "epic/beta-epic": "beta-epic",
		"features/gamma/gamma-cleanup/gamma-cleanup.story.md": "gamma",
	}
	for in, want := range cases {
		if got := normalizeEpic(in); got != want {
			t.Errorf("normalizeEpic(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestModeOfLaunchPrompt(t *testing.T) {
	cases := map[string]Mode{"boss atw alpha": "atw", "boss pmf x": "atw", "boss ATW x": "atw", "boss atwater": "other", "boss alpha": "other", "boss all-atw": "atw"}
	for in, want := range cases {
		if got := modeOf(in); got != want {
			t.Errorf("modeOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWordingCollapsedAndCut(t *testing.T) {
	long := strings.Repeat("é ", 80)
	got := wording("  a \n\n b\t" + long)
	if len([]rune(got)) != 100 || !strings.HasPrefix(got, "a b é é") {
		t.Errorf("wording = %q (%d)", got, len([]rune(got)))
	}
}

func TestExtractRelayCountsOnceUnderTheChannelNicolasSaw(t *testing.T) {
	_, s := mustExtract(t, "relay")
	qs := questionsOf(s, "alpha")
	if len(qs) != 3 {
		t.Fatalf("got %d questions: %+v", len(qs), qs)
	}
	wantVia := []Channel{"end-of-turn", "question-tool", "question-tool"}
	for i, q := range qs {
		if q.Channel != "relay" || q.Via != wantVia[i] || q.Mode != "atw" || !q.Answered || q.Story != "story-one" {
			t.Errorf("question %d = %+v", i, q)
		}
	}
	if !strings.HasSuffix(qs[1].ID, "#1") || !strings.HasSuffix(qs[2].ID, "#2") {
		t.Errorf("ids %q %q lack the #n suffix", qs[1].ID, qs[2].ID)
	}
	if qs[1].Wording != "Quel nom ?" {
		t.Errorf("wording %q", qs[1].Wording)
	}
	if candidateOf(t, s, "alpha").Detected != 3 {
		t.Errorf("detected %d", candidateOf(t, s, "alpha").Detected)
	}
}

func TestExtractQuestionAskedAgainAfterAnswerCountsTwice(t *testing.T) {
	_, s := mustExtract(t, "reasked")
	if n := len(questionsOf(s, "alpha")); n != 2 {
		t.Errorf("got %d, want 2", n)
	}
}

func TestExtractPurgedRunMakesTheCountALowerBound(t *testing.T) {
	_, s := mustExtract(t, "purged")
	c := candidateOf(t, s, "alpha")
	if c.PurgedRuns != 1 || c.Detected != 1 {
		t.Errorf("candidate %+v", c)
	}
	e := stage(t, "purged", "/unused")
	_, out, _ := extract(t, e)
	if !strings.Contains(out, "alpha 1 not replayable lower bound") {
		t.Errorf("stdout %q", out)
	}
}

func TestExtractModeAtwPmfOtherAreMarkedApart(t *testing.T) {
	_, s := mustExtract(t, "mode")
	got := map[string]Mode{}
	for _, q := range s.Questions {
		got[q.Epic] = q.Mode
	}
	want := map[string]Mode{"alpha": "other", "beta": "atw", "gamma": "other"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: mode %q, want %q", k, got[k], v)
		}
	}
}

func TestExtractInterruptedSessionLeavesQuestionsUnanswered(t *testing.T) {
	_, s := mustExtract(t, "interrupted")
	qs := questionsOf(s, "alpha")
	if len(qs) != 2 {
		t.Fatalf("got %d", len(qs))
	}
	for _, q := range qs {
		if q.Answered {
			t.Errorf("%+v should be unanswered", q)
		}
	}
}

func TestExtractRloqFileEntryThenAskedCountsOnceUnderQuestionTool(t *testing.T) {
	_, s := mustExtract(t, "filemain")
	qs := questionsOf(s, "alpha")
	if len(qs) != 2 {
		t.Fatalf("got %d: %+v", len(qs), qs)
	}
	var asked, file *Question
	for i := range qs {
		if qs[i].Channel == "file" {
			file = &qs[i]
		} else {
			asked = &qs[i]
		}
	}
	if asked == nil || asked.Channel != "question-tool" || asked.Via != "" || asked.Mode != "atw" {
		t.Errorf("asked = %+v", asked)
	}
	if file == nil || !file.Answered || file.Wording != "Autre sujet ?" {
		t.Errorf("file = %+v", file)
	}
}

func git(t *testing.T, repo string, date string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func makeRepo(t *testing.T) (repo, first string) {
	repo = t.TempDir()
	git(t, repo, "2026-11-09T08:00:00Z", "init", "-q", "-b", "main")
	git(t, repo, "2026-11-09T08:00:00Z", "commit", "-q", "--allow-empty", "-m", "one")
	first = git(t, repo, "2026-11-09T08:00:00Z", "rev-parse", "HEAD")
	git(t, repo, "2026-11-09T08:00:00Z", "branch", "epic/alpha")
	git(t, repo, "2026-11-12T08:00:00Z", "checkout", "-q", "epic/alpha")
	git(t, repo, "2026-11-12T08:00:00Z", "commit", "-q", "--allow-empty", "-m", "two")
	return repo, first
}

func TestExtractReplayAnchorsAndNotReplayable(t *testing.T) {
	repo, first := makeRepo(t)
	e := stage(t, "replay", repo)
	if code, _, errs := extract(t, e); code != 0 {
		t.Fatal(errs)
	}
	s := snapshotOf(t, e)
	a := candidateOf(t, s, "alpha")
	if a.Replay == nil || a.Replay.Commit != first || a.Replay.Branch != "epic/alpha" {
		t.Errorf("alpha replay %+v, want commit %s", a.Replay, first)
	}
	if r, _ := filepath.EvalSymlinks(repo); a.Replay != nil && a.Replay.Repo != r && a.Replay.Repo != repo {
		t.Errorf("repo %q", a.Replay.Repo)
	}
	if candidateOf(t, s, "beta").Replay != nil || candidateOf(t, s, "gamma").Replay != nil {
		t.Errorf("beta and gamma must not be replayable")
	}
}

func TestExtractUnattributedRunsThenAttribution(t *testing.T) {
	e := stage(t, "unattributed", "/unused")
	code, out, _ := extract(t, e)
	if code != 0 {
		t.Fatal(out)
	}
	s := snapshotOf(t, e)
	if len(s.Unattributed) != 1 || s.Unattributed[0].Session != "s10" || s.Unattributed[0].AgentID != "b1" || s.Unattributed[0].Detected != 1 {
		t.Errorf("unattributed %+v", s.Unattributed)
	}
	if !strings.Contains(out, "unattributed s10 b1 1") {
		t.Errorf("stdout %q", out)
	}
	if len(s.Unreadable) != 1 || s.Unreadable[0].Lines != 1 || !strings.Contains(out, "unreadable") {
		t.Errorf("unreadable %+v", s.Unreadable)
	}
	candidateOf(t, s, "features-x")
	jf := JudgementFile{Attribution: []Attribution{{Session: "s10", AgentID: "b1", Epic: "delta"}}}
	b, _ := json.Marshal(jf)
	os.WriteFile(filepath.Join(e.story, "harness-baseline.judgement.json"), b, 0o644)
	if code, _, errs := extract(t, e); code != 0 {
		t.Fatal(errs)
	}
	s = snapshotOf(t, e)
	if len(s.Unattributed) != 0 || candidateOf(t, s, "delta").Detected != 1 {
		t.Errorf("after attribution: %+v %+v", s.Unattributed, s.Candidates)
	}
}

func TestExtractWithoutBossRunOrJournalFails(t *testing.T) {
	e := stage(t, "noboss", "/unused")
	if code, _, _ := extract(t, e); code != 1 {
		t.Errorf("no boss run: exit %d", code)
	}
	empty := stage(t, "nothing", "/unused")
	if code, _, _ := extract(t, empty); code != 1 {
		t.Errorf("no journal: exit %d", code)
	}
}

func TestExtractIsDeterministic(t *testing.T) {
	e := stage(t, "relay", "/unused")
	var first []byte
	for i := 0; i < 2; i++ {
		if code, _, errs := extract(t, e); code != 0 {
			t.Fatal(errs)
		}
		b, _ := os.ReadFile(filepath.Join(e.story, "harness-baseline.questions.json"))
		if i == 0 {
			first = b
		} else if !bytes.Equal(first, b) {
			t.Error("snapshots differ between two runs")
		}
	}
}

func TestGitignoreHoldsTheSnapshot(t *testing.T) {
	b, err := os.ReadFile(".gitignore")
	if err != nil || strings.TrimSpace(string(b)) != "harness-baseline.questions.json" {
		t.Errorf(".gitignore = %q, %v", b, err)
	}
}

func report(t *testing.T, name string) (env, int, string, string) {
	t.Helper()
	e := stage(t, name, "/unused")
	code, out, errs := run([]string{"report"}, e.story)
	return e, code, out, errs
}

func reportText(t *testing.T, e env) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.story, "harness-baseline.report.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReportTieRetainsLatestAndNamesTheOthers(t *testing.T) {
	e, code, _, errs := report(t, "report-tie")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	r := reportText(t, e)
	for _, want := range []string{"Épique retenue : b", "- a : 2 questions", "- c : 5 questions", "non rejouable", "- d : 1 question", "commit abc123", "branche epic/b", "Conclusion de test",
		"effet de bord hors du worktree non délégué"} {
		if !strings.Contains(r, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	if strings.Contains(r, "|---") || strings.Contains(r, "| ---") {
		t.Error("report holds a table")
	}
	if !strings.Contains(r, "motif 3") || !strings.Contains(r, "relève aussi du motif 6") {
		t.Error("report lacks the stop class and the second reason")
	}
}

func TestReportTotalsPerModeAndLowerBound(t *testing.T) {
	e, code, _, errs := report(t, "report-totals")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	r := reportText(t, e)
	for _, want := range []string{"borne inférieure", "story-remplie", "Toutes origines", "ATW", "Hors ATW",
		"décision à trancher : 2 sur 4 (50 %)", "relay : 2", "file : 1", "end-of-turn : 1", "RLOQ en ATW : 2"} {
		if !strings.Contains(r, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	if strings.Count(r, "« Mot »") != 4 {
		t.Errorf("%d questions listed, want the 4 kept", strings.Count(r, "« Mot »"))
	}
}

func TestReportRefusesAnUnsettledRetention(t *testing.T) {
	e, code, _, errs := report(t, "report-unsettled")
	if code != 1 || !strings.Contains(errs, "à juger : a") {
		t.Errorf("exit %d: %s", code, errs)
	}
	if _, err := os.Stat(filepath.Join(e.story, "harness-baseline.report.md")); err == nil {
		t.Error("a report was written")
	}
	_, code, _, errs = report(t, "report-fallback")
	if code != 1 || !strings.Contains(errs, "à juger : b") {
		t.Errorf("fallback: exit %d: %s", code, errs)
	}
}

func TestReportListsInvalidJudgements(t *testing.T) {
	e, code, _, errs := report(t, "report-invalid")
	if code != 1 || !strings.Contains(errs, "a1") || !strings.Contains(errs, "a2") || !strings.Contains(errs, "a3") {
		t.Errorf("exit %d: %s", code, errs)
	}
	if _, err := os.Stat(filepath.Join(e.story, "harness-baseline.report.md")); err == nil {
		t.Error("a report was written")
	}
}

func TestReportWithNoReplayableCandidateFails(t *testing.T) {
	if _, code, _, errs := report(t, "report-noreplay"); code != 1 || !strings.Contains(errs, "rejouable") {
		t.Errorf("exit %d: %s", code, errs)
	}
}

func TestReportIsDeterministic(t *testing.T) {
	e, code, _, _ := report(t, "report-tie")
	if code != 0 {
		t.Fatal("report failed")
	}
	first := reportText(t, e)
	if code, _, _ := run([]string{"report"}, e.story); code != 0 || reportText(t, e) != first {
		t.Error("reports differ between two runs")
	}
}

func TestExtractThenReportSetsAsideTheNotReplayableCandidate(t *testing.T) {
	repo, _ := makeRepo(t)
	e := stage(t, "replay", repo)
	if code, _, errs := extract(t, e); code != 0 {
		t.Fatal(errs)
	}
	s := snapshotOf(t, e)
	jf := JudgementFile{Conclusion: "Conclusion d'essai."}
	for _, q := range questionsOf(s, "alpha") {
		jf.Judgements = append(jf.Judgements, Judgement{ID: q.ID, Kept: true, Reason: "r", Cause: "other"})
	}
	b, _ := json.Marshal(jf)
	os.WriteFile(filepath.Join(e.story, "harness-baseline.judgement.json"), b, 0o644)
	code, _, errs := run([]string{"report"}, e.story)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	r := reportText(t, e)
	if !strings.Contains(r, "Épique retenue : alpha") || !strings.Contains(r, "- beta : 2") || !strings.Contains(r, "non rejouable") {
		t.Errorf("report:\n%s", r)
	}
}
