---
lastUpdate: '2026-11-03'
infix: BOSSPREPARE
---
# Brainstorm: boss-prepare

**Participants:** bsman (autonomous)
**Source:** [boss-prepare.story.md](boss-prepare.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per story AC:

- AC-BOSSPREPARE-1: testable (files and status lines after the run), in business language. To reword: `nothing` writes no entry, so it cannot be signed; `decide` entries are signed by their writer (`lgtm (bsman)`, `lgtm (designman)`), boss signs only those a writer left empty.
- AC-BOSSPREPARE-2: testable through the prompts boss sends to bsman and designman (they name the assumed keys). Sufficient.
- AC-BOSSPREPARE-3: not achievable as written for an epic. `bulker` gathers every pending entry of the epic, outside the batch too, grouped by document and never ordered by impact (Gap-BOSSPREPARE-1).
- AC-BOSSPREPARE-4: testable, sufficient.
- AC-BOSSPREPARE-5: testable, insufficient: it misses the epic with no batch, the partial arbitration and the pending hand-off (edge cases below).
- AC-BOSSPREPARE-6: testable by reading the design: every AC ID of the story cited, a `## Boundaries` section present. Sufficient.
- AC-BOSSPREPARE-7: not a Given/When/Then, it bundles four cases. Proposed to storyman: split it into four AC. "dans la session" should read "dans la session ou dans le prompt de boss": boss is a subagent and only sees what its prompt carries.

Missing business edge cases, proposed to storyman:

- Given an epic whose À faire carries no "Batch Bn", When Nicolas runs `boss prepare <epic>`, Then boss writes nothing and the report names `epicman <epic>` (OQ-BOSSPREPARE-3).
- Given a batch line "story à écrire" with no story file, When `boss prepare <epic>` runs, Then storyman creates the story in the epic directory from that line, and it is prepared as in AC-BOSSPREPARE-1.
- Given Nicolas answered some `ask` entries of Bn but not all, When he relaunches boss, Then the stories with no pending `ask` are coded one after the other, the others stay at design DRAFT, and Bn+1 does not start.
- Given a submitted story of Bn leaves a hand-off to Nicolas (global `CLAUDE.md`, `settings.json`), When all of Bn is SUBMITTED, Then Bn+1 starts and the report names the hand-off first (OQ-BOSSPREPARE-4).
- Given `boss epic <epic> batch B3` while B2 is not all SUBMITTED, When boss runs, Then B3 is prepared but not coded, and the report names the unfinished stories of B2 (OQ-BOSSPREPARE-2).

No Business Rule: the story changes Compound's workflow, not a business policy.

---

## 1. Product Role

It is a new verb of boss, `prepare`, that stops before code, plus a default (rloq) and a batch scope for the epic form. It is not a new agent, and boss still never writes the `.epic.md`.

**Décision (autonome):** `prepare` is the existing pipeline with its stop set before code and the design approval kept, not a second pipeline in `agents/boss.md`.

**Rationale:** Phases 1 to 5 already do the work; a stop point is the smallest change.

---

## 2. Target Audience

Nicolas, driving Compound daily, and the main agent that launches boss (psh mode turns the `ask` entries into phone questions).

**Décision (autonome):** one persona; the report format stays readable by the main agent (keys, file, Proposition).

**Rationale:** psh already consumes the report's OQ list.

---

## 3. Core Problem

**Problème:** between story and code Nicolas chains about ten manual steps (updates, folds, approval, bulk round trip, branch, commits) that need no judgement, and is interrupted for trivial questions.

**Décision (autonome):** the success measure stays `action-audit summary`, actions launched by Nicolas between story and code, before and after.

**Rationale:** the journal exists; audit-coverage refines it later without blocking.

---

## 4. Unique Value Proposition

One launch, one arbitration pass per batch, only on `ask` entries. Alternatives: `boss <feature> until design, rloq` already exists but stops each story separately and does not chain batches.

**Décision (autonome):** the value is the batch scope and the single pass, not the automation of each step, which boss already does.

**Rationale:** that is the difference with today's rloq run.

---

## 5. Functional Scope

In: `boss prepare <feature|epic>`, the batch qualifier, rloq by default, resume after arbitration, linear code inside a batch, chaining of batches, the approval gate, the three documents of the Documentation plan.

Out: any change to epicman, bulker, storyman or designman; batch definition; worktrees per story; push.

**Décision (autonome):** no code change in `bulker`; the report carries what the bulk cannot (Gap-BOSSPREPARE-1).

**Rationale:** the story is a prompt change; touching bulker's CLI would bring a second boundary.

---

## 6. Core Features

### Feature: prepare a feature

**Capability:** story created or resumed, its entries sorted first, brainstorm, `storyman update avec brainstorm`, design, entries sorted, design APPROVED when nothing is `ask`; stop before code.

**Acceptance Criteria:** AC-BOSSPREPARE-1 (to reword), AC-BOSSPREPARE-2, AC-BOSSPREPARE-6

**Test Approach:** replay `boss prepare` on a small feature of this repo, then check the files: status lines, signatures, one commit per stage, no code file touched.

---

### Feature: prepare the next batch of an epic

**Capability:** the first batch not entirely SUBMITTED, its documents in parallel, `bulkman <epic>` at the end, one arbitration pass; "Hors batch" stories ignored.

**Acceptance Criteria:** AC-BOSSPREPARE-3 (Gap-BOSSPREPARE-1), AC-BOSSPREPARE-7
- Proposed to storyman: the epic without batch, and the "story à écrire" line (see AC challenge).

**Test Approach:** replay `boss prepare compound-plugins-epic` on B1 (three stories to write), check that boss-prepare and audit-coverage are untouched and that the bulk and the report agree on the pending count.

---

### Feature: resume after arbitration

**Capability:** filled Resolutions in the bulk or the documents go to their owner (`bulkman resolve`, `storyman update`, `designman update`); a changed contract sends the design back to DRAFT; nothing already answered is asked again.

**Acceptance Criteria:** AC-BOSSPREPARE-4
- Proposed to storyman: the partial arbitration (see AC challenge).

**Test Approach:** fill one Resolution in the bulk, relaunch, check the fold in the owner document and the absence of the key in the next report.

---

### Feature: chain the batches, code linear

**Capability:** inside a batch, one story coded and submitted after the other on `epic/<epic>`; when all are SUBMITTED, the next batch is prepared, then launched if no `ask` is pending.

**Acceptance Criteria:** AC-BOSSPREPARE-5, AC-BOSSPREPARE-7
- Proposed to storyman: the pending hand-off, and the batch named out of order (see AC challenge).

**Test Approach:** scenario replay on a toy epic of two one-story batches; check the commit order and the stop on a `wip` commit.

---

## 7. Critical Edge Cases

Listed in the AC challenge. The main one for this epic: routine-split (B1) moves the Code Routine that this story edits, and both touch the global `CLAUDE.md`, a hand-off of Nicolas.

**Décision (autonome):** the edge cases go to storyman as proposals; the hot spot stays as the epic states it, never coded at the same time.

**Rationale:** the epic already orders it.

---

## 8. Non-Functional Constraints

- Cost: a batch of four stories runs up to twelve document agents in parallel. Acceptable, epicman caps a batch at four stories.
- Safety: never push, stage by explicit path, branch guard of Phase 1 unchanged.
- Drift: the approval gate (AC-BOSSPREPARE-6) is the only automatic check; tests and the checker cover the code.

**Décision (autonome):** no new guard beyond the approval gate.

**Rationale:** the `ask` sort and the gate carry the drift control the story asks for.

---

## 9. External Dependencies

`bulker` (CLI), `relevant-oq` and `open-question` skills, the batch format of epicman (`* Batch Bn`, "bloqué par", "Hors batch"), `storyman update <epic> [Bn]`, `designman update`, `action-audit` for the measure.

**Décision (autonome):** boss reads the batches with the same rules as `storyman update <epic> [Bn]` (links under "Batch Bn" of À faire).

**Rationale:** one reading of the batch format across agents.

---

## 10. Major Risks

- Runaway run: chaining batches can code an entire epic in one launch. Mitigated by rloq by default and the stop on any `wip`.
- Prompt growth: `agents/boss.md` already mixes English and a French TODO (§Phase 2); adding a verb can bloat it. Keep `prepare` as a stop point.
- Self-edit: boss may run this very story; it reads its prompt at launch, so the edit applies to the next run only.
- CLAUDE.md conflict with routine-split.

**Décision (autonome):** no extra mitigation; the risks are covered by existing stops.

**Rationale:** each risk already has its stop in the pipeline.

---

## 11. Boundaries

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

- Invocations, new: `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]`, `boss epic <epic> batch <Bn>`.
- Invocations, existing: `boss <feature>`, `boss epic <epic>`, `until <step>`; `rloq` becomes the default and stays accepted.
- Stop: `prepare` ends before Phase 6.
- Output: the end-of-run report, one line per story, then the pending `ask` entries (key, file, Proposition), or the pointer to `<epic>.bulk.md` with the count.
- Calls, APIs unchanged: storyman (`update`, `update <epic> [Bn]`, `submit`), bsman, designman (`update`), bulkman (`<epic>`, `resolve <epic>`), tddman, codeman.
- Reads `<epic>.epic.md`, never writes it.

Direction: boss depends on the agents it calls and on the `.epic.md`; nothing depends on boss but its launcher. No other boundary is created or modified: `CLAUDE.md` and `README.md` are documentation.

---

## Open Questions & Gaps


---

## Next Steps

- `storyman update features/compound-plugins-epic/boss-prepare/boss-prepare.story.md avec brainstorm`: reword AC-BOSSPREPARE-1 and AC-BOSSPREPARE-7, add the proposed edge cases, fold the signed entries.
- `designman` on the story: the design of `agents/boss.md` §Input, §Pipeline Overview, §Phase 2, and the report format.
- Do not code it while routine-split moves the Code Routine of `CLAUDE.md`.
