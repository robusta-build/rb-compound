package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

// clockedRepo opens a launched ATW state whose clock the test moves.
func clockedRepo(t *testing.T) (*store, string, *time.Time) {
	t.Helper()
	s, dir := openRepo(t)
	launch(t, s, ATW, "B9", false)
	now := t0
	s.now = func() time.Time { return now }
	return s, dir, &now
}

func attempt(t *testing.T, s StateStore, bug, model, changed string) int {
	t.Helper()
	n, err := s.Attempt(bug, model, changed)
	if err != nil {
		t.Fatalf("%s %s %q: %v", bug, model, changed, err)
	}
	return n
}

func refusalOf(t *testing.T, err error) *Refusal {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("want *Refusal, got %v", err)
	}
	return r
}

func TestAttemptCountsDownAndStampsTheRound(t *testing.T) {
	s, _, _ := clockedRepo(t)
	for _, want := range []int{4, 3} {
		if got := attempt(t, s, "FIX-X-1", "sonnet", "step "+string(rune('0'+want))); got != want {
			t.Fatalf("got %d want %d", got, want)
		}
	}
	st, _ := s.Read()
	if st.Counters.FixRounds["FIX-X-1"] != 2 || len(st.Attempts) != 2 {
		t.Fatalf("got %+v", st)
	}
	if a := st.Attempts[1]; a.Bug != "FIX-X-1" || a.Round != 2 || a.Model != "sonnet" || a.At != "2026-11-29T10:00:00Z" {
		t.Fatalf("got %+v", a)
	}
}

func TestTwoBugsKeepSeparateCounts(t *testing.T) {
	s, _, _ := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "")
	attempt(t, s, "FIX-X-1", "sonnet", "split")
	if got := attempt(t, s, "FIX-X-2", "sonnet", ""); got != 4 {
		t.Fatalf("got %d", got)
	}
	st, _ := s.Read()
	if st.Counters.FixRounds["FIX-X-1"] != 2 || st.Counters.FixRounds["FIX-X-2"] != 1 {
		t.Fatalf("got %v", st.Counters.FixRounds)
	}
}

func TestSameModelWithoutChangeIsRefusedAndWritesNothing(t *testing.T) {
	s, dir, _ := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "split the test")
	before := readFile(t, dir)
	for _, changed := range []string{"", "  ", " split the test "} {
		_, err := s.Attempt("FIX-X-1", "sonnet", changed)
		r := refusalOf(t, err)
		if r.Reason != SameModelNoChange || r.Error() != "same-model-no-change" || errors.Unwrap(r) != nil {
			t.Fatalf("%q: got %+v", changed, r)
		}
	}
	if string(readFile(t, dir)) != string(before) {
		t.Error("a refusal wrote the file")
	}
}

func TestFirstAttemptAndAnotherModelPassWithEmptyChange(t *testing.T) {
	s, _, _ := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "")
	attempt(t, s, "FIX-X-1", "opus", "")
	attempt(t, s, "FIX-X-1", "sonnet", "")
}

func TestAttemptTrimsItsValues(t *testing.T) {
	s, _, _ := clockedRepo(t)
	attempt(t, s, " FIX-X-1 ", " sonnet ", "")
	if _, err := s.Attempt("FIX-X-1", "sonnet", ""); refusalOf(t, err).Reason != SameModelNoChange {
		t.Fatalf("got %v", err)
	}
}

func TestBlankBugOrModelIsAFieldError(t *testing.T) {
	s, dir, _ := clockedRepo(t)
	before := readFile(t, dir)
	for bug, model := range map[string]string{"": "m", " ": "m", "b": "", "b ": " "} {
		_, err := s.Attempt(bug, model, "")
		want := "model"
		if strings.TrimSpace(bug) == "" {
			want = "bug"
		}
		if got := fieldOf(t, err); got != want {
			t.Errorf("%q %q: got %s", bug, model, got)
		}
	}
	if string(readFile(t, dir)) != string(before) {
		t.Error("an error wrote the file")
	}
}

func TestRoundsSpentRefuseBeforeTheChangeCheck(t *testing.T) {
	s, _, _ := clockedRepo(t)
	_ = s.Update(func(st *State) error { st.Budgets.FixRounds = 2; return nil })
	attempt(t, s, "FIX-X-1", "sonnet", "")
	attempt(t, s, "FIX-X-1", "opus", "")
	_, err := s.Attempt("FIX-X-1", "opus", "")
	r := refusalOf(t, err)
	if r.Reason != BudgetExhausted || r.Error() != "budget-exhausted fixRounds 2/2" || !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("got %q", r.Error())
	}
	if got := attempt(t, s, "FIX-X-2", "sonnet", ""); got != 1 {
		t.Fatalf("another bug must pass, got %d", got)
	}
}

func TestRoundsAndMinutesSpentAreListedRoundsFirst(t *testing.T) {
	s, _, now := clockedRepo(t)
	_ = s.Update(func(st *State) error { st.Budgets.FixRounds = 1; return nil })
	attempt(t, s, "FIX-X-1", "sonnet", "")
	*now = t0.Add(17*time.Minute + 30*time.Second)
	_, err := s.Attempt("FIX-X-1", "sonnet", "")
	if got := refusalOf(t, err).Error(); got != "budget-exhausted fixRounds 1/1, minutes 17/15" {
		t.Fatalf("got %q", got)
	}
}

func TestHookRelaunchesSpentRefuseAttempts(t *testing.T) {
	s, _, _ := clockedRepo(t)
	_ = s.Update(func(st *State) error { st.Counters.HookRelaunches = 3; return nil })
	_, err := s.Attempt("FIX-X-1", "sonnet", "")
	if got := refusalOf(t, err).Error(); got != "budget-exhausted hookRelaunches 3/3" {
		t.Fatalf("got %q", got)
	}
}

func TestCommitRestartsTheMinutes(t *testing.T) {
	s, dir, now := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "")
	*now = t0.Add(10 * time.Minute)
	attempt(t, s, "FIX-X-1", "opus", "")
	git(t, dir, "commit", "--allow-empty", "-q", "-m", "progress")
	head := time.Now().UTC()
	*now = head.Add(20 * time.Minute)
	if _, err := s.Attempt("FIX-X-1", "sonnet", ""); err != nil {
		t.Fatalf("the first attempt after a commit opens the loop: %v", err)
	}
	*now = head.Add(20*time.Minute + 14*time.Minute)
	attempt(t, s, "FIX-X-1", "opus", "")
	*now = head.Add(20*time.Minute + 15*time.Minute)
	_, err := s.Attempt("FIX-X-1", "sonnet", "")
	if got := refusalOf(t, err).Error(); got != "budget-exhausted minutes 15/15" {
		t.Fatalf("got %q", got)
	}
}

func TestWithoutCommitMinutesRunFromTheEarliestAttempt(t *testing.T) {
	s, _, now := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "")
	*now = t0.Add(14 * time.Minute)
	attempt(t, s, "FIX-X-2", "sonnet", "")
	*now = t0.Add(15 * time.Minute)
	_, err := s.Attempt("FIX-X-3", "sonnet", "")
	if got := refusalOf(t, err).Error(); got != "budget-exhausted minutes 15/15" {
		t.Fatalf("got %q", got)
	}
}

func TestNoAttemptMeansZeroMinutes(t *testing.T) {
	s, _, now := clockedRepo(t)
	*now = t0.Add(10 * time.Hour)
	attempt(t, s, "FIX-X-1", "sonnet", "")
}

func TestAbsentStateFileCreatesNothing(t *testing.T) {
	s, dir := openRepo(t)
	if _, err := s.Attempt("FIX-X-1", "sonnet", ""); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Read(); !errors.Is(err, ErrAbsent) {
		t.Fatal("a file appeared in " + dir)
	}
}

func TestBumpRefusesFixRoundsAndMinutes(t *testing.T) {
	s, _, _ := clockedRepo(t)
	for _, c := range []Counter{FixRounds, Minutes} {
		_, err := s.Bump(c)
		if fieldOf(t, err) != "counter" {
			t.Errorf("%s: got %v", c, err)
		}
	}
}

func TestVersionOneFileIsRewrittenAsTheCurrentVersionByTheNextAttempt(t *testing.T) {
	s, dir, _ := clockedRepo(t)
	old := `{"version":1,"presets":["atw"],"target":"B1","counters":{"fixRounds":3,"hookRelaunches":2}}`
	writeRaw(t, dir, old)
	if got, _ := s.Read(); got.Version != schemaVersion || got.Counters.HookRelaunches != 2 {
		t.Fatalf("got %+v", got)
	}
	if string(readFile(t, dir)) != old {
		t.Fatal("read rewrote the file")
	}
	if got := attempt(t, s, "FIX-X-1", "sonnet", ""); got != 4 {
		t.Fatalf("got %d", got)
	}
	out := string(readFile(t, dir))
	if !strings.Contains(out, `"version": 4`) || !strings.Contains(out, `"hookRelaunches": 2`) {
		t.Fatalf("got %s", out)
	}
}

func TestSameTargetKeepsRoundsAndAttemptsOtherTargetAndResetDropThem(t *testing.T) {
	s, _, _ := clockedRepo(t)
	attempt(t, s, "FIX-X-1", "sonnet", "")
	launch(t, s, ATW, "B9", false)
	if got, _ := s.Read(); got.Counters.FixRounds["FIX-X-1"] != 1 || len(got.Attempts) != 1 {
		t.Fatalf("got %+v", got)
	}
	launch(t, s, ATW, "B9", true)
	if got, _ := s.Read(); len(got.Counters.FixRounds) != 0 || len(got.Attempts) != 0 {
		t.Fatalf("reset: %+v", got)
	}
	attempt(t, s, "FIX-X-1", "sonnet", "")
	launch(t, s, ATW, "B10", false)
	if got, _ := s.Read(); len(got.Counters.FixRounds) != 0 || len(got.Attempts) != 0 {
		t.Fatalf("other target: %+v", got)
	}
}

func TestSpentBugNeverStopsARelaunch(t *testing.T) {
	s, _, _ := clockedRepo(t)
	_ = s.Update(func(st *State) error { st.Budgets.FixRounds = 1; return nil })
	attempt(t, s, "FIX-X-1", "sonnet", "")
	if _, err := seededLaunch(t, s, LaunchRequest{Preset: ATW, Target: "B9"}); err != nil {
		t.Fatalf("got %v", err)
	}
	if got, _ := s.Read(); got.Stop != nil {
		t.Fatalf("got %+v", got.Stop)
	}
}

func writeRaw(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, StateFile), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
