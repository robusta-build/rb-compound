---
lastUpdate: '2026-12-06'
feature: drop-nxt
infix: DROPNXT
---
# Brainstorm: drop-nxt

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

- AC-DROPNXT-1: testable by one grep. Contradicted by the code: `agents/boss.md:213` holds `drop-nxt` in an example line, and a word search matches it. Raised as Gap-DROPNXT-1.
- AC-DROPNXT-2: testable by running `/rbc:start` in a project with and without each file. Sufficient. The sentence "ne lit pas `features/`" is checkable on the command text.
- AC-DROPNXT-3: testable by reading the Words and the description. Sufficient.
- AC-DROPNXT-4: three promises in one AC (designman sentence, untouched files, build green). Testable, but best read as three checks. Business language is fine.

Business edge cases proposed to storyman:

- Given a user who types `nxt` after the change, When the session starts, Then the plugin does not react and does not load `rbc:compound-routine` for that word alone.
- Given a project without `README.md` and without `ubiquitous-language.md`, When `/rbc:start` runs, Then it prints two `<file>: absent` lines and no purpose, and creates nothing.
- Given `rb-compound.archi.md:131`, which makes `/rbc:start` read `root.archi.md`, When the command is trimmed, Then the archi text matches the command (README and `ubiquitous-language.md` only).
- Given a feature document of `features/` still in progress (not delivered) that cites `nxt`, When AC-1 is rerun, Then it is not in the searched paths and stays as it is.

---

## 1. Product Role

Problem: the plugin carries a personal shortcut whose rules diverge from the Boss.

**Decision (autonomous):** the plugin is the routine, the agents and the Boss; `nxt` is not part of it, `/rbc:start` is not a status board.

**Rationale:** the story states it; a second state reader is a second source of truth.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, sole user of `nxt`; other plugin users lose nothing they were promised, since `nxt` was never a Boss feature.

**Rationale:** the story names him as the decider.

---

## 3. Core Problem

Problem: `nxt` proposes to integrate answers before `rbc:boss`, which integrates by itself, and will do the same for the bulk (`boss-update`).

**Decision (autonomous):** remove it rather than align it.

**Rationale:** aligning would keep two readers of `features/` to maintain.

---

## 4. Unique Value Proposition

**Decision (autonomous):** one entry point for "what next": `rbc:boss`. The user may keep a private shortcut outside the plugin.

**Rationale:** the story's decision of 2026-12-06.

---

## 5. Functional Scope

In: the five places listed by the story, plus `rb-compound.archi.md:110` and `:131`. Out: `testdata/`, delivered documents, the user's local copy.

Options considered:
- Keep `/rbc:start` printing a one-line state: rejected by the story's decision.
- Delete `/rbc:start`: loses the purpose-loading step users still use.

**Decision (autonomous):** trim `/rbc:start` to purpose and absent files.

**Rationale:** smallest change that satisfies AC-2.

---

## 6. Core Features

### Feature: remove `nxt` from the routine skill

**Capability:** drop the `## nxt` section, the Words entry (`SKILL.md:96`), `nxt` in the description and the call signals (`SKILL.md:5-6`).

**Acceptance Criteria:** AC-DROPNXT-1, AC-DROPNXT-3 (from the story)

**Test Approach:** grep of the word on the listed paths; diff of the Words list showing only the `nxt` line removed.

---

### Feature: trim `/rbc:start`

**Capability:** two reads, conditional skill load, purpose in at most 3 lines, `<file>: absent` lines, no options.

**Acceptance Criteria:** AC-DROPNXT-2 (from the story)
- Proposed to storyman: Given a project missing both files, When `/rbc:start` runs, Then two absent lines and nothing created.

**Test Approach:** manual run of the command in three fixtures (all files, one missing, none); read the command text for the absence of `features/`.

---

### Feature: clean the prose around it

**Capability:** `designman.md:91` loses the `nxt` sentence and keeps its rule; `README.md` and `rb-compound.archi.md` stop citing `nxt`.

**Acceptance Criteria:** AC-DROPNXT-1, AC-DROPNXT-4 (from the story)

**Test Approach:** grep, reading the designman sentence, `go run ./cmd/build check` green.

---

## 7. Critical Edge Cases

See the challenge section: a user typing `nxt`, missing files, the archi/command mismatch on `root.archi.md`, and the `drop-nxt` word match in `boss.md`.

**Decision (autonomous):** the archi line 131 is aligned on the command (no `root.archi.md`).

**Rationale:** the command is the executable text; the archi describes it.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** no security, cost or performance impact; `go run ./cmd/build check` green is the only gate. The check may reference `nxt` somewhere in `go/`: grep found none outside `testdata`.

**Rationale:** prose-only change.

---

## 9. External Dependencies

**Decision (autonomous):** none. The hook injects the routine skill and does not cite `nxt` (grep found none in `hooks/`).

**Rationale:** verified by grep.

---

## 10. Major Risks

- A user relying on `nxt` finds the word dead: accepted, the decision is Nicolas's.
- A leftover mention makes AC-1 fail: mitigated by the final grep, with the `boss.md` match handled by Gap-DROPNXT-1.
- `boss-update` assumes `nxt` is gone: no dependency on it found in `boss.md` beyond the example.

**Decision (autonomous):** run the grep as the last step of delivery.

**Rationale:** cheapest proof.

---

## 11. Boundaries

No API is touched. Prose files of the plugin and the text of the command `/rbc:start` (CLI-like slash command: no argument, stdout = purpose and absent lines). Nothing new, nothing crossed, no dependency direction to state.

**Decision (autonomous):** no boundary block.

**Rationale:** an undrawn boundary here is the story's own statement.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rbc:storyman update drop-nxt avec brainstorm`: fold the proposed edge cases and the `archi` line 110/131 scope into the story, then delete the entries from this brainstorm.
- `rbc:designman` on `drop-nxt`.
