---
lastUpdate: '2026-11-30'
feature: remove-boundaries-gate
infix: REMOVEGATE
---
# Brainstorm : Retirer la porte des boundaries et les modes d'epic

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration/remove-boundaries-gate/remove-boundaries-gate.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B6). Facts checked in the tree: `go/internal/harness/boundaries.go` also holds `resolveEpic`, `epicsNamed`, `relativeTo` and `mergeBase`, which `review.go` and `gate.go` call; `fix-loop.md` lines 15-27 and `boss.md` lines 211-212, 399, 407 carry the `Mode :` conditions.

---

## Acceptance Criteria challenge

- AC-REMOVEGATE-1: testable (`rbc harness check boundaries` exits with a usage error; `report` and `gate` output has no `boundaries:` line). Sufficient only if the epic lookup still works: today `resolveEpic` lives in the file that goes away. Business language: acceptable for a CLI story.
- AC-REMOVEGATE-2: testable by reading an epic written by epicman. The "figure d'ensemble reste" half is checkable on the epic template. Sufficient.
- AC-REMOVEGATE-3: testable by reading `boss.md` Phase 6 and a run report. "Le rapport ne mentionne plus de porte sautée" is checkable by grep on the report wording.
- AC-REMOVEGATE-4: testable by replaying the stop list on three cases (red tests, review, CI). The motive 5 judgement ("exige de changer le code d'une autre epic") is the only subjective part; it is a Boss judgement, not a mechanical check.
- AC-REMOVEGATE-5: testable by grep plus `go run ./cmd/build check`. Weak point: the grep list does not include `Path :` or `— unchanged`, which the story also removes. Proposed to storyman: add both patterns to the grep.
- AC-REMOVEGATE-6: mixes four checks in one criterion (old epics readable, unchanged things, frozen documents). Testable but dense; acceptable.

Missing business edge cases, proposed to storyman:

- Given an epic still carrying `Mode : read-only` blocks (agent-iteration itself, `__done/` epics), When `rbc harness check report` and `check gate` run, Then they report no `boundaries:` line and no error. Covered in spirit by AC-6, not by a test; propose an explicit one.
- Given a run in progress that was started before the removal, When the Boss resumes with a state file or decision register that mentions motive 5 for a gate failure, Then the register is read without error. Motive numbering does not change, so this should hold; to confirm.
- Given a fix that touches code of the current epic and of a frozen other epic, When the Boss weighs the loop against motive 5, Then the stop applies only if the other epic's code must change, not if it is merely read. Proposed as a sentence in the story's motive 5 wording.
- Given `Mode: atw` on the prompt line and an epic that still says `Mode :` in prose, When the prompt is parsed, Then only the prompt line counts. AC-6 states it; keep.

---

## 1. Product Role

**Problème:** The gate checks a maturity level the plugin does not have.

**Decision (autonomous):** This story is a removal. It is the inverse of boundaries-gate, parked in `features/__future/boundaries-gate/`; it adds nothing and it is not a rewrite of the notation.

**Rationale:** A removal that tries to keep a "light" variant would recreate the premature rule.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, as plugin author and epic owner, and the agents that read `agents/`, `skills/`, `references/` (epicman, Boss, fixman, tddman). No end user outside the plugin.

**Rationale:** The story names Nicolas as the sole persona.

---

## 3. Core Problem

**Problème:** A gate, two line formats (`Mode :`, `Path :`) and a conditional fix-loop entry weigh on every epic, for a rule that is too uncertain to enforce.

**Décision (autonome):** Remove the gate and the format lines; keep the `## Boundaries` chapter and the API notation.

**Rationale:** The chapter helps humans and agents name boundaries; only the enforcement is premature.

---

## 4. Unique Value Proposition

**Décision (autonome):** Less to write per epic (no mode, no path), a fix loop that always runs in atw, and a Boss with fewer conditions. Alternative considered: keep `Mode :` as optional prose; rejected, a line nobody reads rots.

**Rationale:** Fewer conditions in the Boss body also serves the boss-reduction target.

---

## 5. Functional Scope

In:

- `rbc harness check boundaries` and its files, tests and usage line.
- The `boundaries` reason of `check report`, the `boundaries:` line of `check gate`.
- `Mode :`, `Path :`, `— unchanged` in skill, epicman, epic template.
- Boss Phase 6 steps 4 and 5, stop motives 5 and 7 wording.
- `fix-loop.md` entry and scope, `delivery.md` lines.
- `harness-mechanics.epic.md`: the `node` line becomes the Go executable, two `//TODO:` removed, Nicolas's uncommitted edit kept.
- The documentation updates of the story.

Out: `Mode: atw`, "read-only" of agents, `__done/`, `__future/`, bulks, other features/ documents.

**Décision (autonome):** Scope as the story states.

**Rationale:** The story already draws the line; migration of frozen documents is deferred by Nicolas.

---

## 6. Core Features

### Feature: Remove the CLI check and its report lines

**Capability:** `check boundaries` disappears; `check report` and `check gate` keep their other lines and still find the branch epic.

**Acceptance Criteria:** AC-REMOVEGATE-1, AC-REMOVEGATE-5

**Test Approach:** Go unit tests of `review` and `gate` updated (no `boundaries:` line, epic still found with an epic that has `Mode :` lines); `rbc harness check boundaries` returns the usage error; `go run ./cmd/build check` green.

---

### Feature: Epic Boundaries without modes

**Capability:** epicman writes epic blocks like story blocks; skill and template lose the mode section.

**Acceptance Criteria:** AC-REMOVEGATE-2, AC-REMOVEGATE-5

**Test Approach:** grep over `agents/`, `skills/`, `references/`; read a regenerated epic template.

---

### Feature: Boss without the gate, fix loop always on in atw

**Capability:** Phase 6 has no boundaries step; the fix loop has no `Mode :` entry condition; motive 5 reads "the fix requires changing another epic's code".

**Acceptance Criteria:** AC-REMOVEGATE-3, AC-REMOVEGATE-4 (edge case on motive 5 proposed above)

**Test Approach:** read-through of `boss.md`, `fix-loop.md`, `delivery.md` against the three cases of AC-4; grep for leftover conditions.

---

### Feature: Harness-mechanics epic cleanup

**Capability:** the `node` constraint line becomes the Go executable; two `//TODO:` removed.

**Acceptance Criteria:** AC-REMOVEGATE-6 (the unchanged/kept half), none for the cleanup itself.

**Test Approach:** git diff of the epic shows only these lines and Nicolas's own pending edit.

---

## 7. Critical Edge Cases

**Décision (autonome):** The cases are listed in the challenge section above; the one with real cost is the shared helper in `boundaries.go`: deleting the file as is breaks `review.go` and `gate.go`. The epic lookup (`resolveEpic`, `epicsNamed`, `relativeTo`) moves to a file of its own before the deletion; `mergeBase` and `gitList` move only if `review.go` uses them.

**Rationale:** AC-1 demands the epic is still found; this is the only coupling in the removal.

---

## 8. Non-Functional Constraints

**Décision (autonome):** No security, cost or compliance impact. Build stays green (`go run ./cmd/build check`); the Boss word budget only goes down.

**Rationale:** Pure deletion.

---

## 9. External Dependencies

**Décision (autonome):** None outside the repo. Sequencing dependencies are the story's Dep 1 to 4 (drop-batches, submit-with-fix, agent-levels, definition-of-done all edit `boss.md` and the fix loop): not parallel, the epic's batch plan orders them.

**Rationale:** Same files, same lines; parallel work would conflict.

---

## 10. Major Risks

- Conflict with sibling stories in `boss.md` and `fix-loop.md` (Dep 1 to 4). Mitigation: batch order from the epic.
- A leftover reference to `Mode :` in a file outside the grep (for instance `go/` test data) leaves a dangling condition. Mitigation: AC-5 grep, extended with `Path :` and `— unchanged`.
- The fix loop now always runs in atw: more attempts on a bug of another epic. Mitigation: motive 5 stays, and the loop budgets of fixman-budgets are unchanged.

**Décision (autonome):** Accept; no extra safeguard.

**Rationale:** The budgets already bound the loop.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ CLI
      └───────────────→ package `harness` in module `go`  [modified]
```

The figure is the story's; the names exist in the tree.

### CLI API of package `harness` in module `go` — modified

```
rbc harness check boundaries   // removed
rbc harness check report       // no `boundaries:` line
rbc harness check gate         // no `boundaries:` line
```

### library API of package `harness` in module `go` — modified

```ts
interface EpicLookup {
  // the epic of the current branch or of --epic; kept, moved out of boundaries.go
  resolveEpic(...)
}
// removed: CheckBoundaries, ReadEpicBoundaries, BoundaryMode, EpicBoundary
```

`resolveEpic` is internal code today (unexported); the block names it because `review.go` and `gate.go` depend on it. It stays internal.

Dependencies go one way: `agents` read `skills`, `references` and call the CLI. No new arrow, no cycle.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update remove-boundaries-gate avec brainstorm`: add `Path :` and `— unchanged` to the AC-5 grep, add the three edge cases above (old epics with `Mode :` lines through `report` and `gate`, resumed register, motive 5 wording), fold OQ-REMOVEGATE-1 and 2.
- Then designman, with the order of Dep 1 to 4 fixed by the epic batch plan.
