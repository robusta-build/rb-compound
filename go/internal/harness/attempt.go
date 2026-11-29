package harness

import (
	"fmt"
	"strings"
	"time"
)

// RefusalReason says why Attempt refused a round.
type RefusalReason string

const (
	SameModelNoChange RefusalReason = "same-model-no-change"
	BudgetExhausted   RefusalReason = "budget-exhausted"
)

// SpentCounter is one budget that reached its limit.
type SpentCounter struct {
	Counter Counter
	Count   int
	Budget  int
}

// Refusal is the error of an attempt the harness declines; Spent lists the exhausted budgets.
type Refusal struct {
	Reason RefusalReason
	Spent  []SpentCounter
}

// Error is the stdout line of the refusal.
func (r *Refusal) Error() string {
	if r.Reason != BudgetExhausted {
		return string(r.Reason)
	}
	parts := make([]string, len(r.Spent))
	for i, c := range r.Spent {
		parts[i] = fmt.Sprintf("%s %d/%d", c.Counter, c.Count, c.Budget)
	}
	return string(r.Reason) + " " + strings.Join(parts, ", ")
}

// Unwrap is ErrBudgetExhausted for a budget refusal, nil otherwise.
func (r *Refusal) Unwrap() error {
	if r.Reason == BudgetExhausted {
		return ErrBudgetExhausted
	}
	return nil
}

func (s *store) Attempt(bug, model, changed string) (int, error) {
	bug, model, changed = strings.TrimSpace(bug), strings.TrimSpace(model), strings.TrimSpace(changed)
	remaining := 0
	err := s.Update(func(st *State) error {
		switch {
		case bug == "":
			return &FieldError{"bug", "must not be empty"}
		case model == "":
			return &FieldError{"model", "must not be empty"}
		}
		now := s.now().UTC()
		if spent := spentBudgets(*st, bug, minutesWithoutProgress(*st, s.headDate(), now)); len(spent) > 0 {
			return &Refusal{Reason: BudgetExhausted, Spent: spent}
		}
		if noChange(*st, bug, model, changed) {
			return &Refusal{Reason: SameModelNoChange}
		}
		round := st.Counters.FixRounds[bug] + 1
		st.Counters.FixRounds[bug] = round
		st.Attempts = append(st.Attempts, Attempt{Bug: bug, Round: round, Model: model, Changed: changed, At: now.Format(time.RFC3339)})
		remaining = st.Budgets.FixRounds - round
		return nil
	})
	return remaining, err
}

// headDate is the committer date of HEAD; the zero time when HEAD has no commit.
func (s *store) headDate() time.Time {
	out, err := runGit(s.root, "log", "-1", "--format=%cI")
	if err != nil {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(out))
	if err != nil {
		return time.Time{}
	}
	return t
}

// minutesWithoutProgress runs from the earliest attempt not older than HEAD; 0 when none.
func minutesWithoutProgress(st State, head, now time.Time) int {
	var start time.Time
	for _, a := range st.Attempts {
		at, err := time.Parse(time.RFC3339, a.At)
		if err != nil || at.Before(head) {
			continue
		}
		if start.IsZero() || at.Before(start) {
			start = at
		}
	}
	if start.IsZero() || now.Before(start) {
		return 0
	}
	return int(now.Sub(start) / time.Minute)
}

func spentBudgets(st State, bug string, minutes int) []SpentCounter {
	var spent []SpentCounter
	if n := st.Counters.FixRounds[bug]; n >= st.Budgets.FixRounds {
		spent = append(spent, SpentCounter{FixRounds, n, st.Budgets.FixRounds})
	}
	if n := st.Counters.HookRelaunches; n >= st.Budgets.HookRelaunches {
		spent = append(spent, SpentCounter{HookRelaunches, n, st.Budgets.HookRelaunches})
	}
	if minutes >= st.Budgets.Minutes {
		spent = append(spent, SpentCounter{Minutes, minutes, st.Budgets.Minutes})
	}
	return spent
}

func noChange(st State, bug, model, changed string) bool {
	for i := len(st.Attempts) - 1; i >= 0; i-- {
		prev := st.Attempts[i]
		if prev.Bug != bug {
			continue
		}
		return prev.Model == model && (changed == "" || changed == strings.TrimSpace(prev.Changed))
	}
	return false
}
