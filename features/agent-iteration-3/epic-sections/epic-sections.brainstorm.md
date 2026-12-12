---
feature: epic-sections
infix: EPICSECTIONS
---

# Brainstorm : Deux sections d'epic aux noms stricts

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

- AC-EPICSECTIONS-1: testable (read the template), sufficient, business language. Kept.
- AC-EPICSECTIONS-2: testable by a replay on an old epic. Sufficient only if epicman's restructure step ("restructure the content to the template") is made to spare these three titles; today that step would rename them. See OQ-EPICSECTIONS-2.
- AC-EPICSECTIONS-3: testable by reading headers.md. Today `## Epic` sits in the list of strings identical in both series; it must move to the legacy markers. See OQ-EPICSECTIONS-1.
- AC-EPICSECTIONS-4: testable by grep. The wording "agents/, skills/, references/, README.md and go/" is clear; the Go test data (`go/internal/bulker/testdata/**/design-pipeline.epic.md`) carry the old titles and are the allowed exception.
- AC-EPICSECTIONS-5: testable. The `grep -ri "rooftop\|relay"` check is a verification of the whole story's documentation, not a behaviour; acceptable as a closing check.

Business edge cases proposed to storyman:

- Given an epic with `## Epic` and `## Feature Statement`, When an agent reads it, Then the statement comes from `## Feature Statement` and the content under `## Epic` is neither dropped nor merged (already in AC-5).
- Given an old epic with `## Contexte & architecture cible`, When epicman records a delivered story in it, Then it writes only `## Done`, `## To do` and the decisions sections, and the context title stays as written.
- Given an epic with neither `## Context` nor an old context title, When read, Then it stays valid (already in AC-5).
- Given a new epic written in the French series, When read, Then `## Feature Statement` and `## Context` stay in English; the other sections stay French (the mix is intended, to be stated in headers.md).

---

## 1. Product Role

Problem: epic section names differ by series and by age, so a program cannot extract them.

Decision (autonomous): a naming change in the plugin prose: two section names, identical in both series. Not a migration tool, not a validator.

Rationale: the story limits itself to what epicman writes.

---

## 2. Target Audience

Decision (autonomous): epicman and the agents that read epics (boss, storyman, designman) for the writing side; an external program, outside this repo, as the strict reader.

Rationale: the consumer is named in the story's context only; nothing in the plugin names it (AC-INTEGRATION-5).

---

## 3. Core Problem

Problem: `## Epic` and the context title vary (`Contexte & architecture cible` / `Context & target architecture`), forcing a reader to know the series.

Decision (autonomous): one name per section, series-independent.

Rationale: the cheapest way to make extraction exact.

---

## 4. Unique Value Proposition

Options considered:
- Rename and keep old names readable: no break for existing epics.
- Migrate existing epics: rejected by the story, Nicolas migrates by hand.

Decision (autonomous): rename, tolerant reading.

Rationale: zero-cost for existing epics.

---

## 5. Functional Scope

In: template, headers.md, any other mention found by grep, epicman's restructure exception.
Out: migrating epics, any Go change, any validator, naming the consumer.

Decision (autonomous): as the story states.

Rationale: the story already draws the line.

---

## 6. Core Features

### Feature: New names in the template

Capability: the epic template and the mandatory-section list say `Feature Statement` and `Context`.

Acceptance Criteria: AC-EPICSECTIONS-1 (verdict above).

Test Approach: read the template; write an epic with epicman in both series and grep the two titles.

---

### Feature: Header registry and legacy markers

Capability: headers.md holds the two new names in the identical strings and the three old titles as legacy markers.

Acceptance Criteria: AC-EPICSECTIONS-3.

Test Approach: read headers.md; grep the old titles across the plugin (AC-4).

---

### Feature: Tolerant reading and non-migration

Capability: an old epic reads as before and epicman never renames its titles.

Acceptance Criteria: AC-EPICSECTIONS-2, AC-EPICSECTIONS-5.
- Proposed to storyman: Given an old epic with the three old titles, When epicman runs a pass for a delivered story, Then the three titles are byte for byte unchanged.

Test Approach: manual replay of epicman on a copy of an old epic; the Go test data stay as proof of tolerant reading.

---

## 7. Critical Edge Cases

See the proposals in the AC challenge section. Decision (autonomous): both old and new titles in one epic read on the new one, nothing lost.

Rationale: matches AC-5.

---

## 8. Non-Functional Constraints

Decision (autonomous): no mention of the consumer in `agents/`, `skills/`, `references/`; documentation states the rename without the reason.

Rationale: AC-INTEGRATION-5.

---

## 9. External Dependencies

Decision (autonomous): none inside the plugin. The strict reader lives outside.

Rationale: boundary of the story.

---

## 10. Major Risks

- A mention of the old titles missed by the grep (README, agents): AC-4 closes it.
- epicman's restructure step silently renaming old titles: covered by OQ-EPICSECTIONS-2.
- `## Epic` left in the identical-strings list of headers.md: covered by OQ-EPICSECTIONS-1.

Decision (autonomous): accept; all three are caught by the ACs once the two entries are applied.

Rationale: small prose change.

---

## 11. Boundaries

No API is touched: prose of the plugin only (`references/epicman/epic.template.md`, `skills/compound-routine/references/headers.md`, `agents/epicman.md`). The Go code reads none of these titles; no figure and no definition.

---

---

## Next Steps

- `rbc:storyman update epic-sections with brainstorm`: take up the edge cases and the two entries (agents/epicman.md joins the Boundaries and Documentation updates lists).
- Then `rbc:designman`.
