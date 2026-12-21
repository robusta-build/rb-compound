// Package harness holds the ATW harness: the stop motives, the decision register reader, the state file `.harness-state.json`, the resolved check of a story, the run reports of the sub-agents, the tidy of the feature branch, the refusal journal, the permissions check, the merge gate, the forge: settings check, pull request, auto-merge and the GitLab CI reader, and the replay of an epic with its report and comparison.
//
// Design: ./features/harness/__done/stop-list/stop-list.design.md
// Requirements: R-STOPLIST-41, R-STOPLIST-42, R-STOPLIST-43
//
// Design: ./features/harness/__done/decision-register/decision-register.design.md
// Requirements: R-DECISIONREG-41, R-DECISIONREG-42, R-DECISIONREG-43, R-DECISIONREG-44, R-DECISIONREG-45, R-DECISIONREG-46
//
// Design: ./features/harness-mechanics/atw-state-file/atw-state-file.design.md
// Requirements: R-ATWSTATEFILE-01, R-ATWSTATEFILE-02, R-ATWSTATEFILE-03, R-ATWSTATEFILE-04, R-ATWSTATEFILE-05, R-ATWSTATEFILE-06, R-ATWSTATEFILE-07, R-ATWSTATEFILE-21, R-ATWSTATEFILE-22, R-ATWSTATEFILE-23, R-ATWSTATEFILE-24, R-ATWSTATEFILE-25, R-ATWSTATEFILE-26, R-ATWSTATEFILE-27, R-ATWSTATEFILE-41, R-ATWSTATEFILE-42, R-ATWSTATEFILE-43, R-ATWSTATEFILE-44, R-ATWSTATEFILE-45, R-ATWSTATEFILE-46
//
// Design: ./features/harness-mechanics/__done/reintegration-check/reintegration-check.design.md
// Requirements: R-REINTCHECK-21, R-REINTCHECK-22, R-REINTCHECK-23, R-REINTCHECK-24, R-REINTCHECK-41, R-REINTCHECK-42, R-REINTCHECK-43, R-REINTCHECK-44, R-REINTCHECK-61, R-REINTCHECK-62
//
// Design: features/agent-iteration/remove-boundaries-gate/remove-boundaries-gate.design.md
// Requirements: R-REMOVEGATE-03, R-REMOVEGATE-04, R-REMOVEGATE-05, R-REMOVEGATE-07, R-REMOVEGATE-08
//
// Design: ./features/agent-iteration/drop-roadmap-prepare/drop-roadmap-prepare.design.md
// Requirements: R-DROPROADMAP-01, R-DROPROADMAP-02, R-DROPROADMAP-03, R-DROPROADMAP-04, R-DROPROADMAP-05, R-DROPROADMAP-06, R-DROPROADMAP-07, R-DROPROADMAP-21, R-DROPROADMAP-22, R-DROPROADMAP-23, R-DROPROADMAP-24
//
// Design: ./features/harness-mechanics/__done/fixman-budgets/fixman-budgets.design.md
// Requirements: R-FIXMANBUDGETS-21, R-FIXMANBUDGETS-22, R-FIXMANBUDGETS-23, R-FIXMANBUDGETS-24, R-FIXMANBUDGETS-25, R-FIXMANBUDGETS-26, R-FIXMANBUDGETS-27, R-FIXMANBUDGETS-28, R-FIXMANBUDGETS-29, R-FIXMANBUDGETS-30, R-FIXMANBUDGETS-31
//
// Design: ./features/harness-mechanics/__done/run-report/run-report.design.md
// Requirements: R-RUNREPORT-21, R-RUNREPORT-22, R-RUNREPORT-23, R-RUNREPORT-24, R-RUNREPORT-42, R-RUNREPORT-43, R-RUNREPORT-44, R-RUNREPORT-45, R-RUNREPORT-46, R-RUNREPORT-65, R-RUNREPORT-81, R-RUNREPORT-82
//
// Design: ./features/agent-iteration-3/__done/document-access/document-access.design.md
// Requirements: R-DOCUMENTACCESS-81
//
// Design: ./features/harness-delivery/__done/merge-review/merge-review.design.md
// Requirements: R-MERGEREVIEW-01, R-MERGEREVIEW-02, R-MERGEREVIEW-03, R-MERGEREVIEW-04, R-MERGEREVIEW-05, R-MERGEREVIEW-06, R-MERGEREVIEW-07, R-MERGEREVIEW-21, R-MERGEREVIEW-22, R-MERGEREVIEW-23
//
// Design: ./features/harness-delivery/__done/branch-tidy/branch-tidy.design.md
// Requirements: R-BRANCHTIDY-01, R-BRANCHTIDY-21, R-BRANCHTIDY-22, R-BRANCHTIDY-23, R-BRANCHTIDY-24, R-BRANCHTIDY-25, R-BRANCHTIDY-41, R-BRANCHTIDY-42, R-BRANCHTIDY-43, R-BRANCHTIDY-61, R-BRANCHTIDY-62
//
// Design: ./features/harness-delivery/permission-guard/permission-guard.design.md
// Requirements: R-PERMISSIONGUARD-42, R-PERMISSIONGUARD-43, R-PERMISSIONGUARD-61, R-PERMISSIONGUARD-62, R-PERMISSIONGUARD-63, R-PERMISSIONGUARD-64
//
// Design: ./features/harness-delivery/__done/merge-gate/merge-gate.design.md
// Requirements: R-MERGEGATE-01, R-MERGEGATE-02, R-MERGEGATE-03, R-MERGEGATE-04, R-MERGEGATE-05, R-MERGEGATE-06, R-MERGEGATE-07, R-MERGEGATE-21, R-MERGEGATE-22, R-MERGEGATE-23, R-MERGEGATE-24
//
// Design: ./features/harness-delivery/forge-auto-merge/forge-auto-merge.design.md
// Requirements: R-FORGEAUTOMERGE-01, R-FORGEAUTOMERGE-02, R-FORGEAUTOMERGE-03, R-FORGEAUTOMERGE-21, R-FORGEAUTOMERGE-22, R-FORGEAUTOMERGE-23, R-FORGEAUTOMERGE-41, R-FORGEAUTOMERGE-42, R-FORGEAUTOMERGE-43, R-FORGEAUTOMERGE-44, R-FORGEAUTOMERGE-45, R-FORGEAUTOMERGE-61, R-FORGEAUTOMERGE-62, R-FORGEAUTOMERGE-63
//
// Design: ./features/__done/harness-tuning/__done/modes-presets/modes-presets.design.md
// Requirements: R-MODESPRESETS-01, R-MODESPRESETS-02, R-MODESPRESETS-03, R-MODESPRESETS-04, R-MODESPRESETS-21, R-MODESPRESETS-22, R-MODESPRESETS-23, R-MODESPRESETS-24, R-MODESPRESETS-25
//
// Design: ./features/__done/harness-tuning/__done/harness-replay/harness-replay.design.md
// Requirements: R-HARNESSREPLAY-01, R-HARNESSREPLAY-02, R-HARNESSREPLAY-03, R-HARNESSREPLAY-04, R-HARNESSREPLAY-05, R-HARNESSREPLAY-06, R-HARNESSREPLAY-07, R-HARNESSREPLAY-21, R-HARNESSREPLAY-22, R-HARNESSREPLAY-23, R-HARNESSREPLAY-24, R-HARNESSREPLAY-25, R-HARNESSREPLAY-26, R-HARNESSREPLAY-27, R-HARNESSREPLAY-41, R-HARNESSREPLAY-42, R-HARNESSREPLAY-43, R-HARNESSREPLAY-44, R-HARNESSREPLAY-45, R-HARNESSREPLAY-61, R-HARNESSREPLAY-62
//
// Design: ./features/agent-iteration/boss-reduction/boss-reduction.design.md
// Requirements: R-BOSSREDUCTION-82
//
// Design: ./features/agent-iteration/tdd-review-loop/tdd-review-loop.design.md
// Requirements: R-TDDREVIEW-81, R-TDDREVIEW-82, R-TDDREVIEW-83, R-TDDREVIEW-84
//
// Design: features/agent-iteration/boss-update/boss-update.design.md
// Requirements: R-BOSSUPDATE-21, R-BOSSUPDATE-22, R-BOSSUPDATE-23, R-BOSSUPDATE-24
//
// Design: features/agent-iteration/boss-prepare/boss-prepare.design.md
// Requirements: R-BOSSPREPARE-01, R-BOSSPREPARE-02, R-BOSSPREPARE-03, R-BOSSPREPARE-04, R-BOSSPREPARE-05
//
// Design: features/agent-iteration-2/__done/resolved-key/resolved-key.design.md
// Requirements: R-RESOLVEDKEY-21, R-RESOLVEDKEY-22, R-RESOLVEDKEY-23, R-RESOLVEDKEY-24, R-RESOLVEDKEY-25, R-RESOLVEDKEY-45
//
// Design: features/agent-iteration-3/no-git-flow/no-git-flow.design.md
// Requirements: R-NOGITFLOW-41, R-NOGITFLOW-42, R-NOGITFLOW-43, R-NOGITFLOW-61, R-NOGITFLOW-62, R-NOGITFLOW-81
//
// Design: features/frontmatter/__done/bulker-yaml/bulker-yaml.design.md
// Requirements: R-BULKERYAML-161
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
