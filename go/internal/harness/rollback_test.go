package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func launchRepo(t *testing.T) (*store, string) {
	t.Helper()
	s, dir := openRepo(t)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "first")
	return s, dir
}

func pmfRequest() LaunchRequest {
	return LaunchRequest{Preset: PMF, Target: "e"}
}

func tagCommit(t *testing.T, dir string) string {
	t.Helper()
	out, err := runGit(dir, "rev-parse", "--verify", "--quiet", "refs/tags/pmf/e/avant")
	if err != nil {
		return ""
	}
	return out
}

func hasExcludeLine(dir string) bool {
	ex, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	return strings.Contains(string(ex), ".harness-state.json")
}

func TestRollbackTagNamesTheEpic(t *testing.T) {
	if got := RollbackTag("harness-tuning"); got != "pmf/harness-tuning/avant" {
		t.Fatalf("got %q", got)
	}
}

func TestPresetValuesOfBothPresets(t *testing.T) {
	s, dir := launchRepo(t)
	launch(t, s, ATW, "B1", false)
	atw, _ := s.Read()
	if strings.Join(atw.Presets, ",") != "atw" || atw.Settings != (Settings{"boss", "stop-list", "feature", true}) || !atw.Delivery.Tidy {
		t.Fatalf("atw %+v", atw)
	}
	if _, err := seededLaunch(t, s, pmfRequest()); err != nil {
		t.Fatal(err)
	}
	pmf, _ := s.Read()
	if strings.Join(pmf.Presets, ",") != "atw,pmf" || pmf.Settings != (Settings{"boss", "stop-list", "current", false}) || pmf.Delivery.Tidy {
		t.Fatalf("pmf %+v", pmf)
	}
	if tagCommit(t, dir) == "" {
		t.Error("no tag")
	}
}

func TestSwitchingResumeAppliesDefaultRbcYamlPresetAndKeepsCountersAndAttempts(t *testing.T) {
	s, dir := launchRepo(t)
	launch(t, s, ATW, "e", false)
	_ = s.Update(func(st *State) error { st.Delivery.Merge = "auto-to-develop"; return nil })
	if _, err := s.Bump(HookRelaunches); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Attempt("bug-1", "m", "c"); err != nil {
		t.Fatal(err)
	}
	before, _ := s.Read()
	l, err := seededLaunch(t, s, pmfRequest())
	if err != nil || l.Outcome != Resumed || l.Switched != ATW || l.Rollback != "pmf/e/avant" {
		t.Fatalf("%+v %v", l, err)
	}
	after, _ := s.Read()
	if strings.Join(after.Presets, ",") != "atw,pmf" || after.Settings.WorkBranch != "current" || after.Delivery.Tidy {
		t.Errorf("preset fields %+v", after)
	}
	if after.Delivery.Merge != "none" || after.Counters.HookRelaunches != 1 || len(after.Attempts) != 1 || after.Budgets != before.Budgets || after.Target != "e" {
		t.Errorf("fields reset or kept wrongly %+v", after)
	}
	l, err = seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "e"})
	if err != nil || l.Switched != PMF || l.Rollback != "" {
		t.Fatalf("back %+v %v", l, err)
	}
	back, _ := s.Read()
	if strings.Join(back.Presets, ",") != "atw" || back.Settings.WorkBranch != "feature" || !back.Delivery.Tidy || back.Counters.HookRelaunches != 1 {
		t.Errorf("back %+v", back)
	}
	if tagCommit(t, dir) == "" {
		t.Error("switch back to ATW must keep the tag")
	}
	if l, err = seededLaunch(t, s, pmfRequest()); err != nil || l.Switched != ATW {
		t.Fatalf("second PMF %+v %v", l, err)
	}
}

func TestResumeWithTheSamePresetResetsAHandEditToDefaultRbcYamlPreset(t *testing.T) {
	s, _ := launchRepo(t)
	if _, err := seededLaunch(t, s, pmfRequest()); err != nil {
		t.Fatal(err)
	}
	_ = s.Update(func(st *State) error { st.Settings.WorkBranch = "feature"; return nil })
	l, err := seededLaunch(t, s, pmfRequest())
	if err != nil || l.Switched != "" || l.Rollback != "pmf/e/avant" {
		t.Fatalf("%+v %v", l, err)
	}
	if got, _ := s.Read(); got.Settings.WorkBranch != "current" {
		t.Errorf("hand edit kept: %+v", got.Settings)
	}
}

func TestRequestFieldsAreRefusedWithoutWriting(t *testing.T) {
	s, dir := launchRepo(t)
	putEpic(t, dir, "e")
	putEpic(t, dir, "a b")
	putEpic(t, dir, "a..b")
	putStory(t, dir, "e", "story", "ACTIVE", "")
	cases := []struct {
		req   LaunchRequest
		field string
	}{
		{LaunchRequest{Preset: "x", Target: "e"}, "preset"},
		{LaunchRequest{Preset: PMF}, "target"},
		{LaunchRequest{Preset: PMF, Target: "story"}, "target"},
		{LaunchRequest{Preset: PMF, Target: "a b"}, "target"},
		{LaunchRequest{Preset: PMF, Target: "a..b"}, "target"},
	}
	for _, c := range cases {
		_, err := s.Launch(c.req)
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != c.field {
			t.Errorf("%+v: %v", c.req, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); err == nil || hasExcludeLine(dir) {
		t.Error("a refusal wrote")
	}
}

func TestDetachedHeadAndEmptyHeadAreRefused(t *testing.T) {
	s, dir := openRepo(t)
	putEpic(t, dir, "e")
	_, err := seededLaunch(t, s, pmfRequest())
	var ref *LaunchRefusal
	if !errors.As(err, &ref) || ref.Reason != NoCommit || err.Error() != "no commit on HEAD" {
		t.Fatalf("no commit: %v", err)
	}
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "x")
	git(t, dir, "checkout", "-q", "--detach")
	_, err = seededLaunch(t, s, pmfRequest())
	if !errors.As(err, &ref) || ref.Reason != DetachedHead || err.Error() != "detached HEAD: pmf needs a current branch" {
		t.Fatalf("detached: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, StateFile)); statErr == nil || hasExcludeLine(dir) {
		t.Error("a refusal wrote")
	}
	if tagCommit(t, dir) != "" {
		t.Error("tag set")
	}
}

func TestAnExistingTagRefusesAFreshLaunchAndIsNeverMoved(t *testing.T) {
	s, dir := launchRepo(t)
	git(t, dir, "tag", "pmf/e/avant")
	old := tagCommit(t, dir)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "second")
	_, err := seededLaunch(t, s, pmfRequest())
	var ref *LaunchRefusal
	if !errors.As(err, &ref) || ref.Reason != TagExists || ref.Tag != "pmf/e/avant" ||
		err.Error() != "tag pmf/e/avant exists: git tag -d pmf/e/avant to launch again" {
		t.Fatalf("%v", err)
	}
	if tagCommit(t, dir) != old {
		t.Error("tag moved")
	}
	if _, statErr := os.Stat(filepath.Join(dir, StateFile)); statErr == nil || hasExcludeLine(dir) {
		t.Error("a refusal wrote")
	}
}

func TestTagIsKeptOnResumeResetAndReplaceOfAPMFState(t *testing.T) {
	s, dir := launchRepo(t)
	if _, err := seededLaunch(t, s, pmfRequest()); err != nil {
		t.Fatal(err)
	}
	first := tagCommit(t, dir)
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "second")
	for _, req := range []LaunchRequest{pmfRequest(), {Preset: PMF, Target: "e", Reset: true}, pmfRequest()} {
		if l, err := seededLaunch(t, s, req); err != nil || l.Rollback != "pmf/e/avant" || l.Dirty {
			t.Fatalf("%+v: %+v %v", req, l, err)
		}
	}
	if tagCommit(t, dir) != first {
		t.Error("tag moved")
	}
}

func TestReplacingAnATWStateWithAnExistingTagIsRefused(t *testing.T) {
	s, dir := launchRepo(t)
	git(t, dir, "tag", "pmf/e/avant")
	launch(t, s, ATW, "B1", false)
	var ref *LaunchRefusal
	if _, err := seededLaunch(t, s, pmfRequest()); !errors.As(err, &ref) {
		t.Fatalf("%v", err)
	}
	if got, _ := s.Read(); got.Target != "B1" {
		t.Errorf("state changed %+v", got)
	}
}

func TestDirtyTrackedTreeSetsTheTagAndFlagsIt(t *testing.T) {
	s, dir := launchRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "a.txt")
	l, err := seededLaunch(t, s, pmfRequest())
	if err != nil || !l.Dirty || tagCommit(t, dir) == "" {
		t.Fatalf("%+v %v", l, err)
	}
}

func TestUntrackedFilesAreNotDirty(t *testing.T) {
	s, dir := launchRepo(t)
	_ = os.WriteFile(filepath.Join(dir, "u.txt"), []byte("u"), 0o644)
	if l, err := seededLaunch(t, s, pmfRequest()); err != nil || l.Dirty {
		t.Fatalf("%+v %v", l, err)
	}
}

func TestAFailedStateWriteDeletesTheTagThisCallCreated(t *testing.T) {
	s, dir := launchRepo(t)
	s.beforeRename = func() error { return errors.New("disk full") }
	if _, err := seededLaunch(t, s, pmfRequest()); err == nil {
		t.Fatal("expected failure")
	}
	if tagCommit(t, dir) != "" {
		t.Fatal("tag left behind")
	}
	s.beforeRename = nil
	if _, err := seededLaunch(t, s, pmfRequest()); err != nil {
		t.Fatalf("next launch refused: %v", err)
	}
}

func TestAFailedStateWriteKeepsAnOlderTag(t *testing.T) {
	s, dir := launchRepo(t)
	if _, err := seededLaunch(t, s, pmfRequest()); err != nil {
		t.Fatal(err)
	}
	s.beforeRename = func() error { return errors.New("disk full") }
	if _, err := seededLaunch(t, s, pmfRequest()); err == nil {
		t.Fatal("expected failure")
	}
	if tagCommit(t, dir) == "" {
		t.Fatal("older tag deleted")
	}
}

func TestSpentBudgetOnASwitchingResumeSetsNoTag(t *testing.T) {
	s, dir := launchRepo(t)
	launch(t, s, ATW, "e", false)
	for i := 0; i < 3; i++ {
		if _, err := s.Bump(HookRelaunches); err != nil {
			t.Fatal(err)
		}
	}
	_, err := seededLaunch(t, s, pmfRequest())
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("%v", err)
	}
	got, _ := s.Read()
	if got.Stop == nil || got.Stop.Motive != EscalationBudgetExhausted {
		t.Errorf("stop %+v", got.Stop)
	}
	if tagCommit(t, dir) != "" {
		t.Error("tag set")
	}
}

func TestAnATWLaunchNeverTouchesATag(t *testing.T) {
	s, dir := openRepo(t)
	launch(t, s, ATW, "B1", false)
	if out := git(t, dir, "tag", "--list"); out != "" {
		t.Errorf("tags %q", out)
	}
}
