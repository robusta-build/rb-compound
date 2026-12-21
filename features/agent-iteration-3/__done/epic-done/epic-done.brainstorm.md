---
feature: epic-done
infix: EPICDONE
---
# Brainstorm : `epic done` termine l'epic lui-même

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration-3/__done/epic-done/epic-done.story.md`.

---

## Acceptance Criteria challenge

- AC-EPICDONE-1: testable (one `donebot <epic>` call, no `storyman done` per story), business language. Sufficient for the sunny day. Verdict: OK.
- AC-EPICDONE-2: testable on the `agent-iteration-2` case. Verdict: OK.
- AC-EPICDONE-3: testable; the report names the blocking stories. Verdict: OK.
- AC-EPICDONE-4: "comme pour l'archivage d'aujourd'hui" refers to the current donebot behavior instead of stating it; testable only by reading donebot §2-3. Verdict: acceptable, the reference is stable.
- AC-EPICDONE-5: bundles four cases in one criterion; each can fail on its own. Verdict: testable but should be four Given/When/Then lines. Proposed to storyman: split it.
- AC-EPICDONE-6: bundles three rules (cancelled counts as finished, `__cancelled/` creation, `cancel` modes). Verdict: too dense, same split. The `cancelled` status of an epic has no home today (see Gap-EPICDONE-1).

Business edge cases proposed to storyman:

- Given a story SUBMITTED, When `rbc:storyman cancel <story>` is asked, Then it is refused or archived-despite: the story already carries a delivery (`commit`, open fix keys) and cancelling it is not delivering it.
- Given a standalone feature (no epic), When `rbc:storyman cancel` runs, Then it goes to `features/__cancelled/<feature>/`.
- Given an epic whose stories are all cancelled and none DONE, When donebot runs on it, Then it goes to `features/__cancelled/<epic>/` and its status reads `cancelled`, even if nobody ran `epicman cancel`.
- Given an epic with a non-empty To do (planned stories without a feature yet), When `rbc:epicman cancel <epic>` runs, Then the To do lines are not left behind as live work.
- Given an epic archived in `__done/` with stories in its own `__cancelled/`, When paths are rewritten, Then links to the cancelled stories point inside `__done/<epic>/__cancelled/`.
- Given a cancelled story that has an open `*.fix.md` entry, When it is archived, Then the fix document moves with it and stays open (a fix document is never deleted).
- Given an epic with a story in `__future/` or `__chore/`, When `done` is asked, Then those directories are ignored as today, and the report says so.

---

## 1. Product Role

**Problème:** `done` on an epic stops half way, and archiving an epic depends on a story being archived last.

**Décision (autonome):** `epic done` is the closing command of an epic: stories then epic, in one launch. `cancel` is its sibling for abandoning. It is not a new agent and not a release or deploy step.

**Raison:** the story states it: no new agent, epicman hands off through `Launch:`.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, as the only operator of the Compound routine, plus boss running in atw. Mature user, knows the routine words.

**Raison:** the routine has no other consumer; a README line is enough.

---

## 3. Core Problem

**Problème:** `agent-iteration` holds 17 DONE stories never archived; `agent-iteration-2` is complete and nothing archives it.

**Options considérées:**
- A: a periodic scan by donebot — already exists, but it archives only after a story archive.
- B: donebot takes the epic as a direct target — removes the coupling.

**Décision (autonome):** B.

**Raison:** the coupling story/epic is the cause; a scan would hide it.

---

## 4. Unique Value Proposition

**Décision (autonome):** one command per epic instead of one per story; an epic that ends is findable in `__done/` or `__cancelled/` without reading its index.

**Raison:** removes 17 manual calls on `agent-iteration` alone.

---

## 5. Functional Scope

In:
- `epicman done` rendering one `Launch: rbc:donebot <epic>`.
- `donebot <epic>` archiving stories (with brainstorm and design) then the epic.
- `cancelled` status, `__cancelled/`, `storyman cancel`, `epicman cancel`.
- `rbc frontmatter` accepts `cancelled`.

Out:
- A new agent, a new CLI command, any change of the Definition of Done.
- Un-cancelling (reopening a cancelled story): not asked.
- Migration of already archived stories.

**Décision (autonome):** scope as the story writes it.

**Raison:** each item maps to an AC.

---

## 6. Core Features

### Feature: epic done in one launch

**Capability:** `epicman done` passes SUBMITTED stories to DONE and rends `Launch: rbc:donebot <epic>`.

**Acceptance Criteria:** AC-EPICDONE-1, AC-EPICDONE-5 (verdict above).

**Test Approach:** replay on a copy of `agent-iteration-2` and on a fixture epic with one SUBMITTED story, one with an open fix, one stale Checkbot line; check the archived tree and the single `Launch:` line.

---

### Feature: donebot archives an epic as a direct target

**Capability:** stories archived with brainstorm and design, then the epic, its fix documents moved, its bulk deleted, paths rewritten.

**Acceptance Criteria:** AC-EPICDONE-2, AC-EPICDONE-3, AC-EPICDONE-4.

**Test Approach:** fixture projects: complete epic with empty To do; epic with one ACTIVE story (stays, report names it); grep for dead links after the move.

---

### Feature: cancel

**Capability:** `storyman cancel`, `epicman cancel`, `__cancelled/`, epic with a DONE story goes to `__done/`.

**Acceptance Criteria:** AC-EPICDONE-6; edge cases proposed above.

**Test Approach:** fixtures for the three destinations (story, epic with DONE story, epic with none); check `__cancelled/` is absent when nothing is cancelled.

---

### Feature: `cancelled` in the frontmatter schema

**Capability:** `rbc frontmatter` validates `cancelled` on stories and epics.

**Acceptance Criteria:** AC-EPICDONE-6.

**Test Approach:** Go unit tests on `go/internal/frontmatter/schema.go`: a story `cancelled` with its carried keys, an epic with `status: cancelled`, an epic without status.

---

## 7. Critical Edge Cases

**Décision (autonome):** the edge cases of the challenge section are the list; none is solved here, they go to storyman.

**Raison:** a brainstorm captures, the story owns the AC.

---

## 8. Non-Functional Constraints

**Décision (autonome):** no secret, no network. Archiving uses `git mv` so history is kept; a run is idempotent: an epic already archived changes nothing (AC-EPICDONE-5). Prose only for agents; Go change limited to the status set.

**Raison:** reuses donebot's existing mechanics.

---

## 9. External Dependencies

**Décision (autonome):** none beyond git and `rbc harness check fixes`, both already used by donebot.

**Raison:** story §Dependencies: none.

---

## 10. Major Risks

- A move of an epic with a wrong path rewrite breaks links silently. Mitigation: the dead-link grep in the test approach.
- A cancelled story can be mistaken for delivered work by a reader of `__done/<epic>/__cancelled/`. Mitigation: separate directory and status word `cancelled`.
- Cancel is destructive in intent (abandons work), kept out of boss to avoid an accidental call; the story already decides this.

**Décision (autonome):** accept these three with the mitigations.

**Raison:** all reversible by `git mv` or `git revert`.

---

## 11. Boundaries

No public API touched; prose of agents plus one Go package.

```likec4
specification {
  element app
  element module
  element package
  element external
  tag modified
}
model {
  rbc = app {
    description 'epic-done'
  }
  frontmatter = package {
    #modified
    description 'epic-done'
  }
  rbc -> frontmatter 'library'
}
```

- library API of package `frontmatter` in app `rbc` — modified

```ts
enum Status { ACTIVE, SUBMITTED, DONE, cancelled /* new, stories and epics */ }

interface Schema {
  /** status values allowed for a kind, epic included when it gains a status */
  statusSet(kind: string): string[];
}
```

The agent prose (`epicman`, `storyman`, `donebot`) is not an API. Hand-offs between agents are `Launch:` lines, not calls: `epicman` -> `donebot <epic>`, `storyman cancel` -> `donebot`. `Schema` is a sketch name; the real name is `statusSets` in `go/internal/frontmatter/schema.go`, the designer fixes the shape.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update epic-done with brainstorm`: split AC-EPICDONE-5 and AC-EPICDONE-6, take up the proposed edge cases, carry the answers above.
- `rbc:designman epic-done` after the story update: Boundaries of `frontmatter`, donebot §3 rewrite, `cancel` modes.
