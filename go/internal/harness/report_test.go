package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const validReport = `{"version":1,"agent":"rbc:tddman","story":"run-report","status":"DONE",
"files":["a.go"],"commands":["go test"],"tests":{"passed":3,"failed":0},
"ruled":[{"decided":"x","why":"y","costIfWrong":"reversible-in-story","origin":"OQ-1"}]}`

var at0 = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func openReports(t *testing.T) (ReportStore, string) {
	t.Helper()
	dir := newRepo(t)
	rs, err := OpenReports(dir)
	if err != nil {
		t.Fatal(err)
	}
	return rs, dir
}

func writeReport(t *testing.T, rs ReportStore, id, content string) {
	t.Helper()
	path, err := rs.Path(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readReport(t *testing.T, rs ReportStore, id string) map[string]any {
	t.Helper()
	path, _ := rs.Path(id)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestOpenReportsOutsideARepository(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if _, err := OpenReports(dir); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("got %v", err)
	}
}

func TestPathIsAbsoluteUnderTheWorktreeRoot(t *testing.T) {
	rs, dir := openReports(t)
	got, err := rs.Path("a1")
	if err != nil || got != filepath.Join(dir, ".harness-reports", "a1.json") {
		t.Fatalf("got %q %v", got, err)
	}
}

func TestPathRefusesAnUnsafeAgentID(t *testing.T) {
	rs, _ := openReports(t)
	for _, id := range []string{"", ".hidden", "a/b", `a\b`, "..", "a..b"} {
		if _, err := rs.Path(id); !errors.Is(err, ErrInvalidAgentID) {
			t.Errorf("%q: got %v", id, err)
		}
	}
}

func TestBeginCreatesTheFolderAndExcludesItFromGit(t *testing.T) {
	rs, dir := openReports(t)
	if _, err := rs.Begin("a1", at0, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness-reports", ".runs", "a1.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := rs.Begin("a2", at0, ""); err != nil {
		t.Fatal(err)
	}
	exclude, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if n := strings.Count(string(exclude), "/.harness-reports/\n"); n != 1 {
		t.Errorf("exclude lines %d in %q", n, exclude)
	}
	if out := git(t, dir, "status", "--porcelain"); out != "" {
		t.Errorf("status %q", out)
	}
}

func TestBeginKeepsTheStartOfARunNotEnded(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	_, _ = rs.Begin("a1", at0.Add(time.Hour), "")
	writeReport(t, rs, "a1", validReport)
	if err := rs.Complete("a1", at0.Add(90*time.Second)); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if m["start"] != "2026-11-29T10:00:00Z" || m["seconds"].(float64) != 90 {
		t.Errorf("measured %v", m)
	}
}

func TestBeginAfterAnEndedRunArchivesTheReport(t *testing.T) {
	rs, dir := openReports(t)
	for i := 0; i < 3; i++ {
		start := at0.Add(time.Duration(i) * time.Hour)
		if _, err := rs.Begin("a1", start, ""); err != nil {
			t.Fatal(err)
		}
		if ended, _ := rs.Ended("a1"); ended {
			t.Fatalf("run %d starts ended", i)
		}
		writeReport(t, rs, "a1", validReport)
		if err := rs.Complete("a1", start.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if ended, _ := rs.Ended("a1"); !ended {
			t.Fatalf("run %d not ended", i)
		}
	}
	for _, name := range []string{"a1.json", "a1.1.json", "a1.2.json"} {
		if _, err := os.Stat(filepath.Join(dir, ".harness-reports", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if m["start"] != "2026-11-29T12:00:00Z" {
		t.Errorf("new run start %v", m["start"])
	}
}

func TestCheckFaults(t *testing.T) {
	rs, _ := openReports(t)
	if err := rs.Check("a1"); !errors.Is(err, ErrNoReport) {
		t.Fatalf("absent: %v", err)
	}
	cases := map[string]struct{ content, field string }{
		"not json":      {`nope`, "json"},
		"trailing data": {validReport + ` {}`, "json"},
		"unknown field": {strings.Replace(validReport, `"version":1,`, `"version":1,"extra":1,`, 1), "extra"},
		"missing story": {strings.Replace(validReport, `"story":"run-report",`, ``, 1), "story"},
		"missing ruled": {`{"version":1,"agent":"a","story":"s","status":"DONE","files":[],"commands":[],"tests":{"passed":0,"failed":0}}`, "ruled"},
		"version 2":     {strings.Replace(validReport, `"version":1`, `"version":2`, 1), "version"},
		"blank agent":   {strings.Replace(validReport, `"rbc:tddman"`, `" "`, 1), "agent"},
		"blank story":   {strings.Replace(validReport, `"run-report"`, `""`, 1), "story"},
		"bad status":    {strings.Replace(validReport, `"DONE"`, `"FINE"`, 1), "status"},
		"blank decided": {strings.Replace(validReport, `"decided":"x"`, `"decided":""`, 1), "ruled[0].decided"},
		"bad cost":      {strings.Replace(validReport, `reversible-in-story`, `cheap`, 1), "ruled[0].costIfWrong"},
	}
	for name, c := range cases {
		writeReport(t, rs, "a1", c.content)
		var fe *FieldError
		if err := rs.Check("a1"); !errors.As(err, &fe) || fe.Field != c.field {
			t.Errorf("%s: got %v want field %s", name, err, c.field)
		}
	}
}

func TestCheckAcceptsEachStatusAndMeasuredFromTheAgent(t *testing.T) {
	rs, _ := openReports(t)
	for _, s := range []string{"DONE", "DONE_WITH_CONCERNS", "NEEDS_CONTEXT", "BLOCKED"} {
		writeReport(t, rs, "a1", strings.Replace(validReport, `"DONE"`, `"`+s+`"`, 1))
		if err := rs.Check("a1"); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	writeReport(t, rs, "a1", strings.Replace(validReport, `"ruled"`, `"measured":{"start":"x","end":"y","seconds":1},"missing":true,"ruled"`, 1))
	if err := rs.Check("a1"); err != nil {
		t.Errorf("agent measured: %v", err)
	}
}

func TestCompleteReplacesTheMeasuredPartOfTheAgent(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	writeReport(t, rs, "a1", strings.Replace(validReport, `"ruled"`, `"measured":{"start":"fake","end":"fake","seconds":9999},"missing":true,"ruled"`, 1))
	if err := rs.Complete("a1", at0.Add(1049*time.Second)); err != nil {
		t.Fatal(err)
	}
	r := readReport(t, rs, "a1")
	m := r["measured"].(map[string]any)
	if m["start"] != "2026-11-29T10:00:00Z" || m["end"] != "2026-11-29T10:17:29Z" || m["seconds"].(float64) != 1049 {
		t.Errorf("measured %v", m)
	}
	if _, ok := r["missing"]; ok {
		t.Errorf("missing kept: %v", r["missing"])
	}
	if r["story"] != "run-report" {
		t.Errorf("declared part lost: %v", r)
	}
}

func TestCompleteWithoutARecordedStartWritesTheEndOnly(t *testing.T) {
	rs, _ := openReports(t)
	writeReport(t, rs, "a1", validReport)
	if err := rs.Complete("a1", at0); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if _, ok := m["start"]; ok {
		t.Errorf("start invented: %v", m)
	}
	if _, ok := m["seconds"]; ok {
		t.Errorf("seconds invented: %v", m)
	}
	if m["end"] != "2026-11-29T10:00:00Z" {
		t.Errorf("end %v", m["end"])
	}
}

func TestSecondsNeverNegativeAndWholeSeconds(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	writeReport(t, rs, "a1", validReport)
	if err := rs.Complete("a1", at0.Add(-5*time.Second)); err != nil {
		t.Fatal(err)
	}
	if s := readReport(t, rs, "a1")["measured"].(map[string]any)["seconds"].(float64); s != 0 {
		t.Errorf("seconds %v", s)
	}
	_, _ = rs.Begin("b", at0, "")
	writeReport(t, rs, "b", validReport)
	_ = rs.Complete("b", at0.Add(1999*time.Millisecond))
	if s := readReport(t, rs, "b")["measured"].(map[string]any)["seconds"].(float64); s != 1 {
		t.Errorf("seconds %v", s)
	}
}

func TestRefuseCountsUpToTheBudget(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	for want := 2; want >= 0; want-- {
		left, err := rs.Refuse("a1", 3)
		if err != nil || left != want {
			t.Fatalf("want %d got %d %v", want, left, err)
		}
	}
	if _, err := rs.Refuse("a1", 3); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("got %v", err)
	}
}

func TestRefuseWithoutARecordCreatesOneWithoutStart(t *testing.T) {
	rs, _ := openReports(t)
	if left, err := rs.Refuse("a1", 3); err != nil || left != 2 {
		t.Fatalf("%d %v", left, err)
	}
	writeReport(t, rs, "a1", validReport)
	_ = rs.Complete("a1", at0)
	if _, ok := readReport(t, rs, "a1")["measured"].(map[string]any)["start"]; ok {
		t.Error("start invented")
	}
}

func TestMissingWritesTheStubAndEndsTheRun(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	writeReport(t, rs, "a1", `garbage`)
	if err := rs.Missing("a1", "rbc:tddman", at0.Add(10*time.Second), "no report"); err != nil {
		t.Fatal(err)
	}
	r := readReport(t, rs, "a1")
	if r["missing"] != true || r["fault"] != "no report" || r["agent"] != "rbc:tddman" || r["version"].(float64) != 1 {
		t.Errorf("stub %v", r)
	}
	if r["measured"].(map[string]any)["seconds"].(float64) != 10 {
		t.Errorf("measured %v", r["measured"])
	}
	if _, ok := r["story"]; ok {
		t.Errorf("stub carries story: %v", r)
	}
	if ended, _ := rs.Ended("a1"); !ended {
		t.Error("run not ended")
	}
}

func TestEndedIsFalseWithoutRecord(t *testing.T) {
	rs, _ := openReports(t)
	if ended, err := rs.Ended("a1"); ended || err != nil {
		t.Fatalf("%v %v", ended, err)
	}
}

func TestTheStoreNeverTouchesTheStateFile(t *testing.T) {
	rs, dir := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	_, _ = rs.Refuse("a1", 3)
	if _, err := os.Stat(filepath.Join(dir, StateFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("state file: %v", err)
	}
}
