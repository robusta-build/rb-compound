---
lastUpdate: '2026-12-08'
feature: lean-reading
infix: LEANREADING
---
# Brainstorm : Lecture ciblée et Boss qui ne refait pas

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

- AC-LEANREADING-1 (orders of magnitude, no probe, submit corrects nothing): testable by reading the prose of storyman and bsman. Sufficient for the rule, but "submit ne corrige aucun chiffre" lands in storyman submit (step 3 re-checks the doc bullets) and docman; the story lists neither as touched beyond storyman.
- AC-LEANREADING-2 (tddman: grep or line range, no whole-file `cat`): testable. Business language is thin, acceptable for a prose-only plugin story. A very small file is not addressed.
- AC-LEANREADING-3 (checkbot green and tddman done: boss reruns nothing, re-reads nothing): testable on a run transcript. It does not say what boss does when checkbot is red or absent from the report.
- AC-LEANREADING-4 (edge cases): lists three cases, all testable, but the "suite reste verte" check cannot be run on prose alone; it is the plugin's own test suite.

Business edge cases proposed to storyman:

- Given a story whose document already holds a precise figure, When storyman or bsman updates it, Then the figure stays untouched (covered by AC-4, keep).
- Given tddman's report with a green checkbot but no Review, When boss resumes, Then boss does not rerun the tests: it relaunches tddman (existing rule, boss.md step 5), it does not verify itself.
- Given a green checkbot, When the human asked "vérifie les tests" in the request, Then boss runs them (AC-4 covers it, keep).
- Given a code file of ten lines, When tddman needs it, Then reading it whole is allowed: the rule targets large files, not every file.
- Given a story whose figures come from an earlier measurement in the document, When bsman cites them, Then it quotes them as written and does not remeasure.

---

## 1. Product Role

Prose rules of four agents (boss, tddman, storyman, bsman). It is not a tool, a hook or a harness change.

**Décision (autonome):** rules written in the agent files, nothing enforced by code.

**Rationale:** the story states "aucune API touchée"; enforcement by hook would be another story.

---

## 2. Target Audience

Nicolas, running long epics where context cost is turns times context size. The agents are the readers of the change.

**Décision (autonome):** the audience is the plugin's own agents, judged by transcript size.

**Rationale:** the story's measure (`resolveur`) is a transcript measure.

---

## 3. Core Problem

**Problem:** about half of the context is whole-file `cat` and `sed`, a third is Compound documents read again, and boss pays for rechecking what checkbot and tddman have checked.

**Décision (autonome):** attack the three habits: whole-file reads, measuring probes, boss re-verification. Test output (0.8 %) is left alone.

**Rationale:** these are the three causes the story measured.

---

## 4. Unique Value Proposition

Fewer turns and a smaller context, with no change in the checks themselves: the verification happens once, by the agent that owns it.

**Décision (autonome):** boss trusts the checkbot report; it does not duplicate it.

**Rationale:** the simplest sound rule is single ownership of a check.

---

## 5. Functional Scope

In: the four agent files. Out: `resolveur`-specific levers (pmf launch, frozen theory docs), the test suite, the harness, any hook.

**Décision (autonome):** keep the story's scope; no reading hook.

**Rationale:** a hook that blocks `cat` is a boundary change with its own cost; prose first.

---

## 6. Core Features

### Feature: Targeted reading in tddman

**Capability:** tddman reads code and documents by grep or a line range.

**Acceptance Criteria:** AC-LEANREADING-2, AC-LEANREADING-4
- Proposed to storyman: Given a very small file, When tddman reads it, Then reading it whole is allowed.

**Test Approach:** review of `agents/tddman.md` for the rule; sample a run transcript for whole-file `cat`.

---

### Feature: Orders of magnitude in storyman and bsman

**Capability:** figures are written as orders of magnitude, no probe is run to measure, submit corrects no figure.

**Acceptance Criteria:** AC-LEANREADING-1, AC-LEANREADING-4
- Proposed to storyman: Given a precise figure already in a document, When an agent edits around it, Then the figure stays as written.

**Test Approach:** review of `agents/storyman.md` (update and submit) and `agents/bsman.md`; a run where a story cites a count and no `find | wc` follows.

---

### Feature: Boss does not redo

**Capability:** once checkbot is green and tddman has handed back, boss neither reruns tests, compares outputs, nor rereads the documents they verified.

**Acceptance Criteria:** AC-LEANREADING-3, AC-LEANREADING-4
- Proposed to storyman: Given a red or missing checkbot in the report, When boss resumes, Then the existing retry and BLOCKED rule applies; the new rule covers the green case only.
- Proposed to storyman: Given an explicit human request to verify, When boss resumes, Then it verifies.

**Test Approach:** review of the §Sub-agent contract and step 5 of `agents/boss.md`; run transcript with no test command issued by boss after a green checkbot.

---

## 7. Critical Edge Cases

See the proposals above: small files, precise figures kept, human-requested verification, red or missing checkbot, tddman green with no Review.

**Décision (autonome):** the rules are default behaviours with two explicit exceptions: a figure already in a document, a human request.

**Rationale:** those are the two AC-4 cases; the rest follows the existing retry rules.

---

## 8. Non-Functional Constraints

No security, compliance or performance constraint of its own. The gain is measured in tokens; the cost is a risk of unverified work (axis 10).

**Décision (autonome):** no new mechanism; the plugin's own test suite stays unchanged and green.

**Rationale:** AC-4 forbids modifying tests.

---

## 9. External Dependencies

None. Order dependency inside the epic: lean-epic first, both stories edit `agents/boss.md`, never in parallel (epic decision of 2026-12-08).

**Décision (autonome):** edit boss.md after lean-epic is committed, on its resulting text.

**Rationale:** avoids a merge of two prose edits on the same file.

---

## 10. Major Risks

- Boss trusts a green checkbot that is wrong: mitigated by reviewbot and tddman's Review staying in the commit condition (boss.md step 5).
- Prose rule ignored by the model: measured by transcript sampling after delivery (agent action, in Next Steps).
- "Order of magnitude" read as license to be vague where a precise figure is needed: kept to figures that no document owns yet.

**Décision (autonome):** accept the first risk as is; boss reads the report, not the code.

**Rationale:** the checks already have an owner; duplicating them is the cost being removed.

---

## 11. Boundaries

No API crossed or created: prose files of the plugin (`agents/boss.md`, `agents/tddman.md`, `agents/storyman.md`, `agents/bsman.md`). Nothing to draw; consistent with the story's Boundaries section.

**Décision (autonome):** no block.

**Rationale:** no app, module or package API changes.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update lean-reading avec brainstorm`: fold the edge cases above (small file, red or missing checkbot, human-requested verification).
- After lean-epic is committed: `rbc:designman` on lean-reading.
- After delivery: sample a run transcript for whole-file reads and boss test commands.
