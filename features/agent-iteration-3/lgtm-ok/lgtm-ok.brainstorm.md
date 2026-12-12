---
feature: lgtm-ok
infix: OKANSWER
---
# Brainstorm : `ok` vaut `lgtm` comme valeur d'Answer

Participants: bsman (autonomous)
Source: [lgtm-ok.story.md](lgtm-ok.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-OKANSWER-1: testable (an entry answered `ok` is carried like `lgtm`), business language. Sufficient for the sunny day. Verdict: keep.
- AC-OKANSWER-2: testable, and the symmetry with `lgtm` plus text is the right call. Verdict: keep.
- AC-OKANSWER-3: testable by a grep of the skills and agents: the rule is stated once in `open-question` §Rules. The wording "n'est définie qu'une fois" is checkable, but the README already says `lgtm` or `ok` (line 91) and states the human's value: it is a mention to point back to §Rules, and the story's documentation plan lists the README as unchanged. Verdict: keep, with the README mention proposed to storyman below.
- AC-OKANSWER-4: testable by reading §Words (no `ok` line). Verdict: keep.
- AC-OKANSWER-5: testable, dense (case, spaces, final punctuation, agent signature, legacy `Note: lgtm`). It names `ok.` and `ok !` but not `ok ?` or `ok,` followed by nothing. Verdict: keep, see proposals.

Business edge cases proposed to storyman:

- Proposed to storyman: Given an entry whose Answer is `ok ?`, When the entry is resolved, Then it is free text, not an acceptance (a question is not a yes); the entry stays pending if the body cannot absorb it.
- Proposed to storyman: Given an entry whose Answer is `ok` and whose Proposition contradicts an AC of the story, When the entry is resolved, Then the entry stays and the report names it, exactly as for `lgtm`.
- Proposed to storyman: Given an Answer `ok` written by boss or an agent in a signature position (`ok (boss atw)`), When the document is read, Then it is not a valid signature: agents sign `lgtm (<agent>)` only (already in AC-OKANSWER-5, make the reading explicit: such a line is free text).
- Proposed to storyman: Given an answer typed `okay`, `oui` or `yes`, When the entry is resolved, Then it is free text: only `ok` is the alias.
- Proposed to storyman: Given the README line 91 (`lgtm` or `ok` takes the Proposition as written), When §Rules becomes the single definition, Then the README mention points to §Rules or stays as a user-facing summary; storyman decides and updates the documentation plan.

---

## 1. Product Role

**Problem:** the human answers an entry in two letters instead of a jargon word.

**Decision (autonomous):** `ok` is a second spelling of an Answer value, nothing else. It is not a routine word, not a command, not a slang term.

**Rationale:** AC-OKANSWER-4 already draws that line; widening it would change the meaning of "ok" in conversation.

---

## 2. Target Audience

**Problem:** one persona, Nicolas, answering entries in an editor or from a tool that writes the `Answer:` line; agents read the result.

**Decision (autonomous):** the human is the only writer of `ok`; agents never write it.

**Rationale:** signatures keep a single shape (`lgtm (<agent>)`), which keeps them greppable.

---

## 3. Core Problem

**Problem:** `lgtm` is jargon to remember; `ok` is what a human types naturally.

**Decision (autonomous):** accept `ok` where `lgtm` is read as a human value.

**Rationale:** the smallest change that removes the friction.

---

## 4. Unique Value Proposition

**Options considered:**
- A tool that expands `ok` into `lgtm` on write: needs code, and the document would still hold `ok` when typed by hand.
- Prose rule: `ok` is read as `lgtm`, no code.

**Decision (autonomous):** prose rule.

**Rationale:** `bulker resolve` copies the Answer verbatim and no Go code interprets `lgtm`; the readers are the agents.

---

## 5. Functional Scope

In: the Answer rule in `open-question` §Rules, its three copies (`open-question` SKILL line 69, `ubiquitous-language.md`, `compound-routine/SKILL.md` §Words), a pointer in any mention that defines the human's value.

Out: Go code, tests and testdata (they use `lgtm`), agent signatures, §Words, conversation semantics of "ok".

**Decision (autonomous):** the scope is the story's documentation plan, plus the README line 91 check.

**Rationale:** the README is the one place outside the plan that already names `ok`.

---

## 6. Core Features

### Feature: `ok` is an accepted Answer value

**Capability:** an Answer `ok` is carried like `lgtm`: Proposition accepted as written, entry deleted at resolve.

**Acceptance Criteria:** AC-OKANSWER-1, AC-OKANSWER-2
- Proposed to storyman: Given an Answer `ok ?`, When resolved, Then free text.
- Proposed to storyman: Given `ok` on an entry whose Proposition contradicts an AC, When resolved, Then the entry stays, as for `lgtm`.

**Test Approach:** replay of the resolve of a document holding entries answered `ok`, `ok mais …`, `lgtm`; same result expected between `ok` and `lgtm`. The harness replay tests (`go/internal/harness`) are the natural place if an agent replay exists; otherwise a review of the prose by grep.

---

### Feature: single definition of the rule

**Capability:** the rule lives once, in `open-question` §Rules; the other mentions point to it.

**Acceptance Criteria:** AC-OKANSWER-3
- Proposed to storyman: Given the README line 91, When the rule is moved, Then the README is listed in the documentation plan.

**Test Approach:** grep of `lgtm` and `ok` across `skills`, `agents`, `README.md`: each human-value definition is in §Rules or points to it; each remaining `lgtm` is a signature.

---

### Feature: tolerant reading of the value

**Capability:** `OK`, `Ok`, `ok`, surrounding spaces, final `.` or `!` all read as `ok`.

**Acceptance Criteria:** AC-OKANSWER-5
- Proposed to storyman: Given `ok ?`, Then free text.

**Test Approach:** a table of spellings replayed by hand in the rule's examples; the rule states them in one sentence.

---

### Feature: unchanged conversation and signatures

**Capability:** "ok" in conversation and §Words stay as they are; agent signatures stay `lgtm (<agent>)`.

**Acceptance Criteria:** AC-OKANSWER-4, AC-OKANSWER-5
- Proposed to storyman: Given a signature `ok (<agent>)`, Then free text.

**Test Approach:** grep: no `ok` line in §Words, no `ok (` in agents.

---

## 7. Critical Edge Cases

Business edge cases the AC miss: see the proposals in the Acceptance Criteria challenge (`ok ?`, `ok` against an AC, `ok (<agent>)`, `okay`/`oui`/`yes`, the README mention).

**Decision (autonomous):** these are proposed to storyman, not decided here.

**Rationale:** the story owns its AC.

---

## 8. Non-Functional Constraints

Nothing runs: no security, cost, or performance concern. The only constraint is that old documents keep their meaning: `Note: lgtm` stays an empty Answer, existing `lgtm` Answers stay valid.

**Decision (autonomous):** no migration, no sweep.

**Rationale:** the change only adds a spelling.

---

## 9. External Dependencies

The Robusta Relay tool that writes `lgtm` or free text into an `Answer:` line lives outside the repo; it keeps writing `lgtm` and is not touched.

**Decision (autonomous):** no change on the Relay side.

**Rationale:** `ok` is typed by the human, tools keep their shape.

---

## 10. Major Risks

- An agent reads `ok` in an Answer as free text because one skill kept the old wording: mitigated by the grep of AC-OKANSWER-3.
- A reader generalises `ok` to conversation: mitigated by AC-OKANSWER-4 and the absence of `ok` in §Words.
- A legitimate free-text answer starting with `ok` read as an acceptance: AC-OKANSWER-2 covers `ok` followed by text.

**Decision (autonomous):** no further mitigation.

**Rationale:** the risks are prose-level and cheap to fix.

---

## 11. Boundaries

No API touched: prose of skills and agents, no Go code changes. No figure, no definition.

**Decision (autonomous):** no boundary block.

**Rationale:** the story says the same and the code confirms it: `bulker resolve` copies the Answer verbatim and the only `lgtm` in non-test Go code is a comment in `go/internal/bulker/section.go`.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update lgtm-ok with brainstorm`: take up the five edge-case proposals, add the README line 91 to the documentation plan, resolve OQ-OKANSWER-1.
- Then designman: prose changes only, one pass over `skills` and `agents`.
