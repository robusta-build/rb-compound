package harness

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q")
	return dir
}

func openRepo(t *testing.T) (*store, string) {
	t.Helper()
	dir := newRepo(t)
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return st.(*store), dir
}

func readFile(t *testing.T, dir string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, StateFile))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// seededLaunch writes the story or epic the request targets when the repository holds none, then launches.
func seededLaunch(t *testing.T, s StateStore, req LaunchRequest) (Launch, error) {
	t.Helper()
	root := s.(*store).root
	if req.Target == "e" {
		if _, err := os.Stat(filepath.Join(root, "features", "e")); err != nil {
			putEpic(t, root, "e")
		}
	} else if _, _, err := resolveTarget(root, req.Target); err != nil {
		putStory(t, root, "seeded", req.Target, "ACTIVE", "")
	}
	return s.Launch(req)
}

func launch(t *testing.T, s StateStore, p Preset, target string, reset bool) Launch {
	t.Helper()
	l, err := seededLaunch(t, s, LaunchRequest{Preset: p, Target: target, Reset: reset})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestOpenOutsideARepositoryIsNotARepository(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if _, err := Open(dir); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("got %v", err)
	}
}

func TestFreshLaunchWritesTheFileAtTheRootAndIgnoresIt(t *testing.T) {
	s, dir := openRepo(t)
	sub := filepath.Join(dir, "sub")
	_ = os.Mkdir(sub, 0o755)
	inner, err := Open(sub)
	if err != nil {
		t.Fatal(err)
	}
	l := launch(t, inner, ATW, "B6", false)
	if l.Outcome != Fresh {
		t.Fatalf("got %+v", l)
	}
	oneStory := "\"stories\": [\n    {\n      \"story\": \"B6\",\n      \"dependsOn\": [],\n      \"status\": \"running\"\n    }\n  ],"
	if string(readFile(t, dir)) != strings.Replace(atwFile, `"stories": [],`, oneStory, 1) {
		t.Fatalf("file %s", readFile(t, dir))
	}
	if git(t, dir, "check-ignore", StateFile, StateFile+".lock", StateFile+".tmp") == "" {
		t.Error("not ignored")
	}
	if git(t, dir, "status", "--porcelain", "--", ".", ":!features") != "" {
		t.Error("worktree not clean")
	}
	_ = s
}

func TestRelaunchKeepsOneExcludeLineAndLeavesGitignoreAlone(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	launch(t, s, ATW, "B6", false)
	ex, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if strings.Count(string(ex), "/.harness-state.json*") != 1 {
		t.Errorf("exclude %q", ex)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err == nil {
		t.Error(".gitignore created")
	}
}

func TestLinkedWorktreeHasItsOwnFileAndSharesTheExcludeLine(t *testing.T) {
	s, dir := openRepo(t)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "x")
	wt := filepath.Join(dir, "wt")
	git(t, dir, "worktree", "add", "-q", wt)
	other, err := Open(wt)
	if err != nil {
		t.Fatal(err)
	}
	launch(t, s, ATW, "B6", false)
	launch(t, other, ATW, "B7", false)
	if !bytes.Contains(readFile(t, dir), []byte(`"B6"`)) || !bytes.Contains(readFile(t, wt), []byte(`"B7"`)) {
		t.Error("two worktrees must hold two files")
	}
	ex, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if strings.Count(string(ex), "/.harness-state.json*") != 1 {
		t.Errorf("exclude %q", ex)
	}
}

func TestSameTargetKeepsCountersAndClearsStopAndEndMarker(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B6", false)
	if _, err := s.Bump(HookRelaunches); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(Stop{UndelegatedOutsideEffect, "pr"}); err != nil {
		t.Fatal(err)
	}
	_ = s.Finish()
	if l := launch(t, s, ATW, "B6", false); l.Outcome != Resumed {
		t.Fatalf("got %+v", l)
	}
	got, _ := s.Read()
	if got.Counters.HookRelaunches != 1 || got.Stop != nil || got.Finished {
		t.Fatalf("got %+v", got)
	}
}

func TestResumeOnSpentCounterRecordsMotive7NamingReset(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B6", false)
	for i := 0; i < 3; i++ {
		if _, err := s.Bump(HookRelaunches); err != nil {
			t.Fatal(err)
		}
	}
	_, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "B6"})
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("got %v", err)
	}
	got, _ := s.Read()
	if got.Stop == nil || got.Stop.Motive != EscalationBudgetExhausted ||
		!strings.Contains(got.Stop.Detail, "hookRelaunches") || !strings.Contains(got.Stop.Detail, "--reset") {
		t.Fatalf("got %+v", got.Stop)
	}
	if !strings.Contains(err.Error(), "hookRelaunches 3/3") || !strings.Contains(err.Error(), "--reset") {
		t.Errorf("message %q", err)
	}
}

func TestResetAndOtherTarget(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B6", false)
	for i := 0; i < 3; i++ {
		_, _ = s.Bump(HookRelaunches)
	}
	l := launch(t, s, ATW, "B7", false)
	if l.Outcome != Replaced || l.OldTarget != "B6" {
		t.Fatalf("got %+v", l)
	}
	if got, _ := s.Read(); got.Target != "B7" || got.Counters.HookRelaunches != 0 {
		t.Fatalf("got %+v", got)
	}
	_, _ = s.Bump(HookRelaunches)
	if l := launch(t, s, ATW, "B7", true); l.Outcome != Reset {
		t.Fatalf("got %+v", l)
	}
	if got, _ := s.Read(); got.Counters.HookRelaunches != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestStopRefusalLeavesFileByteIdenticalAndNewStopReplacesOld(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	before := readFile(t, dir)
	for _, bad := range []Stop{{0, "x"}, {8, "x"}, {3, "  "}} {
		err := s.Stop(bad)
		var fe *FieldError
		if !errors.As(err, &fe) || !strings.HasPrefix(fe.Field, "stop.") {
			t.Errorf("%+v: got %v", bad, err)
		}
	}
	if !bytes.Equal(before, readFile(t, dir)) {
		t.Error("file changed")
	}
	_ = s.Stop(Stop{BrokenPlan, "first"})
	_ = s.Stop(Stop{BrokenEpicBoundary, "second"})
	if got, _ := s.Read(); got.Stop == nil || got.Stop.Motive != 5 || got.Stop.Detail != "second" {
		t.Fatalf("got %+v", got.Stop)
	}
}

func TestFinishSetsMarkerAndRelaunchClearsIt(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B6", false)
	_ = s.Finish()
	got, _ := s.Read()
	if !got.Finished || got.Enforced() {
		t.Fatalf("got %+v", got)
	}
	launch(t, s, ATW, "B6", false)
	if got, _ := s.Read(); got.Finished || !got.Enforced() {
		t.Fatalf("got %+v", got)
	}
}

func TestBumpCountsDownThenRefusesAndWritesNothing(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	for _, want := range []int{2, 1, 0} {
		if got, err := s.Bump(HookRelaunches); err != nil || got != want {
			t.Fatalf("got %d %v want %d", got, err, want)
		}
	}
	before := readFile(t, dir)
	_, err := s.Bump(HookRelaunches)
	if !errors.Is(err, ErrBudgetExhausted) || err.Error() != "budget exhausted: hookRelaunches 3/3" {
		t.Fatalf("got %v", err)
	}
	if !bytes.Equal(before, readFile(t, dir)) {
		t.Error("file changed")
	}
}

func TestReadAbsentInvalidAndOlderFile(t *testing.T) {
	s, dir := openRepo(t)
	if _, err := s.Read(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
	path := filepath.Join(dir, StateFile)
	_ = os.WriteFile(path, []byte(`{"version":1,"presets":["atw"],"target":"B1","budgets":{"fixRounds":-1}}`), 0o644)
	_, err := s.Read()
	if errors.Is(err, ErrAbsent) || fieldOf(t, err) != "budgets.fixRounds" {
		t.Fatalf("got %v", err)
	}
	old := `{"version":1,"presets":["atw"],"target":"B1"}`
	_ = os.WriteFile(path, []byte(old), 0o644)
	got, err := s.Read()
	if err != nil || got.Budgets.HookRelaunches != 3 || got.Settings.WorkBranch != "feature" {
		t.Fatalf("got %v %+v", err, got)
	}
	if string(readFile(t, dir)) != old {
		t.Error("read rewrote the file")
	}
}

func TestRacingStopAndBumpKeepBothChanges(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			a, _ := Open(dir)
			if err := a.Stop(Stop{BrokenPlan, "plan"}); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			b, _ := Open(dir)
			if _, err := b.Bump(HookRelaunches); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got, _ := s.Read()
	if got.Stop == nil || got.Counters.HookRelaunches != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestManyWritersLoseNothing(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	_ = s.Update(func(st *State) error { st.Budgets.HookRelaunches = 100; return nil })
	var wg sync.WaitGroup
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w, _ := Open(dir)
			if _, err := w.Bump(HookRelaunches); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got, _ := s.Read(); got.Counters.HookRelaunches != 15 {
		t.Fatalf("got %d", got.Counters.HookRelaunches)
	}
}

func TestLiveLockGivesErrLockedNamingThePath(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	s.lockWait = 120 * time.Millisecond
	lock := filepath.Join(dir, StateFile+".lock")
	_ = os.WriteFile(lock, []byte("1 now"), 0o644)
	_, err := s.Bump(HookRelaunches)
	if !errors.Is(err, ErrLocked) || !strings.Contains(err.Error(), lock) {
		t.Fatalf("got %v", err)
	}
}

func TestAbandonedLockIsRemovedAndTheWriteGoesThrough(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	lock := filepath.Join(dir, StateFile+".lock")
	_ = os.WriteFile(lock, []byte("99999 old"), 0o644)
	old := time.Now().Add(-11 * time.Second)
	_ = os.Chtimes(lock, old, old)
	if _, err := s.Bump(HookRelaunches); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lock); err == nil {
		t.Error("lock left behind")
	}
}

func TestInterruptedWriteLeavesThePreviousFileValid(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	before := readFile(t, dir)
	s.beforeRename = func() error { return errors.New("disk full") }
	if _, err := s.Bump(HookRelaunches); err == nil {
		t.Fatal("want failure")
	}
	s.beforeRename = nil
	if !bytes.Equal(before, readFile(t, dir)) {
		t.Error("previous file damaged")
	}
	if _, err := s.Read(); err != nil {
		t.Errorf("previous file invalid: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile+".lock")); err == nil {
		t.Error("lock left behind")
	}
}

func TestUpdateWithFailingChangeOrInvalidResultLeavesFileUnchanged(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B6", false)
	before := readFile(t, dir)
	boom := errors.New("boom")
	if err := s.Update(func(*State) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	err := s.Update(func(st *State) error { st.Budgets.FixRounds = -1; return nil })
	if fieldOf(t, err) != "budgets.fixRounds" || !bytes.Equal(before, readFile(t, dir)) {
		t.Fatalf("got %v", err)
	}
}

func TestStateStoreWithoutFileRefusesToUpdate(t *testing.T) {
	s, _ := openRepo(t)
	if err := s.Finish(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
}

func TestResumedLaunchClearsTheOwnerOfThePreviousRun(t *testing.T) {
	s, _ := openRepo(t)
	launch(t, s, ATW, "B6", false)
	if err := s.Update(func(st *State) error { st.Owner = "A"; return nil }); err != nil {
		t.Fatal(err)
	}
	if l := launch(t, s, ATW, "B6", false); l.Outcome != Resumed {
		t.Fatalf("got %+v", l)
	}
	if st, _ := s.Read(); st.Owner != "" {
		t.Errorf("owner %q", st.Owner)
	}
}
