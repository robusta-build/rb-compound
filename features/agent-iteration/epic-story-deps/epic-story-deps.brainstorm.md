---
lastUpdate: '2026-12-02'
feature: epic-story-deps
infix: EPICSTORYDEPS
---

# Brainstorm : Le dependsOn d'une epic accepte des stories

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration/epic-story-deps/epic-story-deps.story.md`. Code read: `go/internal/harness/stories.go`, `go/internal/frontmatter/schema.go`. Pick lives in the text of `agents/boss.md` (§pmf), the resolution rule in `agents/epicman.md` §Dependencies.

---

## Acceptance Criteria challenge

- AC-EPICSTORYDEPS-1: testable, business language. Sufficient only with the state set: the story says SUBMITTED or DONE, the harness also counts LANDED (Gap-EPICSTORYDEPS-1).
- AC-EPICSTORYDEPS-2: testable. "Le message nomme la story attendue": the Pick message today reads `<epic> waits for <ids>`; the story slug fits there, no new format needed.
- AC-EPICSTORYDEPS-3: testable. Complete for "introuvable"; silent on a slug found in several places (OQ-EPICSTORYDEPS-2).
- AC-EPICSTORYDEPS-4: testable by `rbc frontmatter check` on a fixture. The schema (`slugListPattern`) already accepts any item without space or comma, so the AC passes without code; the test pins it.
- AC-EPICSTORYDEPS-5: testable only by reading agent text (epicman prompt and its Proposition wording); no executable check. "Dernière story nécessaire, dans l'ordre de À faire" is a judgement of the agent, not verifiable by a tool.
- AC-EPICSTORYDEPS-6: testable, clear. Needs a fixture with a colliding id.
- AC-EPICSTORYDEPS-7: three cases in one AC; each should be its own Given/When/Then to be tested alone. Proposed split to storyman, see below.

Business edge cases proposed to storyman:

- Given B waits for a story of A and that story is later reopened (SUBMITTED back to ACTIVE), When Pick runs again, Then B reads blocked again; a B already running is not stopped.
- Given B waits for a story of A and A is under `__future/`, When Pick resolves the item, Then the story is resolved by its status and B is not blocked by the location alone (already in AC-7, to split out).
- Given the item names a slug carried by two story files outside `__done`, When Pick resolves it, Then B reads blocked and the message names the ambiguity.
- Given B lists an epic id and a story slug of the same epic A, When the story is SUBMITTED but A is not done, Then B stays blocked on the epic item: both items must hold.
- Given B waits for a story of A that sits in B itself, When Pick resolves it, Then it reads as a `dependsOn` cycle on B alone.

---

## 1. Product Role

Problem: an epic waits for a whole epic when it needs one part of it.

Decision (autonomous): extend the meaning of an existing key (`dependsOn` of an epic) to a second kind of item. It is not a new key, not a new planning tool.

Rationale: the story's `dependsOn` already does this; the epic copies the form.

---

## 2. Target Audience

Decision (autonomous): epicman (writes the key), boss in pmf (Pick reads it), Nicolas (reads the blocked message).

Rationale: only agents and one human touch the key.

---

## 3. Core Problem

Problem: lists of seven stories as dependencies, or B idle until A ends.

Options considered:
- Slugs of story in the epic `dependsOn`: reuses the story form.
- Milestone or "phase" ids on the epic: new concept, new documents to maintain.

Decision (autonomous): slugs of story.

Rationale: no new concept, the story slug is already unique and resolved repo-wide.

---

## 4. Unique Value Proposition

Decision (autonomous): B starts as soon as the one story it needs is SUBMITTED, with at most 2 items written.

Rationale: short, readable dependencies; the 2-item cap is the trade against the unchecked order.

---

## 5. Functional Scope

In: items of kind story in an epic `dependsOn`; resolution, Pick, writing rule, ambiguity rule; five documentation edits listed by the story.

Out: story-level checks on A's order, a lint of the 2-item limit, a new frontmatter key, any change to the story `dependsOn`, the harness (Go) resolution of epic items.

Decision (autonomous): as the story states.

Rationale: the story fixes them as requirements.

---

## 6. Core Features

### Feature: Mixed items in the epic dependsOn

Capability: an item is an epic id or a story slug; an id that is both reads as the epic.

Acceptance Criteria: AC-EPICSTORYDEPS-4, AC-EPICSTORYDEPS-6
- Proposed to storyman: Given an item matching no epic id and one story slug, When it is resolved, Then it reads as that story.

Test Approach: `rbc frontmatter check` on fixtures (mixed list, three items, colliding id); for the resolution rule, a scripted Pick scenario on a fixture repository.

---

### Feature: Pick unblocks on a delivered story

Capability: an epic is unblocked when its epic items are done and its story items are delivered; the blocked message names the awaited story.

Acceptance Criteria: AC-EPICSTORYDEPS-1, -2, -3, -7
- Proposed to storyman: see the edge cases above (reopened story, ambiguous slug, both kinds on one epic).

Test Approach: Pick is agent text; verified by a dry run of boss pmf on a fixture repository with A (one SUBMITTED story, one ACTIVE) and B waiting for the SUBMITTED one, then for the ACTIVE one, then for a missing slug.

---

### Feature: Writing rule of epicman

Capability: at most 2 items, last necessary story of a chain, also in the Proposition of a dependency OQ.

Acceptance Criteria: AC-EPICSTORYDEPS-5
- Proposed to storyman: Given a chain of seven stories in A needed by B, When epicman writes the Proposition, Then it names the last one only.

Test Approach: a review of the prompt text plus one replayed epicman run on the seven-story case of 2026-12-02.

---

## 7. Critical Edge Cases

Decision (autonomous): the edge cases of the AC challenge above go to storyman; the accepted risk (A delivered out of order) stays as the story states it.

Rationale: the risk is the human's, already accepted.

---

## 8. Non-Functional Constraints

Decision (autonomous): none beyond reading cost: a story lookup scans `features/` like the story `dependsOn` does. No security or compliance impact.

Rationale: text and a list read.

---

## 9. External Dependencies

Decision (autonomous): none. A dependency outside the repository never enters `dependsOn` (existing rule of epicman).

Rationale: unchanged.

---

## 10. Major Risks

- B starts too early when the human delivers A's stories out of order: accepted by the story.
- Id collision silently shadows a story: mitigated by the "reads as the epic" rule; a story slug renamed to avoid it is the fix.
- Pick (boss.md) and the Go harness resolve the same slug differently: the harness is not in scope; Pick copies the story rule of `idx.find` (outside `__done` first, then `__done`).

Decision (autonomous): accept all three; copy the harness lookup order in the text of epicman.

Rationale: one lookup rule for slugs across the plugin.

---

## 11. Boundaries

No code API is touched. The only contract is a text one: epicman §Dependencies defines how an item resolves, boss Pick applies it. Dependency direction: boss reads epicman's rule, never the reverse. `go/internal/frontmatter` is unchanged (`slugListPattern` accepts any item without space or comma). `go/internal/harness` keeps its own story resolution (`storyIndex.find`, `delivered`), used here as the model only.

### text API of agent `epicman` §Dependencies — modified

Client code: agent `boss` Pick (pmf)

```ts
type Item = string           // epic id or story slug
type Resolution = "done" | "delivered" | "waiting" | "blocked"

interface DependencyResolver {
  // epic id wins over story slug
  resolve(item: Item): Resolution
}
```

Rule sketch: an epic id resolves as today (done, else waiting, not found blocked); a story slug resolves `delivered` at SUBMITTED, DONE (LANDED per Gap-EPICSTORYDEPS-1) or archived, `waiting` when ACTIVE or DRAFT, `blocked` when not found.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rbc:storyman update epic-story-deps avec brainstorm`: add the edge cases above as AC (split AC-EPICSTORYDEPS-7), fold OQ-EPICSTORYDEPS-2 and settle Gap-EPICSTORYDEPS-1.
- `rbc:designman epic-story-deps`: wording of the resolution rule in epicman §Dependencies and Pick in boss.md, then the five documentation edits.
