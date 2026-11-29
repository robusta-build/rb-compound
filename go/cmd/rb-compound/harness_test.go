package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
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

func runHarness(dir string, args ...string) (code int, out, errOut string) {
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
	dir := harnessRepo(t)
	steps := []struct {
		args []string
		line string
	}{
		{[]string{"write", "--preset", "atw", "--batch", "B6"}, "fresh B6\n"},
		{[]string{"write", "--preset", "atw", "--batch", "B6"}, "resumed B6\n"},
		{[]string{"write", "--preset", "pmf", "--batch", "B7"}, "replaced B6 by B7\n"},
		{[]string{"write", "--preset", "atw", "--batch", "B7", "--reset"}, "reset B7\n"},
	}
	for _, s := range steps {
		if code, out, errOut := runHarness(dir, s.args...); code != 0 || out != s.line {
			t.Fatalf("%v: %d %q %q", s.args, code, out, errOut)
		}
	}
}

func TestHarnessWriteOnSpentBudgetExitsOneNamingReset(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--batch", "B6")
	for i := 0; i < 3; i++ {
		runHarness(dir, "bump", "hookRelaunches")
	}
	code, _, errOut := runHarness(dir, "write", "--preset", "atw", "--batch", "B6")
	if code != 1 || errOut != "rb-compound harness: budget exhausted: hookRelaunches 3/3; relaunch with --reset\n" {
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
		{}, {"nope"}, {"write"}, {"write", "--preset", "x", "--batch", "B"}, {"write", "--preset", "atw"},
		{"write", "--preset", "atw", "--batch", "B", "--wat"}, {"stop", "--motive", "3"}, {"stop", "--detail", "x"},
		{"bump"}, {"bump", "fixRounds"}, {"bump", "nope"}, {"read", "extra"}, {"finish", "extra"},
	}
	for _, args := range cases {
		code, _, errOut := runHarness(dir, args...)
		if code != 1 || !strings.HasPrefix(errOut, "rb-compound harness: ") || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestHarnessStopRefusalNamesTheFieldAndKeepsTheFile(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--batch", "B6")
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
	runHarness(dir, "write", "--preset", "atw", "--batch", "B6")
	for _, want := range []string{"2\n", "1\n", "0\n"} {
		if code, out, _ := runHarness(dir, "bump", "hookRelaunches"); code != 0 || out != want {
			t.Fatalf("%d %q want %q", code, out, want)
		}
	}
	code, _, errOut := runHarness(dir, "bump", "hookRelaunches")
	if code != 1 || errOut != "rb-compound harness: budget exhausted: hookRelaunches 3/3\n" {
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
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json"), []byte(`{"version":1,"presets":["atw"],"batch":"B1"}`), 0o644)
	code, out, _ := runHarness(dir, "read")
	if code != 0 || !strings.HasPrefix(out, "{\n  \"version\": 1,\n  \"presets\": [\n    \"atw\"\n  ],") || !strings.Contains(out, `"minutes": 15`) || !strings.HasSuffix(out, "}\n") {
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
		{notRepo, []string{"write", "--preset", "atw", "--batch", "B"}, 2},
		{notRepo, []string{"stop", "--motive", "3", "--detail", "x"}, 2},
		{notRepo, []string{"finish"}, 2},
		{notRepo, []string{"bump", "hookRelaunches"}, 2},
	} {
		if code, _, errOut := runHarness(x.dir, x.args...); code != x.code || !strings.HasPrefix(errOut, "rb-compound harness: ") {
			t.Errorf("%v: %d %q want %d", x.args, code, errOut, x.code)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json"), []byte(`{"version":1,"presets":["atw"],"batch":"B1","budgets":{"fixRounds":-1}}`), 0o644)
	code, _, errOut := runHarness(dir, "read")
	if code != 1 || !strings.Contains(errOut, "budgets.fixRounds") {
		t.Errorf("%d %q", code, errOut)
	}
}

func TestHarnessLockedExitsFour(t *testing.T) {
	dir := harnessRepo(t)
	runHarness(dir, "write", "--preset", "atw", "--batch", "B6")
	_ = os.WriteFile(filepath.Join(dir, ".harness-state.json.lock"), []byte("1 now"), 0o644)
	code, _, errOut := runHarness(dir, "finish")
	if code != 4 || !strings.Contains(errOut, ".harness-state.json.lock") {
		t.Fatalf("%d %q", code, errOut)
	}
}

func checkFiles(t *testing.T, dir, storyText string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "x.story.md"), []byte(storyText), 0o644); err != nil {
		t.Fatal(err)
	}
	brainstorm := "---\nlastUpdate: '2026-11-29'\n---\n# B\n"
	if err := os.WriteFile(filepath.Join(dir, "x.brainstorm.md"), []byte(brainstorm), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHarnessCheckReintegrationPasses(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nreintegration: '2026-11-29'\n---\n# S\n")
	if code, out, errOut := runHarness(dir, "check", "reintegration", "x.story.md"); code != 0 || out != "" || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckReintegrationPrintsOneLinePerFailedFactWithTheGivenPath(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nlastUpdate: '2026-11-28'\n---\n# S\n")
	code, out, errOut := runHarness(dir, "check", "reintegration", "x.story.md")
	want := "x.story.md: no reintegration key (brainstorm x.brainstorm.md)\n"
	if code != 1 || out != want || errOut != "" {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
}

func TestHarnessCheckUsageErrorsExitFiveWithOneStderrLine(t *testing.T) {
	dir := t.TempDir()
	checkFiles(t, dir, "---\nreintegration: '2026-11-29'\n---\n# S\n")
	cases := [][]string{
		{"check"},
		{"check", "other", "x.story.md"},
		{"check", "reintegration"},
		{"check", "reintegration", "x.story.md", "extra"},
		{"check", "reintegration", "absent.story.md"},
		{"check", "reintegration", "x.brainstorm.md"},
	}
	for _, args := range cases {
		code, out, errOut := runHarness(dir, args...)
		if code != 5 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.HasPrefix(errOut, "rb-compound harness: ") {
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
