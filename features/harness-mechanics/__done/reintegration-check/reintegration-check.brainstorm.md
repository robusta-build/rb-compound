# Brainstorm : reintegration-check

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** REINTCHECK
**Source :** features/harness-mechanics/__done/reintegration-check/reintegration-check.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Read: the story, `features/harness/__done/reintegration-steps/` (R-REINTEGRATION-07, the gate), `go/internal/frontmatter` (key `reintegration`, `ReadMarker`, `Validate`), `go/cmd/rb-compound/harness.go` and `go/internal/harness/README.md` (exit codes), Phase 5 step 0 of `skills/boss-method/SKILL.md`.

Verdict per AC:

- AC-REINTCHECK-1: testable, business language. Sufficient only if "has not moved" is defined when git cannot order the two files (same commit, uncommitted). See proposal 1.
- AC-REINTCHECK-2: testable. The key date is compared with the brainstorm date at day grain, as text: equal passes. Say it, or an equal date reads as a bug.
- AC-REINTCHECK-3: testable, and the only AC that names both facts. It holds the case the key gate alone cannot catch: a bare key set on the day of the brainstorm.
- AC-REINTCHECK-4: testable, sufficient.
- AC-REINTCHECK-5: testable, good guard against scope creep (the check never judges quality).
- AC-REINTCHECK-6: testable. "Reads git" must not turn into "needs a git repository": see proposal 1.
- AC-REINTCHECK-7: four cases in one AC, hard to fail alone. "Story not found" asks for a check failure, but no rewrite fixes it: it is an invalid call (see OQ-REINTCHECK-3). Proposal: split the AC in four.

Business edge cases proposed to storyman:

1. Given a brainstorm and a story committed together, or both still uncommitted, When the check runs, Then the git fact is not proven false and the check relies on the key and its date alone.
2. Given a story whose key dates from an earlier brainstorm of the same day, When a new brainstorm is written and the story has not moved, Then the check fails (only the git fact catches it).
3. Given a story reopened after SUBMITTED with a new brainstorm, When the key predates the brainstorm's `lastUpdate`, Then the check fails and names both files.
4. Given a brainstorm with no readable date (neither `lastUpdate` nor `**Date :**`), When the key is present, Then the check passes on the key's presence, as in R-REINTEGRATION-07.
5. Given a `reintegration` key that is not a valid date, When the check runs, Then it fails and says the key is unreadable, like a missing one.
6. Given a story touched only by a `lastUpdate` bump, When the key is current, Then the check passes: movement is not quality (AC-REINTCHECK-5 extended).
7. Given a story path that does not exist, When the Boss calls the check, Then the call is invalid (stderr, own exit code), not a missing reintegration.

---

## 1. Product Role

**Problem:** the Boss can skip the reintegration step on a long session; the text of `reintegration-steps` has no teeth.

**Decision (autonomous):** the check is a mechanical smoke detector the Boss runs before the design file. It states two facts, it judges nothing: not quality, not the epic, not the brainstorm answers.

**Rationale:** quality stays with agents and reviewer (AC-REINTCHECK-5); an exact check is the only thing a prompt cannot fake.

---

## 2. Target Audience

**Problem:** who reads the output.

**Decision (autonomous):** the Boss agent first (exit code, one line per failure), Nicolas second when an ATW run stops on it.

**Rationale:** the line must be enough for the Boss to act without a human: name the story, the brainstorm and the missing fact.

---

## 3. Core Problem

**Problem:** the gate of R-REINTEGRATION-07 lives only in Boss prose (Phase 5 step 0). A skipped step goes unnoticed until the design file is built on a stale story.

**Decision (autonomous):** move the comparison of the two dates into code, and add the git fact as a second witness.

**Rationale:** the date gate is already specified; coding it costs little and removes the Boss's own reading of it.

---

## 4. Unique Value Proposition

**Problem:** why code rather than a stronger prompt.

**Options considered:**
- Option A: stronger Boss text — free, but it is the very mechanism that fails.
- Option B: a Go check with the key/date gate only — exact, no git, never a false failure on ordering.
- Option C: key/date gate plus the git fact — catches a bare key, costs a git dependency and ordering edge cases.

**Decision (autonomous):** option C, with the git fact failing only on proof (OQ-REINTCHECK-4).

**Rationale:** the story asks for both facts (AC-REINTCHECK-1, 3); B alone leaves AC-1 and the "key but identical" half of AC-3 unmet.

---

## 5. Functional Scope

In:
- `rb-compound harness check reintegration <story>`.
- Brainstorm found next to the story as `<feature>.brainstorm.md`.
- Facts: key present and valid, key on or after the brainstorm date, story moved since the brainstorm.
- Result recomputed at each call, nothing stored.

Out:
- The reintegration toward the epic (D9 of the epic register, OQ-REINTCHECK-1).
- Any read or write of `.harness-state.json` (AC-REINTCHECK-6).
- Quality of the rewrite, answers copied or not.
- Any other `check` name: the grammar reserves the word, only `reintegration` exists.

**Decision (autonomous):** scope as listed.

**Rationale:** it is the batch line, no more.

---

## 6. Core Features

### Feature: Key and date gate

**Capability:** fails when the story has no `reintegration` key, or an unreadable one, or one older than the brainstorm's date (key `lastUpdate`, else the `**Date :**` marker, compared as text); a brainstorm with no readable date needs only the key.

**Acceptance Criteria:** AC-REINTCHECK-2, AC-REINTCHECK-3 (first half), AC-REINTCHECK-4, AC-REINTCHECK-7 (third case)
- Proposed to storyman: edge cases 3, 4, 5 above.

**Test Approach:** table-driven unit tests over fixture stories and brainstorms, no git. Same comparison as Phase 5 step 0: one reader, so Boss text and code cannot diverge.

---

### Feature: Story-moved fact

**Capability:** reads git to say whether the story changed since the brainstorm last did, working tree included. Fails only when git proves the story older and clean. Not provable (same commit, untracked, no repository): the fact abstains.

**Acceptance Criteria:** AC-REINTCHECK-1, AC-REINTCHECK-3 (second half), AC-REINTCHECK-6
- Proposed to storyman: edge cases 1, 2, 6 above.

**Test Approach:** integration tests on a throwaway git repository built by the test (commits in the three orders, a dirty tree, no repository).

---

### Feature: Boss-facing output

**Capability:** one line per failed fact, naming story and brainstorm; exit codes told apart for "check failed" and "invalid use".

**Acceptance Criteria:** AC-REINTCHECK-1, AC-REINTCHECK-7 (first and fourth cases)
- Proposed to storyman: edge case 7.

**Test Approach:** CLI tests through `harnessCommand.Run` with a captured `cli.Stdio`, as the other subcommands.

---

## 7. Critical Edge Cases

See the AC challenge. The two that decide the design:

- Same-day ordering: the date gate has day grain, so a bare key written on the brainstorm day passes it; only the git fact stops it.
- Git cannot order two files committed together: a failure there would punish the normal "write brainstorm, fold, commit once" flow.

**Decision (autonomous):** the git fact abstains whenever it cannot prove the story unchanged.

**Rationale:** a false failure burns a Boss fix round (budget `fixRounds`) and ends in motive 7; a missed bare key is caught by the reviewer.

---

## 8. Non-Functional Constraints

- Speed: one `git log` per file at most, a few milliseconds; the Boss calls it once per story.
- No network, no write, no state: safe to run anywhere (AC-REINTCHECK-6).
- Portable: the call goes through `rb-compound` (Windows included), already covered by `allowed-tools: harness *` of `boss-method`.

**Decision (autonomous):** as listed.

**Rationale:** the existing `harness` conventions already carry them.

---

## 9. External Dependencies

- `git` binary: already required by `harness.Open` (`runGit`).
- `go/internal/frontmatter`: reads the key, the `**Date :**` marker, validates the date.

**Decision (autonomous):** no new dependency.

**Rationale:** both exist; the check reuses them.

---

## 10. Major Risks

- Adoption: a check that fails wrongly teaches the Boss to ignore it. Mitigation: abstain when unproven.
- Divergence: the Boss prose and the Go gate drift apart. Mitigation: Phase 5 step 0 calls the command and keeps the rule in one sentence.
- Squash or rebase rewrites history: commit order is lost. Mitigation: abstain when order is unclear.
- Exit code confusion: the Boss fixes the story when its own call was wrong (OQ-REINTCHECK-3).

**Decision (autonomous):** accept these with the mitigations.

**Rationale:** each has a cheap mitigation in the design.

---

## 11. Boundaries

Dependencies go one way: command, then package, then `frontmatter`. Nothing depends on `harness`.

```
 skill boss-method ---CLI---> command harness [modified]
                                  |
                                  v
                          package harness [modified] ---library---> package frontmatter
                                  |
                                  +---(git binary)
```

### CLI API of command `harness` — modified

Client code: `boss-method`.

```
rb-compound harness check reintegration <story path>
    exit 0   pass
    exit 1   check failed
    exit 5   invalid use (no path, unknown check name, story not found)   [OQ-REINTCHECK-3]
    stdout   one line per failed fact: story, reason, brainstorm
    stderr   the invalid use, one line
```

The other subcommands keep their codes.

### library API of package `harness` — modified

Client code: command `harness`.

```ts
type Finding

interface ReintegrationChecker {
  /** empty list means pass; the result is recomputed at each call */
  check(storyPath): Finding[];
}
```

`Finding` carries the story, the brainstorm and the reason (new). `ReintegrationChecker` is new; `StateStore` is untouched. `harness` gains a dependency on `frontmatter` (reads the key and the markers: `Parse`, `ReadMarker`, `Validate`); `frontmatter` never imports `harness`.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update reintegration-check with brainstorm`: fold the answers, split AC-REINTCHECK-7, add proposals 1 to 7, add `check` exit codes to the CLI block.
- `rb-compound:designman reintegration-check`: requirements for the two facts, the line format, the exit codes; README of `go/internal/harness` gets code 5 if OQ-REINTCHECK-3 is kept.
- Phase 5 step 0 of `skills/boss-method/SKILL.md`: call `harness check reintegration <story>` instead of describing the comparison (design of this story, not this brainstorm).
