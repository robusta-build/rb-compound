package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func classified(t *testing.T, dir string, targets ...string) CleanState {
	t.Helper()
	state, err := ClassifyClean(dir, targets...)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func wantClasses(t *testing.T, state CleanState, want ...string) {
	t.Helper()
	var got []string
	for _, p := range state.Paths {
		got = append(got, p.Class+" "+p.Path)
	}
	wantLines(t, got, want...)
}

func TestClassifyCleanLabelsEachDirtyPathByOwner(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "features/ep/s1/s1.story.md", "features/ep/s2/s2.story.md", "features/ep/ep.bulk.md",
		"features/other/o/o.story.md", "features/solo/solo.fix.md", "src/main.go", "features/ep/s1/notes.md")
	wantClasses(t, classified(t, dir),
		"epic:ep features/ep/ep.bulk.md", "other features/ep/s1/notes.md", "epic:ep features/ep/s1/s1.story.md",
		"epic:ep features/ep/s2/s2.story.md", "epic:other features/other/o/o.story.md",
		"story:solo features/solo/solo.fix.md", "other src/main.go")
}

func TestClassifyCleanTargetIsTargetAndASiblingStoryBelongsToItsEpic(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "features/ep/s1/s1.story.md", "features/ep/s1/s1.design.md", "features/ep/ep.fix.md", "features/ep/s2/s2.story.md", "src/main.go")
	wantClasses(t, classified(t, dir, "features/ep/s1/s1.story.md"),
		"target features/ep/ep.fix.md", "target features/ep/s1/s1.design.md", "target features/ep/s1/s1.story.md",
		"epic:ep features/ep/s2/s2.story.md", "other src/main.go")
}

func TestClassifyCleanNonTargetPathsAreThoseOfCheckClean(t *testing.T) {
	dir := epicScene(t)
	dirty(t, dir, "features/ep/s1/s1.story.md", "features/ep/ep.epic.md", "features/other/other.epic.md", "src/main.go")
	targets := []string{"features/ep/s1/s1.story.md"}
	want, err := CheckClean(dir, targets...)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range classified(t, dir, targets...).Paths {
		if p.Class != "target" {
			got = append(got, p.Path)
		}
	}
	wantLines(t, got, want...)
}

func TestClassifyCleanADeletedBulkIsClassifiedByItsFolder(t *testing.T) {
	dir := epicScene(t)
	if err := os.Remove(filepath.Join(dir, "features/ep/ep.bulk.md")); err != nil {
		t.Fatal(err)
	}
	wantClasses(t, classified(t, dir), "epic:ep features/ep/ep.bulk.md")
	wantClasses(t, classified(t, dir, "features/ep"), "target features/ep/ep.bulk.md")
}

func TestTheYamlFormOfTheBulkIsACompoundDocumentOfItsEpic(t *testing.T) {
	dir := epicScene(t)
	mkdirPut(t, dir, "features/ep/ep.bulk.yaml", "questions: []\n")
	commitAll(t, dir)
	dirty(t, dir, "features/ep/ep.bulk.yaml")

	wantTarget(t, dir, []string{"features/ep"})
	wantTarget(t, dir, []string{"features/ep/s1/s1.story.md"}, "features/ep/ep.bulk.yaml")
	wantClasses(t, classified(t, dir, "features/ep"), "target features/ep/ep.bulk.yaml")
	wantClasses(t, classified(t, dir), "epic:ep features/ep/ep.bulk.yaml")
}

func TestClassifyCleanIgnoresUntrackedAndAnUnmergedDocumentIsOther(t *testing.T) {
	dir := epicScene(t)
	put(t, dir, "untracked.md", "x\n")
	if got := classified(t, dir); len(got.Paths) != 0 || len(got.Unsafe) != 0 {
		t.Fatalf("%+v", got)
	}
	dirty(t, dir, "features/ep/s1/s1.story.md")
	gitIn(t, dir, "stash", "-q")
	put(t, dir, "features/ep/s1/s1.story.md", "other\n")
	commitAll(t, dir)
	_ = gitTry(t, dir, "stash", "pop")
	wantClasses(t, classified(t, dir, "features/ep/s1/s1.story.md"), "other features/ep/s1/s1.story.md")
}

func gitTry(t *testing.T, dir string, args ...string) error {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
	_, _, err := gitRun(dir, nil, full...)
	return err
}

func TestClassifyCleanUnsafeStatesPrintNoPathEvenOnACleanTree(t *testing.T) {
	dir := epicScene(t)
	gitIn(t, dir, "checkout", "-q", "--detach")
	state := classified(t, dir)
	if strings.Join(state.Unsafe, ",") != "detached HEAD" || len(state.Paths) != 0 {
		t.Fatalf("%+v", state)
	}
	gitIn(t, dir, "checkout", "-q", "main")
	for marker, reason := range map[string]string{"MERGE_HEAD": "merge in progress", "rebase-apply": "rebase in progress", "CHERRY_PICK_HEAD": "cherry-pick in progress", "REVERT_HEAD": "revert in progress", "rebase-merge": "rebase in progress"} {
		path := filepath.Join(dir, ".git", marker)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		dirty(t, dir, "src/main.go")
		state := classified(t, dir)
		if strings.Join(state.Unsafe, ",") != reason || len(state.Paths) != 0 {
			t.Errorf("%s: %+v", marker, state)
		}
		os.Remove(path)
	}
}

func TestClassifyCleanErrors(t *testing.T) {
	if _, err := ClassifyClean(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
	dir := epicScene(t)
	var fe *FieldError
	if _, err := ClassifyClean(dir, "src/main.go"); !errors.As(err, &fe) || fe.Field != "target" {
		t.Fatalf("%v", err)
	}
}

func TestInProgressReportsTheOperationsAndNeverDetachedHead(t *testing.T) {
	dir := epicScene(t)
	got, err := InProgress(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("clean: %v %v", got, err)
	}
	gitIn(t, dir, "checkout", "-q", "--detach")
	if got, _ := InProgress(dir); len(got) != 0 {
		t.Fatalf("detached HEAD alone: %v", got)
	}
	gitIn(t, dir, "checkout", "-q", "main")
	for _, name := range []string{"MERGE_HEAD", "rebase-merge", "rebase-apply", "CHERRY_PICK_HEAD", "REVERT_HEAD"} {
		if err := os.WriteFile(filepath.Join(dir, ".git", name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, _ = InProgress(dir)
	wantLines(t, got, "merge in progress", "rebase in progress", "cherry-pick in progress", "revert in progress")
	if _, err := InProgress(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}

func TestInProgressSeesARebaseStoppedOnEditWithACleanTree(t *testing.T) {
	dir := epicScene(t)
	put(t, dir, "src/main.go", "second\n")
	gitIn(t, dir, "commit", "-q", "-am", "second")
	put(t, dir, "src/main.go", "third\n")
	gitIn(t, dir, "commit", "-q", "-am", "third")
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "rebase", "-i", "HEAD~2")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_SEQUENCE_EDITOR=sed -i.bak 's/^pick/edit/'")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("rebase: %v %s", err, out)
	}
	got, _ := InProgress(dir)
	wantLines(t, got, "rebase in progress")
	if paths, _ := CheckClean(dir); len(paths) != 0 {
		t.Fatalf("tree not clean: %v", paths)
	}
}

func TestInProgressReadsTheGitDirOfALinkedWorktree(t *testing.T) {
	dir := epicScene(t)
	tree := filepath.Join(t.TempDir(), "wt")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "wt", tree)
	gitDir := strings.TrimSpace(git(t, tree, "rev-parse", "--absolute-git-dir"))
	if err := os.WriteFile(filepath.Join(gitDir, "MERGE_HEAD"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := InProgress(tree); strings.Join(got, ",") != "merge in progress" {
		t.Fatalf("worktree: %v", got)
	}
	if got, _ := InProgress(dir); len(got) != 0 {
		t.Fatalf("main tree: %v", got)
	}
}
