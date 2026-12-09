---
lastUpdate: '2026-12-09'
feature: answer-resolve
infix: ANSWERRESOLVE
---
# Brainstorm : Answer et resolve, un seul verbe

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Source: `answer-resolve.story.md`, 7 AC.

- AC-ANSWERRESOLVE-1: testable by grep (zero `Resolution`) plus the Go tests. Contradiction with AC-ANSWERRESOLVE-7, which replays a document carrying `Resolution:`: the fixture must keep the word. See Gap-ANSWERRESOLVE-1 and OQ-ANSWERRESOLVE-2.
- AC-ANSWERRESOLVE-2: testable by grep on `fold`, `integrator`, « entrées résolues ». Business language, sufficient. Risk of false positives: `fold` inside unrelated words (`unfold`, code folding); the grep must be on the whole word.
- AC-ANSWERRESOLVE-3: testable (Go tests of the bulker). Sufficient: verbatim copy, bulk rebuilt, document wins.
- AC-ANSWERRESOLVE-4: testable only by replaying an agent on a fixture; prose behaviour, so checked by reading the agent files and one manual run. Sufficient.
- AC-ANSWERRESOLVE-5: dense (five behaviours in one sentence): epic and stories scope, answered, empty, RLOQ outside atw, bulk or in-place source, report. Testable but hard to read; proposed to storyman to split it in two, scope and sources on one side, empty-question handling on the other.
- AC-ANSWERRESOLVE-6: testable by grep on the five old forms. Sufficient.
- AC-ANSWERRESOLVE-7: lists cases but mixes five checks; sufficient once each is a Given/When/Then of its own.

Business edge cases proposed to storyman:

- Given an epic whose bulk holds an Answer and whose story holds a different filled `Answer:`, When `boss resolve <epic>` runs, Then the story's Answer wins (AC-ANSWERRESOLVE-3 covers `bulkman resolve`, not the boss path).
- Given an answered entry the target document cannot absorb (the Answer contradicts the body), When `storyman resolve` runs, Then the entry stays and the report names it, nothing is deleted.
- Given an entry answered with free text that redirects the task instead of answering, When `resolve` runs, Then nothing is written into the body (same rule as the psh mode of the user's CLAUDE.md).
- Given a pending document still carrying `- Resolution:` (a story already in the repo), When the bulker gathers it, Then the line is an unknown field, not an Answer, and the report says the entry has no `Answer:` line.
- Given an epic without a bulk and without answered stories, When `boss resolve <epic>` runs, Then only the epic's own entries are resolved and the report says so (already in AC-ANSWERRESOLVE-7, kept).
- Given a `decide` entry signed `Answer: lgtm (bsman)`, When `boss resolve` runs outside atw, Then it is resolved like a human answer (AC-ANSWERRESOLVE-7, kept).

---

## 1. Product Role

Problem: `Resolution` names both the answer and the act of integrating it; three verbs (`resolve`, `fold`, `update`) cover the same idea.

Décision (autonome): rename the line to `Answer:`, give `resolve` one definition (carry each answered entry to where it goes, then remove it), and name the agents as they are. It is a vocabulary and format story, not a new capability.

Rationale: one word per concept lets Nicolas stop chaining `bulkman resolve` then `boss update`.

---

## 2. Target Audience

Nicolas, running Compound by hand or in atw through boss. The plugin's agents read the new words.

Décision (autonome): no other persona; no compatibility for projects using the old format (version 0.1).

Rationale: the story states it.

---

## 3. Core Problem

Problem: a double meaning and three verbs make the cycle of an entry unreadable and cost an extra command per epic.

Décision (autonome): the three-state cycle pending, answered, resolved, defined once in `skills/open-question/SKILL.md` and cited elsewhere.

Rationale: a single definition site avoids the drift the story is fixing.

---

## 4. Unique Value Proposition

Décision (autonome): `boss resolve <epic>` as the single command that turns a questioned epic into integrated documents.

Rationale: it replaces `bulkman resolve` + `boss update`; alternative considered, keeping both as steps, rejected as the current pain.

---

## 5. Functional Scope

In: the rename in agents, skills, references, README, Go package `bulker`, harness tests; the `resolve` modes of five agents; the removal of the old forms; `Answer` in the ubiquitous language.

Out: `bulkman <epic>` (gather), `submit`, `done`, `prepare`, `fixman reopen`; migration of the documents under `features/`; new bulker features.

Décision (autonome): documents under `features/` keep their history and are outside the « nulle part » of AC-ANSWERRESOLVE-1. See OQ-ANSWERRESOLVE-2.

Rationale: rewriting old documents is a large diff without value in 0.1.

---

## 6. Core Features

### Feature: Answer line

Capability: the entry grammar reads and writes `Answer:`; `Resolution:` becomes an unknown field.

Acceptance Criteria: AC-ANSWERRESOLVE-1, AC-ANSWERRESOLVE-7 (verdicts above)
- Proposed to storyman: Given a document with `- Resolution: oui`, When the bulker gathers it, Then the entry counts as pending.

Test Approach: the Go tests of `bulker` rewritten on `Answer:`, plus one test that `Resolution:` is not an answer; grep over the plugin.

---

### Feature: bulkman resolve (mechanical)

Capability: bulk Answers go back to their source entries verbatim.

Acceptance Criteria: AC-ANSWERRESOLVE-3

Test Approach: existing Go behaviour tests, field name changed.

---

### Feature: storyman, designman, epicman resolve (judgement)

Capability: rewrite answered entries into the body, delete them, keep pending ones.

Acceptance Criteria: AC-ANSWERRESOLVE-4, AC-ANSWERRESOLVE-6
- Proposed to storyman: the contradicting-Answer case above.

Test Approach: review of the agent prose plus a manual replay on a fixture epic.

---

### Feature: boss resolve

Capability: resolve the questions of an epic and its stories, or of one story; answer empty ones except a blank RLOQ outside atw.

Acceptance Criteria: AC-ANSWERRESOLVE-5 (split proposed)
- Proposed to storyman: the bulk-versus-story-Answer case above.

Test Approach: manual replay on an epic with and without a bulk; the report names its Answer source.

---

## 7. Critical Edge Cases

See the proposals under « Acceptance Criteria challenge »: a document written in the old format, a contradicting Answer, a redirecting free text, a story answered while the bulk differs.

Décision (autonome): the old-format document is not read as an answer and the report says so.

Rationale: silent loss of a human's answer typed on `Resolution:` is the worst failure here.

---

## 8. Non-Functional Constraints

None of security or cost. The Go tests of `bulker` and the harness stay green (AC-ANSWERRESOLVE-7). Parsing stays byte for byte on rendering.

Décision (autonome): no new dependency.

Rationale: a label rename in a regex.

---

## 9. External Dependencies

None.

---

## 10. Major Risks

- Partial rename: a `Resolution` left in a skill makes an agent write the old line. Mitigation: grep as the final check, scoped per AC-ANSWERRESOLVE-1.
- Agents of a user's other project still on the old plugin version write `Resolution:`. Accepted by the story (0.1).
- `boss resolve` gets heavy on a big epic (answers empty questions and integrates); it reads by grep per the lean-reading story.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  engineer = external 'Nicolas'
  bulkman = external 'agent bulkman'
  boss = external 'agent boss'
  bulker = module {
    #modified
    description 'answer-resolve'
  }
  bulkman -> bulker 'CLI'
  boss -> bulker 'CLI'
}
```

- CLI API of module `bulker` — modified

```
rbc bulker resolve <epic>   exit codes and stdout unchanged in shape
reads and writes the entry field line `Answer:` (was `Resolution:`)
```

Client code: agents `bulkman`, `boss`. The agents' `resolve` verbs are prose, with no API. The report line of the bulker that names `Resolution` changes wording: see Gap-ANSWERRESOLVE-1.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rbc:storyman update answer-resolve with brainstorm`: take the AC challenge (split AC-ANSWERRESOLVE-5 and -7, add the edge cases), correct the Boundaries line on the output.
- `rbc:designman answer-resolve` once Gap-ANSWERRESOLVE-1 is answered.
