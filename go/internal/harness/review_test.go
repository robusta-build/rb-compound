package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: epic x on branch epic/x, forked from main. Its story s declares infix X
// and the criteria AC-X-1 and AC-X-2. The branch adds go/a.go and go/a_test.go (citing AC-X-1);
// a run report of agent "tdd-1" lists both files and cites AC-X-2.

const storyBody = "# S\n\n- AC-X-1 : first\n- AC-X-2 : second\n"

func storyWith(infix, body string) string {
	if infix == "" {
		return "---\nlastUpdate: '2026-11-29'\n---\n" + body
	}
	return "---\ninfix: " + infix + "\n---\n" + body
}

type reviewScene struct{ dir string }

func newReviewScene(t *testing.T, epicBlocks string) reviewScene {
	t.Helper()
	dir := repoDir(t)
	gitIn(t, dir, "checkout", "-q", "-b", "main")
	mkdirPut(t, dir, "features/x/x.epic.md", epicText(epicBlocks))
	mkdirPut(t, dir, "features/x/s/s.story.md", storyWith("X", storyBody))
	mkdirPut(t, dir, "base.txt", "base\n")
	commitAll(t, dir)
	gitIn(t, dir, "checkout", "-q", "-b", "epic/x")
	return reviewScene{dir}
}

func (s reviewScene) commit(t *testing.T, files map[string]string) {
	t.Helper()
	for name, text := range files {
		mkdirPut(t, s.dir, name, text)
	}
	commitAll(t, s.dir)
}

func (s reviewScene) work(t *testing.T) {
	t.Helper()
	s.commit(t, map[string]string{"go/a.go": "package a\n", "go/a_test.go": "// AC-X-1\npackage a\n"})
}

func reportJSON(files ...string) string {
	quoted := make([]string, len(files))
	for i, f := range files {
		quoted[i] = `"` + strings.ReplaceAll(f, `\`, `\\`) + `"`
	}
	return `{"version":1,"agent":"tddman","story":"s","status":"DONE","files":[` + strings.Join(quoted, ",") +
		`],"commands":["go test AC-X-2"],"tests":{"passed":1,"failed":0},"ruled":[]}`
}

func (s reviewScene) report(t *testing.T, id, text string) {
	t.Helper()
	mkdirPut(t, s.dir, filepath.Join(ReportsDir, runsDir, id+".json"), `{"refusals":0,"ended":true}`)
	if text != "" {
		mkdirPut(t, s.dir, filepath.Join(ReportsDir, id+".json"), text)
	}
}

func (s reviewScene) lines(t *testing.T) []string {
	t.Helper()
	failures, err := CheckReport(ReviewInput{Dir: s.dir, Epic: "features/x/x.epic.md"})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range failures {
		out = append(out, f.Line())
	}
	return out
}

func (s reviewScene) green(t *testing.T) {
	t.Helper()
	s.work(t)
	s.report(t, "tdd-1", reportJSON("go/a.go", "go/a_test.go"))
}

func TestCheckReportPassesWhenReportsMatchTheDiffAndEveryACIsCited(t *testing.T) {
	s := newReviewScene(t, "")
	s.green(t)
	wantLines(t, s.lines(t))
}

func TestCheckReportEmptyNetDiffIsAloneAndNamesTheBase(t *testing.T) {
	s := newReviewScene(t, "")
	s.report(t, "tdd-1", "")
	got := s.lines(t)
	if len(got) != 1 || !strings.HasPrefix(got[0], "empty review: no committed change since ") {
		t.Fatalf("%v", got)
	}
}

func TestCheckReportUntrackedAndStagedFilesAreNotRead(t *testing.T) {
	s := newReviewScene(t, "")
	mkdirPut(t, s.dir, "go/untracked.go", "x\n")
	if got := s.lines(t); len(got) != 1 || !strings.HasPrefix(got[0], "empty review") {
		t.Fatalf("%v", got)
	}
}

func TestCheckReportMissingReportAndStub(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.report(t, "tdd-1", reportJSON("go/a.go", "go/a_test.go"))
	s.report(t, "tdd-2", "")
	s.report(t, "tdd-3", `{"version":1,"agent":"tddman","missing":true,"fault":"none","measured":null}`)
	wantLines(t, s.lines(t), "report tdd-2: missing", "report tdd-3: missing")
}

func TestCheckReportInvalidReportNamesFieldAndRule(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.report(t, "tdd-1", strings.Replace(reportJSON("go/a.go", "go/a_test.go"), `"status":"DONE"`, `"status":"WRONG"`, 1))
	got := s.lines(t)
	if len(got) < 1 || got[0] != "report tdd-1: invalid status: must be DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT or BLOCKED" {
		t.Fatalf("%v", got)
	}
}

func TestCheckReportArchivedReportsAreNeverRead(t *testing.T) {
	s := newReviewScene(t, "")
	s.green(t)
	mkdirPut(t, s.dir, filepath.Join(ReportsDir, "tdd-1.1.json"), `{"not":"a report"}`)
	wantLines(t, s.lines(t))
}

func TestCheckReportReportedFileTouchedByNoCommitFails(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.report(t, "tdd-1", reportJSON("go/a.go", "go/a_test.go", "./base.txt", "ghost.go", "/outside/elsewhere.go"))
	wantLines(t, s.lines(t),
		"report tdd-1: /outside/elsewhere.go changed by no commit of the branch",
		"report tdd-1: base.txt changed by no commit of the branch",
		"report tdd-1: ghost.go changed by no commit of the branch")
}

func TestCheckReportFileChangedThenRevertedStaysTouched(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.commit(t, map[string]string{"base.txt": "changed\n"})
	s.commit(t, map[string]string{"base.txt": "base\n"})
	s.report(t, "tdd-1", reportJSON("go/a.go", "go/a_test.go", "base.txt"))
	wantLines(t, s.lines(t))
}

func TestCheckReportAbsolutePathInsideTheWorktreeAndBackslashesAreNormalized(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.report(t, "tdd-1", reportJSON(filepath.Join(s.dir, "go", "a.go"), `go\a_test.go`))
	wantLines(t, s.lines(t))
}

func TestCheckReportDiffFileInNoReportOutsideTheExemptions(t *testing.T) {
	s := newReviewScene(t, "")
	s.green(t)
	s.commit(t, map[string]string{
		"go/bin/rb-compound":                    "bin\n",
		".harness-state.json":                   "{}\n",
		".harness-verdict.json":                 "{}\n",
		"features/x/decisions-and-questions.md": "d\n",
		"features/y/decisions-and-questions.md": "d\n",
		"go/b.go":                               "b\n",
	})
	wantLines(t, s.lines(t), "diff: features/y/decisions-and-questions.md in no report", "diff: go/b.go in no report")
}

func TestCheckReportACCitedOnlyByAPrefixOfAnotherIsNamed(t *testing.T) {
	s := newReviewScene(t, "")
	s.commit(t, map[string]string{"go/a.go": "x\n", "go/a_test.go": "// AC-X-10\n"})
	s.report(t, "tdd-1", strings.Replace(reportJSON("go/a.go", "go/a_test.go"), "AC-X-2", "none", 1))
	wantLines(t, s.lines(t),
		"AC AC-X-1 (features/x/s/s.story.md): cited by no test and no report",
		"AC AC-X-2 (features/x/s/s.story.md): cited by no test and no report")
}

func TestCheckReportACCitedOnlyInAReportPasses(t *testing.T) {
	s := newReviewScene(t, "")
	s.commit(t, map[string]string{"docs/d.md": "# doc\n"})
	s.report(t, "doc-1", strings.Replace(reportJSON("docs/d.md"), "AC-X-2", "AC-X-1 AC-X-2", 1))
	wantLines(t, s.lines(t))
}

func TestCheckReportStoryWithoutInfixOrWithoutACIsNamedAndNoACIsInvented(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	s.report(t, "tdd-1", reportJSON("go/a.go", "go/a_test.go", "features/x/n/n.story.md", "features/x/m/m.story.md"))
	s.commit(t, map[string]string{
		"features/x/n/n.story.md":        storyWith("", storyBody),
		"features/x/m/m.story.md":        storyWith("M", "# no criteria\n"),
		"features/x/__done/d/d.story.md": storyWith("", "# archived\n"),
	})
	wantLines(t, s.lines(t),
		"diff: features/x/__done/d/d.story.md in no report",
		"story features/x/n/n.story.md: no infix",
		"story features/x/m/m.story.md: no AC")
}

const goModNoPath = "### library API of module `go` — modified\n\nMode : modifiable-by-this-epic\n\n"

func TestCheckReportBoundariesRunOnlyWhenTheEpicCarriesAModeLine(t *testing.T) {
	withMode := newReviewScene(t, goModNoPath)
	withMode.green(t)
	wantLines(t, withMode.lines(t), "boundaries: library API of module `go` — modified has no path")

	without := newReviewScene(t, "### CLI API of package `harness` — modified\n\nNo mode here.\n\n")
	without.green(t)
	wantLines(t, without.lines(t))
}

func TestCheckReportLinesFollowTheGroupOrder(t *testing.T) {
	s := newReviewScene(t, goModNoPath)
	s.commit(t, map[string]string{"go/a.go": "x\n"})
	s.report(t, "tdd-2", "")
	s.report(t, "tdd-1", strings.Replace(reportJSON("go/a.go", "ghost.go"), "AC-X-2", "none", 1))
	got := s.lines(t)
	want := []string{
		"report tdd-2: missing",
		"report tdd-1: ghost.go changed by no commit of the branch",
		"AC AC-X-1 (features/x/s/s.story.md): cited by no test and no report",
		"AC AC-X-2 (features/x/s/s.story.md): cited by no test and no report",
		"boundaries: library API of module `go` — modified has no path",
	}
	wantLines(t, got, want...)
}

func TestCheckReportInvalidUses(t *testing.T) {
	outside := t.TempDir()
	if _, err := CheckReport(ReviewInput{Dir: outside}); !errorsIs(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
	s := newReviewScene(t, "")
	if _, err := CheckReport(ReviewInput{Dir: s.dir, Epic: "features/x/s/s.story.md"}); !errorsIs(err, ErrNotEpic) {
		t.Fatalf("%v", err)
	}
	gitIn(t, s.dir, "checkout", "-q", "-b", "other")
	if _, err := CheckReport(ReviewInput{Dir: s.dir}); !errorsIs(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
	gitIn(t, s.dir, "checkout", "-q", "epic/x")
	gitIn(t, s.dir, "branch", "-q", "-m", "main", "trunk")
	if _, err := CheckReport(ReviewInput{Dir: s.dir}); !errorsIs(err, ErrNoBase) {
		t.Fatalf("%v", err)
	}
}

func TestCheckReportSameWorktreeSameOutputAndNothingWritten(t *testing.T) {
	s := newReviewScene(t, "")
	s.work(t)
	before, _ := os.ReadDir(s.dir)
	a, b := s.lines(t), s.lines(t)
	after, _ := os.ReadDir(s.dir)
	if strings.Join(a, "|") != strings.Join(b, "|") || len(before) != len(after) {
		t.Fatalf("%v %v", a, b)
	}
}
