---
lastUpdate: '2026-11-28'
infix: FRONTSCHEMA
---
# Brainstorm : frontmatter-schema

**Participants :** bsman (autonomous)
**Source :** [frontmatter-schema.story.md](frontmatter-schema.story.md), epic [frontmatter.epic.md](../frontmatter.epic.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Entry keys start at 3: OQ-FRONTSCHEMA-1 and OQ-FRONTSCHEMA-2 belong to the story.

Facts read before deciding:

- The real documents differ from the story's table: designs and English-series documents write `**Status:**`, `**Last update:**`, `**Infix:**` with no space before the colon; brainstorms carry `**Date :**`, `**Participants :**`, `**Source :**`; a design status can read `APPROVED (2026-08-08 — validated by the human, four arbitrations folded)`.
- `skills/storyman-method/SKILL.md` §old statuses: `LANDED` reads `SUBMITTED`, `READY` reads `ACTIVE`, and a LANDED story is not rewritten until its next transition.
- Existing code to be constrained: `bulker/` (TypeScript), `hooks/session-start.mjs`, `skills/compound-routine/references/headers.md`.

---

## Acceptance Criteria challenge

- AC-FRONTSCHEMA-1 (keys per document type): testable only if the schema gives a matrix document type by key, with required, optional or absent. The story lists keys by key, not by type, and "type" is ambiguous (document type or value type). Verdict: sufficient once the matrix is explicit; wording to split in "per document type" and "value type".
- AC-FRONTSCHEMA-2 (one marker, one key): contradicts AC-FRONTSCHEMA-3, where `**Status :**` answers up to four keys. Verdict: reword as "one marker, one fixed set of keys, the same in both series". The table also misses real markers: `**Date :**`, `**Participants :**`, `**Source :**` of brainstorms, and the spelling without space before the colon (`**Status:**`).
- AC-FRONTSCHEMA-3 (composite status): testable and well aimed. Insufficient on partial composites (date only, no commit) and on free text after the date (see edge cases).
- AC-FRONTSCHEMA-4 (`.fix.md`): testable, but redundant with AC-FRONTSCHEMA-1 once the matrix exists. Verdict: keep as the explicit check that the fix has its own row (`OPEN`, `CLOSED`, `BATCH`).
- AC-FRONTSCHEMA-5 (ambiguous YAML values): testable. Insufficient on the trap list: `yes`, `no`, `null`, `~`, a leading zero, a sha such as `1e10234` that YAML reads as a float. It also says nothing on who protects: the writer quotes, the reader gives the text back as written.
- AC-FRONTSCHEMA-6 (edge cases): four cases in one AC, not testable as one. Verdict: split in four. Sorts proposed: missing `statusDate` is omission; unknown key is conservation, reported by `check`; `status` outside its set is reported by `check`, file untouched; structured value is an error naming the line.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a story SUBMITTED or DONE that is reopened to ACTIVE, When its status is rewritten, Then `statusDate`, `commit` and `branch` are removed with the old status, and none survives to describe a state that no longer holds.
- Proposed to storyman: Given an old document with `SUBMITTED (2026-05-01)` and no commit, or `DONE (…, commit abc1234)` with no branch, When it is decomposed, Then `statusDate` is set, the absent keys stay absent, and the document is not reported as invalid.
- Proposed to storyman: Given a design with `APPROVED (2026-08-08 — validated by the human)`, When it is decomposed, Then `status` is `APPROVED`, `statusDate` is `2026-08-08`, and the free text follows OQ-FRONTSCHEMA-4.
- Proposed to storyman: Given a document of one series written without space before the colon (`**Status:**`, `**Last update:**`), When the table is read, Then it answers the same key as the spaced spelling.
- Proposed to storyman: Given a brainstorm with `**Date :**`, `**Participants :**` and `**Source :**`, When it is migrated, Then each marker has a stated sort, per Gap-FRONTSCHEMA-3.
- Proposed to storyman: Given a LANDED story or a READY document, When it is read or checked, Then it is valid as legacy and read as SUBMITTED or ACTIVE, per OQ-FRONTSCHEMA-5.
- Proposed to storyman: Given a key legal for another type (`status` in an epic, `owner` in a story), When `check` runs, Then it is treated as an unknown key.
- Proposed to storyman: Given a branch named `2026`, `no` or `null`, or a sha `1234567` or `1e10234`, When the key is written then read, Then the value comes back as the same string.

The Boundaries sketch of the story types `Meta` as `Record<Key, …>`, which makes every key mandatory, and lists `string | number | boolean` while all 14 keys are strings. Storyman to fix the sketch: partial record, strings only for now, the scalar union kept as the room for later.

---

## 1. Product Role

Problem: the keys, types and marker mapping live nowhere, so five stories would each invent them.

Decision (autonome): the schema is a reference document (`skills/compound-routine/references/frontmatter.md`) that readers cite and the `frontmatter` library enforces. It is not a program, not a validator, not a migration.

Rationale: the story states it writes no program; the parser, migrate and check read this one source.

---

## 2. Target Audience

Problème: the readers are programs (parser, migrate, check, bulker, hook) and the agents (storyman, designman, doneman, nxt) that edit lines with Edit (OQ-FRONTMATTER-10 of the epic). Nicolas reads it when a check fails.

Décision (autonome): write the reference for the agent who must write a correct line without running anything, and for the Go developer who maps it to code. One table per document type.

Rationale: an agent that edits a line by hand needs the allowed values next to the key.

---

## 3. Core Problem

Problème: two series of bold markers, composite statuses, spellings with or without space before the colon. Each reader reimplements the guesswork.

Décision (autonome): fix one series of 14 keys, one value grammar and one table from every marker found in real documents, not only the ones the story names.

Rationale: the table is only useful if every marker in the archived documents resolves.

---

## 4. Unique Value Proposition

Options considered:
- Option A: leave each reader to decide — nothing to maintain, but divergence is certain.
- Option B: a JSON Schema file — machine checkable, but a second format and a YAML-to-JSON step in Go for five keys.

Décision (autonome): a markdown reference with the matrix, the value grammar and the table; `check` encodes the same rules in Go.

Rationale: the lightest sound option; a JSON Schema pays off only when keys become structured, which the epic excludes.

---

## 5. Functional Scope

In:
- the 14 keys, their value type and allowed values;
- the matrix key by document type (`.epic`, `.story`, `.design`, `.brainstorm`, `.fix`): required, optional, absent;
- the marker to key table, both series, both spellings of the colon;
- the decomposition of composite statuses;
- the sort of the edge cases of AC-FRONTSCHEMA-6;
- the quoting rule: the writer quotes `lastUpdate`, `statusDate`, `commit` and `branch`; the reader returns these keys as text whatever the YAML says.

Out: the parser, the migration, `check` code, the order of precedence when a file carries both forms (OQ-FRONTMATTER-8 of the epic), CRLF and BOM (OQ-FRONTMATTER-9), the removal of the fallback.

Décision (autonome): the scope above.

Rationale: matches the story; the rest belongs to the sibling stories.

---

## 6. Core Features

### Feature: Matrix document type by key

Capability: for each of the five document types, the keys with required, optional or absent.

Acceptance Criteria: AC-FRONTSCHEMA-1, AC-FRONTSCHEMA-4. Proposed matrix, for storyman to confirm:
- `.epic`: required `lastUpdate`, `epic`, `infix`, `version`; optional `module`, `dependsOn`; no `status`.
- `.story`: required `lastUpdate`, `feature`, `infix`, `status`; `statusDate` for SUBMITTED and DONE, `commit` for SUBMITTED and DONE when known, `branch` for DONE when known.
- `.design`: required `lastUpdate`, `feature`, `infix`, `status`; optional `statusDate`, `sources`.
- `.brainstorm`: required `lastUpdate`, `infix`; `feature` per Gap-FRONTSCHEMA-3.
- `.fix`: required `lastUpdate`, `owner`, `infix`, `status`, `grain`.

Test Approach: a fixture per type; a test reads the matrix from the reference and `check` agrees on valid and invalid examples. Review by reading for the markdown itself.

---

### Feature: Marker to key table

Capability: every bold marker of both series gives its keys.

Acceptance Criteria: AC-FRONTSCHEMA-2. Proposals above: both colon spellings, brainstorm markers.

Test Approach: extract every distinct marker from the `features/` of this repository, including `__done/`, and check that each one is in the table or declared body text. The extraction is the test.

---

### Feature: Composite status decomposition

Capability: `status` carries the word, the date, commit and branch go to their keys.

Acceptance Criteria: AC-FRONTSCHEMA-3 (partial composites and free text proposed above), AC-FRONTSCHEMA-5.

Test Approach: table of before and after strings, French and English series, with the partial and free-text forms.

---

### Feature: Edge-case sorts

Capability: the sort of a missing date, an unknown key, an out-of-set status and a structured value.

Acceptance Criteria: AC-FRONTSCHEMA-6, to be split in four.

Test Approach: one `check` run per case, with the expected report and exit code.

---

## 7. Critical Edge Cases

Listed in the Acceptance Criteria challenge, as proposals to storyman.

Décision (autonome): the unknown key is kept by every writer and reported by `check` as a warning; a `status` outside its set is reported as an error; a structured value is an error. Warning and error both name the file and the line.

Rationale: an unknown key is likely a newer schema or a hand addition that nothing should destroy; an invalid status breaks every reader.

---

## 8. Non-Functional Constraints

Décision (autonome): the grammar must read identically under CRLF and LF, and a key is never longer than one line. Dates are ISO `YYYY-MM-DD` in both languages. No secret or personal data is in any key.

Rationale: git diff of a migration must stay small; the schema is the only place that fixes dates.

---

## 9. External Dependencies

- YAML 1.2 core schema behavior of the Go library chosen by `frontmatter-parser`: the quoting rule is the answer to its type guessing.
- `roadmap.yaml` for the `module` id, `skills/storyman-method/SKILL.md` for the legacy statuses.

Décision (autonome): the schema takes no library position and names no Go type.

Rationale: the choice belongs to `frontmatter-parser`.

---

## 10. Major Risks

- A marker absent from the table (found: brainstorm markers, spellings without space) makes migrate drop or reject real documents. Mitigation: the extraction test of Axis 6.
- A free text in a status is lost on migration. Mitigation: OQ-FRONTSCHEMA-4.
- `dependsOn` and `sources` as comma strings break on a link containing a comma. Mitigation: the schema states the limit; a relative link with a comma is reported by `check`.
- Adoption: agents keep writing bold markers. Covered by `frontmatter-agents`.

Décision (autonome): accept the comma limit.

Rationale: relative links of this repository have none, and a list is excluded by the epic.

---

## 11. Boundaries

Zoom: the packages of the plugin. One format, no new dependency direction: `bulker`, hook `SessionStart` and the agents read the format; nothing in `frontmatter` reads them.

```
  Arrow = depends on, from client code to the API it uses.

  package `bulker`        hook `SessionStart`      skills and agents
  [modified: Go port]     [modified: Go port]      [modified]
        │                       │                       │
        │ library               │ library               │ CLI (check)
        ↓                       ↓                       ↓
     package `frontmatter` [new]
        │
        │ constrained by
        ↓
     reference `frontmatter.md` [new, not code]
```

### library API of package `frontmatter` — new

Client code: package `bulker`, hook `SessionStart`. Existing names in the epic: `Codec` (Parse, Stringify), `Meta`.

```ts
type Key   // the 14 keys, camelCase
type Meta  // some keys, strings only for now

interface Codec {
  // reads, tolerant, reports repairs
  parse()
  // writes keys in the schema's order, quotes the four text keys
  stringify()
}
```

### CLI API of package `frontmatter` — new

- `frontmatter check <target> [--json]`: reports, per file, the sorts of the Axis 7 decision (absent, invalid, unknown key warning, structured value). Exit codes stay those of the epic.

### Reference document — new

`skills/compound-routine/references/frontmatter.md`: matrix, grammar, marker table. `headers.md` points to it for the metadata markers.

Décision (autonome): the schema is one document and a small constraint on `Codec`; no other boundary.

Rationale: the story touches no code API.

---

## Next Steps

- `rb-compound:storyman update frontmatter-schema avec brainstorm`: fold the eight edge cases, the split of AC-FRONTSCHEMA-2 and AC-FRONTSCHEMA-6, the per-type matrix, the sketch fix of `Meta` and the table rows for brainstorm markers and the unspaced colon.
- Then `rb-compound:designman frontmatter-schema`, which writes the reference document and cites OQ-FRONTSCHEMA-6 and -7 once folded.
