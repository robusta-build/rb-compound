package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: an epic of a legacy shape, whose Boundaries still carry `Mode :` and `Path :` lines, sits on main; the branch epic/x
// is cut from it. Those lines are prose: the lookup never reads them.

func epicText(blocks string) string {
	return "---\nepic: x\n---\n# Epic\n\n## Boundaries\n\n" + blocks + "\n## Next\n\n### CLI API of package `ignored` — new\n\nMode : read-only\n"
}

type scene struct {
	dir  string
	epic string
}

// newScene commits the epic and sources on main, then branches to epic/x.
func newScene(t *testing.T, boundaries string) scene {
	t.Helper()
	dir := repoDir(t)
	gitIn(t, dir, "checkout", "-q", "-b", "main")
	mkdirPut(t, dir, "features/x/x.epic.md", epicText(boundaries))
	for _, f := range []string{"go/a.go", "go/internal/harness/h.go", "go/core/c.go", "apps/web/w.ts", "docs/d.md"} {
		mkdirPut(t, dir, f, "x\n")
	}
	commitAll(t, dir)
	gitIn(t, dir, "checkout", "-q", "-b", "epic/x")
	return scene{dir: dir, epic: "features/x/x.epic.md"}
}

func mkdirPut(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, dir, name, text)
}

func wantLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const goRO = "### library API of module `go` — unchanged\n\nMode : read-only\nPath : go\n\n"

func (s scene) resolve(t *testing.T, epic string) (string, string, error) {
	t.Helper()
	top, err := runGit(s.dir, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatal(err)
	}
	return resolveEpic(s.dir, epic, top)
}

func TestResolveEpicFindsTheEpicOfTheBranchAndIgnoresItsModeLines(t *testing.T) {
	s := newScene(t, goRO)
	for _, given := range []string{"", s.epic} {
		file, display, err := s.resolve(t, given)
		if err != nil || display != s.epic || !strings.HasSuffix(file, s.epic) {
			t.Fatalf("%q: %s %s %v", given, file, display, err)
		}
	}
}

func TestResolveEpicInvalidUses(t *testing.T) {
	s := newScene(t, goRO)
	for _, given := range []string{"features/x/nope.epic.md", "docs/d.md"} {
		if _, _, err := s.resolve(t, given); !errors.Is(err, ErrNotEpic) {
			t.Fatalf("%s: %v", given, err)
		}
	}
	mkdirPut(t, s.dir, "features/y/x.epic.md", epicText(goRO))
	if _, _, err := s.resolve(t, ""); !errors.Is(err, ErrSeveralEpics) {
		t.Fatalf("%v", err)
	}
	if err := os.RemoveAll(filepath.Join(s.dir, "features")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.resolve(t, ""); !errors.Is(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
	gitIn(t, s.dir, "checkout", "-q", "main")
	if _, _, err := s.resolve(t, ""); !errors.Is(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
}

func TestMergeBaseErrors(t *testing.T) {
	s := newScene(t, goRO)
	if _, err := mergeBase(s.dir, "nope"); !errors.Is(err, ErrNoBase) {
		t.Fatalf("%v", err)
	}
	gitIn(t, s.dir, "branch", "-m", "main", "trunk")
	if _, err := mergeBase(s.dir, ""); !errors.Is(err, ErrNoBase) {
		t.Fatalf("%v", err)
	}
}

func TestMergeBasePrefersDevelopToMain(t *testing.T) {
	s := newScene(t, goRO)
	gitIn(t, s.dir, "branch", "develop", "main")
	mkdirPut(t, s.dir, "docs/d.md", "changed\n")
	commitAll(t, s.dir)
	gitIn(t, s.dir, "checkout", "-q", "develop")
	gitIn(t, s.dir, "merge", "-q", "--ff-only", "epic/x")
	gitIn(t, s.dir, "checkout", "-q", "epic/x")
	want := headOf(t, s.dir)
	if got, err := mergeBase(s.dir, ""); err != nil || got != want {
		t.Fatalf("%s %v, want %s", got, err, want)
	}
}
