---
feature: no-git-flow
infix: NOGITFLOW
---
# Brainstorm: RBC imposes no Git flow

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration-3/no-git-flow/no-git-flow.story.md`.

## Acceptance Criteria challenge

- AC-NOGITFLOW-1: testable (branch name before and after the run is identical, no `git checkout`/`switch`/`branch` issued). Sufficient for the sunny day; see the proposals below. Business language: yes.
- AC-NOGITFLOW-2: testable by grep, but it tests documents, not behaviour. Acceptable, it is a documentation AC. The "once" count is checkable.
- AC-NOGITFLOW-3: testable (no merge, rebase or sync command in the run trace). Business language: yes.
- AC-NOGITFLOW-4: testable on wkbot alone. Sufficient.
- AC-NOGITFLOW-5: testable with a state file carrying `workBranch`. Sufficient once the stale-state proposal below is added.
- AC-NOGITFLOW-6: bundles four cases in one AC; each is testable but a failure is not attributable. Business language: mixed (`resolveEpic` is code vocabulary). Proposal: storyman splits it, one case per line.
- AC-NOGITFLOW-7: testable (refusal message, nothing written). Does not say what happens to `on <branch>`; see OQ-NOGITFLOW-2.

Business edge cases proposed to storyman:

- Given an old harness state whose `delivery.branch` is set, When `boss <cible>` resumes, Then boss ignores the delivery key and runs no delivery phase.
- Given a rebase or merge in progress started by the user (HEAD detached by Git), When `boss <cible>` runs, Then boss refuses like a dirty tree and says why, instead of committing in the middle of the user's operation.
- Given pmf on a branch with no upstream, When pmf pushes, Then it pushes the current branch under its own name (see OQ-NOGITFLOW-3).
- Given a worktree opened by `wk` on `feat/<feature>`, When boss runs there, Then it commits on that branch like on any other, with no worktree-specific rule.
- Given a story of an epic and a current branch unrelated to the epic, When boss runs without naming the epic, Then it stops and says the epic must be passed (split out of AC-NOGITFLOW-6).

---

## 1. Product Role

Problem: RBC guesses and enforces a branch layout (`epic/<epic>`, `feat/<story>`) and a delivery phase; it is a pipeline of document agents, not a Git workflow tool.

Decision (autonomous): RBC commits where the user is and never integrates; delivery is out of the product.

Rationale: three decisions of Nicolas (2026-12-11) already state it; the code follows.

---

## 2. Target Audience

Problem: a single user today (Nicolas), who mixes branches, worktrees and manual merges; later any project owner with their own flow.

Decision (autonomous): design for a user who owns their Git flow entirely; no persona beyond that.

Rationale: any imposed flow fits some teams and breaks others; removing it is the common denominator.

---

## 3. Core Problem

Problem: boss switches or creates branches, limits commits to two branch families and carries a delivery phase; it fights the user's own branch, worktree and merge habits.

Decision (autonomous): remove every rule that names or compares a branch.

Rationale: the current branch is the only branch information that is always true.

---

## 4. Unique Value Proposition

Problem: why RBC rather than a tool with a built-in Git flow.

Decision (autonomous): RBC is workflow-agnostic; whoever wants delivery adds their own skill.

Rationale: lower surface, no flow to maintain, and no surprise on someone else's branch.

---

## 5. Functional Scope

In:
- boss commits each step on the current branch, whatever it is.
- Removal of `workBranch`, `on <branch>` (see OQ-NOGITFLOW-2), `deliver`, `--deliver`, `references/boss/delivery.md`.
- pmf keeps pushing the current branch.
- wkbot stays optional.
- `resolveEpic` takes the epic explicitly.

Out:
- Any merge, rebase, sync, tidy, pull request, gate or auto-merge.
- Rewriting the `harness-delivery` epic (Gap-NOGITFLOW-1).

Decision (autonomous): scope as the story states it.

Rationale: the story is already tight; nothing to add.

---

## 6. Core Features

### Feature: Commit on the current branch

Capability: boss commits every step on the branch it finds, never switches, creates or compares.

Acceptance Criteria: AC-NOGITFLOW-1, AC-NOGITFLOW-6 (detached HEAD, `main`/`master`/`develop`, dirty tree).
- Proposed to storyman: Given a rebase or merge in progress, When boss runs, Then it refuses and says why.

Test Approach: Go tests on the harness with temp repositories (named branch, detached HEAD, `main`, dirty tree); one end-to-end boss run on a scratch repo asserting the branch name is unchanged.

---

### Feature: No integration, no delivery

Capability: no merge, rebase, sync, tidy, pull request, gate or auto-merge exists; `deliver` is refused.

Acceptance Criteria: AC-NOGITFLOW-3, AC-NOGITFLOW-7.
- Proposed to storyman: Given an old state with `delivery.branch` set, When boss resumes, Then no delivery phase runs.

Test Approach: refusal message test on the boss argument parser; resume test with a stale state; grep that no agent or reference names `delivery.md`.

---

### Feature: Settings and epic resolution

Capability: `workBranch` removed, an old key ignored on read; the epic is passed explicitly when no branch tells it.

Acceptance Criteria: AC-NOGITFLOW-5, AC-NOGITFLOW-6.
- Proposed to storyman: Given a story of an epic on an unrelated branch, When boss runs without the epic, Then it stops and asks for it.

Test Approach: state read test with a legacy file; `resolveEpic` unit tests for explicit epic and absent epic.

---

### Feature: Documentation sweep and wk

Capability: agents, skill, README and harness README say the one sentence; `wk` unchanged, no `wk sync`.

Acceptance Criteria: AC-NOGITFLOW-2, AC-NOGITFLOW-4.

Test Approach: grep for `epic/<epic>`, `feat/<story>`, `workBranch`, `deliver` across `agents/`, `skills/`, `README.md`; one count of the sentence.

---

## 7. Critical Edge Cases

Decision (autonomous): the five edge cases proposed to storyman above, plus the three already in AC-NOGITFLOW-6.

Rationale: a run mid-rebase and a stale state are the two realistic ways an old install meets the new rule.

---

## 8. Non-Functional Constraints

Problem: committing on `main` unreviewed is now possible by design; no secret or cost concerns.

Decision (autonomous): no guard; the user owns branch protection (Git hosting side).

Rationale: adding a refusal on `main` would be a flow rule, the thing being removed.

---

## 9. External Dependencies

Decision (autonomous): only the local `git` binary; the forge (`harness forge`, `harness check forge`) disappears from the boss pipeline.

Rationale: delivery was the only forge consumer.

---

## 10. Major Risks

- Dead code: `harness check gate|forge`, `harness forge`, `harness write --deliver` stay in Go with no entry point until the `harness-delivery` fate is settled (Gap-NOGITFLOW-1).
- Adoption: a user used to `deliver` loses it; mitigated by the user's own skill, as the story states.
- Silent commits on a shared branch: accepted by design.

Decision (autonomous): accept the dead code for this story, tracked by the Gap, rather than deleting Go code that another epic still describes.

Rationale: deleting it here pre-empts a decision that is not this story's.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element package
  element external
  tag modified
  tag deleted
}
model {
  user = external 'Nicolas at a CLI'
  boss = package 'boss' {
    #modified
  }
  harness = package 'harness' {
    #modified
  }
  delivery = package 'delivery' {
    #deleted
  }
  git = external 'git'
  user -> boss 'CLI'
  boss -> harness 'CLI'
  boss -> delivery 'CLI'
  harness -> git 'CLI'
}
```

- CLI API of package `boss` (agent `agents/boss.md`) — modified

```
boss [atw | all the way] <target> [until <step>]
  refuses: deliver, and on <branch> (OQ-NOGITFLOW-2)
  commits on the current branch, whatever it is
  exit: refusal on dirty tree
```

- CLI API of package `harness` (`go/internal/harness`) — modified

```
rbc harness write --preset <p> --target <t>      (no --deliver)
settings: workBranch removed; an old key is ignored on read
epic: passed explicitly; resolveEpic no longer reads epic/<name> from the branch
```

- CLI API of package `delivery` (`references/boss/delivery.md`, `harness check gate|forge`, `harness forge`) — deleted: livrer depends on each user's Git flow; the Go entry points remain until Gap-NOGITFLOW-1 is settled

Direction: user -> boss -> harness -> git; nothing depends on boss.

---

## Open Questions & Gaps

---

## Next Steps

- Run `rbc:storyman update no-git-flow with brainstorm`: split AC-NOGITFLOW-6, add the proposed edge cases, carry the answers.
- Arbitrate Gap-NOGITFLOW-1 (epicman or Nicolas) before the design step touches the Go delivery code.
- Then `rbc:designman` for the harness and boss changes.
