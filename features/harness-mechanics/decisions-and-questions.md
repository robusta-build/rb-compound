# Decisions and questions — harness-mechanics

Log written by boss. Line format: `skills/boss-method/references/decision-register.md` of this branch.

## 2026-11-28 — boss atw harness-mechanics (B6 to B8), on epic/harness

- D1 — atw — harness-mechanics.epic.md — decided: run on `epic/harness`, batch by batch from B6, the documents of `Bn+1` written once `Bn` is submitted; `features/bulker/` stays untracked and untouched; the lines of this log follow the register format of this branch. Why: the branch named by the request, already checked out; later designs read the delivered files; one format with `harness`'s log from D18 on. Cost-if-wrong: reversible-in-epic. Confidence: high.
- D2 — atw OQ-ATWSTATEFILE-1 — atw-state-file.story.md — decided: the Proposition, a relaunch on the same batch keeps the counters and clears only the handled stop, `--reset` sets everything back to zero, another batch writes a fresh state. Why: a relaunch without memory would bypass the budgets of motive 7; resetting on every relaunch was set aside. Cost-if-wrong: reversible-in-epic. Confidence: high.
- D3 — atw Gap-ATWSTATEFILE-1 — atw-state-file.brainstorm.md — decided: the Proposition, the state is the Go subcommand `rb-compound harness` in `go/internal/harness`, no `harness/state.mjs`; the sibling stories follow on their next update. Why: the structuring decision of `harness.epic.md` (2026-11-28) puts the harness programs and hooks in Go, without Node; keeping the `.mjs` sketch was set aside. Cost-if-wrong: reversible-in-epic. Confidence: high.
- D4 — atw Gap-ATWSTATEFILE-2 — atw-state-file.brainstorm.md — decided: the Proposition, a `finish` command sets an end marker, every hook does nothing while it is set, a new `write` clears it. Why: the stop list counts `until <step>` and the lock as ends of run, not motives, so a normal end needs its own marker; an eighth motive was set aside, the list is closed. Cost-if-wrong: reversible-in-epic. Confidence: high.
