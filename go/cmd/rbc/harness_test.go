package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

func harnessRepo(t *testing.T) string {
	t.Helper()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	return dir
}

// committedHarnessRepo is a repository with one commit, which a PMF launch needs for its rollback tag.
func committedHarnessRepo(t *testing.T) string {
	t.Helper()
	dir := harnessRepo(t)
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	return dir
}

// runHarness runs the command; a `write` first gets the story, or the epic e, its --target names.
func runHarness(dir string, args ...string) (code int, out, errOut string) {
	seedTarget(dir, args)
	return runHarnessRaw(dir, args...)
}

func seedTarget(dir string, args []string) {
	if len(args) == 0 || args[0] != "write" {
		return
	}
	for i, a := range args {
		if a != "--target" || i+1 >= len(args) || args[i+1] == "" {
			continue
		}
		target := args[i+1]
		folder, file := filepath.Join(dir, "features", "seeded", target), target+".story.md"
		body := "---\nlastUpdate: 2026-12-01\nfeature: " + target + "\ninfix: X\nstatus: ACTIVE\n---\n"
		if target == "e" {
			folder, file = filepath.Join(dir, "features", "e"), "e.epic.md"
			body = "---\nlastUpdate: 2026-12-01\nepic: e\ninfix: E\nversion: MVP\n---\n"
		}
		if _, err := os.Stat(filepath.Join(folder, file)); err == nil {
			return
		}
		_ = os.MkdirAll(folder, 0o755)
		_ = os.WriteFile(filepath.Join(folder, file), []byte(body), 0o644)
	}
}

func runHarnessRaw(dir string, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = harnessCommand{Cwd: dir}.Run(args, cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

func TestHarnessIsRegisteredAfterBulker(t *testing.T) {
	index := map[string]int{}
	for i, c := range commands() {
		index[c.Name()] = i
	}
	h, ok := index["harness"]
	if !ok || h < index["bulker"] {
		t.Fatalf("harness must be registered after bulker: %v", index)
	}
}

func TestHarnessWriteLines(t *testing.T) {
	dir := committedHarnessRepo(t)
	steps := []struct {
		args []string
		line string
	}{
		{[]string{"write", "--preset", "atw", "--target", "B6"}, "fresh B6\n"},
		{[]string{"write", "--preset", "atw", "--target", "B6"}, "resumed B6\n"},
		{[]string{"write", "--preset", "pmf", "--target", "e"}, "replaced B6 by e\nrollback: git reset --hard pmf/e/avant\n"},
		{[]string{"write", "--preset", "atw", "--target", "B7"}, "replaced e by B7\n"},
		{[]string{"write", "--preset", "atw", "--target", "B7", "--reset"}, "reset B7\n"},
	}
	for _, s := range steps {
		if code, out, errOut := runHarness(dir, s.args...); code != 0 || out != s.line {
			t.Fatalf("%v: %d %q %q", s.args, code, out, errOut)
		}
	}
}

func TestHarnessWriteOnSpentBudgetExitsOneNamingReset(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	for i := 0; i < 3; i++ {
		runHarness(dir, "bump", "hookRelaunches")
	}
	code, _, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	if code != 1 || errOut != "rbc harness: budget exhausted: hookRelaunches 3/3; relaunch with --reset\n" {
		t.Fatalf("%d %q", code, errOut)
	}
	_, out, _ := runHarness(dir, "read")
	if !strings.Contains(out, `"motive": 7`) {
		t.Errorf("stop 7 not recorded: %s", out)
	}
}

func TestHarnessUsageErrorsExitOne(t *testing.T) {
	dir := harnessRepo(t)
	cases := [][]string{
		{}, {"nope"}, {"write"}, {"write", "--preset", "x", "--target", "B"}, {"write", "--preset", "atw"},
		{"write", "--preset", "atw", "--target", "B", "--wat"}, {"write", "--preset", "atw", "--batch", "B"}, {"write", "--preset", "atw", "--epic", "e", "--target", "B"},
		{"write", "--preset", "atw", "--target", " "}, {"stop", "--story"}, {"stop", "--story", "a", "--motive", "3"}, {"stop", "--motive", "3"}, {"stop", "--detail", "x"},
		{"bump"}, {"bump", "fixRounds"}, {"bump", "nope"}, {"read", "extra"}, {"finish", "extra"},
	}
	for _, args := range cases {
		code, _, errOut := runHarness(dir, args...)
		if code != 1 || !strings.HasPrefix(errOut, "rbc harness: ") || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestHarnessStopRefusalNamesTheFieldAndKeepsTheFile(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	before, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	for _, c := range []struct{ motive, detail, field string }{{"8", "x", "motive"}, {"0", "x", "motive"}, {"03", "x", "motive"}, {"3", "  ", "detail"}} {
		code, _, errOut := runHarness(dir, "stop", "--motive", c.motive, "--detail", c.detail)
		if code != 1 || !strings.Contains(errOut, c.field) {
			t.Errorf("%v: %d %q", c, code, errOut)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	if !bytes.Equal(before, after) {
		t.Error("file changed")
	}
	if code, _, _ := runHarness(dir, "stop", "--motive", "3", "--detail", "pr to open"); code != 0 {
		t.Errorf("code %d", code)
	}
	_, out, _ := runHarness(dir, "read")
	if !strings.Contains(out, `"detail": "pr to open"`) {
		t.Errorf("got %s", out)
	}
}

func TestHarnessFinishAndBump(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	for _, want := range []string{"2\n", "1\n", "0\n"} {
		if code, out, _ := runHarness(dir, "bump", "hookRelaunches"); code != 0 || out != want {
			t.Fatalf("%d %q want %q", code, out, want)
		}
	}
	code, _, errOut := runHarness(dir, "bump", "hookRelaunches")
	if code != 1 || errOut != "rbc harness: budget exhausted: hookRelaunches 3/3\n" {
		t.Fatalf("%d %q", code, errOut)
	}
	if code, _, _ := runHarness(dir, "finish"); code != 0 {
		t.Fatalf("code %d", code)
	}
	_, out, _ := runHarness(dir, "read")
	if !strings.Contains(out, `"finished": true`) {
		t.Errorf("got %s", out)
	}
}

func TestHarnessReadPrintsTheFileLayoutWithDefaults(t *testing.T) {
	dir := harnessRepo(t)
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json"), []byte(`{"version":1,"presets":["atw"],"target":"B1"}`), 0o644)
	code, out, _ := runHarness(dir, "read")
	if code != 0 || !strings.HasPrefix(out, "{\n  \"version\": 4,\n  \"presets\": [\n    \"atw\"\n  ],") || !strings.Contains(out, `"minutes": 15`) || !strings.HasSuffix(out, "}\n") {
		t.Fatalf("%d %s", code, out)
	}
}

func TestHarnessExitCodes(t *testing.T) {
	dir := harnessRepo(t)
	notRepo := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(notRepo))
	type c struct {
		dir  string
		args []string
		code int
	}
	for _, x := range []c{
		{dir, []string{"read"}, 3},
		{notRepo, []string{"read"}, 3},
		{dir, []string{"stop", "--motive", "3", "--detail", "x"}, 3},
		{dir, []string{"finish"}, 3},
		{dir, []string{"bump", "hookRelaunches"}, 3},
		{notRepo, []string{"write", "--preset", "atw", "--target", "B"}, 2},
		{notRepo, []string{"stop", "--motive", "3", "--detail", "x"}, 2},
		{notRepo, []string{"finish"}, 2},
		{notRepo, []string{"bump", "hookRelaunches"}, 2},
	} {
		if code, _, errOut := runHarness(x.dir, x.args...); code != x.code || !strings.HasPrefix(errOut, "rbc harness: ") {
			t.Errorf("%v: %d %q want %d", x.args, code, errOut, x.code)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json"), []byte(`{"version":1,"presets":["atw"],"target":"B1","budgets":{"fixRounds":-1}}`), 0o644)
	code, _, errOut := runHarness(dir, "read")
	if code != 1 || !strings.Contains(errOut, "budgets.fixRounds") {
		t.Errorf("%d %q", code, errOut)
	}
}

func TestHarnessLockedExitsFour(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B6")
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json.lock"), []byte("1 now"), 0o644)
	code, _, errOut := runHarness(dir, "finish")
	if code != 4 || !strings.Contains(errOut, ".harness-state.json.lock") {
		t.Fatalf("%d %q", code, errOut)
	}
}

func gitCommitOn(t *testing.T, dir, date string) {
	t.Helper()
	gitCmd(t, dir, "add", "-A")
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "c")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date+"T12:00:00+0000", "GIT_AUTHOR_DATE="+date+"T12:00:00+0000")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("commit: %v %s", err, out)
	}
}

func writeCheckFile(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// checkFiles builds a repository whose brainstorm is dated 2026-11-29 and whose story carries storyText.
func checkFiles(t *testing.T, dir, storyText string) {
	t.Helper()
	gitCmd(t, dir, "init", "-q")
	writeCheckFile(t, dir, "x.story.md", "---\nfeature: x\n---\n# S\n")
	gitCommitOn(t, dir, "2026-11-01")
	writeCheckFile(t, dir, "x.brainstorm.md", "---\ninfix: B\n---\n# B\n")
	gitCommitOn(t, dir, "2026-11-29")
	writeCheckFile(t, dir, "x.story.md", storyText)
}

func TestHarnessCheckResolvedPasses(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nresolved: '2026-11-29'\n---\n# S\ncarried\n")
	if code, out, errOut := runHarness(dir, "check", "resolved", "x.story.md"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckResolvedPrintsOneLinePerFailedFactWithTheGivenPath(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nfeature: x\n---\n# S\ncarried\n")
	code, out, errOut := runHarness(dir, "check", "resolved", "x.story.md")
	want := "x.story.md: no resolved key (brainstorm x.brainstorm.md)\n"
	if code != 1 || out != want || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckResolvedOutsideAnyRepositoryFailsOnNoGitHistory(t *testing.T) {
	dir := t.TempDir()
	writeCheckFile(t, dir, "x.story.md", "---\nresolved: '2026-11-29'\n---\n# S\n")
	writeCheckFile(t, dir, "x.brainstorm.md", "# B\n")
	code, out, _ := runHarness(dir, "check", "resolved", "x.story.md")
	if code != 1 || out != "x.story.md: no git history (brainstorm x.brainstorm.md)\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestHarnessCheckReintegrationIsAnUnknownCheck(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nresolved: '2026-11-29'\n---\n# S\n")
	code, out, errOut := runHarness(dir, "check", "reintegration", "x.story.md")
	if code != 5 || out != "" || !strings.Contains(errOut, "unknown check") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckUsageErrorsExitFiveWithOneStderrLine(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nresolved: '2026-11-29'\n---\n# S\n")
	cases := [][]string{
		{"check"},
		{"check", "other", "x.story.md"},
		{"check", "resolved"},
		{"check", "resolved", "x.story.md", "extra"},
		{"check", "resolved", "absent.story.md"},
		{"check", "resolved", "x.brainstorm.md"},
	}
	for _, args := range cases {
		code, out, errOut := runHarness(dir, args...)
		if code != 5 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.HasPrefix(errOut, "rbc harness: ") {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
}

func TestHarnessUsageListsCheckAndOtherCodesStay(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := runHarness(dir)
	if code != 1 || !strings.Contains(errOut, "check") {
		t.Fatalf("%d %q", code, errOut)
	}
	if code, _, _ := runHarness(dir, "nope"); code != 1 {
		t.Fatalf("unknown: %d", code)
	}
}

func boundariesRepo(t *testing.T, epic string) string {
	t.Helper()
	dir := harnessRepo(t)
	steps := [][]string{{"checkout", "-q", "-b", "main"}}
	for _, args := range steps {
		gitCmd(t, dir, args...)
	}
	files := map[string]string{
		"features/x/x.epic.md": "---\nepic: x\n---\n# E\n\n## Boundaries\n\n" + epic,
		"go/a.go":              "x\n",
		"web/w.ts":             "x\n",
	}
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", "c")
	gitCmd(t, dir, "checkout", "-q", "-b", "epic/x")
	return dir
}

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

const boundariesEpic = "### library API of module `go` — modified\n\nMode : modifiable-by-this-epic\nPath : go\n\n### library API of app `web` — unchanged\n\nMode : read-only\nPath : web\n\n"

func TestHarnessCheckBoundariesIsAnUnknownCheck(t *testing.T) {
	dir := boundariesRepo(t, boundariesEpic)
	for _, args := range [][]string{
		{"check", "boundaries"},
		{"check", "boundaries", "--epic", "features/x/x.epic.md", "--base", "main"},
		{"check", "boundaries", "extra"},
	} {
		code, out, errOut := runHarness(dir, args...)
		if code != 5 || out != "" || errOut != "rbc harness: unknown check \"boundaries\"\n" {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
}

func TestHarnessCheckGateAndReportReadNoModeLineOfTheEpic(t *testing.T) {
	dir := boundariesRepo(t, boundariesEpic)
	if err := os.WriteFile(filepath.Join(dir, "web/w.ts"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", "c")
	for _, check := range []string{"report", "gate"} {
		_, out, errOut := runHarness(dir, "check", check, "--epic", "features/x/x.epic.md")
		if strings.Contains(out, "boundaries:") || strings.Contains(errOut, "epic") {
			t.Fatalf("%s: %q %q", check, out, errOut)
		}
	}
}

func TestHarnessCheckUsageNamesNoBoundariesCheck(t *testing.T) {
	_, _, errOut := runHarness(t.TempDir(), "check")
	if !strings.Contains(errOut, "check resolved") || strings.Contains(errOut, "boundaries") {
		t.Fatalf("%q", errOut)
	}
}

func TestHarnessAttemptCountsDownThenRefusesSameModelNoChange(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B9")
	code, out, errOut := runHarness(dir, "attempt", "--bug", "FIX-X-1", "--model", "sonnet", "--changed", "")
	if code != 0 || out != "4\n" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	code, out, errOut = runHarness(dir, "attempt", "--bug", "FIX-X-1", "--model", "sonnet")
	if code != 1 || out != "same-model-no-change\n" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	code, out, _ = runHarness(dir, "attempt", "--bug=FIX-X-1", "--model=opus")
	if code != 0 || out != "3\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestHarnessAttemptBudgetRefusalListsEverySpentCounter(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B9")
	path := filepath.Join(dir, ".harness-state.json")
	data, _ := os.ReadFile(path)
	_ = os.WriteFile(path, bytes.Replace(data, []byte(`"fixRounds": 5`), []byte(`"fixRounds": 1`), 1), 0o644)
	runHarness(dir, "attempt", "--bug", "FIX-X-1", "--model", "sonnet")
	code, out, errOut := runHarness(dir, "attempt", "--bug", "FIX-X-1", "--model", "opus", "--changed", "x")
	if code != 1 || out != "budget-exhausted fixRounds 1/1\n" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessAttemptMisuseExitsOneOnStderrAndCountsNothing(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B9")
	before, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	cases := [][]string{
		{"attempt"}, {"attempt", "--model", "m"}, {"attempt", "--bug", "b"}, {"attempt", "--bug", " ", "--model", "m"},
		{"attempt", "--bug", "b", "--model", " "}, {"attempt", "--bug", "b", "--model", "m", "--wat"}, {"attempt", "--bug"},
	}
	for _, args := range cases {
		code, out, errOut := runHarness(dir, args...)
		if code != 1 || out != "" || !strings.HasPrefix(errOut, "rbc harness: ") || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	if !bytes.Equal(before, after) {
		t.Error("file changed")
	}
}

func TestHarnessAttemptExitCodesForAbsentFileAndNoRepository(t *testing.T) {
	dir := harnessRepo(t)
	notRepo, _ := filepath.EvalSymlinks(t.TempDir())
	args := []string{"attempt", "--bug", "b", "--model", "m"}
	if code, out, errOut := runHarness(dir, args...); code != 3 || out != "" || !strings.HasPrefix(errOut, "rbc harness: ") {
		t.Errorf("absent: %d %q %q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness-state.json")); err == nil {
		t.Error("a state file was created")
	}
	if code, _, _ := runHarness(notRepo, args...); code != 2 {
		t.Errorf("not a repository: %d", code)
	}
	runHarness(dir, "write", "--preset", "atw", "--target", "B9")
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json.lock"), []byte("1 now"), 0o644)
	if code, _, _ := runHarness(dir, args...); code != 4 {
		t.Errorf("locked: %d", code)
	}
}

func TestHarnessUsageListsAttemptAndBumpStillRefusesFixRounds(t *testing.T) {
	dir := harnessRepo(t)
	if _, _, errOut := runHarness(dir); !strings.Contains(errOut, "attempt") {
		t.Errorf("usage %q", errOut)
	}
	if code, _, _ := runHarness(dir, "bump", "minutes"); code != 1 {
		t.Errorf("bump minutes: %d", code)
	}
}

func runHarnessIn(dir, stdin string, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = harnessCommand{Cwd: dir}.Run(args, cli.Stdio{In: strings.NewReader(stdin), Out: o, Err: e})
	return code, o.String(), e.String()
}

func reviewRepo(t *testing.T) string {
	t.Helper()
	dir := harnessRepo(t)
	git := func(args ...string) {
		t.Helper()
		full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
		cmd := exec.Command("git", full...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	write := func(name, text string) {
		t.Helper()
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("checkout", "-q", "-b", "main")
	write("features/x/x.epic.md", "---\nepic: x\n---\n# Epic\n")
	write("features/x/s/s.story.md", "---\ninfix: X\n---\n# S\n\n- AC-X-1 : first\n")
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	git("checkout", "-q", "-b", "epic/x")
	return dir
}

func TestHarnessRemovedReviewCommandsAreUnknown(t *testing.T) {
	dir := reviewRepo(t)
	if code, _, errOut := runHarness(dir, "verdict", "write"); code != 1 || errOut != "rbc harness: unknown command \"verdict\"\n" {
		t.Fatalf("verdict: %d %q", code, errOut)
	}
	for _, name := range []string{"verdict", "report"} {
		if code, out, errOut := runHarness(dir, "check", name); code != 5 || out != "" || errOut != "rbc harness: unknown check \""+name+"\"\n" {
			t.Fatalf("check %s: %d %q %q", name, code, out, errOut)
		}
	}
	if _, _, errOut := runHarness(dir, "check"); strings.Contains(errOut, "verdict") || strings.Contains(errOut, "report") {
		t.Fatalf("usage still names a removed check: %q", errOut)
	}
	if _, _, errOut := runHarness(dir); strings.Contains(errOut, "verdict") {
		t.Fatalf("usage still names verdict: %q", errOut)
	}
}

func tidyRepo(t *testing.T) string {
	t.Helper()
	dir := harnessRepo(t)
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("symbolic-ref", "HEAD", "refs/heads/develop")
	run("config", "user.name", "t")
	run("config", "user.email", "t@t")
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644)
	runHarness(dir, "write", "--preset", "atw", "--target", "B1")
	run("add", ".")
	run("commit", "-q", "-m", "chore: base")
	run("checkout", "-q", "-b", "feat/x")
	_ = os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b\n"), 0o644)
	run("add", ".")
	run("commit", "-q", "-m", "feat(x): b")
	return dir
}

func TestHarnessCheckTree(t *testing.T) {
	dir := tidyRepo(t)
	if code, out, _ := runHarness(dir, "check", "tree", "--before", "HEAD", "--after", "HEAD"); code != 0 || out != "" {
		t.Errorf("same: %d %q", code, out)
	}
	if code, out, _ := runHarness(dir, "check", "tree", "--before", "develop", "--after", "HEAD"); code != 1 || out != "b.txt\n" {
		t.Errorf("differs: %d %q", code, out)
	}
	for _, args := range [][]string{
		{"check", "tree"}, {"check", "tree", "--before", "HEAD"}, {"check", "tree", "--before", "nope", "--after", "HEAD"},
	} {
		if code, _, errOut := runHarness(dir, args...); code != 5 || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestHarnessCheckCleanPrintsTheDirtyPathsAndExitsByState(t *testing.T) {
	dir := committedHarnessRepo(t)
	first := "t.txt"
	if err := os.WriteFile(filepath.Join(dir, first), []byte("t\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", first)
	gitCmd(t, dir, "commit", "-q", "-m", "t")
	if code, out, errOut := runHarness(dir, "check", "clean"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("clean: %d %q %q", code, out, errOut)
	}
	if err := os.WriteFile(filepath.Join(dir, first), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runHarness(dir, "check", "clean"); code != 1 || out != first+"\n" || errOut != "" {
		t.Fatalf("dirty: %d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckCleanInvalidUsesExitFive(t *testing.T) {
	dir := committedHarnessRepo(t)
	for _, args := range [][]string{{"check", "clean", "extra"}, {"check", "clean", "--x"}} {
		if code, out, errOut := runHarness(dir, args...); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.HasPrefix(errOut, "rbc harness: ") {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, out, errOut := runHarness(t.TempDir(), "check", "clean"); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
		t.Errorf("not a repository: %d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckCleanTargetToleratesTheCompoundDocumentsOfTheTarget(t *testing.T) {
	dir := committedHarnessRepo(t)
	for _, name := range []string{"features/e/e.epic.md", "features/e/s/s.story.md", "features/e/s/s.design.md", "src.txt"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", "docs")
	for _, name := range []string{"features/e/s/s.story.md", "features/e/s/s.design.md", "src.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if code, out, errOut := runHarness(dir, "check", "clean", "--target", "features/e/s/s.story.md"); code != 1 || out != "src.txt\n" || errOut != "" {
		t.Fatalf("story: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := runHarness(dir, "check", "clean", "--target=features/e,features/e/s/s.story.md"); code != 1 || out != "src.txt\n" || errOut != "" {
		t.Fatalf("epic: %d %q %q", code, out, errOut)
	}
	gitCmd(t, dir, "checkout", "src.txt")
	if code, out, errOut := runHarness(dir, "check", "clean", "--target", "features/e"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("clean: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := runHarness(dir, "check", "clean"); code != 1 || strings.Count(out, "\n") != 2 || errOut != "" {
		t.Fatalf("no target: %d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckCleanBadTargetIsExitFiveWithOneStderrLine(t *testing.T) {
	dir := committedHarnessRepo(t)
	for _, args := range [][]string{{"check", "clean", "--target", "t.txt"}, {"check", "clean", "--target"}, {"check", "clean", "--target="}, {"check", "clean", "--target", ""}} {
		if code, out, errOut := runHarness(dir, args...); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
}

func TestHarnessCheckUsageListsClean(t *testing.T) {
	if _, _, errOut := runHarness(t.TempDir(), "check"); !strings.Contains(errOut, "harness check clean") {
		t.Fatalf("%q", errOut)
	}
}

func TestHarnessTidyRunPrintsTheHeadBefore(t *testing.T) {
	dir := tidyRepo(t)
	head, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if code, out, _ := runHarness(dir, "tidy", "run"); code != 0 || out != string(head) {
		t.Errorf("%d %q want %q", code, out, head)
	}
}

func TestHarnessTidyRefusalExitsOneWithItsLines(t *testing.T) {
	dir := tidyRepo(t)
	cmd := exec.Command("git", "checkout", "-q", "develop")
	cmd.Dir = dir
	_ = cmd.Run()
	if code, out, _ := runHarness(dir, "tidy", "run"); code != 1 || out != "refused: protected branch develop\n" {
		t.Errorf("run: %d %q", code, out)
	}
	if code, out, _ := runHarness(dir, "tidy", "push"); code != 1 || out != "refused: no explicit delivery\n" {
		t.Errorf("push: %d %q", code, out)
	}
}

func TestHarnessTidyUsageErrorsExitFive(t *testing.T) {
	dir := tidyRepo(t)
	for _, args := range [][]string{{"tidy"}, {"tidy", "nope"}, {"tidy", "run", "extra"}, {"tidy", "push", "extra"}} {
		if code, _, errOut := runHarness(dir, args...); code != 5 || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
	empty := harnessRepo(t)
	if code, _, errOut := runHarness(empty, "tidy", "run"); code != 5 || !strings.Contains(errOut, "no state file") {
		t.Errorf("absent: %d %q", code, errOut)
	}
}

func TestHarnessTidyPushPushesTheDeliveryBranch(t *testing.T) {
	dir := tidyRepo(t)
	remote, _ := filepath.EvalSymlinks(t.TempDir())
	for _, c := range [][]string{{"-C", remote, "init", "-q", "--bare"}, {"-C", dir, "remote", "add", "origin", remote}} {
		if out, err := exec.Command("git", c...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	deliverTo(t, dir, "feat/x")
	head, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	want := "pushed origin feat/x " + strings.TrimSpace(string(head)) + "\n"
	if code, out, errOut := runHarness(dir, "tidy", "push"); code != 0 || out != want {
		t.Errorf("%d %q %q want %q", code, out, errOut, want)
	}
}

// deliverTo sets delivery.branch through the library: no CLI flag sets it any more.
func deliverTo(t *testing.T, dir, branch string) {
	t.Helper()
	runHarness(dir, "write", "--preset", "atw", "--target", "B1")
	store, err := harness.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Deliver(branch); err != nil {
		t.Fatal(err)
	}
}

func TestHarnessWriteRefusesDeliverAsAnUnknownArgument(t *testing.T) {
	dir := harnessRepo(t)
	for _, preset := range []string{"atw", "pmf"} {
		code, out, errOut := runHarness(dir, "write", "--preset", preset, "--target", "B1", "--deliver", "feat/x")
		if code != 1 || out != "" || errOut != "rbc harness: unknown argument \"--deliver\"\n" {
			t.Errorf("%s: %d %q %q", preset, code, out, errOut)
		}
	}
	if _, _, errOut := runHarness(dir, "read"); !strings.Contains(errOut, "no state file") {
		t.Errorf("a refused write created a file: %q", errOut)
	}
}

func TestHarnessWriteClearsADeliveryBranchOnResume(t *testing.T) {
	dir := harnessRepo(t)
	deliverTo(t, dir, "feat/x")
	if _, out, _ := runHarness(dir, "read"); !strings.Contains(out, `"branch": "feat/x"`) {
		t.Fatalf("not set: %s", out)
	}
	runHarness(dir, "write", "--preset", "atw", "--target", "B1")
	if _, out, _ := runHarness(dir, "read"); !strings.Contains(out, `"branch": ""`) {
		t.Errorf("a resume must clear the delivery: %s", out)
	}
}

func permissionsSetup(t *testing.T, template, user string) (project string, c harnessCommand) {
	t.Helper()
	root := t.TempDir()
	plugin := filepath.Join(root, "plugin")
	config := filepath.Join(root, "config")
	if template != "" {
		_ = os.MkdirAll(filepath.Join(plugin, "hooks"), 0o755)
		_ = os.WriteFile(filepath.Join(plugin, "hooks", "permissions.template.json"), []byte(template), 0o644)
	}
	if user != "" {
		_ = os.MkdirAll(config, 0o755)
		_ = os.WriteFile(filepath.Join(config, "settings.json"), []byte(user), 0o644)
	}
	project = harnessRepo(t)
	return project, harnessCommand{Cwd: project, PluginRoot: plugin, ConfigDir: config}
}

func runPermissions(c harnessCommand, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = c.Run(append([]string{"check", "permissions"}, args...), cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

const cmdTemplate = `{"permissions":{"allow":["Bash(git status *)"],"deny":["Bash(git push * develop)"]}}`

func TestHarnessCheckPermissionsConformingIsSilent(t *testing.T) {
	_, c := permissionsSetup(t, cmdTemplate, `{"permissions":{"allow":["Bash(git status *)"],"deny":["Bash(git push * develop)"]}}`)
	if code, out, errOut := runPermissions(c); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckPermissionsPrintsOneLinePerFailureAndExitsOne(t *testing.T) {
	project, c := permissionsSetup(t, cmdTemplate, "")
	_ = os.MkdirAll(filepath.Join(project, ".claude"), 0o755)
	local := filepath.Join(project, ".claude", "settings.local.json")
	_ = os.WriteFile(local, []byte(`{"permissions":{"allow":["Bash(git push *)"]}}`), 0o644)
	code, out, errOut := runPermissions(c)
	want := "missing allow Bash(git status *)\nmissing deny Bash(git push * develop)\nextra allow Bash(git push *) (" + local + ")\n"
	if code != 1 || out != want || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckPermissionsInvalidUsesExitFive(t *testing.T) {
	_, c := permissionsSetup(t, cmdTemplate, "")
	_, noTemplate := permissionsSetup(t, "", "")
	_, brokenTemplate := permissionsSetup(t, "{", "")
	_, brokenSettings := permissionsSetup(t, cmdTemplate, "{broken")
	cases := []struct {
		c    harnessCommand
		args []string
	}{{c, []string{"--x"}}, {c, []string{"extra"}}, {noTemplate, nil}, {brokenTemplate, nil}, {brokenSettings, nil}}
	for _, tc := range cases {
		code, out, errOut := runPermissions(tc.c, tc.args...)
		if code != 5 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.HasPrefix(errOut, "rbc harness: ") {
			t.Errorf("%v: %d %q %q", tc.args, code, out, errOut)
		}
	}
}

func TestHarnessCheckPermissionsReadsNoRealSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(`{"permissions":{"allow":["Bash(git status *)"],"deny":["Bash(git push * develop)"]}}`), 0o644)
	_, c := permissionsSetup(t, cmdTemplate, "")
	c.ConfigDir = ""
	if code, out, _ := runPermissions(c); code != 0 || out != "" {
		t.Errorf("the default config directory is $HOME/.claude: %d %q", code, out)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "elsewhere"))
	if code, _, _ := runPermissions(c); code != 1 {
		t.Errorf("CLAUDE_CONFIG_DIR ignored: %d", code)
	}
}

func TestHarnessCheckUsageNamesPermissions(t *testing.T) {
	_, _, errOut := runHarness(harnessRepo(t), "check")
	if !strings.Contains(errOut, "harness check permissions") {
		t.Errorf("usage: %q", errOut)
	}
}

type fakeCIReader struct {
	reading harness.CIReading
	err     error
}

func (f fakeCIReader) Read(dir, branch string) (harness.CIReading, error) { return f.reading, f.err }

func runGate(dir string, ci harness.CIReader, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = harnessCommand{Cwd: dir, CI: ci}.Run(append([]string{"check", "gate"}, args...), cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

func gateRepo(t *testing.T) (dir, head string) {
	t.Helper()
	dir = reviewRepo(t)
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	head = strings.TrimSpace(string(out))
	return dir, head
}

func TestHarnessCheckGateExitCodes(t *testing.T) {
	dir, head := gateRepo(t)
	job := func(state harness.CIState) harness.CIReading {
		return harness.CIReading{Head: head, Jobs: []harness.CIJob{{Name: "ci / test", State: state}}}
	}
	if code, out, errOut := runGate(dir, fakeCIReader{reading: job(harness.CIPass)}, "--epic", "features/x/x.epic.md"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("pass: %d %q %q", code, out, errOut)
	}
	if code, out, _ := runGate(dir, fakeCIReader{reading: job(harness.CIPending)}, "--epic", "features/x/x.epic.md"); code != 2 || out != "ci: pending\n" {
		t.Fatalf("pending: %d %q", code, out)
	}
	if code, out, _ := runGate(dir, fakeCIReader{reading: job(harness.CIFail)}, "--epic", "features/x/x.epic.md", "--wait", "0"); code != 1 || out != "ci: failed ci / test\n" {
		t.Fatalf("fail: %d %q", code, out)
	}
	if code, out, _ := runGate(dir, fakeCIReader{err: errors.New("no pull requests found")}, "--epic", "features/x/x.epic.md"); code != 1 || out != "ci: unreadable no pull requests found\n" {
		t.Fatalf("unreadable: %d %q", code, out)
	}
}

func TestHarnessCheckGateInvalidUses(t *testing.T) {
	dir, head := gateRepo(t)
	ci := fakeCIReader{reading: harness.CIReading{Head: head}}
	for _, args := range [][]string{{"--wait", "abc"}, {"--wait", "-1"}, {"--wait"}, {"--bogus"}, {"extra"}, {"--epic", "features/x/none.epic.md"}} {
		if code, out, errOut := runGate(dir, ci, args...); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, errOut := runGate(t.TempDir(), ci); code != 5 || !strings.Contains(errOut, "not a git repository") {
		t.Fatalf("%d %q", code, errOut)
	}
}

func TestHarnessCheckGateWithoutReaderUsesGitHubCI(t *testing.T) {
	dir, _ := gateRepo(t)
	gitIn(t, dir, "remote", "add", "origin", "https://github.com/o/r.git")
	bin := t.TempDir()
	if err := os.Symlink(mustLookPath(t, "git"), filepath.Join(bin, "git")); err != nil {
		t.Skip("no symlink to git: ", err)
	}
	t.Setenv("PATH", bin)
	if code, out, _ := runGate(dir, nil, "--epic", "features/x/x.epic.md"); code != 1 || out != "ci: unreadable gh not found\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func mustLookPath(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func TestHarnessCheckGateWithoutReaderUsesTheReaderOfTheForgeOfOrigin(t *testing.T) {
	dir, _ := gateRepo(t)
	bin := t.TempDir()
	if err := os.Symlink(mustLookPath(t, "git"), filepath.Join(bin, "git")); err != nil {
		t.Skip("no symlink to git: ", err)
	}
	t.Setenv("PATH", bin)
	gitIn(t, dir, "remote", "add", "origin", "https://gitlab.com/o/r.git")
	if code, out, _ := runGate(dir, nil, "--epic", "features/x/x.epic.md"); code != 1 || out != "ci: unreadable glab not found\n" {
		t.Fatalf("gitlab: %d %q", code, out)
	}
	gitIn(t, dir, "remote", "set-url", "origin", "https://git.example.com/o/r.git")
	if code, out, _ := runGate(dir, nil, "--epic", "features/x/x.epic.md"); code != 1 || out != "ci: unreadable unknown forge host git.example.com\n" {
		t.Fatalf("unknown: %d %q", code, out)
	}
}

type fakeForge struct {
	settings []harness.ForgeSetting
	open     []harness.PullRequest
	created  harness.PullRequest
	calls    []string
}

func (f *fakeForge) Settings(dir string) []harness.ForgeSetting { return f.settings }
func (f *fakeForge) OpenPullRequests(dir, branch string) ([]harness.PullRequest, error) {
	f.calls = append(f.calls, "list")
	return f.open, nil
}
func (f *fakeForge) CreatePullRequest(dir, branch, title, body string) (harness.PullRequest, error) {
	f.calls = append(f.calls, "create")
	return f.created, nil
}
func (f *fakeForge) EnableAutoMerge(dir string, number int, head string) error {
	f.calls = append(f.calls, "enable")
	return nil
}
func (f *fakeForge) DisableAutoMerge(dir string, number int) error {
	f.calls = append(f.calls, "disable")
	return nil
}

func runForgeCmd(dir string, forge harness.Forge, args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = harnessCommand{Cwd: dir, Forge: forge}.Run(args, cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

func deliveryRepo(t *testing.T) (dir, head string) {
	t.Helper()
	dir = reviewRepo(t)
	deliverTo(t, dir, "epic/x")
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return dir, strings.TrimSpace(string(out))
}

func TestHarnessCheckForgeExitCodes(t *testing.T) {
	dir := harnessRepo(t)
	if code, out, errOut := runForgeCmd(dir, &fakeForge{}, "check", "forge"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("all in place: %d %q %q", code, out, errOut)
	}
	f := &fakeForge{settings: []harness.ForgeSetting{{Name: "auto-merge", State: "missing"}, {Name: "admins", State: "unreadable", Detail: "HTTP 403"}}}
	if code, out, _ := runForgeCmd(dir, f, "check", "forge", "github"); code != 1 || out != "auto-merge: missing\nadmins: unreadable HTTP 403\n" {
		t.Fatalf("missing: %d %q", code, out)
	}
}

func TestHarnessCheckForgeInvalidUses(t *testing.T) {
	dir := harnessRepo(t)
	for _, args := range [][]string{{"check", "forge", "bitbucket"}, {"check", "forge", "github", "gitlab"}, {"check", "forge", "--x"}} {
		if code, out, errOut := runForgeCmd(dir, &fakeForge{}, args...); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, errOut := runForgeCmd(t.TempDir(), &fakeForge{}, "check", "forge"); code != 5 || !strings.Contains(errOut, "not a git repository") {
		t.Errorf("not a repository: %d %q", code, errOut)
	}
	if code, _, errOut := runForgeCmd(dir, nil, "check", "forge"); code != 5 || !strings.Contains(errOut, "no remote origin") {
		t.Errorf("no origin: %d %q", code, errOut)
	}
	gitIn(t, dir, "remote", "add", "origin", "https://git.example.com/o/r.git")
	if code, _, errOut := runForgeCmd(dir, nil, "check", "forge"); code != 5 || !strings.Contains(errOut, "unknown forge host git.example.com") {
		t.Errorf("unknown host: %d %q", code, errOut)
	}
}

func TestHarnessCheckForgeWithKindRunsOnAnUnknownHost(t *testing.T) {
	dir := harnessRepo(t)
	gitIn(t, dir, "remote", "add", "origin", "https://git.example.com/o/r.git")
	bin := t.TempDir()
	if err := os.Symlink(mustLookPath(t, "git"), filepath.Join(bin, "git")); err != nil {
		t.Skip("no symlink to git: ", err)
	}
	t.Setenv("PATH", bin)
	code, out, _ := runForgeCmd(dir, nil, "check", "forge", "gitlab")
	if code != 1 || strings.Count(out, "unreadable glab not found") != 4 {
		t.Fatalf("%d %q", code, out)
	}
}

func TestHarnessForgeOpenPrLines(t *testing.T) {
	dir, head := deliveryRepo(t)
	f := &fakeForge{created: harness.PullRequest{Number: 12, URL: "https://forge/pull/12"}}
	if code, out, errOut := runForgeCmd(dir, f, "forge", "open-pr", "--epic", "features/x/x.epic.md"); code != 0 || out != "opened #12 https://forge/pull/12\n" {
		t.Fatalf("opened: %d %q %q", code, out, errOut)
	}
	f.open = []harness.PullRequest{{Number: 12, Base: "develop", Head: head, URL: "https://forge/pull/12"}}
	if code, out, _ := runForgeCmd(dir, f, "forge", "open-pr", "--epic", "features/x/x.epic.md"); code != 0 || out != "reused #12 https://forge/pull/12\n" {
		t.Fatalf("reused: %d %q", code, out)
	}
	f.open[0].Base = "main"
	if code, out, errOut := runForgeCmd(dir, f, "forge", "open-pr", "--epic", "features/x/x.epic.md"); code != 1 || out != "refused: other base main #12\n" || errOut != "" {
		t.Fatalf("other base: %d %q %q", code, out, errOut)
	}
}

func TestHarnessForgeAutoMergeLines(t *testing.T) {
	dir, head := deliveryRepo(t)
	pr := harness.PullRequest{Number: 5, Base: "develop", Head: head, Mergeable: "blocked", URL: "u"}
	f := &fakeForge{open: []harness.PullRequest{pr}}
	if code, out, errOut := runForgeCmd(dir, f, "forge", "auto-merge"); code != 0 || out != "requested #5 blocked\n" {
		t.Fatalf("requested: %d %q %q", code, out, errOut)
	}
	f.open[0].AutoMerge = true
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge"); code != 0 || out != "armed #5 blocked\n" {
		t.Fatalf("armed: %d %q", code, out)
	}
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge", "--cancel"); code != 0 || out != "cancelled #5 blocked\n" {
		t.Fatalf("cancelled: %d %q", code, out)
	}
	f.open[0].AutoMerge = false
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge", "--cancel"); code != 0 || out != "not armed #5 blocked\n" {
		t.Fatalf("not armed: %d %q", code, out)
	}
	f.open[0].Mergeable = "clean"
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge"); code != 1 || out != "refused: mergeable now #5\n" {
		t.Fatalf("mergeable now: %d %q", code, out)
	}
	f.open[0].Head = "old"
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge"); code != 1 || out != "refused: head differs old, head "+head+"\n" {
		t.Fatalf("head differs: %d %q", code, out)
	}
}

func TestHarnessForgeInvalidUses(t *testing.T) {
	dir, _ := deliveryRepo(t)
	f := &fakeForge{}
	for _, args := range [][]string{
		{"forge"}, {"forge", "nope"}, {"forge", "open-pr", "extra"}, {"forge", "open-pr", "--cancel"}, {"forge", "open-pr", "--epic"},
		{"forge", "auto-merge", "extra"}, {"forge", "auto-merge", "--epic", "x"}, {"forge", "open-pr", "--epic", "features/x/none.epic.md"},
	} {
		if code, out, errOut := runForgeCmd(dir, f, args...); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, errOut := runForgeCmd(t.TempDir(), f, "forge", "auto-merge"); code != 5 || !strings.Contains(errOut, "not a git repository") {
		t.Errorf("not a repository: %d %q", code, errOut)
	}
	bare := reviewRepo(t)
	if code, _, errOut := runForgeCmd(bare, f, "forge", "auto-merge"); code != 5 || !strings.Contains(errOut, "no state file") {
		t.Errorf("no state file: %d %q", code, errOut)
	}
	if code, _, errOut := runForgeCmd(dir, nil, "forge", "auto-merge"); code != 5 || !strings.Contains(errOut, "no remote origin") {
		t.Errorf("no origin: %d %q", code, errOut)
	}
	if len(f.calls) != 0 {
		t.Errorf("forge called on an invalid use: %v", f.calls)
	}
}

func TestHarnessForgeRefusalsBeforeAnyForgeCall(t *testing.T) {
	dir := reviewRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "B1")
	f := &fakeForge{}
	if code, out, _ := runForgeCmd(dir, f, "forge", "auto-merge"); code != 1 || out != "refused: no explicit delivery\n" {
		t.Fatalf("%d %q", code, out)
	}
	gitIn(t, dir, "checkout", "-q", "main")
	deliverTo(t, dir, "epic/x")
	if code, out, _ := runForgeCmd(dir, f, "forge", "open-pr", "--epic", "features/x/x.epic.md"); code != 1 || out != "refused: protected branch main\n" {
		t.Fatalf("%d %q", code, out)
	}
	if len(f.calls) != 0 {
		t.Errorf("forge called: %v", f.calls)
	}
}

func TestHarnessUsageNamesForge(t *testing.T) {
	_, _, errOut := runHarness(harnessRepo(t), "check")
	if !strings.Contains(errOut, "harness check forge") {
		t.Errorf("check usage: %q", errOut)
	}
	_, _, errOut = runHarness(harnessRepo(t))
	if !strings.Contains(errOut, "forge") {
		t.Errorf("usage: %q", errOut)
	}
	_, _, errOut = runHarness(harnessRepo(t), "forge")
	if !strings.Contains(errOut, "harness forge open-pr") || !strings.Contains(errOut, "harness forge auto-merge") {
		t.Errorf("forge usage: %q", errOut)
	}
}

func TestHarnessWritePMFPrintsSwitchRollbackAndDirtyWarning(t *testing.T) {
	dir := committedHarnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--target", "e")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "a.txt").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	want := "resumed e\npreset: atw -> pmf\nrollback: git reset --hard pmf/e/avant\nwarning: uncommitted changes are outside the rollback\n"
	if code, out, errOut := runHarness(dir, "write", "--preset", "pmf", "--target", "e"); code != 0 || out != want {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	want = "resumed e\nrollback: git reset --hard pmf/e/avant\n"
	if code, out, _ := runHarness(dir, "write", "--preset", "pmf", "--target", "e"); code != 0 || out != want {
		t.Fatalf("a kept tag prints no warning: %d %q", code, out)
	}
	if code, out, _ := runHarness(dir, "write", "--preset", "atw", "--target", "e"); code != 0 || out != "resumed e\npreset: pmf -> atw\n" {
		t.Fatalf("back to atw: %d %q", code, out)
	}
}

func TestHarnessWritePMFRefusalsWriteNothing(t *testing.T) {
	dir := committedHarnessRepo(t)
	runHarnessGit := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	seedTarget(dir, []string{"write", "--target", "s1"})
	seedTarget(dir, []string{"write", "--target", "e"})
	_ = os.MkdirAll(filepath.Join(dir, "features", "a b"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "features", "a b", "a b.epic.md"), []byte("---\nlastUpdate: 2026-12-01\nepic: a b\ninfix: E\nversion: MVP\n---\n"), 0o644)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"write", "--preset", "pmf"}, "rbc harness: missing --target <slug>\n"},
		{[]string{"write", "--preset", "pmf", "--target", "nope"}, "rbc harness: target: no story or epic nope\n"},
		{[]string{"write", "--preset", "pmf", "--target", "s1"}, "rbc harness: target: pmf runs an epic\n"},
		{[]string{"write", "--preset", "pmf", "--target", "a b"}, "rbc harness: target: \"a b\" makes no valid tag name\n"},
	}
	for _, c := range cases {
		if code, out, errOut := runHarnessRaw(dir, c.args...); code != 1 || out != "" || errOut != c.want {
			t.Errorf("%v: %d %q %q", c.args, code, out, errOut)
		}
	}
	runHarnessGit("tag", "pmf/e/avant")
	code, out, errOut := runHarness(dir, "write", "--preset", "pmf", "--target", "e")
	if code != 1 || out != "" || errOut != "rbc harness: tag pmf/e/avant exists: git tag -d pmf/e/avant to launch again\n" {
		t.Errorf("tag: %d %q %q", code, out, errOut)
	}
	runHarnessGit("tag", "-d", "pmf/e/avant")
	runHarnessGit("checkout", "-q", "--detach")
	code, _, errOut = runHarness(dir, "write", "--preset", "pmf", "--target", "e")
	if code != 1 || errOut != "rbc harness: detached HEAD: pmf needs a current branch\n" {
		t.Errorf("detached: %d %q", code, errOut)
	}
	if code, _, _ := runHarness(dir, "read"); code != 3 {
		t.Errorf("a refusal wrote the state file")
	}
}

// Scenario of reference: a source repository holds features/demo/demo.epic.md at HEAD; the plugin
// root is another repository. `replay run` prepares a clone in TMPDIR, `replay report` reads it.

type replayScene struct{ src, plugin string }

func newReplayScene(t *testing.T) replayScene {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	src := committedHarnessRepo(t)
	if err := os.MkdirAll(filepath.Join(src, "features", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "features", "demo", "demo.epic.md"), []byte("# epic\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "epic"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = src
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	return replayScene{src: src, plugin: committedHarnessRepo(t)}
}

func (s replayScene) run(args ...string) (code int, out, errOut string) {
	o, e := &bytes.Buffer{}, &bytes.Buffer{}
	code = harnessCommand{Cwd: s.src, PluginRoot: s.plugin}.Run(append([]string{"replay"}, args...), cli.Stdio{Out: o, Err: e})
	return code, o.String(), e.String()
}

func (s replayScene) prepare(t *testing.T) map[string]string {
	t.Helper()
	code, out, errOut := s.run("run", "--epic", "features/demo/demo.epic.md", "--ref", "HEAD")
	if code != 0 {
		t.Fatalf("run exit %d: %s %s", code, out, errOut)
	}
	fields := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		label, value, _ := strings.Cut(line, ": ")
		fields[label] = value
	}
	return fields
}

func TestReplayRunPrintsTheSixLabelsInOrder(t *testing.T) {
	s := newReplayScene(t)
	code, out, _ := s.run("run", "--epic", "features/demo/demo.epic.md", "--ref", "HEAD", "--budget", "3.5")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var labels []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		label, _, _ := strings.Cut(line, ": ")
		labels = append(labels, label)
	}
	if strings.Join(labels, ",") != "replay,clone,transcript,command,report,remove" {
		t.Fatalf("labels %v\n%s", labels, out)
	}
	if !strings.Contains(out, "--max-budget-usd 3.5") || !strings.Contains(out, "remove: rm -rf ") {
		t.Fatalf("%s", out)
	}
}

func TestReplayRunRefusalsAndUsage(t *testing.T) {
	s := newReplayScene(t)
	code, out, _ := s.run("run", "--epic", "features/demo/demo.epic.md", "--ref", "nope")
	if code != 1 || strings.TrimSpace(out) != "refused: unknown-ref nope" {
		t.Fatalf("%d %q", code, out)
	}
	if entries, _ := os.ReadDir(os.TempDir()); len(entries) != 0 {
		t.Errorf("a refusal created %d entries", len(entries))
	}
	for _, args := range [][]string{
		{"run", "--ref", "HEAD"},
		{"run", "--epic", "features/demo/demo.epic.md"},
		{"run", "--epic", "CLAUDE.md", "--ref", "HEAD"},
		{"run", "--epic", "features/demo/demo.epic.md", "--ref", "HEAD", "--budget", "0"},
		{"run", "--epic", "features/demo/demo.epic.md", "--ref", "HEAD", "--budget", "abc"},
		{"run", "--epic", "features/demo/demo.epic.md", "--ref", "HEAD", "--budget", "1e3"},
		{"report"},
		{"compare", "one.json"},
		{"bogus"},
		{},
	} {
		if code, _, errOut := s.run(args...); code != 5 || errOut == "" {
			t.Errorf("%v: exit %d %q", args, code, errOut)
		}
	}
}

func TestReplayReportThenCompare(t *testing.T) {
	s := newReplayScene(t)
	fields := s.prepare(t)
	if code, _, errOut := s.run("report", "--dir", fields["replay"]); code != 5 {
		t.Fatalf("an absent transcript: exit %d %s", code, errOut)
	}
	if code, _, _ := s.run("report", "--dir", t.TempDir()); code != 5 {
		t.Fatalf("not a replay dir: exit %d", code)
	}
	if err := os.WriteFile(fields["transcript"], []byte("{\"type\":\"result\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := harness.Open(fields["clone"])
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Finish(); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := s.run("report", "--dir", fields["replay"])
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), ".json") {
		t.Fatalf("report: %d %q %s", code, out, errOut)
	}
	first := strings.TrimSpace(out)
	_, out, _ = s.run("report", "--dir", fields["replay"], "--transcript", fields["transcript"])
	second := strings.TrimSpace(out)
	if first == second {
		t.Fatal("a second report must have its own file")
	}
	code, out, _ = s.run("compare", first, second)
	if code != 0 || !strings.Contains(out, "questions: 0 -> 0 (0)") || strings.Contains(out, "fail:") {
		t.Fatalf("compare: %d %q", code, out)
	}
	rose := strings.Replace(readText(t, second), `"outOfList": 0`, `"outOfList": 2`, 1)
	risen := filepath.Join(t.TempDir(), "rose.json")
	if err := os.WriteFile(risen, []byte(rose), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = s.run("compare", first, risen)
	if code != 1 || !strings.Contains(out, "fail: out-of-list rose 0 -> 2") {
		t.Fatalf("rise: %d %q", code, out)
	}
	other := filepath.Join(t.TempDir(), "other.json")
	if err := os.WriteFile(other, []byte(strings.Replace(readText(t, second), `"epic": "demo"`, `"epic": "else"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := s.run("compare", first, other); code != 5 || !strings.Contains(errOut, "other epics: demo else") {
		t.Fatalf("other epics: %d %q", code, errOut)
	}
	if code, _, _ := s.run("compare", first, filepath.Join(t.TempDir(), "absent.json")); code != 5 {
		t.Fatalf("unreadable: %d", code)
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func fixesRepo(t *testing.T, fixed string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("features/x/x.epic.md", "# E\n")
	write("features/x/x.fix.md", "## FIX-X-1 — a (P2)\n\n- Fixed:"+fixed+"\n")
	write("features/x/billing/billing.story.md", "---\nstatus: SUBMITTED\n---\n# S\n\n## Decisions\n\n- 2026-12-01 — submitted with fix FIX-X-1. Why: a.\n")
	return dir
}

func TestHarnessCheckFixesExitCodes(t *testing.T) {
	open := fixesRepo(t, "")
	closed := fixesRepo(t, " 2026-12-01")
	for _, tc := range []struct {
		name, dir string
		args      []string
		code      int
		out       string
	}{
		{"open key", open, []string{"check", "fixes", "features/x/x.epic.md"}, 1, "billing: submitted with fix FIX-X-1\n"},
		{"closed key", closed, []string{"check", "fixes", "features/x"}, 0, ""},
		{"no path", open, []string{"check", "fixes"}, 5, ""},
		{"not an epic nor a story", open, []string{"check", "fixes", "features/x/x.fix.md"}, 5, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runHarness(tc.dir, tc.args...)
			if code != tc.code || out != tc.out || (tc.code == 5) != (strings.Count(errOut, "\n") == 1) {
				t.Fatalf("%d %q %q", code, out, errOut)
			}
		})
	}
}

func TestHarnessCheckFixesMarksAMissingEntry(t *testing.T) {
	dir := fixesRepo(t, "")
	if err := os.Remove(filepath.Join(dir, "features/x/x.fix.md")); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runHarness(dir, "check", "fixes", "features/x/billing/billing.story.md")
	if code != 1 || out != "billing: submitted with fix FIX-X-1 (no entry)\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestHarnessWriteReadsTheTargetAndItsStories(t *testing.T) {
	dir := harnessRepo(t)
	seedTarget(dir, []string{"write", "--target", "e"})
	for _, c := range []struct{ slug, dependsOn string }{{"a", ""}, {"b", "dependsOn: a\n"}} {
		folder := filepath.Join(dir, "features", "e", c.slug)
		_ = os.MkdirAll(folder, 0o755)
		_ = os.WriteFile(filepath.Join(folder, c.slug+".story.md"), []byte("---\nlastUpdate: 2026-12-01\nfeature: "+c.slug+"\ninfix: X\nstatus: ACTIVE\n"+c.dependsOn+"---\n"), 0o644)
	}
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "e"); code != 0 || out != "fresh e\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	_, out, _ := runHarness(dir, "read")
	for _, want := range []string{`"target": "e"`, `"stories": [`, `"story": "a"`, `"status": "running"`} {
		if !strings.Contains(out, want) {
			t.Errorf("read lacks %s: %s", want, out)
		}
	}
	if strings.Contains(out, `"batch"`) {
		t.Errorf("read still names a batch: %s", out)
	}
}

func TestHarnessWriteRefusesAStateFileHoldingBatchUntilReset(t *testing.T) {
	dir := harnessRepo(t)
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json"), []byte(`{"version":2,"presets":["atw"],"batch":"B1"}`), 0o644)
	code, _, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B1")
	if code != 1 || errOut != "rbc harness: batch: unknown field\n" {
		t.Fatalf("%d %q", code, errOut)
	}
	if code, out, errOut := runHarness(dir, "write", "--preset", "atw", "--target", "B1", "--reset"); code != 0 || out != "reset B1\n" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessWriteRefusesTheOldArgumentsWithoutAlias(t *testing.T) {
	dir := harnessRepo(t)
	for _, args := range [][]string{
		{"write", "--preset", "atw", "--batch", "B1"},
		{"write", "--preset", "pmf", "--epic", "e", "--target", "e"},
	} {
		code, out, errOut := runHarness(dir, args...)
		if code != 1 || out != "" || !strings.Contains(errOut, "unknown argument") {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, _ := runHarness(dir, "read"); code != 3 {
		t.Error("a refusal wrote the state file")
	}
}

func TestHarnessStopStory(t *testing.T) {
	dir := harnessRepo(t)
	seedTarget(dir, []string{"write", "--target", "e"})
	for _, c := range []struct{ slug, dependsOn string }{{"a", ""}, {"b", "a"}, {"c", ""}} {
		folder := filepath.Join(dir, "features", "e", c.slug)
		_ = os.MkdirAll(folder, 0o755)
		body := "---\nlastUpdate: 2026-12-01\nfeature: " + c.slug + "\ninfix: X\nstatus: ACTIVE\n"
		if c.dependsOn != "" {
			body += "dependsOn: " + c.dependsOn + "\n"
		}
		_ = os.WriteFile(filepath.Join(folder, c.slug+".story.md"), []byte(body+"---\n"), 0o644)
	}
	runHarness(dir, "write", "--preset", "atw", "--target", "e")
	before, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json"))
	for _, args := range [][]string{
		{"stop", "--story", "zz", "--motive", "4", "--detail", "x"},
		{"stop", "--story", "a", "--motive", "3", "--detail", "x"},
		{"stop", "--story", "a", "--motive", "4", "--detail", " "},
	} {
		if code, _, errOut := runHarness(dir, args...); code != 1 || !strings.HasPrefix(errOut, "rbc harness: stop.") {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(dir, ".harness-state.json")); !bytes.Equal(before, after) {
		t.Error("a refusal changed the file")
	}
	if code, _, errOut := runHarness(dir, "stop", "--story", "a", "--motive", "4", "--detail", "plan broke"); code != 0 {
		t.Fatalf("%d %q", code, errOut)
	}
	_, out, _ := runHarness(dir, "read")
	for _, want := range []string{`"status": "stopped"`, `"detail": "plan broke"`, `"status": "skipped"`, `"cause": "a"`, `"stop": null`} {
		if !strings.Contains(out, want) {
			t.Errorf("read lacks %s: %s", want, out)
		}
	}
	if code, _, _ := runHarness(dir, "stop", "--motive", "1", "--detail", "run stop"); code != 0 {
		t.Error("the run stop keeps working")
	}
}

func TestHarnessCheckDocExitCodes(t *testing.T) {
	const story = "# Story : S\n\n## Story\n\nx\n\n## Context & goal\n\nc\n\n## Acceptance Criteria\n\n- AC-X-1 : a\n- AC-X-2 : b\n\n## Boundaries\n\nb\n"
	dir := t.TempDir()
	run := func(args ...string) (int, string, string) { return runHarness(dir, args...) }
	for _, args := range [][]string{{"init", "-q"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	path := filepath.Join(dir, "x.story.md")
	write := func(text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(story)
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "c"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	if code, out, _ := run("check", "doc", "x.story.md"); code != 0 || out != "" {
		t.Fatalf("whole: %d %q", code, out)
	}
	write(strings.Replace(story, "- AC-X-2 : b\n", "", 1))
	if code, out, _ := run("check", "doc", "x.story.md"); code != 1 || out != "x.story.md: lost AC-X-2\n" {
		t.Fatalf("lost: %d %q", code, out)
	}
	if code, out, _ := run("check", "doc", "x.story.md", "--dropped", "AC-X-2,AC-X-9"); code != 0 || out != "" {
		t.Fatalf("dropped: %d %q", code, out)
	}
	if code, _, errOut := run("check", "doc"); code != 5 || errOut == "" {
		t.Fatalf("no path: %d", code)
	}
	if code, _, _ := run("check", "doc", "x.epic.md"); code != 5 {
		t.Fatalf("epic: %d", code)
	}
}

func TestHarnessCheckCleanClassifyPrintsClassAndPath(t *testing.T) {
	dir := committedHarnessRepo(t)
	for _, name := range []string{"features/e/e.epic.md", "features/e/s/s.story.md", "src.txt"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", "docs")
	if code, out, errOut := runHarness(dir, "check", "clean", "--classify"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("clean: %d %q %q", code, out, errOut)
	}
	for _, name := range []string{"features/e/s/s.story.md", "src.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := "target features/e/s/s.story.md\nother src.txt\n"
	if code, out, errOut := runHarness(dir, "check", "clean", "--classify", "--target", "features/e/s/s.story.md"); code != 1 || out != want || errOut != "" {
		t.Fatalf("target: %d %q %q", code, out, errOut)
	}
	want = "epic:e features/e/s/s.story.md\nother src.txt\n"
	if code, out, _ := runHarness(dir, "check", "clean", "--classify"); code != 1 || out != want {
		t.Fatalf("no target: %d %q", code, out)
	}
	if code, out, errOut := runHarness(dir, "check", "clean", "--classify", "--target", "src.txt"); code != 5 || out != "" || strings.Count(errOut, "\n") != 1 {
		t.Fatalf("bad target: %d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckCleanClassifyUnsafePrintsOnlyReasons(t *testing.T) {
	dir := committedHarnessRepo(t)
	gitCmd(t, dir, "checkout", "-q", "--detach")
	if err := os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "x.txt")
	if code, out, _ := runHarness(dir, "check", "clean", "--classify"); code != 1 || out != "unsafe detached HEAD\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestHarnessCheckCleanPrintsTheUnsafeLinesBeforeThePaths(t *testing.T) {
	dir := committedHarnessRepo(t)
	conflict := filepath.Join(dir, "conflict.txt")
	if err := os.WriteFile(conflict, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "conflict.txt")
	gitIn(t, dir, "commit", "-q", "-m", "tracked")
	mergeHead := filepath.Join(dir, ".git", "MERGE_HEAD")
	if err := os.WriteFile(mergeHead, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runHarness(dir, "check", "clean"); code != 1 || out != "unsafe merge in progress\n" || errOut != "" {
		t.Fatalf("clean tree: %d %q %q", code, out, errOut)
	}
	if err := os.WriteFile(conflict, []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runHarness(dir, "check", "clean"); code != 1 || out != "unsafe merge in progress\nconflict.txt\n" {
		t.Fatalf("unsafe then paths: %d %q", code, out)
	}
	if err := os.Remove(mergeHead); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "checkout", "-q", "--", "conflict.txt")
	gitIn(t, dir, "checkout", "-q", "--detach")
	if code, out, errOut := runHarness(dir, "check", "clean"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("detached HEAD alone: %d %q %q", code, out, errOut)
	}
	if code, out, _ := runHarness(dir, "check", "clean", "--classify"); code != 1 || out != "unsafe detached HEAD\n" {
		t.Fatalf("classify: %d %q", code, out)
	}
}
