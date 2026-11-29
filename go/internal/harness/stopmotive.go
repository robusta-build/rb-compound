// Package harness holds the ATW harness: the stop motives, the decision register reader, the state file `.harness-state.json` and the reintegration check of a story.
//
// Design: ./features/harness/stop-list/stop-list.design.md
// Requirements: R-STOPLIST-41, R-STOPLIST-42, R-STOPLIST-43
//
// Design: ./features/harness/decision-register/decision-register.design.md
// Requirements: R-DECISIONREG-41, R-DECISIONREG-42, R-DECISIONREG-43, R-DECISIONREG-44, R-DECISIONREG-45, R-DECISIONREG-46, R-DECISIONREG-63
//
// Design: ./features/harness-mechanics/atw-state-file/atw-state-file.design.md
// Requirements: R-ATWSTATEFILE-01, R-ATWSTATEFILE-02, R-ATWSTATEFILE-03, R-ATWSTATEFILE-04, R-ATWSTATEFILE-05, R-ATWSTATEFILE-06, R-ATWSTATEFILE-07, R-ATWSTATEFILE-21, R-ATWSTATEFILE-22, R-ATWSTATEFILE-23, R-ATWSTATEFILE-24, R-ATWSTATEFILE-25, R-ATWSTATEFILE-26, R-ATWSTATEFILE-27, R-ATWSTATEFILE-41, R-ATWSTATEFILE-42, R-ATWSTATEFILE-43, R-ATWSTATEFILE-44, R-ATWSTATEFILE-45, R-ATWSTATEFILE-46
//
// Design: ./features/harness-mechanics/reintegration-check/reintegration-check.design.md
// Requirements: R-REINTCHECK-21, R-REINTCHECK-22, R-REINTCHECK-23, R-REINTCHECK-24, R-REINTCHECK-41, R-REINTCHECK-42, R-REINTCHECK-43, R-REINTCHECK-44, R-REINTCHECK-61, R-REINTCHECK-62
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
