---
lastUpdate: '2026-11-29'
feature: fixman-budgets
infix: FIXMANBUDGETS
---
# Brainstorm : Un bug dans le périmètre se corrige en boucle, dans un budget

Participants: bsman (autonomous)

Source: [fixman-budgets.story.md](fixman-budgets.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Read before deciding: `go/internal/harness` (`state.go`, `store.go`, README), `skills/fixman-method`, `agents/boss.md`, `skills/boss-method/references/stop-list.md`, `features/harness/decisions-and-questions.md` (D10), `features/harness-mechanics/boundaries-gate/boundaries-gate.story.md` (the `Mode :` line). `atw.md` does not exist in this worktree: D10 is read from the register only.

---

## Acceptance Criteria challenge

- AC-FIXMANBUDGETS-1: testable, in business language. A fix document entry exists before the first attempt; its key is the `--bug` of AC-2.
- AC-FIXMANBUDGETS-2: testable by the state file (`attempts`, `counters.fixRounds`). "Ce qui a changé" is a declared text: the harness counts and compares, it cannot check that the change is real. Say so in the AC.
- AC-FIXMANBUDGETS-3: testable only if "aucun changement déclaré" is defined: empty text, or text equal to the previous attempt's (OQ-FIXMANBUDGETS-5).
- AC-FIXMANBUDGETS-4: not testable by code as written. The harness records no rung, so "sans échelon sauté ni répété" lives in prose only (OQ-FIXMANBUDGETS-6). "Modèle plus capable" has no ordered source (Gap-FIXMANBUDGETS-1).
- AC-FIXMANBUDGETS-5: testable. Three budgets, one exit line: the refusal must say which one ran out, or the motive 7 detail cannot name "les compteurs". The relaunch budget (`hookRelaunches`) is already enforced by the stop hook, which writes motive 7 itself; here it only refuses a further attempt.
- AC-FIXMANBUDGETS-6: testable by reference to OQ-HARNESS-7, nothing more to challenge.
- AC-FIXMANBUDGETS-7: five cases in one AC, storyman may split them. "Une correction qui touche l'extérieur est un arrêt" names no motive.

Business edge cases proposed to storyman:

- Proposed to storyman: Given tests still red after the two retries of Phase 6 in ATW, When the Boss reaches that point, Then the red tests are a bug in scope and enter the loop (the stop-list says motive 7 covers them only until this story delivers); an agent BLOCKED, a failing design check and a stopped submit stay motive 7 as today.
- Proposed to storyman: Given a bug fixed, then reopened by `fixman reopen`, When the Boss attempts again, Then the rounds already counted for its key stay counted; the budget is not refunded by a reopen.
- Proposed to storyman: Given a correction whose diff touches a read-only module, When the boundaries gate runs, Then the Boss stops with motive 5 (boundaries-gate, AC-BOUNDARIESGATE-2 and 3) and counts no further attempt on that bug.
- Proposed to storyman: Given Nicolas answered a motive 7 and the bug is still at its limit, When the Boss resumes, Then the state file budget is what Nicolas raises; the Boss never edits a budget or a counter.
- Proposed to storyman: Given the same defect captured twice under two keys by Fixman, When the Boss loops on both, Then each key holds its own budget; the story states that this is accepted (Risks).
- Proposed to storyman: Given the state file is absent, When the Boss asks for an attempt, Then the command exits 3, the Boss counts nothing and treats it as "no budget enforced", as AC-7 says; the story names the exit code.

---

## 1. Product Role

Problème: in ATW the Boss stops on bugs it could fix, and nothing bounds its retries.

Décision (autonome): the feature is a loop contract plus counters. Agents judge (scope, what changes, which rung); the harness counts, refuses and signals exhaustion. It is not a new fixer, not an autonomous Fixman daemon, not a test runner.

Rationale: the split of the epic, and the one the story already states.

---

## 2. Target Audience

Décision (autonome): Nicolas, running ATW overnight or away from the keyboard; the Boss as the only client of the new command. No other persona.

Rationale: the harness has one user; tddman and codeman never call it.

---

## 3. Core Problem

Problème: two failures with one cause, no bound. Either the Boss stops on a fixable bug (cost: a question), or it loops without limit (cost: tokens and a broken tree).

Options considérées:
- Prompt-only budget ("try at most five times"): free, but the agent counts and an agent that miscounts never stops.
- Counters in the state file, refusal by the harness: one more subcommand, exact.

Décision (autonome): counters and refusal in the harness.

Rationale: AC-2 and AC-5 forbid the agent to declare a counter.

---

## 4. Unique Value Proposition

Décision (autonome): a bounded loop. The only question Nicolas gets about a bug is the motive 7 at the end, with the bug and its counters named.

Rationale: matches AC-5; alternatives (Superpowers retries, native continuation limit) bound nothing per bug.

---

## 5. Functional Scope

In:
- Attempt recording with model and declared change, per-bug round counter.
- Refusal of a same-model attempt with no change, and of an attempt on a spent budget.
- Time without progress and relaunch budgets, checked at the same call.
- The ladder and the loop contract in `fixman-method` and `boss-method`; `rb-compound:fixman` added to the Boss, ATW only.
- Schema version 2.

Out:
- Scope detection by code: "in scope" stays a judgement of the Boss, read from the `Mode :` lines of boundaries-gate; the mechanical check of the diff is the gate's job. Until the gate lands, the stories' paths.
- Any `compound.yaml` tier resolution (OQ-HARNESS-8, another story).
- Run report display of the counters (run-report).
- A hook that ends the loop: only the Boss's calls to `attempt` are checked.

Décision (autonome): as above.

Rationale: the story's own split; the scope check already has an owner.

---

## 6. Core Features

### Feature: Record an attempt

Capability: `attempt` counts a round for a bug, stores model and declared change, prints the remaining rounds.

Acceptance Criteria: AC-FIXMANBUDGETS-2.
- Proposed to storyman: Given two attempts on two bugs, When the first bug's counter is read, Then it shows only its own rounds.

Test Approach: Go unit tests on `StateStore`, then CLI integration tests on a temporary git repository, as for `bump`.

---

### Feature: Refuse an unchanged attempt

Capability: same model as the previous attempt of the bug and no declared change: exit 1, `same-model-no-change`, nothing counted.

Acceptance Criteria: AC-FIXMANBUDGETS-3, verdict "testable once defined".
- Proposed to storyman: Given a different model and no change text, When the Boss asks, Then the attempt is accepted: the model is the change.

Test Approach: table-driven unit tests: empty text, equal text, different model, first attempt of a bug (no previous, always accepted).

---

### Feature: Refuse on exhausted budget

Capability: rounds of the bug, relaunches or time without progress at their limit: exit 1, `budget-exhausted` with the name of the spent counter; the Boss writes motive 7 with `harness stop`.

Acceptance Criteria: AC-FIXMANBUDGETS-5, AC-FIXMANBUDGETS-7 (absent file).

Test Approach: unit tests per counter, one test per budget set to 0, an injected clock for the time budget.

---

### Feature: The ladder and the loop contract

Capability: `fixman-method` states the four rungs and the contract (Fixman lists and enriches, tddman or codeman fixes, the Boss loops); `boss-method` ATW path calls `attempt` before each try.

Acceptance Criteria: AC-FIXMANBUDGETS-1, AC-FIXMANBUDGETS-4, AC-FIXMANBUDGETS-6.

Test Approach: prompt cannot be unit tested. One trial run in a throwaway worktree with a seeded failing test and a budget lowered to 2: the run ends on motive 7 naming the bug. The harness half is covered above.

---

## 7. Critical Edge Cases

Décision (autonome): the six cases proposed to storyman in the AC challenge, plus the story's own AC-7.

Rationale: all are situations of the domain, none an input error.

---

## 8. Non-Functional Constraints

- Exactness: a refused call leaves the file unchanged; a counted attempt is durable before the command returns (atomic write and lock of `Update`).
- No secret in `--changed`: it is stored as written, like `stop.detail`.
- State file growth: five attempts per bug, no purge needed.
- Time: no clock thread; the time budget is evaluated at the `attempt` call.

Décision (autonome): reuse `Update` for the whole read-modify-write, no new lock.

Rationale: one writer of the schema (D10 of this epic).

---

## 9. External Dependencies

- `git`, already used by `Open`: read the date of HEAD for the progress measure (OQ-FIXMANBUDGETS-4).
- `boundaries-gate` (B8, same batch): the `Mode :` line. Prose dependency only, no code.
- `compound.yaml` tiers (OQ-HARNESS-8): absent today (Gap-FIXMANBUDGETS-1).

Décision (autonome): no new dependency.

Rationale: nothing here needs a library.

---

## 10. Major Risks

- Duplicate keys: Fixman never decides two captures are the same bug, so a duplicate holds a fresh budget. Mitigation: the time budget; accepted.
- A chain of bugs, each born from the fix of the last, each with its own five rounds (AC-7), bounded only by the time budget, which a commit resets (OQ-FIXMANBUDGETS-7).
- The agent lies in `--changed` ("retry"): the harness cannot see it. Accepted, the cost is one extra round.
- Absent file means no cap (AC-7). In ATW `harness write` creates the file at launch, so the case is non-ATW only.
- Schema bump: an older binary refuses version 2. The plugin and its binary ship together.

Décision (autonome): accept the four, mitigate none beyond what is written.

Rationale: each is bounded by the time budget or by a shipped-together binary.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  agent `boss` [modified]            skill `fixman-method` [modified]
      │ Agent tool                         ↑ prose only
      ↓                                    │
  skill `boss-method` [modified] ──────────┘
      │ CLI
      ↓
  command `harness` ──→ package `go/internal/harness` [modified]
                                │ reads
                                ↓
                           git HEAD date

  Prose only, no arrow: `Mode :` lines of boundaries-gate, read by the Boss.
```

### CLI API of command `harness` — modified

Client code: skill `boss-method`, through the executable `rb-compound`.

```
rb-compound harness attempt --bug <key> --model <id> --changed "<text>"
    exit 0 counted; stdout: rounds left for the bug
    exit 1 refused; stdout: same-model-no-change | budget-exhausted <counter n/max>
    exit 3 no state file; nothing counted
```

Invalid use (missing flag) is refused on stderr, as the other subcommands. `bump` keeps `hookRelaunches` only.

### library API of package `harness` — modified

```go
type Attempt struct { Bug; Round; Model; Changed }   // new
type Counters      // FixRounds becomes a map keyed by bug
type State         // gains Attempts
interface StateStore { Attempt(bug, model, changed) (remaining, err) }  // new method
```

Existing, unchanged names: `StateStore`, `Update`, `Bump`, `Budgets`, `ErrBudgetExhausted`. `Spent()` and the resume check of `Launch` stop reading per-bug rounds (Gap-FIXMANBUDGETS-2). Version 2 (OQ-FIXMANBUDGETS-3).

### skill APIs — modified

- `boss-method`, ATW path: call `attempt` before each try, run the ladder, stop with `harness stop --motive 7`.
- `fixman-method`: the rung order `retry-with-change | fixman | stronger-model | nicolas` and the loop contract. Fixman lists, never counts.
- `agents/boss.md`: `rb-compound:fixman` joins the `Agent(...)` list of `tools`. The frontmatter cannot say "ATW only": `boss-method` forbids the call outside ATW.

Direction: client to harness only, nothing depends on the Boss, no cycle.

---

## Next Steps

- storyman update fixman-budgets avec brainstorm: take the AC verdicts and the six proposed cases, fold the `decide` entries (versions, progress, no-change), name the exit codes and the refusal stdout.
- designman fixman-budgets: version 2 reading (custom decode of `fixRounds`), `Spent()` and `write` after Gap-FIXMANBUDGETS-2, the `attempt` method on `StateStore`.
- docman: `skills/boss-method/references/stop-list.md` line on the Fixman loop, README ATW section, `go/internal/harness/README.md`, the atw-state-file design note on version 2.
- Order inside B8: boundaries-gate first, so the fallback "paths of the stories" in the story can be dropped.
