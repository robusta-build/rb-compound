---
infix: RELEVANTOQ
---
# Brainstorm: relevant-oq

Date: 2026-10-10
Participants: bsman (autonomous)
Source: `relevant-oq.story.md`, read with `relevant-oq.analysis.md` and `../../open-question.epic.md`

The keys of this brainstorm start at 3, so they never read like OQ-RELEVANTOQ-1 and 2 of the story, cited here by key and assumed at their Proposition. The brainstorm applies the story's own sort to its doubts: one entry, the rest asserted.

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

- AC-RELEVANTOQ-1: testable by replaying its five examples, business language. Insufficient on two points. A contradiction between two documents, or between a document and the code, is not listed, and the story's order (verifiable first) lets an agent settle it silently in favour of the code. And the Proposition of an asked entry is unconstrained: the corpus shows conservative Propositions corrected toward the modern tool (Prettier, ESLint).
- AC-RELEVANTOQ-2: testable, sufficient with the exceptions of AC-7. Its Then speaks of a tool only; a config number is asserted the same way, value and motive.
- AC-RELEVANTOQ-3: testable. Same hole as AC-1: a verification that finds two answers is a contradiction, not a fact.
- AC-RELEVANTOQ-4: testable once "nothing requires" has sources. Decided here: the story's tooling sources (project manifests and CLAUDE.md, global CLAUDE.md) plus the registry, the README and the upstream documents. The UL part already holds at HEAD: docman is the only agent that proposes a UL term, after ship (`agents/docman.md` §UL and BR proposals, commit `9fa16a6`), so a writer proposes none.
- AC-RELEVANTOQ-5: four rules are mechanical (ends with "?", about 150 characters, no key, no `file:line`); one decision, options by consequence and vocabulary need a reader. Decided: it applies to Gaps too. A Gap head line names what is missing and ends with the decision expected; a Gap with no decision for Nicolas is an agent action, AC-3.
- AC-RELEVANTOQ-6: testable by grep (each writer and boss load the skill, no competing criterion left) and by one doubt run through two writers. The story's Documentation updates plan alone does not meet it: passages outside the plan still tell writers to open entries the skill forbids (Axis 11, OQ writers block).
- AC-RELEVANTOQ-7: testable by replay, sufficient.

Missing business edge cases, proposed to storyman:

- Given the code or another document contradicts the story on a point, When an agent writes, Then it opens a Gap with a Proposition: a contradiction is not a verified answer.
- Given a doubt that must be asked, When the agent writes its Proposition, Then the Proposition follows the defaults of a decided choice (tool in place, else the modern standard; the lightest option).
- Given a tool in place that its maintainers have deprecated, When an agent picks a tool, Then it asserts the modern standard: the tool in place wins only while maintained.
- Given a doubt Nicolas already settled in the session or in the agent's prompt (interactive brainstorm, boss instruction), When the agent writes, Then it asserts the answer, no entry.
- Given a Gap, When Nicolas reads it in the bulk, Then its head line ends with the question he has to answer.

No Business Rule: the sort is agent behaviour, an `R-` of the design. New BRs are OQ-RELEVANTOQ-1 of the story. One verified fact for its arbitration: docman already claims to be the only agent proposing a BR or a UL term, after ship. The Rationale of OQ-RELEVANTOQ-1 ("the only route into the registry") misses that route. Whatever the answer, either docman's "only agent" or the BR-as-Open-Question route of `business-rule`, storyman, bsman and the `brainstorm` skill has to change.

---

## 1. Product Role

Problème: writers open an entry for any doubt; the one-line "Be selective" rule of `open-question` sorts nothing.

**Décision (autonome):** `relevant-oq` is a sorting procedure a writer applies to each doubt before it becomes an entry, with three outcomes: ask, decide, write nothing. It is not a format (`open-question` keeps key, fields, lifecycle), not a linter, not a cleaner of entries already written (AC-7), not the BR policy (OQ-RELEVANTOQ-1).

**Rationale:** sorting before writing shortens the documents; sorting after (boss) only shortens the arbitration.

---

## 2. Target Audience

- Nicolas, sole arbiter. Answers the same day (197 Resolutions out of 199), in the bulk or on the phone through `psh`, four entries per push.
- The writers: storyman, bsman, the `brainstorm` skill, designman, epicman. LLM agents, consumers of the skill.
- boss, second filter on what writers still open.
- Two project kinds: the projects of the corpus (mts, trwg), run fast, and client projects (army, hospital), absent from the corpus.

**Décision (autonome):** calibrate on the corpus projects; the client-project default is OQ-RELEVANTOQ-3.

**Rationale:** the corpus holds no client project.

---

## 3. Core Problem

Problème: about 50 entries out of 328 changed the direction. The others mix interchangeable tools, config numbers, agent chores and questions unreadable without their source. Nicolas sorts by hand, and on interchangeable tools the agents proposed the conservative option he then corrected.

**Décision (autonome):** the problem is which entries are opened and how they are worded, not their format nor their circulation (bulk-oq-flow).

**Rationale:** the epic keeps the entry format out of scope; circulation belongs to the sister stories.

---

## 4. Unique Value Proposition

Options considérées:
- Status quo, the "Be selective" line: it produced the corpus.
- boss alone as filter: sorts after writing, documents stay long, interactive sessions have no boss.
- A cap of entries per document: arbitrary, cuts a decisive entry as readily as noise.
- A skill with yes/no criteria drawn from the corpus, shared by every writer and boss.

**Décision (autonome):** the skill, boss kept as second filter.

**Rationale:** only a sort applied before writing reaches interactive sessions, and its replay keeps about 27 of the 50 decisive entries and settles 17 others right by default.

---

## 5. Functional Scope

In:
- `skills/relevant-oq/SKILL.md`: criteria, three outcomes, defaults, tooling sources, question-writing rules.
- Writers load it, boss sorts with it, `open-question` and the README point to it.
- The competing passages absent from the story's plan (Axis 11, OQ writers block).

Out:
- Entry format, key, `open-question` §Lifecycle (bulk-resolve-copy), the bulk, `bulker`.
- The BR route (OQ-RELEVANTOQ-1) and where decided choices show (OQ-RELEVANTOQ-2).
- Pending entries already written (AC-7).
- tddman and codeman: their Gap is a code-against-design blocker in a report, a boundary by nature, so already "ask".
- docman's UL and BR proposals, teachman, bsman's English-only rule.

**Décision (autonome):** as listed.

**Rationale:** each out item belongs to another story or agent, or hangs on an open question of the story.

---

## 6. Core Features

### Feature: sort a doubt

Capability: classify each doubt as ask, decide or nothing. A doubt carrying two decisions is split first. Then verifiable or dependent, a contradiction being neither; then the four ask criteria; else decide.

Acceptance Criteria: AC-RELEVANTOQ-1, AC-RELEVANTOQ-3, AC-RELEVANTOQ-7.
- Proposed to storyman: the contradiction case and the session-settled case.

Test Approach: replay. About 30 doubts rewritten from the analysis examples (§2) and from AC-7, each with the outcome Nicolas's Resolution implies, run through a writer that loaded the skill. Pass: every AC example lands in its expected outcome.

---

### Feature: defaults for a decided choice

Capability: assert the tool in place (project manifests, project CLAUDE.md, global CLAUDE.md, then installed on the poste), else the modern accepted standard; the lightest option; no UL term that neither the code nor a contract uses; a one-line motive where the choice applies.

Acceptance Criteria: AC-RELEVANTOQ-2, AC-RELEVANTOQ-4, AC-RELEVANTOQ-7 (Terraform, business-tolerance numbers).
- Proposed to storyman: the deprecated-tool case and the Proposition-follows-defaults case.

Test Approach: the same replay on the corpus's tool and number cases (Prettier or oxfmt, ESLint or Biome, OpenTofu or Terraform, cron hour, 20 or 100 posts, 25 bps margin, 3-day staleness), on this poste.

---

### Feature: write an asked entry

Capability: the question line ends with "?", fits in about 150 characters, carries one decision, names options by their consequence, uses UL or plain words, no key or `file:line`, in the document's language; the Rationale carries at most one key and one `file:line`.

Acceptance Criteria: AC-RELEVANTOQ-5, extended to Gaps.
- Proposed to storyman: the Gap head-line case.

Test Approach: after one fresh writer run on a real story, `bulker` gathers the epic bulk; a throwaway script checks the four mechanical rules on each new head line, a human reads for the three others.

---

### Feature: one sort for every writer

Capability: storyman, bsman, the `brainstorm` skill, designman and epicman load the same skill, and no other text of theirs says when to open an entry. boss sorts the entries it reads with it.

Acceptance Criteria: AC-RELEVANTOQ-6.

Test Approach: grep every writer and boss for the load and for the competing phrases of Axis 11; one doubt run through storyman and designman yields the same outcome.

---

## 7. Critical Edge Cases

The five cases proposed to storyman above. The heaviest is the contradiction: with "verifiable first", an agent reading the code can settle a story/code disagreement alone, while contradictions and missing upstream pieces are the Gaps the analysis found critical.

**Décision (autonome):** a contradiction found while verifying is always asked, as a Gap.

**Rationale:** which side wins changes what the feature delivers.

---

## 8. Non-Functional Constraints

- Context: five writers and boss load the skill; it stays under about 100 lines.
- Determinism: agents apply it unevenly; the Axis 6 replay measures it once, at implementation.
- Tool on the poste: `command -v` on Linux and macOS, `Get-Command` on Windows.
- Language: an entry is written in its document's language. bsman writes English, so its entries reach a French epic bulk in English; bsman's rule stays out of scope.
- No new format read by a program: `bulker` parses entries unchanged.

**Décision (autonome):** as listed.

**Rationale:** lightest options, none moves a boundary.

---

## 9. External Dependencies

- `open-question`: format and key of the ask outcome. bulk-resolve-copy edits its §Lifecycle in the same batch B1; the epic keeps both edits section-disjoint.
- `business-rule` and docman: the BR and UL routes, pending OQ-RELEVANTOQ-1.
- `bulker`: copies entries verbatim into the bulk, where AC-5 is judged.
- Tooling sources: project manifests and CLAUDE.md, global CLAUDE.md, the poste.
- teachman: its teaching block goes in the Rationale, never before the question line, or the bulk loses it.

**Décision (autonome):** none of them changes in this story.

**Rationale:** the story's Boundaries touch none of them.

---

## 10. Major Risks

- Under-asking: a structuring choice settled silently. Mitigation: location and boundary doubts, the most corrected category, fire an ask criterion; decided choices listed in the agent report (OQ-RELEVANTOQ-2); boss as second filter.
- Under the Proposition of OQ-RELEVANTOQ-2, a subagent's list of decided choices reaches boss, whose final report has no line for it. Follows that question.
- Old habits: competing passages left in agents keep the noise (AC-6). Mitigation: remove them in the same change.
- Defaults calibrated on the corpus applied to a client project: OQ-RELEVANTOQ-3.
- An agent action named only in a report vanishes when the parent agent summarises. Accepted: 29 such entries stayed empty in mts on delivered features, and boss runs storyman refine after every brainstorm.
- "Modern standard" judged on the model's knowledge, possibly behind. Accepted: the tool in place wins first, and Nicolas's corrections are the signal.
- Parallel edits: `agents/storyman.md`, `agents/epicman.md`, `skills/open-question/SKILL.md` and `README.md` are edited by the sister stories of B1. Mitigation: section-disjoint edits, as the epic states.

**Décision (autonome):** ship with these mitigations, no added safeguard.

**Rationale:** the story's own default, the lightest option.

---

## 11. Boundaries

```
  Arrow = depends on, labelled by how. The dotted arrow cites without
  loading. Nothing points back from `relevant-oq`, no loop.

  OQ writers [modified]                               agent `boss` [modified]
  storyman, bsman, designman, epicman,                      │
  skill `brainstorm`                                        │ load, to sort
      │                                    │                │ the entries
      │ load                               │ load           │ it reads
      ↓                                    ↓                │
  skill `open-question` ··cites··→ skill `relevant-oq` ←────┘
  [modified]                       [new]
```

### skill `relevant-oq` — new

```
input:  a doubt an agent is about to write as an OQ or a Gap
order:  split a two-decision doubt; verifiable or dependent first
        (a contradiction is neither); then the four ask criteria;
        else decide
output: ask     → OQ or Gap, Proposition on the defaults,
                  question line readable in the bulk
        decide  → no entry; choice asserted where it applies,
                  one-line motive
        nothing → no entry; fact asserted, root key cited,
                  or the agent's action named in its report
parts:  criteria, defaults, tooling sources, question-writing rules
```

It never names `open-question`: the writer already holds the format.

### skill `open-question` — modified

- "Be selective" names `relevant-oq` as the rule to open and word an entry.
- §Gap vs Open Question loses "a judgement call you made autonomously that they could plausibly override": that is the decide outcome now. Absent from the story's plan.
- Format, key and §Lifecycle unchanged.

### agent `boss` — modified

- §Sorting Open Questions loads `relevant-oq`: ask stays pending, decide or nothing gets `lgtm (boss)`.
- "Every prompt to storyman, bsman and designman carries the criterion" goes.
- `rloq` and `lgtm (boss)` unchanged.

### OQ writers — modified

- Each loads `relevant-oq` before writing its Open Questions & Gaps section, as the story plans.
- Passages that still say when to open an entry, absent from the story's plan:
  - `agents/bsman.md` Step 1, `skills/brainstorm/SKILL.md` §Acceptance Criteria challenge, `agents/designman.md` §Identifiants: a story without AC gets a Gap asking for `storyman refine`. An agent action: named in the report.
  - `agents/designman.md` intro: « Tout arbitrage nécessaire devient une entrée Open Questions & Gaps ».
  - `agents/designman.md` §Le scope du design doc: a missing documentation place opens a Gap. storyman already sends it to the report.
  - `ubiquitous-language.md`, term Open Question: the same autonomous-call clause as `open-question`. Registrar: epicman.
  - storyman §Open Questions and bsman Step 1, the BR lines: follow OQ-RELEVANTOQ-1.

---

## Open Questions & Gaps


## Next Steps

- `storyman refine relevant-oq`, with this brainstorm: the five edge cases, AC-5 extended to Gaps, the sources of "nothing requires", and the passages of Axis 11 added to Documentation updates.
- Nicolas arbitrates OQ-RELEVANTOQ-1 (knowing docman's claim), OQ-RELEVANTOQ-2 and OQ-RELEVANTOQ-3.
- `designman relevant-oq`, which can start on the assumed Propositions.
