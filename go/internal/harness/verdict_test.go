package harness

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Scenario of reference: a reviewer hands a pass on conformity and a fail on quality for the head
// of the branch; the file stamps that head, then any new commit makes it stale.

func errorsIs(err, target error) bool { return errors.Is(err, target) }

const passJudgement = `{"result":"pass","gaps":[]}`

func failJudgement(story, ac string) string {
	return `{"result":"fail","gaps":[{"what":"no test","evidence":"a.go:3","story":"` + story + `","ac":"` + ac + `"}]}`
}

func judged(conformity, quality string) string {
	return `{"conformity":` + conformity + `,"quality":` + quality + `}`
}

var verdictNow = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func committedRepo(t *testing.T) string {
	t.Helper()
	dir := repoDir(t)
	mkdirPut(t, dir, "a.txt", "a\n")
	commitAll(t, dir)
	return dir
}

func headOf(t *testing.T, dir string) string {
	t.Helper()
	out, err := runGit(dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func writeVerdict(t *testing.T, dir, input string) (Verdict, error) {
	t.Helper()
	return WriteVerdict(dir, strings.NewReader(input), verdictNow)
}

func TestWriteVerdictStampsHeadAndTimeAndExcludesTheFileFromGit(t *testing.T) {
	dir := committedRepo(t)
	v, err := writeVerdict(t, dir, judged(passJudgement, passJudgement))
	if err != nil {
		t.Fatal(err)
	}
	if v.Version != 1 || v.Head != headOf(t, dir) || v.Written != "2026-11-29T10:00:00Z" {
		t.Fatalf("%+v", v)
	}
	if status, _ := runGit(dir, "status", "--porcelain"); status != "" {
		t.Fatalf("verdict file visible to git: %q", status)
	}
	check, err := CheckVerdict(dir)
	if err != nil || check.State != VerdictPassed || len(check.Lines()) != 0 {
		t.Fatalf("%+v %v", check, err)
	}
}

func TestWriteVerdictRefusesInvalidShapesAndWritesNothing(t *testing.T) {
	dir := committedRepo(t)
	cases := map[string]struct{ input, field string }{
		"fail with no gap":      {judged(`{"result":"fail","gaps":[]}`, passJudgement), "verdict.conformity.gaps"},
		"pass with a gap":       {judged(passJudgement, `{"result":"pass","gaps":[{"what":"w","evidence":"e"}]}`), "verdict.quality.gaps"},
		"one judgement only":    {`{"conformity":` + passJudgement + `}`, "verdict.quality"},
		"unknown result":        {judged(`{"result":"maybe","gaps":[]}`, passJudgement), "verdict.conformity.result"},
		"blank what":            {judged(passJudgement, `{"result":"fail","gaps":[{"what":" ","evidence":"e"}]}`), "verdict.quality.gaps[0].what"},
		"blank evidence":        {judged(passJudgement, `{"result":"fail","gaps":[{"what":"w","evidence":""}]}`), "verdict.quality.gaps[0].evidence"},
		"head field refused":    {`{"head":"abc","conformity":` + passJudgement + `,"quality":` + passJudgement + `}`, "head"},
		"written field refused": {`{"written":"x","conformity":` + passJudgement + `,"quality":` + passJudgement + `}`, "written"},
		"not json":              {`nope`, "json"},
	}
	for name, c := range cases {
		_, err := writeVerdict(t, dir, c.input)
		var field *FieldError
		if !errors.As(err, &field) || !strings.HasPrefix(field.Field, c.field) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if check, _ := CheckVerdict(dir); check.State != VerdictMissing || check.Invalid != "" {
		t.Fatalf("a refused input wrote a file: %+v", check)
	}
}

func TestWriteVerdictOutsideARepositoryOrWithoutCommit(t *testing.T) {
	if _, err := writeVerdict(t, t.TempDir(), judged(passJudgement, passJudgement)); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
	if _, err := writeVerdict(t, repoDir(t), judged(passJudgement, passJudgement)); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}

func TestCheckVerdictMissingWhenNoFile(t *testing.T) {
	dir := committedRepo(t)
	check, err := CheckVerdict(dir)
	if err != nil || check.State != VerdictMissing || check.Verdict != nil || check.Head != headOf(t, dir) {
		t.Fatalf("%+v %v", check, err)
	}
	wantLines(t, check.Lines(), "missing")
}

func TestCheckVerdictInvalidFileReadsMissingWithTheFieldError(t *testing.T) {
	dir := committedRepo(t)
	mkdirPut(t, dir, VerdictFile, `{"version":1,"head":"`+headOf(t, dir)+`","written":"x","conformity":{"result":"fail","gaps":[]},"quality":`+passJudgement+`}`)
	check, err := CheckVerdict(dir)
	if err != nil || check.State != VerdictMissing || !strings.HasPrefix(check.Invalid, "verdict.conformity.gaps") {
		t.Fatalf("%+v %v", check, err)
	}
	if lines := check.Lines(); len(lines) != 2 || lines[0] != "missing" || !strings.HasPrefix(lines[1], "invalid: verdict.conformity.gaps") {
		t.Fatalf("%v", lines)
	}
}

func TestCheckVerdictStaleAfterANewHeadEvenWithTheSameTree(t *testing.T) {
	dir := committedRepo(t)
	v, _ := writeVerdict(t, dir, judged(passJudgement, passJudgement))
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "same tree")
	check, err := CheckVerdict(dir)
	if err != nil || check.State != VerdictStale {
		t.Fatalf("%+v %v", check, err)
	}
	wantLines(t, check.Lines(), "stale", "reviewed "+v.Head+", head "+headOf(t, dir))
}

func TestCheckVerdictFailListsGapsAndStaleWinsOverFail(t *testing.T) {
	dir := committedRepo(t)
	writeVerdict(t, dir, judged(failJudgement("features/x/s/s.story.md", "AC-X-1"), `{"result":"fail","gaps":[{"what":"dead code","evidence":"b.go:9"}]}`))
	check, _ := CheckVerdict(dir)
	if check.State != VerdictFailed {
		t.Fatalf("%+v", check)
	}
	wantLines(t, check.Lines(), "fail",
		"conformity: features/x/s/s.story.md AC-X-1: no test (a.go:3)",
		"quality: dead code (b.go:9)")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "next")
	if again, _ := CheckVerdict(dir); again.State != VerdictStale {
		t.Fatalf("%+v", again)
	}
}

func TestCheckVerdictWritesNothing(t *testing.T) {
	dir := committedRepo(t)
	CheckVerdict(dir)
	if status, _ := runGit(dir, "status", "--porcelain", "--ignored"); status != "" {
		t.Fatalf("%q", status)
	}
}

func TestCheckVerdictOutsideARepository(t *testing.T) {
	if _, err := CheckVerdict(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}
