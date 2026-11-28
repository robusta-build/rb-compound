# Decisions and questions — harness

Log written by boss. Each entry: decision, alternative set aside, confidence, cost if wrong (reversible in the story, reversible in the epic, touches the outside).

## 2026-11-28 — boss atw harness (B1 to B5), on epic/harness

- D1 — Branch: `epic/harness`, the expected branch, already checked out. `features/bulker/` stays untracked and untouched. Run batch by batch: the documents of `Bn+1` are written once `Bn` is submitted, so that later designs read the delivered files. Cost if wrong: reversible in the epic. Confidence: high.
- D2 — atw Gap-BASELINE-1 — harness-baseline.story.md — retained: the Proposition (Claude Code session transcripts under `~/.claude/projects/`, the action-audit journal only to find the boss sessions). Set aside: the action-audit journal alone, which carries no question text. Cost if wrong: reversible in the story. Confidence: high.
- D3 — atw OQ-BASELINE-1 — harness-baseline.brainstorm.md — retained: the Proposition (the most-questioned epic whose start commit is still in git, the skipped epics named with their counts). Set aside: the most-questioned epic even when not replayable, which leaves goal-trial and harness-replay without a target. Cost if wrong: reversible in the story. Confidence: high.
- D4 — atw OQ-BASELINE-1 (design) — harness-baseline.design.md — retained: labels cut at 100 characters kept in the report, the snapshot `harness-baseline.questions.json` never committed (ignored by git); boss never pushes, Nicolas rereads the report before a push. Set aside: the Proposition as is (snapshot of every project's questions committed to a public repository), and masking the labels, which AC-BASELINE-2 needs. Cost if wrong: reversible in the story (nothing is pushed). Confidence: medium.
