# Brainstorm : stop-list

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** STOPLIST
**Source :** features/harness/__done/stop-list/stop-list.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

- AC-STOPLIST-1: testable (read one file, count seven numbered lines). Sufficient. The file must also say which mode it governs (ATW only), see the proposals.
- AC-STOPLIST-2: testable by reading `skills/boss-method/SKILL.md`: no motif wording copied. Weak on one point: "ne reproduit aucun motif" is a judgement; the checkable form is that the ATW path cites `stop-list.md` and carries none of the seven labels.
- AC-STOPLIST-3: testable, the richest AC. Sufficient for a motif added, removed or renumbered. Does not cover a label changed on one side, which is intended: the constants carry numbers only.
- AC-STOPLIST-4: testable, but the story's API (`IsValid`) takes a number, so "un texte, vide" cannot reach it. Either the AC is narrowed to numbers or the package reads a text (OQ-STOPLIST-4).
- AC-STOPLIST-5: testable by reading the file, provided the file has a section for the non-stops with the three cases named. Sufficient.
- AC-STOPLIST-6: testable case by case. One contradiction with the epic on the release to main (Gap-STOPLIST-3). The dependency line citing OQ-HARNESS-6 and OQ-HARNESS-7 as open is stale: the epic folded both on 2026-11-28 (decisions of the epic), an agent action for storyman.

Business edge cases proposed to storyman:

- Proposed to storyman: Given the Boss in rloq mode (not ATW), When it reads the stop list, Then the file says the seven motifs govern ATW only and rloq keeps its own list.
- Proposed to storyman: Given a situation that fits two motifs (an irreversible migration that also needs a secret), When the Boss names its motif, Then it names exactly one number, the smallest that applies (the hook of B7 reads one number).
- Proposed to storyman: Given tests red after two retries or an agent BLOCKED in ATW, When the Fixman loop still has attempts, Then the list says it is not a stop; When the attempts are used up, Then the motif is 7.
- Proposed to storyman: Given a motif that applies to one story of a batch, When the Boss stops, Then the list says the whole run stops and reports the number and the story (OQ-STOPLIST-5).
- Proposed to storyman: Given a request with `until <step>` reached or the lock between batches closed, When the Boss ends its run, Then the list says it is an end of the run, not a motif (already in the context, not yet an AC).

---

## 1. Product Role

**Problem:** the stops of the Boss are scattered; "ask the human" outweighs ATW.

**Decision (autonomous):** the feature is a reference sheet plus a number set. It is not a stop mechanism: the hook (B7) and the state file (B6) enforce, this story only names.

**Rationale:** one place for the seven motifs, readable by the Boss and checkable by code, nothing more.

---

## 2. Target Audience

**Decision (autonomous):** two readers. The Boss in ATW (reads the sheet, judges the case) and the Go hook of B7 (validates a number). Nicolas reads the Boss's stop reports.

**Rationale:** the judgement stays with the Boss, the exactness with the code, as the epic states.

---

## 3. Core Problem

**Problem:** a Boss that is unsure asks the human, because the old stop list and the "ask" reflex outweigh ATW. Without one closed list, a stop hook has nothing to validate.

**Decision (autonomous):** write the list once, in a form a human reads and a program checks.

**Rationale:** both consumers need the same seven numbers.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: list in prose only, hook parses labels — fragile, labels are free text.
- Option B: list file plus constants plus a comparing test — three artefacts, drift is caught.

**Decision (autonomous):** option B, as the story says.

**Rationale:** a number is the only stable key, and the test makes a one-sided change fail with the number.

---

## 5. Functional Scope

**Decision (autonomous):**
- In: `skills/boss-method/references/stop-list.md` (seven numbered lines, a "not a stop" section, an ATW-only statement); the ATW path of `SKILL.md` cites it; Go constants and `IsValid`; the comparing test.
- Out: decision register, ATW instructions, state file, hook, any command the Boss runs. Out also: rewriting the rloq list.

**Rationale:** the epic assigns those to other stories.

---

## 6. Core Features

### Feature: the stop list file

**Capability:** seven motifs, number, label, example; a section naming what is not a stop (RLOQ, in-scope bug, "should I continue", red tests and BLOCKED before the Fixman budget, the end of the request, the lock).

**Acceptance Criteria:** AC-STOPLIST-1, AC-STOPLIST-5, AC-STOPLIST-6 (from the story)
- Proposed to storyman: the ATW-only statement, one number per stop, whole-run stop (see the challenge above).

**Test Approach:** the comparing test for numbers; review by reading for the "not a stop" cases (judgement, no automated test).

---

### Feature: the single place in SKILL.md

**Capability:** the ATW path cites the file and copies no motif; the old "Stops" list of §Pipeline Overview keeps only what is not a motif (end of request, lock) in ATW.

**Acceptance Criteria:** AC-STOPLIST-2 (from the story), weak as written.

**Test Approach:** a grep for the seven labels in `SKILL.md`, run by hand or as a test of the same package.

---

### Feature: the constants and the comparing test

**Capability:** numbers 1 to 7 as constants, `IsValid`, a test that extracts `^N\. ` lines from the file and compares.

**Acceptance Criteria:** AC-STOPLIST-3, AC-STOPLIST-4 (from the story)

**Test Approach:** Go unit tests: nominal, one motif added to the file only, removed, renumbered, a constant added only; out of range 0 and 8; a gap in the file numbering (1, 2, 4).

---

## 7. Critical Edge Cases

Listed in the challenge section. The sharpest: the release to main (Gap-STOPLIST-3) and a stop that fits two motifs.

**Decision (autonomous):** none is added to the scope beyond those proposals.

**Rationale:** storyman owns the AC.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** the test is a UT, no network, reads one repository file. The sheet is written in English like the rest of the plugin (headers.md: the plugin is English); no UL term added.

**Rationale:** cheap, deterministic, same convention as the other references of `boss-method`.

---

## 9. External Dependencies

**Decision (autonomous):** none. Dependency on harness-baseline (B1) is a measurement that may adjust an example or a label, never the count.

**Rationale:** per the story.

---

## 10. Major Risks

- Drift between the file and the constants: covered by the test.
- The Boss ignores the sheet and asks anyway: not testable here, measured by the baseline and by B7's hook.
- Judgement fuzz between motif 3 and motif 1 (side effects): mitigated by one number per stop, smallest first.

**Decision (autonomous):** accept the judgement risk, it is the Boss's by design.

**Rationale:** the epic keeps judgement with agents.

---

## 11. Boundaries

The story's packages are `harness` and the skill `boss-method`. In the code, Go lives in module `go` (`/go/go.mod`, packages under `go/internal/`, e.g. `bulker`, `hook`, `frontmatter`); no `harness` package exists yet. The new package is `go/internal/harness`.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched by this story. No loop.

  package `harness` in module `go` [new]
      │
      │ library (the test reads stop-list.md)
      ↓
  skill `boss-method` [modified: stop-list.md, SKILL.md ATW path]
```

### library API of skill `boss-method` — modified

Client code: the Boss, and the test of `harness`.

```
1. <label> — <example>
…
7. <label> — <example>
```

### library API of package `harness` in module `go` — new

Client code: the test; later the hook (B7) and the state file (B6).

```ts
type StopMotive

interface StopMotives {
  /** false outside 1..7 */
  isValid(motive: StopMotive): boolean;
  /** refuses text, empty, out of range */
  parse(text: string): StopMotive;
}
```

---

## Next Steps

- `rb-compound:storyman update stop-list with brainstorm`: fold the proposals above, the stale Dep 2 (OQ-HARNESS-6 and OQ-HARNESS-7 are folded in the epic), the package path `go/internal/harness`, and the answers.
- designman: fix the file name in the package, the regex of the test, the grep of AC-STOPLIST-2, and the edit of the "Stops" list in §Pipeline Overview of `SKILL.md`.
