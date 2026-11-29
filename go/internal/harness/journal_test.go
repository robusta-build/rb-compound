package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func journalRepo(t *testing.T) string {
	t.Helper()
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git: %v %s", err, out)
	}
	return dir
}

func sampleLine(command string) RefusalLine {
	return RefusalLine{Date: "2026-11-29T10:00:00Z", Source: SourceGuard, Tool: "Bash", Command: command, Reason: "push to protected branch develop refused"}
}

func TestJournalWritesNothingWithoutAStateFile(t *testing.T) {
	dir := journalRepo(t)
	j, err := OpenJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Append(sampleLine("git push origin develop")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, DeniedFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("journal written without a state file: %v", err)
	}
}

func TestJournalOutsideARepository(t *testing.T) {
	if _, err := OpenJournal(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("got %v", err)
	}
}

func TestJournalAppendThenReadBackInOrder(t *testing.T) {
	dir := journalRepo(t)
	if err := os.WriteFile(filepath.Join(dir, StateFile), []byte("not even valid"), 0o644); err != nil {
		t.Fatal(err)
	}
	j, _ := OpenJournal(dir)
	first, second := sampleLine(`git push origin develop && echo "<ok>"`), sampleLine("line\nbreak")
	second.Source = SourceClassifier
	for _, l := range []RefusalLine{first, second} {
		if err := j.Append(l); err != nil {
			t.Fatal(err)
		}
		reader, _ := OpenJournal(dir)
		lines, err := reader.Read()
		if err != nil || lines[len(lines)-1] != l {
			t.Fatalf("line just appended not read back: %v %v", lines, err)
		}
	}
	lines, _ := j.Read()
	if len(lines) != 2 || lines[0] != first || lines[1] != second {
		t.Fatalf("got %v", lines)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, DeniedFile))
	if got := strings.Count(string(raw), "\n"); got != 2 {
		t.Errorf("one JSON object per line expected, %d newlines: %q", got, raw)
	}
	if !strings.HasPrefix(string(raw), `{"date":"2026-11-29T10:00:00Z","source":"guard","tool":"Bash","command":"git push origin develop && echo \"<ok>\"","reason":`) {
		t.Errorf("keys, order or escaping: %q", raw)
	}
}

func TestJournalIsExcludedFromGit(t *testing.T) {
	dir := journalRepo(t)
	_ = os.WriteFile(filepath.Join(dir, StateFile), []byte("{}"), 0o644)
	j, _ := OpenJournal(dir)
	for i := 0; i < 2; i++ {
		if err := j.Append(sampleLine("x")); err != nil {
			t.Fatal(err)
		}
	}
	exclude, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if got := strings.Count(string(exclude), "/"+DeniedFile+"\n"); got != 1 {
		t.Errorf("exclusion written %d times: %q", got, exclude)
	}
	out, _ := exec.Command("git", "-C", dir, "status", "--porcelain", "--", DeniedFile).Output()
	if len(out) != 0 {
		t.Errorf("journal visible to git: %q", out)
	}
}

func TestJournalReadNoFileIsEmptyAndMalformedLineIsNamed(t *testing.T) {
	dir := journalRepo(t)
	j, _ := OpenJournal(dir)
	if lines, err := j.Read(); err != nil || len(lines) != 0 {
		t.Fatalf("got %v %v", lines, err)
	}
	_ = os.WriteFile(filepath.Join(dir, DeniedFile), []byte(`{"date":"d","source":"guard","tool":"t","command":"c","reason":"r"}`+"\nnope\n"), 0o644)
	_, err := j.Read()
	var field *FieldError
	if !errors.As(err, &field) || field.Field != "line 2" {
		t.Fatalf("got %v", err)
	}
}
