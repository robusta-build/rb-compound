# Fix loop (ATW)

Design: features/harness-mechanics/__done/fixman-budgets/fixman-budgets.design.md (R-FIXMANBUDGETS-42 to R-FIXMANBUDGETS-53). Read with Read by the Boss in an ATW run.

## Ladder

```ts
type Rung = "retry-with-change" | "fixman" | "stronger-model" | "nicolas"
type Tier = string // a `model:` value of agents/*.md, ordered by its paired `effort:`, low < medium < high
type LoopAttempt = { bug: string; rung: Rung; model: Tier; changed: string } // one `harness attempt` call
```

## Rules

- Entry: the loop runs in every ATW run. A bug is in scope unless its correction must change another epic's code, judged by the Boss; reading it keeps the bug in scope. Tests still red after the two relaunches of Phase 6 are a bug in scope. In scope, the Boss launches Fixman (`Mode: atw` on line 1) to capture it in the epic's fix document, `<epic stem>.fix.md`. For a story bug, the prompt carries `Story: <story slug>`, which Fixman writes as is in the entry's `### Context`. The key of its report is the `--bug` of every attempt.
- Routing: the Boss reads the entry and the project's test configuration. Covered (a file is source or test code of an app or module whose build manifest, CLAUDE.md or README names a test command; documentation and agent prose are never covered) or in doubt: tddman. Not covered: codebot.
- Red test, covered entry, before attempt 1: one launch of tddman (`Mode: atw`, `<fix path> <key>`, `Red test only`, its frontmatter model). No `harness attempt` precedes it, it counts no round, it is not a relaunch of §Sub-agent contract's bound. Its report line `Red test: <path>::<test name> — <failure seen>` feeds each attempt.
- Red test impossible (`Red test: impossible — <cause>` and `Tried: <what>` in the report): no relaunch, no `harness attempt`, `harness stop --motive 7 --detail "<fix key>: test rouge impossible"` (`--story <story>` when the bug belongs to a story); §Submit with fix does not apply. Three solutions, in this order, as commands for Nicolas, none picked, no RLOQ:
  1. Nicolas writes or names the test: `rbc:tddman <fix path> <key> LFG fast` with the line `Red test: <path>::<test name>`; no round counted for what happened before the test.
  2. The fix stays captured and open: nothing to run.
  3. Forced, without test: `rbc:codebot <fix path> <key> LFG fast` with the line `No red test: forced by Nicolas`.
- Attempt 1: tddman on the fix entry (covered) or codebot (not covered), its frontmatter model, `--changed ""`.
- Before each correction, `harness attempt --bug <key> --model <id> --changed "<what differs>"`. Exit 0: launch tddman on the fix entry, with that model (`Mode: atw`, `<fix path> <key> LFG fast`, the line `Red test: <ref>` copied from the red-test report); on an uncovered entry, codebot, then the checkbot it returns. Exit 1 with a stdout line: a refusal.
- Each failed attempt climbs one rung, never back, never skipped by choice:
  1. retry-with-change: same model, a new context, split or plan, said in `--changed`.
  2. fixman: Fixman enriches the entry with the failed attempts' material; `--changed` names the enrichment.
  3. stronger-model: the next tier above the previous attempt's model, passed as the `model` of the Agent tool; `--changed` may be empty. Later failures stay here, each with a new `--changed`, while `attempt` accepts.
  4. nicolas: reached when `attempt` refuses `budget-exhausted`, or when no tier sits above the previous model.
- nicolas, a story bug whose story has an implementation commit: §Submit with fix when checkbot is green, motive 7 otherwise.
- nicolas, other cases (a bug of no story such as a gate `ci: failed`, no implementation commit, red checkbot): `harness stop --motive 7 --detail "<bug key>: <refusal line>"` (`--story <story>` when the bug belongs to a story), or `"<bug key>: no stronger model than <model>, fixRounds <n>/<max>"`. It is the only question to Nicolas about that bug.
- `same-model-no-change`: change the context, the split, the plan or the model, then ask again. Never launch a refused attempt.
- Green: tddman stamps `- Fixed:` on the entry (after codebot, the Boss stamps it once checkbot is green, and flips the document's `status` key to CLOSED when no entry is left open); the fix document goes into the Phase 6 commit of the story.
- A bug fixed that reveals another: a new entry, a new key, its own rounds. A bug reopened by `fixman reopen` keeps its key and its counted rounds; its red-test launch counts none.
- No reproduction: captured, no attempt; the run goes on.
- Out of scope: OQ-HARNESS-7 of the root epic. A Fixman ticket, no attempt, the independent stories go on, motive 5 when the rest depends on the fix. A correction that requires changing another epic's code is motive 5, never one more attempt.
- Exit 3 (no state file): the attempt runs uncounted, each rung once, stronger-model not repeated.
- The Boss never edits `.harness-state.json` and never states a counter; only Nicolas raises a budget there.

## Submit with fix

Design: features/agent-iteration/submit-with-fix/submit-with-fix.design.md (R-SUBMITFIX-01 to R-SUBMITFIX-07). Only in an ATW run, at the nicolas rung of a story bug.

1. `rbc:checkbot after <paths>` on the tree. Red: motive 7 as above, nothing else changes.
2. One commit `fix(<story>): <key> left open`: the tree, with the code of the failed attempts and the fix document. The attempts are never discarded back to the implementation commit. No test is skipped, deleted or marked as an expected failure to get the green.
3. Phase 7 for the story, its second line followed by `Open fix: <key>`; the commit sha of step 2 is its `<sha>`. No `harness stop`.
4. The next story starts. A story that depends on this one is not skipped: it starts under the lock of the epic, a SUBMITTED story counting as submitted. Checkbot runs as today for the stories that follow.
5. Phase 8 story lines `submitted with fix <key>` and `inherits <key> from <story>` come from `harness check fixes <epic path>` run at Phase 8, never from the conversation.

Unchanged: motives 1 to 6, an agent BLOCKED before any implementation commit, the design check still failing, a `ci: failed` bug, a `rbc:storyman submit` that stops (motive 7), an unruled review RLOQ (`wip`, no motive).
