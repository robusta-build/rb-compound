---
feature: document-access
infix: DOCUMENTACCESS
---
# Brainstorm : document-access

Participants: bsman (autonomous)

Source: features/agent-iteration-3/__done/document-access/document-access.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

- AC-DOCUMENTACCESS-1: testable (grep of the two titles in each of the 14 `agents/*.md`, count of `Owns:` lines). Sufficient for presence and title; silent on the content of `Resolve policy` and on the three labels being present in that order. Business language: ok.
- AC-DOCUMENTACCESS-2: testable by reading `Edits:`. "L'unique modification permise" reads as one modification per edited document; the story's own examples (storyman: brainstorm and design, two documents) confirm it. Keep, state it in the story.
- AC-DOCUMENTACCESS-3: testable on a fixture CLAUDE.md. Silent on a redefinition of only one of the two sections and on what "l'emporte" replaces (whole section or a line). Proposed below.
- AC-DOCUMENTACCESS-4: testable. "Signalée" does not say by whom or where; the agent's report is the only place every agent has. Proposed below.

Business edge cases proposed to storyman:

- Given a project CLAUDE.md that redefines `Owns:` of agent A to a genre already owned by agent B, When boss resolves, Then the redefinition is refused and reported, as with two `Owns:` in one agent.
- Given a project CLAUDE.md that redefines only `## Resolve policy` of an agent, When the agent runs, Then `## Document access` stays the plugin's and only the policy changes.
- Given a project CLAUDE.md that redefines a section with a title that differs in case or wording from the plugin's, When it is read, Then it is not a redefinition and is reported like an unknown target.
- Given an agent whose `Edits:` names a document, When a project redefinition adds a second modification on the same document, Then it is accepted only if the project states it; the plugin text never grows it silently.
- Given a document with no owner agent (a brainstorm), When boss has an integration content for it, Then boss hands it to the agent whose `Edits:` or `Resolve policy` names it (storyman), never to bsman.

---

## 1. Product Role

**Problème:** the agent / document frontier is blurry (epicman touches story and design, storyman touches brainstorm and design).

**Décision (autonome):** a plugin convention, two prose sections per agent, that makes the frontier readable and gives boss one lookup. It is not code, not a registry, not a permission system: nothing enforces it at runtime.

**Rationale:** the story fixes prose sections, and `rbc.yaml` only carries typed values.

---

## 2. Target Audience

**Problème:** who reads the sections.

**Décision (autonome):** Nicolas as plugin author, boss when it hands content over, a project maintainer who redefines a section in CLAUDE.md.

**Rationale:** the story names exactly these three.

---

## 3. Core Problem

**Problème:** boss carries the special cases (who owns what, who may touch what) itself; without `Resolve policy` it cannot hand content back to the owner.

**Décision (autonome):** move that knowledge into each agent, with identical titles and fixed labels.

**Rationale:** one knowledge, declared where the agent lives, readable by lookup.

---

## 4. Unique Value Proposition

**Options considérées:**
- Table of owners in boss or in the UL: one place, but boss keeps the special cases and a new agent means editing two files.
- Sections in each agent: duplicated structure, but the declaration travels with the agent.

**Décision (autonome):** sections in each agent.

**Rationale:** already decided, not reopened by the story.

---

## 5. Functional Scope

**Décision (autonome):**
- In: `## Document access` and `## Resolve policy` in the 14 agents of `agents/`; the term `document owner` in the UL; the CLAUDE.md redefinition paragraph in `README.md`.
- Out: boss grammar and the handing over itself (story `integration`), any runtime check, any `rbc.yaml` key, any change to what agents do.

**Rationale:** the story declares the half that ships and validates alone.

---

## 6. Core Features

### Feature: declaration in every agent

**Capability:** each `agents/*.md` carries both sections with the exact titles, one `Owns:` at most, `Edits:` with one modification per document, `Reads:`.

**Acceptance Criteria:** AC-DOCUMENTACCESS-1, AC-DOCUMENTACCESS-2 (verdicts above)

**Test Approach:** a script or grep check over `agents/*.md`: both titles once, at most one `Owns:` line, three labels in order. Content correctness is a review of the diff against the current behaviour of each agent.

---

### Feature: project redefinition

**Capability:** a project CLAUDE.md redefines either section for one agent, citing it by text (« storyman §Resolve policy »); the project's version wins for that agent only.

**Acceptance Criteria:** AC-DOCUMENTACCESS-3, AC-DOCUMENTACCESS-4 (verdicts above)
- Proposed to storyman: the edge cases of the section above (partial redefinition, owner conflict, wrong title).

**Test Approach:** replay with a fixture CLAUDE.md in a scratch project: valid redefinition, unknown agent, two `Owns:`, `Owns: none`.

---

### Feature: vocabulary and README

**Capability:** `document owner` defined in the UL; README explains the redefinition.

**Acceptance Criteria:** none of the four covers it; it is a Documentation updates item.

**Test Approach:** read-through, grep of the term.

---

## 7. Critical Edge Cases

See the AC challenge: owner conflict, partial redefinition, near-miss title, document without owner agent. The agents with no Compound document of their own (codebot, checkbot, reviewbot, donebot, wkbot, docman, bulkman for its bulk if the UL names it) are the ones where `Owns:` is least obvious.

**Décision (autonome):** the UL decides `Owns:`; where the UL gives the agent no document genre, `none`.

**Rationale:** the story says "le genre que le langage ubiquitaire donne".

---

## 8. Non-Functional Constraints

**Décision (autonome):** identical title text everywhere; each section short (a few lines per agent); no CLAUDE.md redefinition may alter a plugin file.

**Rationale:** concision rule of the plugin and the lookup by exact title.

---

## 9. External Dependencies

**Décision (autonome):** none. Reads the project CLAUDE.md, already read by every agent.

**Rationale:** no new input.

---

## 10. Major Risks

- Drift between the 14 copies of the section text: mitigated by the grep check.
- `Edits:` too generous over time, silently widening what an agent writes: mitigated by one modification per document, named.
- Redefinition ignored by an agent that does not read CLAUDE.md for that section: the agent text must say where the project version is read.

**Décision (autonome):** accept; the check covers drift, review covers the rest.

**Rationale:** lightest sound option, no runtime machinery.

---

## 11. Boundaries

Plugin prose only (`agents/*.md`, `ubiquitous-language.md`, `README.md`): no app, module, package or code API is created or touched. Nothing to draw.

---

## Open Questions & Gaps

## Next Steps

- `rbc:storyman update document-access with brainstorm`: take the edge cases above into the AC (owner conflict, partial redefinition, near-miss title) and the two clarifications of AC-2 and AC-4.
- Then designman on the story.
