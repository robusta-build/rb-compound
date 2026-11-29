package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: the epic declares `go` read-only except the package go/internal/harness,
// and `web` (apps/web) read-only; every block carries a Path line, no configuration file exists.

func epicText(blocks string) string {
	return "---\nepic: x\n---\n# Epic\n\n## Boundaries\n\n" + blocks + "\n## Next\n\n### CLI API of package `ignored` — new\n\nMode : read-only\n"
}

func block(head, fields string) string { return "### " + head + "\n\n" + fields + "\n\n" }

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

func (s scene) lines(t *testing.T) []string {
	t.Helper()
	failures, err := CheckBoundaries(BoundariesInput{Dir: s.dir, Epic: s.epic})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range failures {
		out = append(out, f.Line())
	}
	return out
}

func wantLines(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const (
	goRO      = "### library API of module `go` — unchanged\n\nMode : read-only\nPath : go\n\n"
	goMod     = "### library API of module `go` — modified\n\nMode : modifiable-by-this-epic\nPath : go\n\n"
	harnessMo = "### CLI API of package `harness` — modified\n\nMode : modifiable-by-this-epic\nPath : go/internal/harness\n\n"
	webRO     = "### library API of app `web` — unchanged\n\nMode : read-only\nPath : apps/web\n\n"
)

func TestReadEpicBoundariesReadsBlocksOfTheSectionOnly(t *testing.T) {
	text := epicText("### CLI API of package `harness` — modified\n\nMode: `modifiable-by-this-epic`\nPath : go\\internal\\harness\n\n### library API of module `go` — unchanged\n\nMode : read-only\n```\nMode : modifiable-by-this-epic\n### fake `x`\n```\n")
	got := ReadEpicBoundaries(text)
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	a, b := got[0], got[1]
	if a.Title != "CLI API of package `harness` — modified" || len(a.Modes) != 1 || a.Modes[0] != "modifiable-by-this-epic" || a.Path != `go\internal\harness` {
		t.Fatalf("%+v", a)
	}
	if b.Title != "library API of module `go` — unchanged" || len(b.Modes) != 1 || b.Modes[0] != "read-only" {
		t.Fatalf("%+v", b)
	}
}

func TestReadEpicBoundariesWithoutSectionIsEmpty(t *testing.T) {
	if got := ReadEpicBoundaries("# E\n\n## Other\n\n### CLI API of package `p` — new\n\nMode : read-only\n"); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestPassesWhenOnlyModifiableOrUnownedFilesChange(t *testing.T) {
	s := newScene(t, goMod+webRO)
	mkdirPut(t, s.dir, "go/a.go", "changed\n")
	mkdirPut(t, s.dir, "docs/d.md", "changed\n")
	mkdirPut(t, s.dir, "skills/new.md", "new\n")
	mkdirPut(t, s.dir, "features/x/x.story.md", "new\n")
	wantLines(t, s.lines(t))
}

func TestReadOnlyPathTouchedByEveryKindOfChange(t *testing.T) {
	s := newScene(t, goMod+webRO)
	mkdirPut(t, s.dir, "apps/web/w.ts", "changed\n")
	gitIn(t, s.dir, "add", "-A")
	gitIn(t, s.dir, "commit", "-q", "-m", "c")
	if err := os.Remove(filepath.Join(s.dir, "apps/web/w.ts")); err != nil {
		t.Fatal(err)
	}
	mkdirPut(t, s.dir, "apps/web/new.ts", "untracked\n")
	wantLines(t, s.lines(t), "apps/web read-only touched: apps/web/new.ts, apps/web/w.ts")
}

func TestFileUnderNoPathIsIgnored(t *testing.T) {
	s := newScene(t, harnessMo)
	mkdirPut(t, s.dir, "go/a.go", "changed\n")
	mkdirPut(t, s.dir, "apps/web/w.ts", "changed\n")
	mkdirPut(t, s.dir, "README.md", "changed\n")
	wantLines(t, s.lines(t))
}

func TestLongestPathDecidesBetweenNestedBlocks(t *testing.T) {
	s := newScene(t, goRO+harnessMo)
	mkdirPut(t, s.dir, "go/internal/harness/h.go", "changed\n")
	wantLines(t, s.lines(t))
	mkdirPut(t, s.dir, "go/a.go", "changed\n")
	wantLines(t, s.lines(t), "go read-only touched: go/a.go")
}

func TestNewFolderWithAManifestIsAFileLikeAnyOther(t *testing.T) {
	s := newScene(t, goMod+webRO)
	mkdirPut(t, s.dir, "tools/new/go.mod", "module z\n")
	mkdirPut(t, s.dir, "go.mod", "module root\n")
	mkdirPut(t, s.dir, "apps/web2/package.json", "{}\n")
	wantLines(t, s.lines(t))
}

func TestRenamedFileCountsBothPaths(t *testing.T) {
	s := newScene(t, goMod+webRO)
	gitIn(t, s.dir, "mv", "apps/web/w.ts", "go/w.ts")
	wantLines(t, s.lines(t), "apps/web read-only touched: apps/web/w.ts")
}

func TestNoRepositoryFileIsRead(t *testing.T) {
	s := newScene(t, goMod)
	mkdirPut(t, s.dir, "roadmap.yaml", "modules: [\n")
	mkdirPut(t, s.dir, "go/a.go", "changed\n")
	gitIn(t, s.dir, "add", "-A")
	wantLines(t, s.lines(t))
}

func TestDataFactsAreAllReportedAndHideTheDiffFacts(t *testing.T) {
	s := newScene(t, "### library API of module `go` — new\n\n### CLI API of package `p` — new\n\nMode : read-only\n\n")
	mkdirPut(t, s.dir, "apps/web/w.ts", "changed\n")
	wantLines(t, s.lines(t),
		"CLI API of package `p` — new has no path",
		"library API of module `go` — new has no mode",
		"library API of module `go` — new has no path")
}

func TestModuleAndAppBlocksWithoutPathFailNamed(t *testing.T) {
	old := "### library API of module `go` — modified\n\nMode : modifiable-by-this-epic\n\n### library API of app `web` — unchanged\n\nMode : read-only\n\n"
	s := newScene(t, old)
	wantLines(t, s.lines(t),
		"library API of app `web` — unchanged has no path",
		"library API of module `go` — modified has no path")
}

func TestDataFactLines(t *testing.T) {
	cases := []struct {
		name, blocks string
		want         []string
	}{
		{"no block", "", []string{"features/x/x.epic.md has no boundary"}},
		{"unknown mode", "### library API of module `go` — new\n\nMode : writable\nPath : go\n\n",
			[]string{"library API of module `go` — new has an unknown mode: writable"}},
		{"conflicting modes in one block", "### library API of module `go` — new\n\nMode : read-only\nMode : modifiable-by-this-epic\nPath : go\n\n",
			[]string{"library API of module `go` — new has conflicting modes"}},
		{"conflicting blocks of one path", goRO + goMod, []string{"go has conflicting modes"}},
		{"same mode twice", goMod + goMod, nil},
		{"conflicting cleaned paths", harnessMo + "### CLI API of package `h2` — new\n\nMode : read-only\nPath : go/internal/harness/\n\n",
			[]string{"go/internal/harness has conflicting modes"}},
		{"invalid paths", goMod + "### skill `s` — new\n\nMode : read-only\nPath : ../x\n\n### skill `t` — new\n\nMode : read-only\nPath : /abs\n\n",
			[]string{"skill `s` — new has an invalid path: ../x", "skill `t` — new has an invalid path: /abs"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantLines(t, newScene(t, c.blocks).lines(t), c.want...)
		})
	}
}

func TestResultIsSortedAndStableAcrossCalls(t *testing.T) {
	s := newScene(t, goRO+webRO)
	mkdirPut(t, s.dir, "go/a.go", "changed\n")
	mkdirPut(t, s.dir, "apps/web/w.ts", "changed\n")
	first := s.lines(t)
	wantLines(t, first, "apps/web read-only touched: apps/web/w.ts", "go read-only touched: go/a.go")
	wantLines(t, s.lines(t), first...)
}
func TestEpicOfTheBranchAndInvalidUses(t *testing.T) {
	s := newScene(t, goMod)
	failures, err := CheckBoundaries(BoundariesInput{Dir: s.dir})
	if err != nil || len(failures) != 0 {
		t.Fatalf("%v %v", failures, err)
	}
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir, Epic: "features/x/nope.epic.md"}); !errors.Is(err, ErrNotEpic) {
		t.Fatalf("%v", err)
	}
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir, Epic: "docs/d.md"}); !errors.Is(err, ErrNotEpic) {
		t.Fatalf("%v", err)
	}
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir, Epic: s.epic, Base: "nope"}); !errors.Is(err, ErrNoBase) {
		t.Fatalf("%v", err)
	}
	mkdirPut(t, s.dir, "features/y/x.epic.md", epicText(goMod))
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir}); !errors.Is(err, ErrSeveralEpics) {
		t.Fatalf("%v", err)
	}
	if err := os.RemoveAll(filepath.Join(s.dir, "features")); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir}); !errors.Is(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
	gitIn(t, s.dir, "checkout", "-q", "main")
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir}); !errors.Is(err, ErrNoEpic) {
		t.Fatalf("%v", err)
	}
	if _, err := CheckBoundaries(BoundariesInput{Dir: t.TempDir()}); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}

func TestNoBaseWhenNeitherDevelopNorMainExists(t *testing.T) {
	s := newScene(t, goMod)
	gitIn(t, s.dir, "branch", "-m", "main", "trunk")
	if _, err := CheckBoundaries(BoundariesInput{Dir: s.dir, Epic: s.epic}); !errors.Is(err, ErrNoBase) {
		t.Fatalf("%v", err)
	}
}

func TestDevelopIsPreferredToMain(t *testing.T) {
	s := newScene(t, goMod+webRO)
	gitIn(t, s.dir, "branch", "develop", "main")
	mkdirPut(t, s.dir, "apps/web/w.ts", "changed\n")
	commitAll(t, s.dir)
	gitIn(t, s.dir, "checkout", "-q", "develop")
	gitIn(t, s.dir, "merge", "-q", "--ff-only", "epic/x")
	gitIn(t, s.dir, "checkout", "-q", "epic/x")
	wantLines(t, s.lines(t))
}
