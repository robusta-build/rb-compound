---
lastUpdate: '2026-12-06'
feature: boss-update
infix: BOSSUPDATE
---

# Brainstorm : boss intègre seul les réponses de l'utilisateur avant chaque run

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Source: `features/agent-iteration/boss-update/boss-update.story.md`.

- AC-BOSSUPDATE-1: testable, business language. Sufficient for the sunny path. Verdict: keep.
- AC-BOSSUPDATE-2: testable (no bulk, exit 0, nothing created). Verdict: keep.
- AC-BOSSUPDATE-3: testable by a dirty tree of Compound documents plus one foreign dirty file. "Documents Compound de la cible" does not say what a story target covers. Verdict: keep, see the proposed edge cases.
- AC-BOSSUPDATE-4: testable, one assertion (no story launched). Verdict: keep.
- AC-BOSSUPDATE-5: testable end to end. Verdict: keep.
- AC-BOSSUPDATE-6: testable by reading two files. Verdict: keep.
- AC-BOSSUPDATE-7: four cases in one criterion; the four are independently testable but one failure hides the others. Verdict: suggest storyman splits it in four.

Business edge cases proposed to storyman:

- Given a Resolution filled both in the bulk and in the source document with different texts, When update runs, Then the source wins and the bulk entry is dropped, per the open-question lifecycle.
- Given a chain step (storyman, designman or epicman) that stops on a failure after earlier steps changed files, When update ends, Then no commit is made, the cause is reported, and the changes stay in the tree.
- Given a dirty Compound document that holds no answer (a story half-written by the user), When update commits, Then the commit includes it; see OQ-BOSSUPDATE-1.
- Given a bulk entry whose question is gone from its source, When resolve runs, Then the entry leaves the bulk and nothing is copied (rule already in the bulker README; no AC states it).
- Given a pmf run over several epics, When the second epic starts, Then its update runs and commits before its stories, independent of the first epic's commit.

---

## 1. Product Role

**Problème:** Boss ignores answers until the user runs bulkman, storyman, designman and epicman by hand.

**Décision (autonome):** boss gains an update step before every run. It is not a new agent and not a new command of its own beyond `boss update <epic>`; it chains existing agents and one CLI call.

**Rationale:** launching boss already means "I am done answering"; the sequence adds no judgement of its own.

---

## 2. Target Audience

**Décision (autonome):** the single user (Nicolas) driving boss in rloq, atw and pmf. In atw the same step runs, so boss-signed RLOQ resolutions (`lgtm (boss atw)`) are folded by the same chain.

**Rationale:** the story names one persona; the modes differ only by who writes the answer.

---

## 3. Core Problem

**Problème:** a bulk answer is ignored until a manual resolve, and answers typed in documents leave the tree dirty, which blocks `harness check clean`.

**Décision (autonome):** treat both as one problem: answers reach their documents, are integrated, and are committed, before any other work.

**Rationale:** both symptoms come from the same missing step.

---

## 4. Unique Value Proposition

**Décision (autonome):** one command instead of four, with a clean tree at the end. Alternative considered: a hook on the bulk file; rejected, it hides the step and does not integrate.

**Rationale:** explicit and visible in the boss report, and no new mechanism to maintain.

---

## 5. Functional Scope

In:

- `boss <epic>` and `boss update <epic>` run the chain, then (for `boss <epic>`) the usual work.
- The `--if-exists` option on `rbc bulker resolve`.
- The tolerance of dirty Compound documents in `harness check clean`.
- Removal of the retired rules in `agents/boss.md` and `skills/compound-routine/SKILL.md`.

Out:

- Cleaning the tree beyond Compound documents (`boss-prepare`).
- Any change to how bulker gathers or arbitrates.
- Launching bulkman: boss calls the CLI directly.

**Décision (autonome):** scope as the story states it.

**Rationale:** the story is already tight; widening it collides with `boss-prepare`.

---

## 6. Core Features

### Feature: Resolve the bulk when present

**Capability:** `rbc bulker resolve <epic> --if-exists` copies filled Resolutions into the sources; absent bulk is a silent exit 0.

**Acceptance Criteria:** AC-BOSSUPDATE-1, AC-BOSSUPDATE-2, AC-BOSSUPDATE-7 (partial fill, unreadable bulk, exit 3)
- Proposed to storyman: the source-wins case above.

**Test Approach:** Go unit and golden tests in `go/internal/bulker` (bulk absent, partial, unreadable), plus the existing command tests for the exit codes.

---

### Feature: Integration chain

**Capability:** storyman (with brainstorms), designman per design with a filled Resolution, epicman fold, then one commit `docs(<epic>): ...`.

**Acceptance Criteria:** AC-BOSSUPDATE-1, AC-BOSSUPDATE-4, AC-BOSSUPDATE-5, AC-BOSSUPDATE-7
- Proposed to storyman: Given an agent of the chain fails midway, When update ends, Then no commit and the cause is reported.
- Proposed to storyman: Given nothing to integrate, When update runs, Then no agent is launched and no commit is made.

**Test Approach:** scenario run of boss on a fixture epic (bulk with filled answers, then without); inspect git log and the tree. The agent text itself is verified by a rbc reading check of `agents/boss.md`.

---

### Feature: Clean check tolerates Compound documents

**Capability:** `harness check clean` accepts dirty Compound documents of the target and refuses any other path.

**Acceptance Criteria:** AC-BOSSUPDATE-3
- Proposed to storyman: Given a dirty story, a dirty brainstorm and one dirty source file, When the check runs, Then it refuses and names only the source file.

**Test Approach:** Go tests in `cmd/rbc/harness_test.go` and `internal/harness`, with a temporary git repo.

---

### Feature: Retire the old rules

**Capability:** documentation of boss and the routine no longer says boss never runs bulkman or bulker.

**Acceptance Criteria:** AC-BOSSUPDATE-6

**Test Approach:** grep of the retired sentences in `agents/boss.md`, `skills/compound-routine/SKILL.md`, `go/internal/bulker/README.md`, `agents/bulkman.md`.

---

## 7. Critical Edge Cases

**Décision (autonome):** the edge cases proposed in the AC challenge section are the list; a story target follows OQ-BOSSUPDATE-1 of the story.

**Rationale:** one list, kept in one place.

---

## 8. Non-Functional Constraints

**Décision (autonome):** update must be idempotent: a second run right after the first changes nothing and commits nothing. No network, no cost beyond the agents launched, and none launched when nothing is to integrate.

**Rationale:** boss reruns the same request after every answer, so update runs often.

---

## 9. External Dependencies

**Décision (autonome):** git and the `rbc` binary (already required by boss), and the agents storyman, designman, epicman already in boss's `tools`.

**Rationale:** nothing new; boss launches those three today.

---

## 10. Major Risks

- A bulker call that writes sources and then the chain fails: sources changed, nothing integrated. Mitigation: no commit, the next run resumes since filled Resolutions stay in the documents.
- Update commits user edits that are not answers; see OQ-BOSSUPDATE-1.
- Update time added to every run, even with nothing to do. Mitigation: skip agents when no filled Resolution is found.

**Décision (autonome):** accept these with the mitigations above.

**Rationale:** each is bounded and recoverable with git.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: boss-update]
      │ CLI
      └───────────────→ package `go`  [modified: boss-update]
```

### CLI API of package `go` — modified

Client code: `agents/boss.md`, through Bash.

```
rbc bulker resolve <target> --if-exists [--json] [--dry-run]
  bulk absent  : exit 0, nothing written, no bulk created   [new]
  bulk present : as today (exit 3 when the bulk is unreadable)

rbc harness check clean
  dirty Compound documents of the target : tolerated        [new]
  any other dirty path : refused as today
```

Real names found: `go/internal/bulker` (`Resolve`, `Run` in `command.go`), `go/cmd/rbc/harness.go` (`check clean`), `go/internal/harness`.

### Agent API of package `agents` — modified

`boss update <epic>`: the chain run by `agents/boss.md`, which launches `rbc:storyman`, `rbc:designman` and `rbc:epicman`, all already in its `tools`. `rbc:bulkman` stays unlaunched; boss calls `rbc bulker` itself.

Dependencies go one way, from `agents` to `go`; nothing depends on `agents`.

---

## Open Questions & Gaps

## Next Steps

- `rbc:storyman update boss-update with brainstorm`: take the proposed edge cases, split AC-BOSSUPDATE-7.
- `rbc:designman` on the story: bulker `--if-exists`, the clean-check tolerance, the boss chain.
