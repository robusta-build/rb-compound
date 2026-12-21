# Brainstorm : decision-register

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** DECISIONREG
**Source :** features/harness/__done/decision-register/decision-register.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-DECISIONREG-1: testable (one line, five readable fields). Insufficient on one point: the confidence field of the story's line format is not named by the AC, so nothing says it is required nor closed. Proposal 1.
- AC-DECISIONREG-2: testable and closed (three values, anything else invalid). Weak on the meaning: the AC names the levels but not what separates `reversible-in-story` from `reversible-in-epic`, so the Boss's pick is a judgement nothing checks. Not an AC defect: the definitions go in the reference file (OQ-DECISIONREG-6).
- AC-DECISIONREG-3: testable only as prompt behaviour (no code refuses a line the Boss never writes). Sufficient given the stop-list; it assumes every `touches-outside` maps to one of the seven reasons. Proposal 2.
- AC-DECISIONREG-4: testable (a fixture file, the fields, the line number of a bad line). Gap on the border: nothing says how a line is known to be "of the new format", so a new-format line damaged enough to lose its marker would be read as legacy and never flagged. Taken in OQ-DECISIONREG-5.
- AC-DECISIONREG-5: testable (a legacy fixture, nothing reported). Sufficient. The legacy lines of the harness epic already carry a prose `Cost if wrong: reversible in the story`; they stay legacy, the hyphenated `Cost-if-wrong:` of the new format tells them apart.
- AC-DECISIONREG-6: testable, one fixture per case. Complete on its four cases, short on the cases below.

Business edge cases proposed to storyman:

1. Given a ruling with a missing or unknown confidence, When the script reads the line, Then the line is invalid, as for an unknown cost.
2. Given a decision the Boss judges `touches-outside`, When it looks for a stop reason, Then a reason of the list always applies (the level means exactly that); when none applies, the cost was over-rated and the Boss re-rates it, it does not stop on an eighth reason.
3. Given a Boss resumed after an interruption, When it sorts an entry whose key already has a `D<n>` line, Then no second line is written: one line per key.
4. Given two `D<n>` lines with the same number (two worktrees merged), When the script reads the file, Then the duplicate is reported with both line numbers; a gap in the numbering is not an error.
5. Given a user who overrides a Boss decision after the run, When the register is reread, Then the line stays as written (the register is history); the new choice is another line, with its own number.
6. Given a Boss decision with no Open Question behind it (like D1 of the harness epic, the branch choice), When the Boss logs it, Then it is covered by the format, with no key (OQ-DECISIONREG-4).

---

## 1. Product Role

**Problem:** the register must say what a wrong decision costs, in a form a script and a reviewer read without judging.

**Decision (autonomous):** it is the extension of the existing `D<n>` line, not a second register. It is a reading aid for the merge, not a control: it blocks nothing by itself.

**Rationale:** OQ-HARNESS-12 retains one file per epic; the control is `merge-gate`, out of this story.

---

## 2. Target Audience

**Problem:** who reads the line.

**Decision (autonomous):** two readers: Nicolas before a merge, who needs the cost first; `merge-gate` (B11), which needs a regex. The Boss is the only writer.

**Rationale:** the format has to serve a glance and a program with the same text.

---

## 3. Core Problem

**Problem:** the current line records the option and a confidence, never the stake. An agent under-rates the cost of its choices, and a reader cannot find the expensive ones.

**Decision (autonomous):** impose the cost as a closed value, next to the confidence (doubt of the Boss), not instead of it.

**Rationale:** confidence measures the Boss's doubt, cost measures the stake; the two cross (a sure decision can be dear).

---

## 4. Unique Value Proposition

**Problem:** why a three-field line and not a free paragraph (Superpowers "rulings" are free text).

**Options considered:**
- Free text with a cost sentence — nothing to check, the cost drifts toward "low".
- Closed three-level cost, one regex — checkable, at the price of a coarse scale.

**Decision (autonomous):** the closed three-level cost.

**Rationale:** a coarse scale a script can check beats a fine one nobody checks.

---

## 5. Functional Scope

**In:** the line format and its regex; the three levels and their definitions; the Boss writing one line per RLOQ decided in atw; the refusal of `touches-outside` as a decision; the reading script that reports malformed lines; legacy lines left alone.

**Out:** the merge control (`merge-gate`), the seven stop reasons (`stop-list`), any migration of legacy lines, the cancellation of a decision.

**Decision (autonomous):** the scope above, and the reading script is one function of the future `harness` package, not a command (the commands come with B6).

**Rationale:** the story keeps the format and its test; a command adds a boundary no consumer calls yet.

---

## 6. Core Features

### Feature: The ruling line

**Capability:** one `D<n>` line per decided RLOQ, with what is decided, why (set-aside options inside), the cost if wrong, the confidence.

**Acceptance Criteria:** AC-DECISIONREG-1, AC-DECISIONREG-2 (from the story)
- Proposed to storyman: proposal 1, proposal 3 above.

**Test Approach:** prompt side, a replay on the transcripts of harness-baseline (does the Boss write the line and a coherent cost); code side, the documented example line of the reference file compared to the regex.

---

### Feature: The closed cost scale

**Capability:** three levels, each defined by its blast radius, with no free field.

**Acceptance Criteria:** AC-DECISIONREG-2, AC-DECISIONREG-3 (from the story)
- Proposed to storyman: proposal 2 above.

**Test Approach:** unit tests on the reader (one fixture per value, one per invalid value); the choice of the level is a judgement, reviewed on a sample of the first runs.

---

### Feature: The reading script

**Capability:** a single regex over the epic's file: fields of each new-format line, line number of each malformed one, legacy lines untouched, duplicate numbers reported.

**Acceptance Criteria:** AC-DECISIONREG-4, AC-DECISIONREG-5, AC-DECISIONREG-6 (from the story)
- Proposed to storyman: proposals 4 and 5 above.

**Test Approach:** table tests over fixture files: valid, each malformed shape, empty why, em dash and labels inside the text, hand-written `touches-outside`, legacy lines of the real harness and frontmatter registers.

---

## 7. Critical Edge Cases

The six proposals of the challenge section. The one that shapes the format: a text field must not shift the others. Labels delimit the fields, not the em dash, and the line is anchored at its end on the closed cost and confidence values, so a `Why:` that contains `Cost-if-wrong:` still reads right.

**Decision (autonomous):** the anchoring above, left to designman as a constraint on the regex.

**Rationale:** it satisfies AC-DECISIONREG-6 without escaping characters, which the Boss would forget.

---

## 8. Non-Functional Constraints

- Language: the reader is in Go like every program of the harness (epic decision of 2026-11-28); no dependency beyond the standard library.
- One line per decision: no multi-line value, so that one regex and one line number are enough.
- The file stays Markdown, readable in an editor with soft wrap; labels and levels stay in English.

**Decision (autonomous):** as listed.

**Rationale:** the register extends the current file without a language or format migration.

---

## 9. External Dependencies

- harness-baseline (B1): measures the real decisions before the format is fixed; delivered in the same epic.
- stop-list (B2): the reason number of AC-DECISIONREG-3; design can start without it, code waits.
- merge-gate (B11): reads the format later, nothing to wait for.

**Decision (autonomous):** no new dependency; the Go module `go/` of the plugin hosts the reader.

**Rationale:** the other programs of the harness live there already.

---

## 10. Major Risks

- Cost under-rated by the agent: the main risk the story names. The closed scale narrows it, nothing removes it. Mitigation, outside this story: Nicolas rereads the register at the start (plan, action 2), `merge-gate` reads the dear lines.
- Format drift: the prompt, the reference file and the regex diverge. Mitigation: the test that compares the documented example with the regex.
- Duplicate numbers when two worktrees write the file: reported by the script, not prevented.
- Two formats in one file: readers must ignore the legacy lines. Accepted, a migration costs more than it brings.

**Decision (autonomous):** accept the risks above, with these mitigations only.

**Rationale:** each stronger remedy (a lock on the file, a migration) is a separate story.

---

## 11. Boundaries

Real names found: skill `boss-method` (`skills/boss-method/SKILL.md` §Sorting Open Questions, `references/`), Go module in `go/` with packages in `go/internal/` (`bulker`, `frontmatter`, `hook`...). No `harness` package exists yet: stop-list creates it. Its location (`go/internal/harness` against a `harness/` at the root, OQ-HARNESS-13) is fixed by designman.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched. No loop.

  skill `boss-method`                    package `harness`
  [modified: reference file, §Sorting]   [new: reader]  (merge-gate later)
      │                                        │
      │ file format (writes)                   │ library (reads)
      ↓                                        ↓
              `decisions-and-questions.md` of the epic
```

### file format API of skill `boss-method` — modified

Client code: the Boss (writes), the reviewer (reads).

One line per decision, labels `decided`, `Why`, `Cost-if-wrong`, `Confidence`, after `D<n> — atw <key> — <file>`. Levels: `reversible-in-story`, `reversible-in-epic`, `touches-outside`. The exact line is the story's; designman fixes it.

### library API of package `harness` — new

Client code: `merge-gate` (B11), later.

```ts
type Cost, Ruling, Problem

interface RegisterReader {
  /** the rulings of the new format, legacy lines skipped */
  read(file): Ruling[]
  /** line number and cause of each malformed or duplicated line */
  check(file): Problem[]
}
```

Direction: the Boss and the package depend on the file, nothing depends on the Boss; `harness` never calls `boss-method`.

**Decision (autonomous):** two blocks, the file format first.

**Rationale:** the format is the real contract; the reader is one client of it.

---

## Open Questions & Gaps


---

## Next Steps

- `rb-compound:storyman update decision-register with brainstorm`: fold proposals 1 to 6 as AC or edge cases of AC-DECISIONREG-1, 3, 4, 6, then the entries once answered.
- `rb-compound:designman` after the story: fix the regex (anchoring of the tail), the package location, the names of the sketch blocks.
- After delivery: replay the baseline transcripts to check the costs the Boss picks.
