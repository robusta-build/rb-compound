package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Scenario of reference: epic/x holds features/x/x.epic.md and, next to it, the register; the reviewer
// wrote a passing verdict on HEAD and the forge ran a green CI on HEAD. Each test breaks one condition.

type fakeCI struct {
	readings []CIReading
	err      error
	calls    int
	branches []string
}

func (f *fakeCI) Read(dir, branch string) (CIReading, error) {
	f.branches = append(f.branches, branch)
	i := min(f.calls, len(f.readings)-1)
	f.calls++
	if f.err != nil {
		return CIReading{}, f.err
	}
	return f.readings[i], nil
}

func green(head string) CIReading {
	return CIReading{Head: head, Jobs: []CIJob{{"ci / build", CIPass}, {"ci / test", CIPass}}}
}

type gateScene struct {
	scene
	ci *fakeCI
}

const registerHead = "# Decisions\n\n"

func atwLine(n int, key, file, cost string) string {
	return "- D" + itoa(n) + " — atw " + key + " — " + file + " — decided: a. Why: b. Cost-if-wrong: " + cost + ". Confidence: high.\n"
}

func userLine(n int, key, file, cost string) string {
	return "- D" + itoa(n) + " — user " + key + " — " + file + " — decided: a. Why: b. Cost-if-wrong: " + cost + ". Confidence: high.\n"
}

func itoa(n int) string { return strconv.Itoa(n) }

// newGateScene is a branch epic/x with a passing verdict and a green CI on HEAD; boundaries are `goMod`, with no Mode line when none.
func newGateScene(t *testing.T, boundaries string) gateScene {
	t.Helper()
	s := newScene(t, baseRoadmap, boundaries)
	g := gateScene{scene: s, ci: &fakeCI{}}
	g.verdict(t, passJudgement, passJudgement)
	g.ci.readings = []CIReading{green(headOf(t, s.dir))}
	return g
}

func (g gateScene) verdict(t *testing.T, conformity, quality string) {
	t.Helper()
	if _, err := writeVerdict(t, g.dir, judged(conformity, quality)); err != nil {
		t.Fatal(err)
	}
}

func (g gateScene) gate(t *testing.T) Gate {
	t.Helper()
	gate, err := CheckGate(GateInput{Dir: g.dir, Epic: g.epic, CI: g.ci})
	if err != nil {
		t.Fatal(err)
	}
	return gate
}

func (g gateScene) strings(t *testing.T) (GateResult, []string) {
	t.Helper()
	gate := g.gate(t)
	var out []string
	for _, l := range gate.Lines {
		out = append(out, l.String())
	}
	return gate.Result, out
}

func (g gateScene) register(t *testing.T, text string) {
	t.Helper()
	put(t, filepath.Join(g.dir, "features/x"), "decisions-and-questions.md", registerHead+text)
}

func noMode() string { return "### CLI API of package `x` — unchanged\n\n" }

func TestGateAllConditionsGreenPasses(t *testing.T) {
	g := newGateScene(t, noMode())
	result, lines := g.strings(t)
	if result != GatePass || len(lines) != 0 {
		t.Fatalf("%s %v", result, lines)
	}
	if g.ci.branches[0] != "epic/x" {
		t.Fatalf("branch %v", g.ci.branches)
	}
}

func TestGateEvaluatesAllFourWithoutStoppingAtTheFirstFailure(t *testing.T) {
	g := newGateScene(t, goRO)
	mkdirPut(t, g.dir, "go/a.go", "changed\n")
	commitAll(t, g.dir)
	g.register(t, atwLine(4, "K1", "f.md", "touches-outside"))
	g.ci.readings = []CIReading{{Head: headOf(t, g.dir), Jobs: []CIJob{{"ci / test", CIFail}, {"ci / build", CIFail}, {"lint", CIPending}}}}
	result, lines := g.strings(t)
	if result != GateFail || len(lines) != 4 {
		t.Fatalf("%s %v", result, lines)
	}
	wantPrefix := []string{"ci: failed ci / build; ci / test", "reviewer: stale reviewed ", "boundaries: failed go read-only touched: go/a.go", "registry: touches-outside D4 line 3"}
	for i, want := range wantPrefix {
		if !strings.HasPrefix(lines[i], want) {
			t.Fatalf("line %d: %q, want prefix %q", i, lines[i], want)
		}
	}
}

func TestGateFailureBeatsAPendingCI(t *testing.T) {
	g := newGateScene(t, noMode())
	g.verdict(t, passJudgement, failJudgement("s", "AC-1"))
	g.ci.readings = []CIReading{{Head: headOf(t, g.dir), Jobs: []CIJob{{"ci", CIPending}}}}
	result, lines := g.strings(t)
	if result != GateFail || len(lines) != 2 || lines[0] != "ci: pending" || !strings.HasPrefix(lines[1], "reviewer: fail quality: s AC-1: no test (a.go:3)") {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGatePendingCIAloneIsPending(t *testing.T) {
	g := newGateScene(t, noMode())
	g.ci.readings = []CIReading{{Head: headOf(t, g.dir), Jobs: []CIJob{{"ci", CIPending}, {"lint", CIPass}}}}
	result, lines := g.strings(t)
	if result != GatePending || strings.Join(lines, "|") != "ci: pending" {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGateCIConditionAnswers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reading func(head string) CIReading
		err     error
		want    string
	}{
		{"red and running on the same head", func(h string) CIReading {
			return CIReading{Head: h, Jobs: []CIJob{{"b", CIFail}, {"a", CIPending}}}
		}, nil, "ci: failed b"},
		{"no run", func(h string) CIReading { return CIReading{Head: h} }, nil, "ci: no run for HEAD"},
		{"stale", func(h string) CIReading { return CIReading{Head: "abc", Jobs: []CIJob{{"a", CIPass}}} }, nil, "ci: stale ran on abc, head HEAD"},
		{"reader error", nil, errors.New("no open pull request (MERGED #4)"), "ci: unreadable no open pull request (MERGED #4)"},
		{"newline of gh stderr", nil, errors.New("boom\nsecond"), "ci: unreadable boom second"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newGateScene(t, noMode())
			head := headOf(t, g.dir)
			if tc.reading != nil {
				g.ci.readings = []CIReading{tc.reading(head)}
			}
			g.ci.err = tc.err
			result, lines := g.strings(t)
			want := strings.ReplaceAll(tc.want, "HEAD", head)
			if result != GateFail || len(lines) != 1 || lines[0] != want {
				t.Fatalf("%s %q want %q", result, lines, want)
			}
		})
	}
}

func TestGateDetachedHeadIsUnreadableWithoutCallingTheReader(t *testing.T) {
	g := newGateScene(t, noMode())
	gitIn(t, g.dir, "checkout", "-q", "--detach")
	result, lines := g.strings(t)
	if result != GateFail || strings.Join(lines, "|") != "ci: unreadable detached HEAD" || g.ci.calls != 0 {
		t.Fatalf("%s %q calls %d", result, lines, g.ci.calls)
	}
}

func TestGateReviewerConditions(t *testing.T) {
	g := newGateScene(t, noMode())
	if err := os.Remove(filepath.Join(g.dir, VerdictFile)); err != nil {
		t.Fatal(err)
	}
	if _, lines := g.strings(t); strings.Join(lines, "|") != "reviewer: missing" {
		t.Fatalf("%q", lines)
	}
	put(t, g.dir, VerdictFile, "{")
	if _, lines := g.strings(t); len(lines) != 1 || !strings.HasPrefix(lines[0], "reviewer: missing invalid: ") {
		t.Fatalf("%q", lines)
	}
	g.verdict(t, passJudgement, passJudgement)
	mkdirPut(t, g.dir, "docs/new.md", "x\n")
	commitAll(t, g.dir)
	g.ci.readings = []CIReading{green(headOf(t, g.dir))}
	if _, lines := g.strings(t); len(lines) != 1 || !strings.HasPrefix(lines[0], "reviewer: stale reviewed ") || !strings.Contains(lines[0], ", head "+headOf(t, g.dir)) {
		t.Fatalf("%q", lines)
	}
}

func TestGateBoundariesRunsOnlyWithAModeLine(t *testing.T) {
	g := newGateScene(t, noMode())
	mkdirPut(t, g.dir, "docs/d.md", "changed\n")
	commitAll(t, g.dir)
	g.verdict(t, passJudgement, passJudgement)
	g.ci.readings = []CIReading{green(headOf(t, g.dir))}
	if result, lines := g.strings(t); result != GatePass || len(lines) != 0 {
		t.Fatalf("no Mode line: %s %q", result, lines)
	}
	ro := newGateScene(t, goRO)
	mkdirPut(t, ro.dir, "go/a.go", "changed\n")
	commitAll(t, ro.dir)
	ro.verdict(t, passJudgement, passJudgement)
	ro.ci.readings = []CIReading{green(headOf(t, ro.dir))}
	if result, lines := ro.strings(t); result != GateFail || len(lines) != 1 || lines[0] != "boundaries: failed go read-only touched: go/a.go" {
		t.Fatalf("%s %q", result, lines)
	}
}

func TestGateRegistry(t *testing.T) {
	touches := atwLine(4, "K1", "f.md", "touches-outside")
	for _, tc := range []struct {
		name, register string
		want           string
	}{
		{"absent", "", ""},
		{"atw touches-outside", touches, "registry: touches-outside D4 line 3"},
		{"overridden by a later user of the same key and file", touches + userLine(5, "K1", "f.md", "reversible-in-story"), ""},
		{"user line before", userLine(3, "K1", "f.md", "reversible-in-story") + atwLine(4, "K1", "f.md", "touches-outside"), "registry: touches-outside D4 line 4"},
		{"user of another key", touches + userLine(5, "K2", "f.md", "reversible-in-story"), "registry: touches-outside D4 line 3"},
		{"user of another file", touches + userLine(5, "K1", "g.md", "reversible-in-story"), "registry: touches-outside D4 line 3"},
		{"user touches-outside never fails", userLine(4, "K1", "f.md", "touches-outside"), ""},
		{"atw cheaper costs pass", atwLine(4, "K1", "f.md", "reversible-in-epic"), ""},
		{"unknown cost", "- D4 — atw K1 — f.md — decided: a. Why: b. Cost-if-wrong: whatever. Confidence: high.\n", "registry: malformed line 3"},
		{"duplicate key", atwLine(4, "K1", "f.md", "reversible-in-epic") + atwLine(5, "K1", "f.md", "reversible-in-epic"), "registry: duplicate-key line 4, first line 3"},
		{"touches-outside then malformed", touches + "- D6 — atw K9 — f.md — decided: a.\n", "registry: touches-outside D4 line 3; malformed line 4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newGateScene(t, noMode())
			if tc.register != "" {
				g.register(t, tc.register)
			}
			result, lines := g.strings(t)
			if tc.want == "" && (result != GatePass || len(lines) != 0) {
				t.Fatalf("%s %q", result, lines)
			}
			if tc.want != "" && (result != GateFail || strings.Join(lines, "|") != tc.want) {
				t.Fatalf("%s %q want %q", result, lines, tc.want)
			}
		})
	}
}

func TestGateWaitEvaluatesAgainEvery30Seconds(t *testing.T) {
	var slept []time.Duration
	defer func(old func(time.Duration)) { gateSleep = old }(gateSleep)
	gateSleep = func(d time.Duration) { slept = append(slept, d) }
	g := newGateScene(t, noMode())
	head := headOf(t, g.dir)
	run := func(seconds int) Gate {
		wait := time.Duration(seconds) * time.Second
		slept, g.ci.calls = nil, 0
		gate, err := CheckGate(GateInput{Dir: g.dir, Epic: g.epic, CI: g.ci, Wait: wait})
		if err != nil {
			t.Fatal(err)
		}
		return gate
	}
	g.ci.readings = []CIReading{{Head: head, Jobs: []CIJob{{"ci", CIPending}}}, green(head)}
	if gate := run(540); gate.Result != GatePass || len(slept) != 1 || slept[0] != 30*time.Second || g.ci.calls != 2 {
		t.Fatalf("%s sleeps %v calls %d", gate.Result, slept, g.ci.calls)
	}
	g.ci.readings = []CIReading{{Head: head, Jobs: []CIJob{{"ci", CIPending}}}}
	if gate := run(90); gate.Result != GatePending || g.ci.calls != 4 || len(slept) != 3 {
		t.Fatalf("%s sleeps %v calls %d", gate.Result, slept, g.ci.calls)
	}
	if gate := run(0); gate.Result != GatePending || g.ci.calls != 1 || len(slept) != 0 {
		t.Fatalf("wait 0: sleeps %v calls %d", slept, g.ci.calls)
	}
	g.ci.readings = []CIReading{{Head: head}, green(head)}
	if gate := run(60); gate.Result != GatePass || g.ci.calls != 2 {
		t.Fatalf("no run then green: %s calls %d", gate.Result, g.ci.calls)
	}
	g.ci.readings = []CIReading{{Head: head}}
	if gate := run(60); gate.Result != GateFail || len(gate.Lines) != 1 || gate.Lines[0].Reason != "no run for" || g.ci.calls != 3 {
		t.Fatalf("no run to the end: %+v calls %d", gate, g.ci.calls)
	}
	g.verdict(t, passJudgement, failJudgement("s", "AC-1"))
	g.ci.readings = []CIReading{{Head: head, Jobs: []CIJob{{"ci", CIPending}}}}
	if gate := run(540); gate.Result != GateFail || g.ci.calls != 1 || len(slept) != 0 {
		t.Fatalf("a red reviewer does not wait: %s sleeps %v calls %d", gate.Result, slept, g.ci.calls)
	}
}

func TestGateWritesNothing(t *testing.T) {
	g := newGateScene(t, goRO)
	g.register(t, atwLine(4, "K1", "f.md", "touches-outside"))
	snapshot := func() string {
		status, _ := runGit(g.dir, "status", "--porcelain", "--ignored")
		refs, _ := runGit(g.dir, "for-each-ref")
		index, _ := runGit(g.dir, "ls-files", "--stage")
		exclude, _ := os.ReadFile(filepath.Join(g.dir, ".git", "info", "exclude"))
		return status + "\n" + refs + "\n" + index + "\n" + string(exclude)
	}
	before := snapshot()
	g.gate(t)
	if after := snapshot(); after != before {
		t.Fatalf("changed:\n%s\n---\n%s", before, after)
	}
}

func TestGateErrors(t *testing.T) {
	g := newGateScene(t, noMode())
	in := GateInput{Dir: t.TempDir(), CI: g.ci}
	if _, err := CheckGate(in); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
	if _, err := CheckGate(GateInput{Dir: g.dir, Epic: "features/x/nope.epic.md", CI: g.ci}); !errors.Is(err, ErrNotEpic) {
		t.Fatalf("%v", err)
	}
	gitIn(t, g.dir, "checkout", "-q", "main")
	if _, err := CheckGate(GateInput{Dir: g.dir, CI: g.ci}); !errors.Is(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
	empty := repoDir(t)
	if _, err := CheckGate(GateInput{Dir: empty, CI: g.ci}); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("no commit: %v", err)
	}
}

func TestGateLineStringHasNoNewline(t *testing.T) {
	line := GateLine{Check: GateCI, Reason: "unreadable", Detail: "a\nb\r\nc"}
	if got := line.String(); got != "ci: unreadable a b  c" {
		t.Fatalf("%q", got)
	}
	if got := (GateLine{Check: GateCI, Reason: "pending"}).String(); got != "ci: pending" {
		t.Fatalf("%q", got)
	}
}

func TestGateWithoutReaderUsesTheReaderOfTheDetectedForge(t *testing.T) {
	g := newGateScene(t, noMode())
	bin := t.TempDir()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Skip("no symlink to git: ", err)
	}
	t.Setenv("PATH", bin)
	for _, tc := range []struct{ origin, want string }{
		{"", "ci: unreadable no remote origin"},
		{"https://git.example.com/o/r.git", "ci: unreadable unknown forge host git.example.com"},
		{"https://github.com/o/r.git", "ci: unreadable gh not found"},
		{"https://gitlab.com/o/r.git", "ci: unreadable glab not found"},
	} {
		if tc.origin != "" {
			if git(t, g.dir, "remote") == "" {
				git(t, g.dir, "remote", "add", "origin", tc.origin)
			}
			git(t, g.dir, "remote", "set-url", "origin", tc.origin)
		}
		gate, err := CheckGate(GateInput{Dir: g.dir, Epic: g.epic})
		if err != nil || len(gate.Lines) != 1 || gate.Lines[0].String() != tc.want {
			t.Errorf("%q: %+v %v, want %q", tc.origin, gate, err, tc.want)
		}
	}
}
