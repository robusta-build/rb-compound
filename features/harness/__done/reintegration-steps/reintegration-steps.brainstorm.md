# Brainstorm : reintegration-steps

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** REINTEGRATION
**Source :** features/harness/__done/reintegration-steps/reintegration-steps.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-REINTEGRATION-1: testable as prompt behaviour (the Boss run shows no question and a storyman call). Sufficient; "mode normal comme en ATW" also covers rloq by omission, see proposal 4.
- AC-REINTEGRATION-2: testable on two facts (the entry is gone from the brainstorm, the AC and boundaries match the answers). "Cohérents, réécrits et non recopiés" is a judgement: only a human or a reviewer reads it. Acceptable, the mechanical part is B7. Not an AC defect.
- AC-REINTEGRATION-3: testable (the key exists and holds a date). Short on what the date means once a second brainstorm arrives, see OQ-REINTEGRATION-5.
- AC-REINTEGRATION-4: testable on the first half (an epic line cites `Réf : <clé>`). The second half ("ne relance pas epicman") is a negative that a transcript proves. "Décision structurante" has no stated test, see OQ-REINTEGRATION-7.
- AC-REINTEGRATION-5: testable (a brainstorm with a stale or absent key, the Boss does not call designman). Assumes every brainstorm has a story that carries the key; a story with no brainstorm is out of its reach, see OQ-REINTEGRATION-6.
- AC-REINTEGRATION-6: four cases in one criterion, each testable. Complete on its cases, short on the cases below.

Business edge cases proposed to storyman:

1. Given a story already reintegrated (key dated D), When a new brainstorm of the same story is written after a reopening, Then the key no longer proves the step done and the Boss goes back to the reintegration step.
2. Given a story with answers in its own Open Questions but no brainstorm, When the Boss advances, Then no `reintegration` key is required and designman is not blocked.
3. Given a brainstorm whose entries are all pending (empty Resolution), When the step runs, Then nothing is folded, the key is written, and the entries stay in the brainstorm for the next pass.
4. Given a run in rloq mode, When a brainstorm holds answers, Then the reintegration runs unasked as in normal and atw modes, and only the design stops on pending RLOQ.
5. Given an answer that contradicts a boundary of the epic, When the story is reintegrated, Then epicman is relaunched in the same step, before design, and the story is not left with a boundary the epic denies.

---

## 1. Product Role

**Problem:** The Boss asks permission to rewrite a validated document. That is a reflex of the model, not one of the seven stops.

**Decision (autonomous):** The feature is a pipeline step with a mark, text only. It is not a new agent, not a new status value, not a check script.

**Rationale:** The story fixes the key and leaves control to `reintegration-check` (B7).

---

## 2. Target Audience

**Problem:** One reader: Nicolas, who runs the Boss in atw and rloq and reads a report afterwards.

**Decision (autonomous):** The agents are the users: the Boss, storyman, epicman read the rule. Nicolas only sees fewer questions.

**Rationale:** The value is measured in questions that no longer reach him.

---

## 3. Core Problem

**Problem:** After a brainstorm, the answers sit in the brainstorm. Either the Boss asks whether to update the story, or the story is not updated and the design starts on stale text.

**Decision (autonomous):** Reintegration is mandatory and marked. The step is done when the story says so, not when the Boss feels it is.

**Rationale:** A mark in the story survives a long session where the Boss skips the step.

---

## 4. Unique Value Proposition

**Options considered:**
- A new `status` value: no frontmatter change to the readers, but it overloads ACTIVE, SUBMITTED, DONE and the Go statuses.
- A dated key `reintegration`: one more key, `status` untouched, readable without parsing the body.

**Decision (autonomous):** The dated key, as the story says.

**Rationale:** It keeps the status set closed and gives B7 a plain value to read.

---

## 5. Functional Scope

In:
- Boss phases 4 and 5: storyman then, if needed, epicman, without a question; the gate before designman.
- storyman `update ... with brainstorm`: rewrite the reasoning, delete the folded entries, write the key.
- epicman: carry the answers that touch the epic, with `Réf : <clé>`.
- The key in the template and in `frontmatter.md`.

Out:
- The check script (B7), the forbidden-questions list (B3), the RLOQ answers sections of the Boss (rloq-atw).
- The Go `frontmatter` package, unless OQ-REINTEGRATION-4 is answered the other way.
- Reintegration of an epic brainstorm (`with brainstorms`).

**Decision (autonomous):** Scope as the story draws it, with the Go schema raised as a Gap.

**Rationale:** The story writes no code, yet a program already reads the frontmatter.

---

## 6. Core Features

### Feature: Reintegration as a pipeline step

**Capability:** After bsman, the Boss calls storyman `update with brainstorm`, with no question, in every mode.

**Acceptance Criteria:** AC-REINTEGRATION-1
- Proposed to storyman: edge case 4 (rloq mode).

**Test Approach:** Replay a Boss run on a fixture story with a brainstorm; the transcript has no question and one storyman call.

---

### Feature: Rewritten story and marked step

**Capability:** The story reads as a whole after the fold; the folded entries disappear from the brainstorm; `reintegration: 'YYYY-MM-DD'` is written.

**Acceptance Criteria:** AC-REINTEGRATION-2, AC-REINTEGRATION-3, AC-REINTEGRATION-6
- Proposed to storyman: edge cases 1 and 3.

**Test Approach:** Review of the diff on a fixture brainstorm (AC, context, boundaries moved, entries gone); the key is checked by B7 once it exists.

---

### Feature: Carry to the epic

**Capability:** A story answer that changes a boundary or a structuring decision goes to the epic with its key; any other answer leaves epicman idle.

**Acceptance Criteria:** AC-REINTEGRATION-4
- Proposed to storyman: edge case 5.

**Test Approach:** Two fixture answers, one that moves a boundary and one that does not; the epic changes for the first only.

---

### Feature: Gate before design

**Capability:** The Boss does not call designman while the key is absent or stale; it goes back to the step.

**Acceptance Criteria:** AC-REINTEGRATION-5
- Proposed to storyman: edge cases 1 and 2.

**Test Approach:** A fixture story without the key and a brainstorm; the run goes back to Phase 4 step 3. Mechanical proof later by B7.

---

## 7. Critical Edge Cases

The five proposals of the Acceptance Criteria challenge. The one that decides the gate is edge case 1: a date alone cannot tell a new brainstorm from an old one, see OQ-REINTEGRATION-5.

**Decision (autonomous):** All five go to storyman as proposals; none is written here as a requirement.

**Rationale:** The story owns its AC.

---

## 8. Non-Functional Constraints

- No new question to Nicolas, in any mode.
- The frontmatter stays a flat `key: value` block (single quotes on the date, no list).
- A rerun of the step on an already reintegrated story changes nothing but the date.

**Decision (autonomous):** Idempotent step, flat key.

**Rationale:** The Boss resumes runs and must be able to replay a step safely.

---

## 9. External Dependencies

- B3 `atw-instructions`: the forbidden question "est-ce que je mets à jour la story ?".
- B4 `rloq-atw`: same file, other sections of the Boss method.
- B7 `reintegration-check`: reads the key. Its Dep 1 still cites a bold line `**Réintégration :**` from OQ-REINTEGRATION-1, which the story replaced by the key; storyman of that story folds it.
- The Go `frontmatter` package: reads and writes the keys of a `.story`.

**Decision (autonomous):** No new dependency; the Go package is raised as a Gap.

**Rationale:** It already carries the schema of every key.

---

## 10. Major Risks

- Skipped step on a long session: the reason for B7; this story alone does not prevent it.
- Copy instead of rewrite: the brainstorm pasted into the story. Only a human reads it; the AC says so.
- Epic over-updated on every answer: the "structuring" test must be narrow.
- A stale key read as done after a reopening, see edge case 1.

**Decision (autonomous):** Accept the first two as residual, treat the last two through OQ-REINTEGRATION-5 and 7.

**Rationale:** The first two are exactly what B7 and review are for.

---

## 11. Boundaries

No code API is touched. One format read by a program crosses the boundary between the documents and the Go `frontmatter` package.

```
  skills/*-method (prompt)          go/internal/frontmatter
  [modified: reintegration-steps]   [modified?: see Gap-REINTEGRATION-4]
        │                                   ↑
        │ writes the key                    │ library, reads the key
        ↓                                   │
   .story frontmatter ──────────────────────┘
        ↑
        │ CLI: harness/check.mjs reintegration  (B7, new, other story)
```

### file API of the `.story` frontmatter — modified

Client code: `frontmatter` Go package, `harness/check.mjs reintegration` (B7), `boss-method` phases 4 and 5.

```
reintegration: 'YYYY-MM-DD'   # optional, absent = step not done
```

Written after `commit` in the key order; the date is that of the step.

Direction: prompts write the key, programs read it; nothing depends on an app.

**Decision (autonomous):** One sketch block, the key; no type and no interface.

**Rationale:** The story states the same single shape.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update features/harness/__done/reintegration-steps/reintegration-steps.story.md with brainstorm`: fold the five edge cases and the entries above.
- Storyman of `reintegration-check`: replace its Dep 1 (bold line, OQ-REINTEGRATION-1) by the `reintegration` key.
- `rb-compound:designman` after the story is reintegrated.
