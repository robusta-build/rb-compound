---
lastUpdate: '2026-11-03'
infix: ALLTHEWAY
---
# Brainstorm: all-the-way

**Participants:** bsman (autonomous)
**Source:** [all-the-way.story.md](all-the-way.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per story AC:

- AC-ALLTHEWAY-1: testable (status lines, commits, story SUBMITTED), in business language. Silent on the design check of boss's Phase 5 (every AC cited verbatim, Boundaries present), which today leaves a design DRAFT without any `ask` entry (Gap-ALLTHEWAY-5).
- AC-ALLTHEWAY-2: testable, sufficient.
- AC-ALLTHEWAY-3: testable, but three cases in one AC (chaining, `batch <Bn>`, removed form). It states that `boss epic <epic>` no longer exists, not what boss answers when Nicolas still types it (edge case below).
- AC-ALLTHEWAY-4: testable by reading the Resolutions and the log. Missing: what the next agents assume when boss retains another option than the Proposition (edge case below). "approuve le design" depends on Gap-ALLTHEWAY-5.
- AC-ALLTHEWAY-5: the log line and the report block are testable. "Nicolas peut contester" is a capability of storyman, not an outcome of the run; the edge case below makes it observable.
- AC-ALLTHEWAY-6: testable. Conflicts with the French free-text stops boss accepts today (Gap-ALLTHEWAY-6).
- AC-ALLTHEWAY-7: "Given les cas limites" is not a Given; five checks in one AC. Each is testable. Kept as a checklist: the story is at storyman's limit of seven AC.

Missing business edge cases, proposed to storyman:

- Given Nicolas types `boss epic <epic>`, When boss reads the request, Then it writes nothing, switches no branch, and answers with the accepted form `boss <epic>`.
- Given atw retains another option than the Proposition on a story or brainstorm entry, When bsman and designman run next, Then their prompts name the retained option, and the design is approved only once the owner has folded it; a retained option that changes a contract sends the design back to DRAFT before boss approves it again.
- Given entries signed `lgtm (boss atw)` by an earlier atw run, When Nicolas runs `boss <feature>` without atw, Then they count as answered, not pending, and nothing stops on them.
- Given Nicolas contests an atw choice on a story already SUBMITTED, When he runs `storyman update <feature> : <event>`, Then the story reopens ACTIVE, the design returns to DRAFT when the contract changes, and the next `boss <feature>` resumes from there.
- Given a name that resolves both to a story and to a folder holding a `*.epic.md`, When Nicolas runs `boss <name>`, Then boss writes nothing and names both paths.
- Given `storyman submit` stops on one of its steps during an atw run, When the batch goes on, Then that story stays where submit left it, the other stories of the batch go on, and the lock holds the next batch.

No Business Rule: the story changes Compound's workflow, not a business policy.

---

## 1. Product Role

It is an amendment of the `boss` contract: the default run goes to submit with rloq, and a new prefix `atw` removes the `ask` stop. It is not a new agent, and not a new stop.

```
  boss <target>                         boss atw <target>

  story → brainstorm → design           story → brainstorm → design
          │ sort entries                        │ sort entries
          ↓                                     ↓
  ask pending ── yes → design DRAFT,    ask pending ── yes → boss retains an
     │               no code               │               option, signs it,
     no                                    │               logs it, goes on
     ↓                                     ↓
  APPROVED → code → submit              APPROVED → code → submit

  Both: until <step>, red tests, BLOCKED agent and batch lock still stop.
```

**Décision (autonome):** atw is a mode of the existing pipeline, read at the same place as rloq: the sort of Open Questions after each document agent.

**Rationale:** the only behaviour that changes is what boss writes in an `ask` Resolution; everything else is already in `agents/boss.md`.

---

## 2. Target Audience

Nicolas, launching boss from the terminal or from the phone (psh), and the main agent that reads the report.

**Décision (autonome):** one persona. The atw block of the report keeps the shape of the current `ask` block (key, file, option), so psh can still read it, as information rather than questions.

**Rationale:** psh already consumes that shape; an atw run has nothing left to ask.

---

## 3. Core Problem

**Problème:** boss stops where Nicolas did not ask it to (D20, D24, the "no word reverts rloq" decision), and each stop costs a relaunch.

**Décision (autonome):** success is measured with `action-audit summary`: relaunches of boss on the same target, before and after.

**Rationale:** the journal exists; audit-coverage refines it without blocking this story.

---

## 4. Unique Value Proposition

One launch reaches submit. With atw, one launch reaches submit even with open questions, and every choice made in Nicolas's place stays readable and contestable afterwards.

**Décision (autonome):** the value is the traceability of atw (log line, report block, signature), not the absence of stops.

**Rationale:** without the trace, an atw run is a black box Nicolas cannot audit.

---

## 5. Functional Scope

In: the default full run, the `atw` / `all the way` prefix on `boss <feature>`, `boss <epic>`, `boss <epic> batch <Bn>` and `boss new story <name>`, the atw signature, the log line, the report block, the removal of `boss epic`, the documentation plan of the story.

Out: any change to `bulker`, storyman, bsman, designman, tddman, codeman; a new stop; `boss prepare`'s contract; push.

Scope of atw: the entries boss already sorts, those of the story, the brainstorm and the design of the run's stories. The `*.epic.md` and its entries are never written by boss, atw included.

**Décision (autonome):** no change to `bulker`.

**Rationale:** `bulker` treats any non-empty Resolution as filled (`isFilled` in `code/bulker/src/plan-refresh.ts` and `plan-resolve.ts`), so `lgtm (boss atw) : <option>` is already outside the bulk.

---

## 6. Core Features

### Feature: full run by default

**Capability:** `boss <feature|epic|batch>` goes from the story to submit; only a pending `ask` entry stops a story before code, at design DRAFT.

**Acceptance Criteria:** AC-ALLTHEWAY-1, AC-ALLTHEWAY-2, AC-ALLTHEWAY-6
- Proposed to storyman: the entries signed by an earlier atw run (see AC challenge).

**Test Approach:** replay `boss <feature>` on a small story of this repo, once without and once with an `ask` entry; check status lines, commits, and the report.

---

### Feature: epic target without `epic`

**Capability:** `boss <epic>` is recognised by its `*.epic.md`, starts at the current batch and chains the next ones under the lock; `batch <Bn>` stops after Bn; `boss epic <epic>` is refused.

**Acceptance Criteria:** AC-ALLTHEWAY-3
- Proposed to storyman: `boss epic <epic>` typed anyway, and the name that resolves to both a story and an epic (see AC challenge).

**Test Approach:** scenario replay on a toy epic of two one-story batches; check the commit order, the refusal of `boss epic`, and that nothing is written on a refusal.

---

### Feature: atw, boss decides the `ask` entries

**Capability:** under `atw` or `all the way`, boss fills each empty `ask` Resolution with the option it retains, signs `lgtm (boss atw)` or `lgtm (boss atw) : <option>`, names the retained option to the next agents, approves the design, codes and submits.

**Acceptance Criteria:** AC-ALLTHEWAY-4, AC-ALLTHEWAY-7
- Proposed to storyman: the retained option propagated to the next agents, and a submit that stops (see AC challenge).

**Test Approach:** replay `boss atw <feature>` on a story carrying two `ask` entries; check one signature per form, the fold by the owner, a filled human Resolution untouched, and a forced red test stopping on a `wip` commit.

---

### Feature: trace and contest

**Capability:** one line per decided entry in `decisions-and-questions.md` (key, file, option, confidence, on the scale the log already uses: high, medium, low); a separate report block, most impactful first; a later `storyman update` reopens the choice.

**Acceptance Criteria:** AC-ALLTHEWAY-5
- Proposed to storyman: the contest of a SUBMITTED story (see AC challenge).

**Test Approach:** after the atw replay above, compare the log lines, the report block and the signed Resolutions one to one; then contest one entry with `storyman update` and check the story back to ACTIVE.

---

## 7. Critical Edge Cases

Listed in the AC challenge. The main one: the existing design check of Phase 5 is a stop absent from the closed list the story and the epic decision give (Gap-ALLTHEWAY-5).

**Décision (autonome):** the edge cases go to storyman as proposals.

**Rationale:** the story owns its AC.

---

## 8. Non-Functional Constraints

- Safety: never push, stage by explicit path, branch guard unchanged. atw codes on `epic/<epic>` or `feat/<story>` only, so a bad choice is a branch to rewind, not a merged change.
- Cost: an atw run on an epic can code several batches in one launch.
- Drift: with atw, the design check of Phase 5 and the checker are the only guards left against a design that drops part of the story.

**Décision (autonome):** no new guard.

**Rationale:** Nicolas set the stops; the trace carries the control.

---

## 9. External Dependencies

`relevant-oq` and `open-question` skills (sort and signature), `bulker` (unchanged, reads any filled Resolution as answered), the batch format of epicman, `storyman update` and `storyman submit`, `designman update`, `decisions-and-questions.md`, `action-audit` for the measure.

**Décision (autonome):** the skills state the atw exception without naming boss or atw (OQ-ALLTHEWAY-7).

**Rationale:** `open-question` goes to the free plugin, where boss and the slang do not exist.

---

## 10. Major Risks

- A wrong atw choice coded and submitted: undoing it means a contract change, design back to DRAFT and a new run. Mitigated by the trace and the `feat/` or `epic/` branch.
- Free-text stops lost: Nicolas writes requests in French; if "jusqu'au brainstorm" stops nothing, boss codes a feature he wanted to stop (Gap-ALLTHEWAY-6).
- Self-edit: boss may run this very story; it reads its prompt at launch, so the change applies from the next run.
- `CLAUDE.md` conflict with routine-split, already ordered by the story's Dependencies.

**Décision (autonome):** no extra mitigation beyond the two Gaps.

**Rationale:** each other risk already has its stop or its order.

---

## 11. Boundaries

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

- Invocations, modified: `boss <feature>`, `boss <epic>` (new form, recognised by its `*.epic.md`), `boss <epic> batch <Bn>`, `boss new story <name>`, each with an optional prefix `atw` / `all the way` and suffix `until <step>`.
- Invocations, unchanged: `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]`.
- Invocation, removed: `boss epic <epic> [batch <Bn>]`, refused.
- Resolution, new value: `lgtm (boss atw)`, `lgtm (boss atw) : <option>`, on an empty `ask` entry of the story, the brainstorm or the design.
- Log, new line: `decisions-and-questions.md`, one per decided entry (key, file, option, confidence).
- Output: the current report, plus in atw a block of the decided entries.
- Calls, APIs unchanged: storyman, bsman, designman, tddman, codeman. Never bulkman nor `bulker`.

Direction: boss depends on the agents it calls and on the skills it loads; nothing depends on boss but its launcher. The signature is read by `bulker` as a filled Resolution and by the integrators as an answer to fold: no reader changes. No other boundary is created: `CLAUDE.md`, `README.md`, the epic and the two skills are documentation.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `storyman update features/compound-plugins-epic/all-the-way/all-the-way.story.md avec brainstorm`: add the proposed edge cases, fold OQ-ALLTHEWAY-7 and 8, and add to the Documentation updates the Resolution definition of `ubiquitous-language.md` (only the human fills it, `lgtm (<agent>)` being the only exception), which atw makes false.
- `designman` on the story: the design of `agents/boss.md` §Input, §Sorting Open Questions, §Phase 2, §Phase 5 and §Phase 8, assuming the Propositions of Gap-ALLTHEWAY-5 and 6 until Nicolas answers.
- `epicman update compound-plugins-epic`: the Hors batch hand-off "Coller dans le CLAUDE.md global le texte de la Code Routine" looks done, the repo `CLAUDE.md` already carries `boss prepare` in its Code Routine.
- Never coded at the same time as routine-split (B1).
