# Fix loop (ATW)

Design: features/harness-mechanics/fixman-budgets/fixman-budgets.design.md (R-FIXMANBUDGETS-42 to R-FIXMANBUDGETS-53). Read with Read by the Boss in an ATW run.

## Ladder

```ts
type Rung = "retry-with-change" | "fixman" | "stronger-model" | "nicolas"
type Tier = string // a `model:` value of agents/*.md, ordered by its paired `effort:`, low < medium < high
type LoopAttempt = { bug: string; rung: Rung; model: Tier; changed: string } // one `harness attempt` call
```

## Rules

- On: the loop runs only when the epic's `## Boundaries` section carries at least one `Mode :` line, read as the gate reads it (`Mode:` accepted, lines inside fenced blocks ignored).
- Off: no fix entry, no `harness attempt`, no gate call from the loop. Red tests after the two relaunches of Phase 6 stay motive 7; every other bug follows the stop list as it stands.
- Entry, loop on: a bug is in scope when its correction touches only the boundaries the epic declares `Mode : modifiable-by-this-epic`. Tests still red after the two relaunches of Phase 6 are a bug in scope. So are a line of a failed `harness check report` other than `boundaries:`, and a gap line of a `fail` verdict of `harness check verdict` (Phase 7 bis of `boss-method`). In scope, the Boss launches Fixman (`Mode: atw` on line 1) to capture it in the epic's fix document, `<epic stem>.fix.md`. The key of its report is the `--bug` of every attempt.
- Attempt 1: tddman on the fix entry, its frontmatter model, `--changed ""`.
- Before each correction, `harness attempt --bug <key> --model <id> --changed "<what differs>"`. Exit 0: launch tddman on the fix entry, with that model (`Mode: atw`, `<fix path> <key> LFG fast`). Exit 1 with a stdout line: a refusal.
- Each failed attempt climbs one rung, never back, never skipped by choice:
  1. retry-with-change: same model, a new context, split or plan, said in `--changed`.
  2. fixman: Fixman enriches the entry with the failed attempts' material; `--changed` names the enrichment.
  3. stronger-model: the next tier above the previous attempt's model, passed as the `model` of the Agent tool; `--changed` may be empty. Later failures stay here, each with a new `--changed`, while `attempt` accepts.
  4. nicolas: reached when `attempt` refuses `budget-exhausted`, or when no tier sits above the previous model.
- nicolas: `harness stop --motive 7 --detail "<bug key>: <refusal line>"`, or `"<bug key>: no stronger model than <model>, fixRounds <n>/<max>"`. It is the only question to Nicolas about that bug.
- `same-model-no-change`: change the context, the split, the plan or the model, then ask again. Never launch a refused attempt.
- After each attempt, red or green, `harness check boundaries --epic <epic path>` before the next attempt or the commit. Exit 1 is motive 5 with the gate's lines, never one more attempt. A repository without `roadmap.yaml` fails the gate there too.
- Green: tddman stamps `- Fixed:` on the entry; the fix document goes into the Phase 6 commit of the story.
- A bug fixed that reveals another: a new entry, a new key, its own rounds. A bug reopened by `fixman reopen` keeps its key and its counted rounds.
- No reproduction: captured, no attempt; the run goes on.
- Out of scope: OQ-HARNESS-7 of the root epic. A Fixman ticket, no attempt, the independent stories go on, motive 5 when the rest depends on the fix. A correction touching a read-only module is motive 5 of the gate, never one more attempt.
- Exit 3 (no state file): the attempt runs uncounted, each rung once, stronger-model not repeated.
- The Boss never edits `.harness-state.json` and never states a counter; only Nicolas raises a budget there.
