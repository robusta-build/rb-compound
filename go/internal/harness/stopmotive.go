// Package harness holds the vocabulary of the ATW harness: the stop motives and the decision register reader.
//
// Design: ./features/harness/stop-list/stop-list.design.md
// Requirements: R-STOPLIST-41, R-STOPLIST-42, R-STOPLIST-43
//
// Design: ./features/harness/decision-register/decision-register.design.md
// Requirements: R-DECISIONREG-41, R-DECISIONREG-42, R-DECISIONREG-43, R-DECISIONREG-44, R-DECISIONREG-45, R-DECISIONREG-46, R-DECISIONREG-63
package harness

import (
	"errors"
	"fmt"
)

type StopMotive int

const (
	IrreversibleOperation     StopMotive = 1
	SecuritySensitiveAction   StopMotive = 2
	UndelegatedOutsideEffect  StopMotive = 3
	BrokenPlan                StopMotive = 4
	BrokenEpicBoundary        StopMotive = 5
	UnmetEpicDependency       StopMotive = 6
	EscalationBudgetExhausted StopMotive = 7
)

var ErrInvalidMotive = errors.New("invalid stop motive")

// IsValid is true for 1..7 only.
func IsValid(motive StopMotive) bool {
	return motive >= IrreversibleOperation && motive <= EscalationBudgetExhausted
}

// Parse accepts exactly one ASCII digit from 1 to 7, nothing around it.
func Parse(text string) (StopMotive, error) {
	if len(text) == 1 && text[0] >= '1' && text[0] <= '7' {
		return StopMotive(text[0] - '0'), nil
	}
	return 0, fmt.Errorf("%w: %q", ErrInvalidMotive, text)
}
