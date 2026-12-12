package harness

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var runIDPattern = regexp.MustCompile(`^\d{8}T\d{6}Z-[0-9a-f]{4}$`)

var runAt = time.Date(2026, 12, 12, 10, 15, 0, 0, time.UTC)

func runKeyOf(t *testing.T, dir string) map[string]any {
	t.Helper()
	m := map[string]any{}
	if err := json.Unmarshal(readFile(t, dir), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestStartRunWritesARunOnlyFileWithoutState(t *testing.T) {
	s, dir := openRepo(t)
	got, err := s.StartRun("feat", runAt, false)
	if err != nil || got.Resumed || !runIDPattern.MatchString(got.ID) || !strings.HasPrefix(got.ID, "20261212T101500Z-") {
		t.Fatalf("got %+v %v", got, err)
	}
	m := runKeyOf(t, dir)
	if len(m) != 1 || m["run"] == nil {
		t.Fatalf("file %v", m)
	}
	if _, err := s.Read(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("a run-only file reads as no state, got %v", err)
	}
	if id := s.Run(); id == nil || *id != got.ID {
		t.Fatalf("run %v", id)
	}
	exclude := git(t, dir, "rev-parse", "--git-path", "info/exclude")
	raw, _ := os.ReadFile(filepath.Join(dir, exclude))
	if !strings.Contains(string(raw), "/"+StateFile+"*") {
		t.Fatalf("exclude %q", raw)
	}
}

func TestStartRunResumesTheSameTarget(t *testing.T) {
	s, _ := openRepo(t)
	first, _ := s.StartRun("feat", runAt, false)
	second, err := s.StartRun("feat", runAt.Add(time.Hour), false)
	if err != nil || !second.Resumed || second.ID != first.ID {
		t.Fatalf("got %+v %v", second, err)
	}
}

func TestStartRunRefusesAnotherTargetUnlessReset(t *testing.T) {
	s, dir := openRepo(t)
	first, _ := s.StartRun("feat", runAt, false)
	before := readFile(t, dir)
	_, err := s.StartRun("other", runAt.Add(time.Hour), false)
	var open *RunOpenError
	if !errors.Is(err, ErrRunOpen) || !errors.As(err, &open) || open.ID != first.ID || open.Target != "feat" {
		t.Fatalf("got %v", err)
	}
	if string(readFile(t, dir)) != string(before) {
		t.Fatal("a refusal writes nothing")
	}
	reset, err := s.StartRun("other", runAt.Add(time.Hour), true)
	if err != nil || reset.Resumed || reset.ID == first.ID {
		t.Fatalf("got %+v %v", reset, err)
	}
}

func TestStartRunKeepsAnExistingStateAndAddsTheKey(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	got, err := s.StartRun("B6", runAt, false)
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.Read()
	if err != nil || st.Run == nil || st.Run.ID != got.ID || st.Run.Target != "B6" || st.Target != "B6" {
		t.Fatalf("got %+v %v", st, err)
	}
	if runKeyOf(t, dir)["run"] == nil {
		t.Fatal("run key written")
	}
}

func TestLaunchKeepsTheRunKeyInEveryOutcome(t *testing.T) {
	s, _ := openRepo(t)
	got, _ := s.StartRun("B6", runAt, false)
	for _, c := range []struct {
		target string
		reset  bool
	}{{"B6", false}, {"B6", false}, {"B7", false}, {"B7", true}} {
		launch(t, s, ATW, c.target, c.reset)
		if id := s.Run(); id == nil || *id != got.ID {
			t.Fatalf("launch %+v lost the run key: %v", c, id)
		}
	}
}

func TestLaunchOverARunOnlyFileIsFresh(t *testing.T) {
	s, _ := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if l := launch(t, s, ATW, "B6", false); l.Outcome != Fresh {
		t.Fatalf("got %+v", l)
	}
}

func TestUpdateOnARunOnlyFileReadsAbsent(t *testing.T) {
	s, _ := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if _, err := s.Sync(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
}

func TestFinishRemovesTheRunKeyOfAState(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	_, _ = s.StartRun("B6", runAt, false)
	if err := s.Finish(); err != nil {
		t.Fatal(err)
	}
	st, err := s.Read()
	if err != nil || !st.Finished || st.Run != nil {
		t.Fatalf("got %+v %v", st, err)
	}
	if s.Run() != nil {
		t.Fatal("no run id after finish")
	}
	if runKeyOf(t, dir)["run"] != nil {
		t.Fatal("key removed from the file")
	}
	again, _ := s.StartRun("B6", runAt.Add(time.Hour), false)
	if again.Resumed {
		t.Fatal("a new run after a finished one")
	}
}

func TestFinishDeletesARunOnlyFile(t *testing.T) {
	s, dir := openRepo(t)
	_, _ = s.StartRun("B6", runAt, false)
	if err := s.Finish(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); !os.IsNotExist(err) {
		t.Fatalf("file still there: %v", err)
	}
}

func TestRunIsNilWithoutKeyOrWithAnUnreadableFile(t *testing.T) {
	s, dir := openRepo(t)
	if s.Run() != nil {
		t.Fatal("no file")
	}
	_ = os.WriteFile(filepath.Join(dir, StateFile), []byte("{not json"), 0o644)
	if s.Run() != nil {
		t.Fatal("unreadable file")
	}
}

func TestBeginRecordsTheRunAndMeasuredCarriesIt(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "20261212T101500Z-3f9a")
	writeReport(t, rs, "a1", validReport)
	if err := rs.Complete("a1", at0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if m["run"] != "20261212T101500Z-3f9a" {
		t.Fatalf("measured %v", m)
	}
}

func TestMissingWritesAnEmptyRunWithoutRunKey(t *testing.T) {
	rs, _ := openReports(t)
	_, _ = rs.Begin("a1", at0, "")
	if err := rs.Missing("a1", "rbc:tddman", at0.Add(time.Minute), "no report"); err != nil {
		t.Fatal(err)
	}
	m := readReport(t, rs, "a1")["measured"].(map[string]any)
	if v, ok := m["run"]; !ok || v != "" {
		t.Fatalf("measured %v", m)
	}
}

func TestARunOnlyFileIsValidJSONWhateverTheTarget(t *testing.T) {
	s, dir := openRepo(t)
	target := "a\x01b\"\\é"
	if _, err := s.StartRun(target, runAt, false); err != nil {
		t.Fatal(err)
	}
	m := runKeyOf(t, dir)
	if m["run"].(map[string]any)["target"] != target {
		t.Fatalf("got %v", m)
	}
}
