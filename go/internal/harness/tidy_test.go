package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Scenario of reference: develop holds base.txt. Branch feat/x carries two story commits
// (f1.txt, f2.txt). A rejection after the first story is a fixup of the first commit.

type tidyScene struct {
	dir    string
	first  string
	second string
}

func putFile(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitFile(t *testing.T, dir, name, text, message string) string {
	t.Helper()
	putFile(t, dir, name, text)
	git(t, dir, "add", name)
	git(t, dir, "commit", "-q", "-m", message)
	return git(t, dir, "rev-parse", "HEAD")
}

func newTidyScene(t *testing.T) tidyScene {
	t.Helper()
	dir := newRepo(t)
	git(t, dir, "symbolic-ref", "HEAD", "refs/heads/develop")
	git(t, dir, "config", "user.name", "t")
	git(t, dir, "config", "user.email", "t@t")
	commitFile(t, dir, "base.txt", "base\n", "chore: base")
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seededLaunch(t, st, LaunchRequest{Preset: ATW, Target: "B1"}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "checkout", "-q", "-b", "feat/x")
	first := commitFile(t, dir, "f1.txt", "one\n", "feat(x): first")
	second := commitFile(t, dir, "f2.txt", "two\n", "feat(x): second")
	return tidyScene{dir, first, second}
}

func (s tidyScene) head(t *testing.T) string { return git(t, s.dir, "rev-parse", "HEAD") }

func (s tidyScene) subjectLines(t *testing.T) []string {
	t.Helper()
	return strings.Split(git(t, s.dir, "log", "--format=%s", "--reverse", "develop..HEAD"), "\n")
}

func (s tidyScene) fixupFirst(t *testing.T) {
	t.Helper()
	putFile(t, s.dir, "f1.txt", "one fixed\n")
	git(t, s.dir, "commit", "-q", "-a", "--fixup="+s.first, "-m", "CI rejected")
}

func (s tidyScene) setState(t *testing.T, change func(*State)) {
	t.Helper()
	st, _ := Open(s.dir)
	if err := st.Update(func(x *State) error { change(x); return nil }); err != nil {
		t.Fatal(err)
	}
}

func asFailure(t *testing.T, err error) *TidyFailure {
	t.Helper()
	var f *TidyFailure
	if !errors.As(err, &f) {
		t.Fatalf("want *TidyFailure, got %v", err)
	}
	return f
}

func TestCheckTreeSameTreeIsEmptyAndDifferingPathsAreSorted(t *testing.T) {
	s := newTidyScene(t)
	head := s.head(t)
	git(t, s.dir, "commit", "-q", "--amend", "-m", "feat(x): reworded")
	if paths, err := CheckTree(s.dir, head, "HEAD"); err != nil || len(paths) != 0 {
		t.Fatalf("same tree: %v %v", paths, err)
	}
	paths, err := CheckTree(s.dir, "develop", "HEAD")
	if err != nil || !reflect.DeepEqual(paths, []string{"f1.txt", "f2.txt"}) {
		t.Fatalf("got %v %v", paths, err)
	}
}

func TestCheckTreeRenamePrintsBothPaths(t *testing.T) {
	s := newTidyScene(t)
	git(t, s.dir, "mv", "f1.txt", "g1.txt")
	git(t, s.dir, "commit", "-q", "-m", "rename")
	paths, _ := CheckTree(s.dir, "HEAD~1", "HEAD")
	if !reflect.DeepEqual(paths, []string{"f1.txt", "g1.txt"}) {
		t.Fatalf("got %v", paths)
	}
}

func TestCheckTreeUnknownCommitAndNotARepository(t *testing.T) {
	s := newTidyScene(t)
	if _, err := CheckTree(s.dir, "nope", "HEAD"); !errors.Is(err, ErrUnknownCommit) {
		t.Errorf("got %v", err)
	}
	outside := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(outside))
	if _, err := CheckTree(outside, "a", "b"); !errors.Is(err, ErrNotRepository) {
		t.Errorf("got %v", err)
	}
}

func TestTidyRunWithNoFixupWritesNothing(t *testing.T) {
	s := newTidyScene(t)
	head := s.head(t)
	tidy, err := TidyRun(s.dir)
	if err != nil || tidy.Before != head || tidy.After != head || s.head(t) != head {
		t.Fatalf("%+v %v", tidy, err)
	}
}

func TestTidyRunAbsorbsTheFixupAndKeepsTheOtherCommits(t *testing.T) {
	s := newTidyScene(t)
	s.fixupFirst(t)
	before := s.head(t)
	tidy, err := TidyRun(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	if tidy.Before != before || tidy.After != s.head(t) || tidy.After == before {
		t.Fatalf("%+v", tidy)
	}
	if got := s.subjectLines(t); !reflect.DeepEqual(got, []string{"feat(x): first", "feat(x): second"}) {
		t.Fatalf("subjects %v", got)
	}
	if paths, _ := CheckTree(s.dir, before, "HEAD"); len(paths) != 0 {
		t.Errorf("tree differs: %v", paths)
	}
	again, err := TidyRun(s.dir)
	if err != nil || again.After != tidy.After || s.head(t) != tidy.After {
		t.Errorf("second run moved the head: %+v %v", again, err)
	}
}

func TestTidyRunRefusals(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(*testing.T, tidyScene)
		reason  TidyReason
		line1   string
	}{
		{"tidy off", func(t *testing.T, s tidyScene) { s.setState(t, func(x *State) { x.Delivery.Tidy = false }) }, TidyOff, "refused: delivery.tidy false"},
		{"develop", func(t *testing.T, s tidyScene) { git(t, s.dir, "checkout", "-q", "develop") }, ProtectedBranch, "refused: protected branch develop"},
		{"detached", func(t *testing.T, s tidyScene) { git(t, s.dir, "checkout", "-q", "--detach") }, ProtectedBranch, "refused: protected branch detached HEAD"},
		{"squash", func(t *testing.T, s tidyScene) {
			putFile(t, s.dir, "f1.txt", "x\n")
			git(t, s.dir, "commit", "-q", "-a", "-m", "squash! feat(x): first")
		}, NotFixup, "refused: not a fixup"},
		{"amend", func(t *testing.T, s tidyScene) {
			putFile(t, s.dir, "f1.txt", "x\n")
			git(t, s.dir, "commit", "-q", "-a", "-m", "amend! feat(x): first")
		}, NotFixup, "refused: not a fixup"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newTidyScene(t)
			c.arrange(t, s)
			head := s.head(t)
			_, err := TidyRun(s.dir)
			f := asFailure(t, err)
			if f.Reason != c.reason || f.RolledBack || f.Lines()[0] != c.line1 || s.head(t) != head {
				t.Fatalf("%+v %v", f, f.Lines())
			}
		})
	}
}

func TestTidyRunDirtyTrackedRefusesAndUntrackedSurvives(t *testing.T) {
	s := newTidyScene(t)
	s.fixupFirst(t)
	head := s.head(t)
	putFile(t, s.dir, "untracked.txt", "u\n")
	if _, err := TidyRun(s.dir); err != nil {
		t.Fatalf("untracked must not refuse: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.dir, "untracked.txt")); err != nil || s.head(t) == head {
		t.Fatal("untracked file lost or no rewrite")
	}
	s2 := newTidyScene(t)
	s2.fixupFirst(t)
	head2 := s2.head(t)
	putFile(t, s2.dir, "f2.txt", "dirty\n")
	_, err := TidyRun(s2.dir)
	f := asFailure(t, err)
	lines := f.Lines()
	if f.Reason != DirtyWorktree || lines[0] != "refused: dirty worktree" || len(lines) != 2 || !strings.Contains(lines[1], "f2.txt") || s2.head(t) != head2 {
		t.Fatalf("%+v %v", f, lines)
	}
}

func TestTidyRunConflictAbortsAndKeepsUntrackedFiles(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "symbolic-ref", "HEAD", "refs/heads/develop")
	git(t, dir, "config", "user.name", "t")
	git(t, dir, "config", "user.email", "t@t")
	commitFile(t, dir, "base.txt", "base\n", "chore: base")
	st, _ := Open(dir)
	if _, err := seededLaunch(t, st, LaunchRequest{Preset: ATW, Target: "B1"}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "checkout", "-q", "-b", "feat/x")
	first := commitFile(t, dir, "f1.txt", "a\n", "feat(x): first")
	commitFile(t, dir, "f1.txt", "b\n", "feat(x): second")
	putFile(t, dir, "f1.txt", "c\n")
	git(t, dir, "commit", "-q", "-a", "--fixup="+first)
	head := git(t, dir, "rev-parse", "HEAD")
	_, err := TidyRun(dir)
	f := asFailure(t, err)
	if f.Reason != Conflict || !f.RolledBack || f.Lines()[0] != "rolled back: conflict" || !reflect.DeepEqual(f.Lines()[1:], []string{"f1.txt"}) {
		t.Fatalf("%+v %v", f, f.Lines())
	}
	if git(t, dir, "rev-parse", "HEAD") != head || git(t, dir, "status", "--short", "--", ".", ":!features") != "" {
		t.Error("branch not back at its head")
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); err != nil {
		t.Error("state file lost")
	}
}

func TestTidyRunFixupWhoseTargetIsInDevelopIsRolledBack(t *testing.T) {
	s := newTidyScene(t)
	base := git(t, s.dir, "rev-parse", "develop")
	putFile(t, s.dir, "base.txt", "base fixed\n")
	git(t, s.dir, "commit", "-q", "-a", "--fixup="+base)
	head := s.head(t)
	_, err := TidyRun(s.dir)
	f := asFailure(t, err)
	if f.Reason != FixupLeft || !f.RolledBack || f.Lines()[0] != "rolled back: fixup left" || len(f.Lines()) != 2 || !strings.Contains(f.Lines()[1], "fixup! chore: base") || s.head(t) != head {
		t.Fatalf("%+v %v", f, f.Lines())
	}
}

func mergeDevelop(t *testing.T, s tidyScene, evil bool) {
	t.Helper()
	git(t, s.dir, "checkout", "-q", "develop")
	commitFile(t, s.dir, "dev.txt", "dev\n", "chore: develop moves")
	git(t, s.dir, "checkout", "-q", "feat/x")
	git(t, s.dir, "merge", "-q", "--no-ff", "--no-commit", "develop")
	if evil {
		putFile(t, s.dir, "resolution.txt", "added by the resolution\n")
		git(t, s.dir, "add", "resolution.txt")
	}
	git(t, s.dir, "commit", "-q", "-m", "merge develop")
}

func TestTidyRunFlattensAMergeWithNoAddedContent(t *testing.T) {
	s := newTidyScene(t)
	mergeDevelop(t, s, false)
	s.fixupFirst(t)
	before := s.head(t)
	tidy, err := TidyRun(s.dir)
	if err != nil || tidy.After == before {
		t.Fatalf("%+v %v", tidy, err)
	}
	if paths, _ := CheckTree(s.dir, before, "HEAD"); len(paths) != 0 {
		t.Errorf("tree differs: %v", paths)
	}
}

func TestTidyRunMergeWithAddedContentIsRolledBackOnTheTree(t *testing.T) {
	s := newTidyScene(t)
	mergeDevelop(t, s, true)
	s.fixupFirst(t)
	head := s.head(t)
	_, err := TidyRun(s.dir)
	f := asFailure(t, err)
	if f.Reason != TreeDiffers || !f.RolledBack || f.Lines()[0] != "rolled back: tree differs" || !reflect.DeepEqual(f.Lines()[1:], []string{"resolution.txt"}) || s.head(t) != head {
		t.Fatalf("%+v %v", f, f.Lines())
	}
}

func TestTidyRunErrors(t *testing.T) {
	outside := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(outside))
	if _, err := TidyRun(outside); !errors.Is(err, ErrNotRepository) {
		t.Errorf("not a repository: %v", err)
	}
	dir := newRepo(t)
	if _, err := TidyRun(dir); !errors.Is(err, ErrAbsent) {
		t.Errorf("absent: %v", err)
	}
	s := newTidyScene(t)
	git(t, s.dir, "branch", "-m", "develop", "trunk")
	if _, err := TidyRun(s.dir); !errors.Is(err, ErrNoBase) {
		t.Errorf("no base: %v", err)
	}
}

type pushScene struct {
	tidyScene
	remote string
}

func newPushScene(t *testing.T) pushScene {
	t.Helper()
	s := newTidyScene(t)
	remote, _ := filepath.EvalSymlinks(t.TempDir())
	git(t, remote, "init", "-q", "--bare")
	git(t, s.dir, "remote", "add", "origin", remote)
	s.setState(t, func(x *State) { x.Delivery.Branch = "feat/x" })
	return pushScene{s, remote}
}

func (p pushScene) remoteHead(t *testing.T) string {
	t.Helper()
	out, _ := runGit(p.remote, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x")
	return out
}

func (p pushScene) otherClone(t *testing.T) string {
	t.Helper()
	other, _ := filepath.EvalSymlinks(t.TempDir())
	git(t, other, "clone", "-q", p.remote, ".")
	git(t, other, "config", "user.name", "t")
	git(t, other, "config", "user.email", "t@t")
	return other
}

func TestTidyPushFirstPushCreatesTheRemoteBranch(t *testing.T) {
	p := newPushScene(t)
	pushed, err := TidyPush(p.dir)
	head := p.head(t)
	if err != nil || pushed != (Pushed{"origin", "feat/x", head}) || p.remoteHead(t) != head {
		t.Fatalf("%+v %v remote %s", pushed, err, p.remoteHead(t))
	}
	if again, err := TidyPush(p.dir); err != nil || again.Head != head {
		t.Fatalf("repush: %+v %v", again, err)
	}
}

func TestTidyPushRewrittenBranchOverwritesItsOwnRemote(t *testing.T) {
	p := newPushScene(t)
	if _, err := TidyPush(p.dir); err != nil {
		t.Fatal(err)
	}
	p.fixupFirst(t)
	if _, err := TidyRun(p.dir); err != nil {
		t.Fatal(err)
	}
	if _, err := TidyPush(p.dir); err != nil || p.remoteHead(t) != p.head(t) {
		t.Fatalf("%v", err)
	}
}

func TestTidyPushRefusals(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(*testing.T, pushScene)
		reason  TidyReason
		line1   string
	}{
		{"tidy off", func(t *testing.T, p pushScene) { p.setState(t, func(x *State) { x.Delivery.Tidy = false }) }, TidyOff, "refused: delivery.tidy false"},
		{"no delivery", func(t *testing.T, p pushScene) { p.setState(t, func(x *State) { x.Delivery.Branch = "" }) }, NoDelivery, "refused: no explicit delivery"},
		{"develop", func(t *testing.T, p pushScene) {
			p.setState(t, func(x *State) { x.Delivery.Branch = "develop" })
			git(t, p.dir, "checkout", "-q", "develop")
		}, ProtectedBranch, "refused: protected branch develop"},
		{"detached", func(t *testing.T, p pushScene) { git(t, p.dir, "checkout", "-q", "--detach") }, ProtectedBranch, "refused: protected branch detached HEAD"},
		{"other branch", func(t *testing.T, p pushScene) { git(t, p.dir, "checkout", "-q", "-b", "feat/y") }, NotDeliveryBranch, "refused: not the delivery branch feat/y, delivery feat/x"},
		{"fixup left", func(t *testing.T, p pushScene) { p.fixupFirst(t) }, FixupLeft, "refused: fixup left"},
		{"no remote", func(t *testing.T, p pushScene) { git(t, p.dir, "remote", "remove", "origin") }, NoRemote, "refused: no remote origin"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newPushScene(t)
			c.arrange(t, p)
			_, err := TidyPush(p.dir)
			f := asFailure(t, err)
			if f.Reason != c.reason || f.RolledBack || f.Lines()[0] != c.line1 || p.remoteHead(t) != "" {
				t.Fatalf("%+v %v", f, f.Lines())
			}
		})
	}
}

func TestTidyPushAbsentState(t *testing.T) {
	dir := newRepo(t)
	if _, err := TidyPush(dir); !errors.Is(err, ErrAbsent) {
		t.Errorf("got %v", err)
	}
}

func TestTidyPushUsesTheUpstreamRemoteOfTheBranch(t *testing.T) {
	p := newPushScene(t)
	git(t, p.dir, "remote", "rename", "origin", "upstream-x")
	git(t, p.dir, "config", "branch.feat/x.remote", "upstream-x")
	pushed, err := TidyPush(p.dir)
	if err != nil || pushed.Remote != "upstream-x" || p.remoteHead(t) != p.head(t) {
		t.Fatalf("%+v %v", pushed, err)
	}
}

func TestTidyPushRemoteMovedSinceTheLastFetchIsRejectedAndUntouched(t *testing.T) {
	p := newPushScene(t)
	if _, err := TidyPush(p.dir); err != nil {
		t.Fatal(err)
	}
	other := p.otherClone(t)
	git(t, other, "checkout", "-q", "feat/x")
	moved := commitFile(t, other, "other.txt", "o\n", "feat: elsewhere")
	git(t, other, "push", "-q", "origin", "feat/x")
	commitFile(t, p.dir, "f3.txt", "three\n", "feat(x): third")
	_, err := TidyPush(p.dir)
	f := asFailure(t, err)
	lines := f.Lines()
	if f.Reason != PushRejected || lines[0] != "refused: push rejected" || lines[1] != "stale info" || p.remoteHead(t) != moved {
		t.Fatalf("%+v %v", f, lines)
	}
}

func TestTidyPushRemoteBranchCreatedMeanwhileIsRejected(t *testing.T) {
	p := newPushScene(t)
	other := p.otherClone(t)
	git(t, other, "checkout", "-q", "-b", "feat/x")
	moved := commitFile(t, other, "other.txt", "o\n", "feat: elsewhere")
	git(t, other, "push", "-q", "origin", "feat/x")
	_, err := TidyPush(p.dir)
	f := asFailure(t, err)
	if f.Reason != PushRejected || p.remoteHead(t) != moved {
		t.Fatalf("%+v %v", f, f.Lines())
	}
}

func TestDeliverSetsTheBranchAndRefusesTheProtectedOnes(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B1", false)
	if err := s.Deliver("feat/x"); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Read(); st.Delivery.Branch != "feat/x" {
		t.Errorf("got %q", st.Delivery.Branch)
	}
	for _, bad := range []string{"", "  ", "develop", "main"} {
		var field *FieldError
		if err := s.Deliver(bad); !errors.As(err, &field) || field.Field != "delivery.branch" {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if st, _ := s.Read(); st.Delivery.Branch != "feat/x" {
		t.Errorf("refusal changed the file: %q", st.Delivery.Branch)
	}
}

func TestEveryLaunchWritesTheDeliveryBranchEmpty(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B1", false)
	for _, c := range []struct {
		target string
		reset  bool
	}{{"B1", false}, {"B2", false}, {"B2", true}} {
		if err := s.Deliver("feat/x"); err != nil {
			t.Fatal(err)
		}
		launch(t, s, ATW, c.target, c.reset)
		if st, _ := s.Read(); st.Delivery.Branch != "" {
			t.Errorf("%v: kept %q", c, st.Delivery.Branch)
		}
	}
}

// Scenario of reference: a repository holding a.txt, b.txt and c/d.txt on main.
func cleanScene(t *testing.T) string {
	t.Helper()
	dir := repoDir(t)
	gitIn(t, dir, "checkout", "-q", "-b", "main")
	mkdirPut(t, dir, "a.txt", "a\n")
	mkdirPut(t, dir, "b.txt", "b\n")
	mkdirPut(t, dir, "c/d.txt", "d\n")
	commitAll(t, dir)
	return dir
}

func wantClean(t *testing.T, dir string, want ...string) {
	t.Helper()
	got, err := CheckClean(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestCheckCleanListsModifiedStagedAndDeletedOnceSorted(t *testing.T) {
	dir := cleanScene(t)
	wantClean(t, dir)
	mkdirPut(t, dir, "b.txt", "staged\n")
	gitIn(t, dir, "add", "b.txt")
	mkdirPut(t, dir, "b.txt", "staged then modified\n")
	mkdirPut(t, dir, "a.txt", "modified\n")
	if err := os.Remove(filepath.Join(dir, "c/d.txt")); err != nil {
		t.Fatal(err)
	}
	wantClean(t, dir, "a.txt", "b.txt", "c/d.txt")
}

func TestCheckCleanListsAStagedDeletionAndBothSidesOfAStagedRename(t *testing.T) {
	dir := cleanScene(t)
	gitIn(t, dir, "rm", "-q", "a.txt")
	gitIn(t, dir, "mv", "b.txt", "e.txt")
	wantClean(t, dir, "a.txt", "b.txt", "e.txt")
}

func TestCheckCleanListsUnmergedPathsOfAStoppedMerge(t *testing.T) {
	dir := cleanScene(t)
	gitIn(t, dir, "checkout", "-q", "-b", "other")
	mkdirPut(t, dir, "a.txt", "other\n")
	commitAll(t, dir)
	gitIn(t, dir, "checkout", "-q", "main")
	mkdirPut(t, dir, "a.txt", "main\n")
	commitAll(t, dir)
	cmd := exec.Command("git", "merge", "other")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Fatal("merge should conflict")
	}
	wantClean(t, dir, "a.txt")
}

func TestCheckCleanIgnoresUntrackedAndExcludedFiles(t *testing.T) {
	dir := cleanScene(t)
	mkdirPut(t, dir, ".git/info/exclude", ".harness-state.json\n.harness-reports/\n")
	mkdirPut(t, dir, ".harness-state.json", "{}\n")
	mkdirPut(t, dir, ".harness-reports/r.json", "{}\n")
	mkdirPut(t, dir, "other-work/x.md", "x\n")
	wantClean(t, dir)
}

func TestCheckCleanWritesNothingAndSeesFromASubfolder(t *testing.T) {
	dir := cleanScene(t)
	mkdirPut(t, dir, "a.txt", "modified\n")
	before, err := os.Stat(filepath.Join(dir, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := CheckClean(filepath.Join(dir, "c"))
	if err != nil || len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("%v %v", got, err)
	}
	after, _ := os.Stat(filepath.Join(dir, ".git", "index"))
	if !after.ModTime().Equal(before.ModTime()) || after.Size() != before.Size() {
		t.Fatal("the index was rewritten")
	}
}

func TestCheckCleanOutsideARepository(t *testing.T) {
	if _, err := CheckClean(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("%v", err)
	}
}
