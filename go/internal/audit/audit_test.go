package audit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func str(s string) *string { return &s }

func sample(at time.Time) Line {
	return Line{Kind: KindGit, At: at, Project: "/p", Session: "s1", Agent: str("commit"), Launcher: "rbc:boss", Run: str("a7c3")}
}

func TestAppendWritesOneOrderedLineInTheMonthFile(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 12, 10, 41, 7, 512e6, time.FixedZone("", 3600))
	j := Open(dir, "0.1.0-rc.3")
	if _, err := os.Stat(filepath.Join(dir, "rbc-audit")); err == nil {
		t.Fatal("Open touched the disk")
	}
	if err := j.Append(sample(at)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "rbc-audit", "2026-12.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"v":"0.1.0-rc.3","at":"2026-12-12T10:41:07.512+01:00","project":"/p","session":"s1","kind":"git","agent":"commit","verb":null,"target":null,"feature":null,"launcher":"rbc:boss","run":"a7c3","agentId":null}` + "\n"
	if string(raw) != want {
		t.Fatalf("got  %q\nwant %q", raw, want)
	}
}

func TestFirstLineOfANewMonthCreatesItsFileBesideTheOld(t *testing.T) {
	dir := t.TempDir()
	j := Open(dir, "v")
	_ = j.Append(sample(time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC)))
	_ = j.Append(sample(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)))
	entries, _ := os.ReadDir(filepath.Join(dir, "rbc-audit"))
	if len(entries) != 2 || entries[0].Name() != "2026-11.jsonl" || entries[1].Name() != "2026-12.jsonl" {
		t.Fatalf("%v", entries)
	}
}

func TestALineOf4096BytesOrMoreIsRefusedAndNothingIsWritten(t *testing.T) {
	dir := t.TempDir()
	l := sample(time.Now())
	l.Target = str(strings.Repeat("x", 4096))
	if err := Open(dir, "v").Append(l); !errors.Is(err, ErrTooLong) {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "rbc-audit")); err == nil {
		t.Fatal("folder created for a refused line")
	}
}

func TestAnUnwritableFolderIsAnError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	_ = os.WriteFile(file, nil, 0o644)
	if err := Open(file, "v").Append(sample(time.Now())); err == nil {
		t.Fatal("no error")
	}
}

func TestParallelAppendsLeaveEveryLineWhole(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = Open(dir, "v").Append(sample(at))
		}()
	}
	wg.Wait()
	raw, _ := os.ReadFile(filepath.Join(dir, "rbc-audit", "2026-12.jsonl"))
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(lines) != 40 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, l := range lines {
		var v map[string]any
		if json.Unmarshal([]byte(l), &v) != nil {
			t.Fatalf("torn line %q", l)
		}
	}
}

func TestRelaunchWords(t *testing.T) {
	if strings.Join(RelaunchWords, ",") != "lgtm,lfg,commit,ok" {
		t.Fatal(RelaunchWords)
	}
}

func appended(t *testing.T, l Line) string {
	t.Helper()
	dir := t.TempDir()
	if err := Open(dir, "v").Append(l); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "rbc-audit", l.At.Format("2006-01")+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestTheFieldsOfRunTraceAreOmittedWhenAbsent(t *testing.T) {
	got := appended(t, Line{Kind: KindAgent, At: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)})
	if strings.Contains(got, "parent") || strings.Contains(got, "load") || strings.Contains(got, "tasks") || strings.Contains(got, "active") {
		t.Fatalf("got %s", got)
	}
}

func TestAnEmptyParentIsWrittenAndDiffersFromAnAbsentOne(t *testing.T) {
	empty := ""
	got := appended(t, Line{Kind: KindAgent, At: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), Parent: &empty, Origin: "Agent", ToolUseID: "toolu_01"})
	if !strings.Contains(got, `"parent":"","origin":"Agent"`) || !strings.Contains(got, `"toolUseId":"toolu_01"`) {
		t.Fatalf("got %s", got)
	}
}

func TestARunningLineWritesEmptyListsAndTheKeptTaskFields(t *testing.T) {
	at := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	got := appended(t, Line{Kind: KindRunning, At: at, Active: []ActiveAgent{}, WithTasks: true})
	if !strings.Contains(got, `"active":[]`) || !strings.Contains(got, `"tasks":[]`) {
		t.Fatalf("got %s", got)
	}
	got = appended(t, Line{Kind: KindRunning, At: at, Active: []ActiveAgent{{"a1", "rbc:tddman"}}, Tasks: []Task{{"t1", "local_agent", "running", "rbc:checkbot"}}})
	if !strings.Contains(got, `"active":[{"agentId":"a1","agent":"rbc:tddman"}]`) || !strings.Contains(got, `"tasks":[{"id":"t1","type":"local_agent","status":"running","agentType":"rbc:checkbot"}]`) {
		t.Fatalf("got %s", got)
	}
}

func TestZeroValuesOfSecondsExitBlockedAndLoadAreWritten(t *testing.T) {
	zero, no, load := 0, false, 0.0
	got := appended(t, Line{Kind: KindShell, At: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC), Seconds: &zero, Exit: &zero, Blocked: &no, Load: &load})
	for _, want := range []string{`"blocked":false`, `"seconds":0`, `"exit":0`, `"load":0`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
}
