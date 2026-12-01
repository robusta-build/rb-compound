---
lastUpdate: '2026-12-01'
feature: submit-with-fix
infix: SUBMITFIX
---

# Brainstorm : submit-with-fix

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Ground read in the code before the axes. Delivered since the story was written:

- remove-boundaries-gate: the fix loop runs in every atw run (`fix-loop.md` §Rules, Entry); motive 5 only for a fix that must change another epic's code.
- agent-levels: the checker skill is checkbot, doneman is donebot (`agents/donebot.md`), plus codebot, reviewbot, wkbot.
- drop-archiman: no archiman.
- tdd-review-loop: review per story in tddman; an unruled review RLOQ stops its story on a `wip` commit and skips its dependents (`agents/boss.md` Phase 6 step 6); no epic review on deliver; the gate evaluates `ci` and `registry` (`references/boss/delivery.md` §Merge gate).
- drop-batches (SUBMITTED, parallel story): a story starts when its `dependsOn` are SUBMITTED or DONE, and a story SUBMITTED with an open fix unblocks its dependents (AC-DROPBATCHES-7).

Consequences for the story text:

- "Phase 6 étape 5, commit `wip`, sans ligne `Mode :`" is stale: in atw, red tests enter the fix loop (`boss.md` Phase 6 step 5); the `wip` stop remains only in rloq and pmf.
- "Le checker" reads checkbot.
- "doneman" reads donebot. Boss never launches `rbc:storyman done` nor donebot (`boss.md` header, Phase 7): done is Nicolas's, after QA.
- The story's "soumet l'épique" has no counterpart: boss no longer submits the epic on deliver, delivery ends at tidy, pull request, gate, auto-merge.
- Motive 7's list in `boss.md` §Rules (nicolas rung, agent BLOCKED, design check failing, submit that stops) is the exact set AC-SUBMITFIX-1 and -6 cut into.

---

## Acceptance Criteria challenge

- AC-SUBMITFIX-1: testable by the report line and the fix entry. Not sufficient: "avec un checker vert" is nearly empty at the nicolas rung. The fix loop starts from red tests or a bug; when its budget is exhausted the failing thing is usually what checkbot sees red. A green checkbot with a motive 7 means the unsolved thing is invisible to tests (a review concern, a design check, an agent BLOCKED before any code). The AC does not say which blocked situations qualify. See Gap-SUBMITFIX-1.
- AC-SUBMITFIX-1, wording: "design check en échec après sa mise à jour" and "agent BLOCKED" have no code to submit; a SUBMITTED story needs an implementation commit (`storyman submit` takes "Implementation commit <sha>, checkbot green"). Proposed to storyman: restrict AC-1 to a story that has an implementation commit.
- AC-SUBMITFIX-2: testable, sufficient on the stop side. Motive 5 now only covers a fix that must change another epic's code, which AC-2 already lists as "frontière d'une autre épique". Add the stop on a review RLOQ not ruled (Phase 6 step 6): it is not a motive and stops no run, it leaves the story at `wip`; AC-2 is silent on it. See OQ-SUBMITFIX-3.
- AC-SUBMITFIX-3: testable, three artefacts named. The report line `submitted with fix <clé>` fits Phase 8's per-story bullets. Missing: the story-to-entry link. A fix entry lives in the epic's `<epic>.fix.md`; AC-4 says "une entrée de fix qui la nomme". Fixman's entry has no field naming a story (head line, Problem, Intended fix, Context, Fixed). See Gap-SUBMITFIX-2.
- AC-SUBMITFIX-4: testable. "doneman" becomes donebot. Today donebot's check list repeats storyman's `done` list (`donebot.md` line 34); the open-fix criterion must be added to both, or donebot reads it from storyman. Epicman `done` goes through SUBMITTED stories of the epic; its criteria must follow.
- AC-SUBMITFIX-5: testable. The sentence "doneman l'archive avec son fichier de fix" is wrong for an epic-level fix document: donebot keeps `*.fix.md` at the epic level until the epic moves (`donebot.md` rule 4). Proposed to storyman: the fix document stays where it is, no archiving with the story.
- AC-SUBMITFIX-6: five cases in one AC, hard to test as one. Proposed to storyman: split into AC for (a) green checkbot for the following stories, (b) the dependent, (c) delivery, (d) submit that stops itself, (e) forced DONE. Case (b) stays valid and matches drop-batches. Case (c) is stale (no epic submit) and, with the gate now evaluating `ci` and `registry`, becomes a third gate line. Case (a) needs a rule: the story's own tests that cannot pass.

Missing business edge cases, proposed to storyman:

- Given a story SUBMITTED with fix, When a later story of the run rewrites the code the fix is about, Then the fix entry is still open until its `- Fixed:` is stamped by tddman; a later closure by tddman on another story's run does not by itself make the first story DONE (it takes `rbc:storyman done`).
- Given a fix entry opened by submit-with-fix, When `fixman reopen` is called on a closed entry of a story already DONE, Then the story stays DONE (the fix then belongs to the epic, not the story).
- Given the nicolas rung of a bug that belongs to no story (found by the gate on `ci: failed`), When the budget is exhausted, Then it stays motive 7 (no story to submit).
- Given a story whose fix is open and whose run is resumed, When the harness state is read, Then the count of stories submitted with fix is recomputed, not trusted.
- Given an open fix, When Nicolas merges the pull request by hand, Then the stories remain SUBMITTED until he runs `rbc:storyman done`, which then refuses on the open fix.

---

## 1. Product Role

Problem: the run stops whole on the nicolas rung, although the other stories could go on.

**Décision (autonome):** a third outcome of a blocked story, SUBMITTED with an open fix, for the atw run. It is not a new status, not a way to hide red tests, not a rloq or pmf feature beyond what they share with the fix loop.

**Rationale:** the story states it; no new status keeps DONE and the frontmatter schema untouched.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, reading the run report and later running `rbc:storyman done` by hand. Boss and fixman are the actors.

**Rationale:** boss never runs done, so the reader of the open-fix refusal is Nicolas.

---

## 3. Core Problem

**Problème:** one story at the nicolas rung ends a run that could have submitted the independent stories. The unsolved item has no place to live but a stopped run.

**Décision (autonome):** keep the story's problem; narrow it to what is not already covered. The review RLOQ unruled already stops one story only (`wip` commit, dependents skipped), so a precedent for a per-story stop exists. The new thing is a story that is SUBMITTED, not `wip`.

**Rationale:** the distinction between `wip` (code unfinished) and SUBMITTED with fix (code committed, defect recorded) is the value.

---

## 4. Unique Value Proposition

**Décision (autonome):** the run goes on and the problem has an owner (the fix entry) and a gate (DONE refuses). The alternative, a `wip` commit as for the review RLOQ, was considered: it keeps SUBMITTED honest but loses the fix entry and skips the dependents.

**Rationale:** drop-batches already unblocks dependents of a story SUBMITTED with an open fix.

---

## 5. Functional Scope

In:

- boss: nicolas rung, with a committed implementation and a green checkbot, opens the fix entry (already opened by the loop, key = `--bug`), submits, goes on.
- storyman `done`, epicman `done`, donebot: an open fix naming the story refuses.
- delivery: the gate reports an open fix.
- report: line `submitted with fix <key>`.
- ubiquitous-language entry.

Out:

- motives 1 to 6, the review RLOQ stop, a submit that stops itself.
- pmf and rloq: the story speaks of atw only.

**Décision (autonome):** atw only, as the fix loop is atw only (`fix-loop.md`, boss's `rbc:fixman` in atw only).

**Rationale:** without the loop there is no entry to submit with.

---

## 6. Core Features

### Feature: Submit with a fix at the nicolas rung

**Capability:** at the nicolas rung with a green checkbot and an implementation commit, boss submits (`rbc:storyman submit`), logs `submitted with fix <key>`, no `harness stop`.

**Acceptance Criteria:** AC-SUBMITFIX-1, AC-SUBMITFIX-2, AC-SUBMITFIX-3 (verdicts above)
- Proposed to storyman: Given the nicolas rung and a red checkbot, When the loop gives up, Then motive 7 as today.
- Proposed to storyman: Given a story with no implementation commit (agent BLOCKED before code), When it stops, Then motive 7, no submit.

**Test Approach:** prompt-level check of `boss.md` and `fix-loop.md` wording plus a `harness` unit test of the run state; a dry atw run on a fixture epic with a forced exhaustion of `fixRounds`.

---

### Feature: Open fix blocks DONE

**Capability:** `rbc:storyman done`, `rbc:epicman done` and `rbc:donebot` refuse a SUBMITTED story named by an open entry and name its key.

**Acceptance Criteria:** AC-SUBMITFIX-4, AC-SUBMITFIX-5
- Proposed to storyman: Given the forced DONE asked by Nicolas, When storyman writes DONE, Then the open fix stays named in the output.

**Test Approach:** fixture feature with an open and a closed `fix.md`; read the three agents' outputs; `grep -- '- Fixed:$'` as the open test.

---

### Feature: Delivery with an open fix

**Capability:** the merge gate refuses auto-merge while an open entry of the epic's fix document exists.

**Acceptance Criteria:** AC-SUBMITFIX-6 (case c)
- Proposed to storyman: Given an open fix at delivery, When the gate runs, Then it emits a stop line (not a relaunch) and the pull request stays open for Nicolas.

**Test Approach:** Go test on `harness check gate` with a fixture epic; a forge-less dry run.

---

## 7. Critical Edge Cases

Listed in the AC challenge section. The two that matter most: a fix closed after the story went SUBMITTED, and a fix with no story (gate failure).

**Décision (autonome):** the open-fix criterion reads the `- Fixed:` line of entries naming the story, never a story-level flag.

**Rationale:** one source of truth, the fix document, so a closure by tddman needs no second write.

---

## 8. Non-Functional Constraints

**Décision (autonome):** none beyond the existing: no secret in the stop detail, the harness counts survive a resume, the fix entry stays under its 2000 characters.

**Rationale:** the story adds no data, only a state reading.

---

## 9. External Dependencies

**Décision (autonome):** forge unchanged. Internal: drop-batches (dependency readiness), tdd-review-loop (SUBMITTED, delivered), fixman entry format.

**Rationale:** the story needs nothing external.

---

## 10. Major Risks

- A story SUBMITTED with fix hides a real defect behind a green run: mitigated by the report line, the DONE refusal and the delivery gate.
- Two ways to leave a story half done (`wip` for a review RLOQ, SUBMITTED with fix): Nicolas reads two states. Mitigated by one report line each.
- A fix opened and never closed blocks the epic's delivery silently: the gate line names it.

**Décision (autonome):** accept; no auto-closure.

**Rationale:** closing is the owner's act, as for any fix.

---

## 11. Boundaries

Zoom: the packages of the plugin. Agents are prose files; their API is their prompt and final message.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified: submit-with-fix]
      │ read
      ├──────────→ package `skills` [modified: submit-with-fix]
      │ read
      ├──────────→ package `references` [modified: submit-with-fix]
      │ CLI
      └──────────→ package `go` [modified: submit-with-fix]
```

### library API of package `agents` — modified

Boss (Stop list, Phase 6 step 5, Phase 8), storyman (`done`), epicman (`done`), donebot, fixman (unchanged except the story link, see Gap-SUBMITFIX-2).

```ts
type FixEntry, Story

interface OpenFixReader {
  /** entries of the epic's fix document naming the story, `- Fixed:` empty */
  openFixesOf(story: Story): FixEntry[];
}
```

`OpenFixReader` is a role the three done paths share; it is a reading rule in three prompts, not code. Names are new; the existing names are `rbc:storyman done`, `rbc:epicman done`, `rbc:donebot`.

### library API of package `skills` — modified

`skills/compound-routine/references/fix-loop.md` (§Ladder, nicolas rung) and `ubiquitous-language.md` (entry "submitted with fix"), `SKILL.md` (Done step).

### library API of package `references` — modified

`references/boss/delivery.md` §Merge gate: a rule for the open fix.

### CLI API of package `go` — modified

```
rbc harness check gate --epic <path>   // a new stop line: fix: open <key>
rbc harness stop --motive <n>          // unchanged, not called on a submit with fix
```

The run state counts the stories submitted with fix; its command name is the design's. The gate in `go/internal/harness` is the existing home of `ci` and `registry`.

Dependencies go one way: agents to skills, references, go; nothing depends on an agent.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update submit-with-fix avec brainstorm`: replace stale words (checker, doneman, Mode condition, epic submit), split AC-6, restrict AC-1 to a story with an implementation commit, fold the arbitrated entries.
- `rbc:designman` after: shape the gate line, the run state counter and the story-to-entry link.
- Check with the drop-batches design that a SUBMITTED story with an open fix passes its readiness test.
