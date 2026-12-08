---
lastUpdate: '2026-12-06'
feature: boss-prepare
infix: BOSSPREPARE
---

# Brainstorm : boss prepare rend le dépôt prêt pour des runs de boss

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `boss-prepare.story.md`. State read in the code: `harness check clean [--target <path>[,<path>…]]` exists (boss-update, README of `go/internal/harness`): it lists the tracked files that differ from HEAD and tolerates the Compound documents of the target. `agents/boss.md` §Update already commits the target's documents and folds the answers. Nothing in `agents/boss.md` names `prepare` today.

---

## Acceptance Criteria challenge

- AC-BOSSPREPARE-1: testable, business language. Sufficient for the target. Gap: a hand-edited document with no answer is committed by `boss update` itself (§Update, "answer or not"), so the prepare commit and the update commit overlap. See OQ-BOSSPREPARE-2.
- AC-BOSSPREPARE-2: testable. Missing: what "another epic" means for a story with no epic, see edge cases.
- AC-BOSSPREPARE-3: testable, precise. The relaunch line is part of the expected output: assertable.
- AC-BOSSPREPARE-4: testable. Missing the case of a path not in the stopped list, see edge cases.
- AC-BOSSPREPARE-5: testable. "bloquée par `dependsOn` (avec la cause)" reuses the pmf wording `<item> (not found)` in `agents/boss.md` §pmf: the AC does not say it. Verdict: sufficient once designman cites it.
- AC-BOSSPREPARE-6: three behaviours in one AC (atw, pmf, dirty tree). Verdict: testable but split in three for the test; atw already runs the update since boss-update, so only the pmf prepare-then-update is new.
- AC-BOSSPREPARE-7: a list of five cases in one AC; testable one by one. Branch case is the only one that cannot be checked from the tree alone: the report names the branch, assertable.

Business edge cases proposed to storyman:

- Given a standalone story (no epic) with a modified document, When `boss prepare` runs with no target, Then it is committed in its own commit named after the story, and the report says it has no epic.
- Given a tracked Compound document deleted (a consumed bulk), When `boss prepare` runs, Then the deletion is committed with the documents of its epic.
- Given a Compound document and a code file modified in the same epic, When `boss prepare` runs, Then the document is committed, the code path is listed, and boss stops: the documents commit is not undone by the stop.
- Given `with <path>` names a path that is not modified, When the relaunch runs, Then the path is reported as ignored and nothing is committed for it.
- Given `with <path>` names a path outside the dirty list of the stop (modified since), When the relaunch runs, Then it is committed only if it is dirty now; the report lists it.
- Given a merge or rebase in progress, When `boss prepare` runs, Then boss stops, committing nothing.
- Given a detached HEAD, When `boss prepare` runs, Then the report names `detached` as the branch and commits on it, or stops: arbitrated in OQ-BOSSPREPARE-3.
- Given files already staged by another session, When `boss prepare` runs, Then only the classified paths are committed, staged by explicit path; the other staged files stay staged.

---

## 1. Product Role

Problem: boss refuses a dirty tree; the usual dirt is Compound documents edited by hand.

Decision (autonomous): `boss prepare [<epic>] [with <path>, …]` is a repository-preparation verb of boss: it commits, folds through `boss update`, reports. It is not a pipeline run, not a branch tool, not a cleanup tool (no stash, checkout, reset).

Rationale: it keeps the refusal of Phase 1 intact and gives a one-line way out of it.

---

## 2. Target Audience

Decision (autonomous): Nicolas, running several sessions on one worktree; boss itself at the head of a pmf run.

Rationale: the parallel-session risk (another session's modified files) drives every safety rule.

---

## 3. Core Problem

Problem: the tree is dirty with work that is safe (documents) and work that is not (code), and nothing separates them.

Decision (autonomous): the classification is made by the Go (`harness check clean`), the agent only commits what the Go labels as Compound document.

Rationale: a judged classification would sometimes commit another session's code.

---

## 4. Unique Value Proposition

Decision (autonomous): one command goes from "dirty" to "ready or told exactly why not", with the epic state report as a by-product.

Alternative considered: `git stash` then run: loses parallel work, rejected by the story.

Rationale: the report removes the separate `nxt` look before launching atw.

---

## 5. Functional Scope

In: classify, commit documents (one commit per epic), commit `with` paths, run `boss update`, report per epic (ready, blocked, pending RLOQ keys), branch named.

Out: branch creation or switch, merge, push, stash, checkout, reset, untracked files, a global `all` word, running any pipeline phase, the old roadmap `prepare`.

Decision (autonomous): the scope above.

Rationale: matches the story; every out item is destructive or unrelated.

---

## 6. Core Features

### Feature: Classified dirty-tree listing

Capability: `harness check clean` labels each dirty path `target`, `epic:<slug>` or `other`.

Acceptance Criteria: AC-BOSSPREPARE-1, 2, 3
- Proposed to storyman: Given a story of an epic is the target, When a sibling story of the same epic is modified, Then it is labelled `epic:<slug>`, not `target`.

Test Approach: Go unit tests in `cleantarget_test.go` on a temp git repo, one case per label, plus deletion and staged cases.

---

### Feature: Commit by epic

Capability: Compound documents of the target, then of each other epic, are committed by explicit path, one commit per epic.

Acceptance Criteria: AC-BOSSPREPARE-1, 2, 7
- Proposed to storyman: the commit-per-epic and deleted-bulk cases above.

Test Approach: scripted scenario on a scratch repo: dirty documents of two epics, expected log and clean tree.

---

### Feature: Stop on code, confirm by path

Capability: code and config paths are listed, nothing committed for them, the exact relaunch line is printed; `with <path>` commits only those paths.

Acceptance Criteria: AC-BOSSPREPARE-3, 4
- Proposed to storyman: the `with` path not dirty and outside the list cases above.

Test Approach: scenario with a modified code file; assert no stash/checkout/reset in the reflog and the file left modified.

---

### Feature: Epic state report

Capability: with no target, every epic is reported ready, blocked by `dependsOn` with cause, or with pending RLOQ keys.

Acceptance Criteria: AC-BOSSPREPARE-5, 7
- Proposed to storyman: Given an epic both blocked and carrying pending RLOQs, When the report is built, Then both facts show on its line.

Test Approach: fixtures of epics (ready, blocked, pending) read through the existing `harness` readers; compare the report.

---

### Feature: Chain with update

Capability: pmf runs prepare then update; atw runs update only.

Acceptance Criteria: AC-BOSSPREPARE-6

Test Approach: review of `agents/boss.md` against the story, plus one pmf dry run on a scratch epic.

---

## 7. Critical Edge Cases

Decision (autonomous): the eight cases of the AC challenge are the set to carry into the story; merge or rebase in progress stops the run.

Rationale: each is a business situation of parallel sessions, not an input error.

---

## 8. Non-Functional Constraints

Decision (autonomous): git only, no network, no push; every commit by explicit path; read-only when the tree is clean; idempotent (a second run commits nothing).

Rationale: safety against parallel sessions and a rerun after a stop.

---

## 9. External Dependencies

Decision (autonomous): `git` and the `harness` Go; `boss update` (story boss-update, SUBMITTED). No forge, no CI.

Rationale: the story's only dependency is satisfied.

---

## 10. Major Risks

- Committing another session's document with a mix of edits: accepted, everything is in git history.
- Overlap of prepare and update commits producing two commits where one suffices: cosmetic, OQ-BOSSPREPARE-2.
- The old `prepare` (roadmap) vocabulary resurfacing in the 4 Go comments citing `drop-roadmap-prepare`: handled by the glossary line.

Decision (autonomous): no mitigation beyond the story's safety rules and the glossary line.

---

## 11. Boundaries

```
+-------------------+  CLI   +--------------------------+
| agent boss        |------->| app go: harness          |
| [modified]        |        | check clean [modified]   |
+-------------------+        +--------------------------+
      |
      | CLI (boss update, existing)
      v
+-------------------+
| agent boss update |
+-------------------+
```

### CLI API of package `harness` in app `go` — modified

Existing: `harness check clean [--target <paths>]`, exit 0 clean, 1 dirty, 5 error. New, additive, to keep the output boss reads today unchanged:

```
harness check clean --target <paths> --classify
stdout: one line per dirty path, `<class> <path>`
  class: target | epic:<slug> | other
exit: 0 clean, 1 dirty, 5 error
```

Direction: boss calls harness; harness reads git only. The name of the flag and the labels are designman's.

### CLI API of agent `rbc:boss` — modified

```
boss prepare [<epic>] [with <path>, <path>]
report: commits, branch, then per epic: ready | blocked by <dependsOn> | pending RLOQ <keys>
```

Client code: Nicolas, boss at the head of a pmf run. Dependency: prepare calls `boss update`, never the reverse.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update boss-prepare avec brainstorm`: take the eight edge cases, split AC-BOSSPREPARE-6, fold the decided entries, carry Gap-BOSSPREPARE-1 as the boundary of `harness check clean`.
- `rbc:designman boss-prepare`: flag name, labels, the commit messages, the report format.
