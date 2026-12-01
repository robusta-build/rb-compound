---
lastUpdate: '2026-12-01'
feature: drop-batches
infix: DROPBATCHES
---
# Brainstorm: drop-batches

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Ground read in the code as it is after the six SUBMITTED stories: remove-boundaries-gate, agent-levels, drop-archiman, tdd-review-loop, submit-with-fix, definition-of-done. The story still names `codeman`, `doneman`, `archiman` and its `Dep 2`, `Dep 3` are met: storyman folds them (see Next Steps).

---

## Acceptance Criteria challenge

What the code says today (`agents/boss.md`, `go/internal/harness`, `go/internal/hook`):

- `boss.md` carries the lock, the current batch, `boss <epic> batch <Bn>`, `harness write --preset atw --batch <batch>`, pmf `--batch <Bn>`, `Outside batch`, and the report header "batch".
- Stop list §Rules: "a motive that touches one story stops the whole run, except the review RLOQ of Phase 6 step 6". Motive 7 "each stops the run" (agent BLOCKED, design check, submit that stops). Phase 6 step 6 skips dependants by "`## Dependencies` names it or the epic marks blocked by it": prose, to be replaced by `dependsOn`.
- `state.go`: `Batch` field, one `Stop *Stop` (motive and detail, no story); `store.go` compares `Batch` to resume or replace; `replay.go` launches with `Batch: "replay"`; `hook/atw.go` `atwTurnEnd` ends the turn on `hasValidStop` only; the budget stop (motive 7) is written by the hook.
- `go/internal/frontmatter`: `dependsOn` is an `epic` key only (`schema.go`), `grain` a required `.fix` key, `Grain` a marker.
- `rbc harness check fixes` and the `fix: open` gate line exist (submit-with-fix): a story submitted with an open fix is SUBMITTED.

Verdict per AC:

- AC-DROPBATCHES-1: testable (read À faire, run `frontmatter check` on a story with `dependsOn`), business language. Sufficient only if migration also covers "story to write" lines that have no frontmatter yet (edge case below).
- AC-DROPBATCHES-2: testable. Missing: the status test. A story at design DRAFT (rloq pending RLOQ) is not SUBMITTED, so its dependants wait; say it. "ACTIVE" excludes a story already SUBMITTED or DONE: say it picks only not-yet-submitted ones.
- AC-DROPBATCHES-3: testable with a three-story epic, story 1 stopped. Insufficient on which motives are story-scoped: today motive 7 "each stops the run" (Gap-DROPBATCHES-2). The "skipped" list must read `dependsOn` transitively, not `## Dependencies` prose.
- AC-DROPBATCHES-4: testable but its list is incomplete relative to the Stop list: motives 1, 2, 3, 5, 6 are run stops by nature; the AC names some by example only. Closed by Gap-DROPBATCHES-2.
- AC-DROPBATCHES-5: testable at Go level. Missing: how the state records a story stopped without a `harness stop`, the review RLOQ case that writes only a `wip` commit today (Gap-DROPBATCHES-3); resume key naming.
- AC-DROPBATCHES-6: testable by grep, but contradicts the epic itself (Gap-DROPBATCHES-1). Also reaches `go/` tests that pass `Batch: "B1"`: they are rewritten, not exempted (only fixtures are exempt; `harness/testdata` counts as fixtures).
- AC-DROPBATCHES-7: testable. Missing a repo-wide slug resolution rule (below).
- AC-DROPBATCHES-8: testable (unknown argument exit). Wording: `boss` is prose, not a binary: the testable half is `rbc harness write --batch B2` exiting non-zero and the agents carrying no `batch` grammar.
- AC-DROPBATCHES-9: testable by grep. `grain` appears in `go/internal/frontmatter` (schema, marker, tests) and `go/internal/frontmattercmd`; both covered by `go/`.

Business edge cases proposed to storyman, in Given/When/Then:

- Proposed to storyman: Given a story A stopped and a story B depending on A and on a submitted C, When the run continues, Then B is skipped and the report names A as the cause, not C.
- Proposed to storyman: Given a story X listed under `dependsOn` that sits in another epic, or in `__done/`, When the Boss picks, Then the slug resolves across `features/` (epic or not) and `features/__done/`; found nowhere reads unknown (AC-7).
- Proposed to storyman: Given an rloq run (no atw) where a story stops at design DRAFT on a pending RLOQ, When the run continues, Then its dependants are not coded, the independent stories are.
- Proposed to storyman: Given an À faire line "story to write" with a dependency, When storyman writes the story, Then the dependency lands in its `dependsOn` and the Boss never runs a story with no file.
- Proposed to storyman: Given a story submitted with an open fix (`rbc harness check fixes`), When its dependant starts, Then it runs and the report reads `inherits <key> from <story>`, as today.
- Proposed to storyman: Given a story that depends on itself, When the Boss picks, Then it is a cycle of one: stopped, others go on (AC-7 covers cycles; the self-loop is the cheapest case).
- Proposed to storyman: Given an interrupted run resumed with the same epic target, When `harness write` runs, Then stories already SUBMITTED are not redone and stopped stories keep their motive (reprise by target).
- Proposed to storyman: Given a run after the migration, When the Boss reads an epic whose À faire lines were reordered by a human, Then the order decides only between independent stories (no hidden dependency).

---

## 1. Product Role

Problem: batches add a lock, a current batch and state that depend on them, and one stopped story halts independent ones.

Decision (autonomous): the Boss runs a dependency graph of stories. It is a scheduler rule, not a planning feature: no priority field, no parallelism, one story after another as today.

Rationale: `dependsOn` already exists for epics, and the same reading rule is the simplest sound one.

Décision (autonome): as above.

---

## 2. Target Audience

Problem: who is affected.

Décision (autonome): Nicolas, the Boss in atw and pmf, epicman, storyman, fixman, the harness. No external user: the plugin is internal.

Rationale: no alias is acceptable because there is one maintainer and the four living epics are migrated in the same run.

---

## 3. Core Problem

Problem: in atw a motive that touches one story stops everything (`boss.md` Stop list §Rules), so independent stories are not delivered.

Décision (autonome): stop the story and its dependants only for story-scoped motives (OQ below), keep run stops for the rest.

Rationale: AC-DROPBATCHES-3 and 4 carry it.

---

## 4. Unique Value Proposition

Décision (autonome): fewer concepts (no batch, no lock, no grain), more delivered stories per atw run. Alternative considered: keep batches as optional labels, rejected by Nicolas in the story.

Rationale: a label with no rule is dead vocabulary.

---

## 5. Functional Scope

In: `dependsOn` on stories; Boss pick, skip and report; Stop list scoping; `harness write` without `--batch`; state per story; hook `atwTurnEnd`; replay; frontmatter `dependsOn` on `.story`, `grain` out of `.fix`; fixman one-mode; epicman migration of four epics; docs and `*.archi.md` prose edits (no agent maintains them since drop-archiman, so codebot edits them as ordinary files).

Out: priority field, parallel stories, `__done/`, `__future/`, any alias or compatibility read.

Décision (autonome): as listed.

Rationale: matches the story; the archi files are listed because they cite `--batch`, they stay hand-edited.

---

## 6. Core Features

### Feature: Dependency-driven pick

Capability: the Boss picks the next ACTIVE story whose `dependsOn` slugs are all SUBMITTED or DONE; ties by the order of À faire.

Acceptance Criteria: AC-DROPBATCHES-1, 2, 7 (from the story)
- Proposed to storyman: the edge cases above on slug resolution, self-loop, DRAFT-stopped dependency.

Test Approach: Boss prose checked by a replay of a recorded three-story epic (`rbc harness replay run`); pick-order and cycle detection in Go if the harness gains a reader of `dependsOn` (OQ-DROPBATCHES-5).

---

### Feature: Stop per story

Capability: a story-scoped motive stops the story, skips its transitive dependants, the run goes on; run motives end the run.

Acceptance Criteria: AC-DROPBATCHES-3, 4, 5
- Proposed to storyman: Given the review RLOQ unruled (tdd-review-loop), When it stops its story, Then the story is recorded stopped in the state like any other (Gap-DROPBATCHES-3).

Test Approach: Go unit tests of the state (stop per story, skipped derived, resume by target) written first by tddman; hook test that `atwTurnEnd` lets the turn end when every story is submitted, stopped or skipped and not before.

---

### Feature: Resume by target

Capability: `harness write` on the same target resumes, on another replaces; the target keys the run instead of `batch`.

Acceptance Criteria: AC-DROPBATCHES-5
- Proposed to storyman: see the resume edge case above.

Test Approach: Go tests on `Launch` outcomes Fresh, Resumed, Replaced; replay launched with the target instead of `Batch: "replay"`.

---

### Feature: Vocabulary removal and migration

Capability: no batch, no grain anywhere; epicman migrates four epics; fixman has one mode.

Acceptance Criteria: AC-DROPBATCHES-1, 6, 8, 9

Test Approach: grep tests (AC-6, 9), `rbc frontmatter check` on migrated epics and stories, `rbc harness write --batch B2` exit non-zero.

---

## 7. Critical Edge Cases

Listed in the AC challenge. Three need a decision beyond the AC: Gap-DROPBATCHES-1, OQ-DROPBATCHES-2, Gap-DROPBATCHES-3.

Décision (autonome): the story-to-write line carries its dependencies through epicman to storyman, and nothing else (OQ-DROPBATCHES-6).

---

## 8. Non-Functional Constraints

Security: unchanged, motives 1 to 3 stay run stops. Performance: reading the dependency graph of a dozen stories is negligible. Compatibility: none by design; a state file with a `batch` key is invalid and must be rewritten (`--reset`), see OQ-DROPBATCHES-4.

Décision (autonome): no compatibility code.

Rationale: the story forbids it and state files are run-scoped.

---

## 9. External Dependencies

None outside the repo. Internal: submit-with-fix (`harness check fixes`, SUBMITTED with open fix), tdd-review-loop (skip rule), agent-levels (names), drop-archiman (no archi maintainer), remove-boundaries-gate (no `Mode :`/`Path :`). All submitted: the story's Dep 1 to 3 are met, not open.

---

## 10. Major Risks

- The run that implements this story reads the very `Batch B12` lines it removes; the epic notes it, so the story lands last and the Boss reads the epic as it was at launch. The removal must be the last commit of the story.
- The story is on the hot path of the run: a bug in the state or in the hook leaves a run unable to end (`atwTurnEnd` loops). Go tests first (tddman) mitigate it.
- The recorded replays of boss-reduction (reprise AC-BOSSREDUCTION-5, still pending in À faire) use state with `batch`: a replay of an older run no longer loads. Fixtures are exempt from AC-6 but must be regenerated or the replay compares different formats.
- Epic readability: 12 stories without grouping, accepted by Nicolas.
- Prose and Go diverge: the Boss states a skip, the Go state does not hold it, hence the per-story state.

Décision (autonome): accept the risks, mitigate by order (Go test first, prose, migration last).

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: drop-batches]
      │ read
      ├───────────────→ package `references`  [modified: drop-batches]
      │ read
      ├───────────────→ package `skills`  [modified: drop-batches]
      │ CLI
      └───────────────→ package `go`  [modified: drop-batches]
```

Names checked against the code: `Stop`, `State`, `LaunchRequest{Preset, Batch, Epic}`, `Launch`, `atwTurnEnd`, `hasValidStop`, `schema.go` key tables, `marker.go`.

### CLI API of package `go` — modified

```
rbc harness write --preset <atw|pmf> --epic <epic> [--deliver <branch>] [--reset]   // --batch removed, target keys the run
rbc harness stop --story <story> --motive <n> --detail <text>                      // story-scoped; without --story, a run stop
rbc frontmatter check <target>                                                    // dependsOn on .story; grain gone from .fix
hook Stop atwTurnEnd                                                              // ends the turn when each story is submitted, stopped or skipped, or on a run stop
```

The current form is `harness stop --motive <n> --detail <text>`; the story's sketch writes `harness stop <story> <motive>`. Which one stays is OQ-DROPBATCHES-5 (decide, below).

### library API of package `harness` in package `go` — modified

```ts
type State, Stop, StoryRun, LaunchRequest

interface Store {
  Launch(req)      // resume on the same target, replace on another
  Stop(stop)       // a story stop or a run stop
  StoryStatus()    // running, submitted, stopped with motive, skipped
}
```

Client code: package `hook` and `cmd/rbc`. `Batch` is removed from State and LaunchRequest.

### library API of package `agents` — modified

Boss: pick by `dependsOn`, scoped Stop list, report header without batch. Storyman: `update <epic>`, writes `dependsOn`. Epicman: migration. Fixman: one document per owner. Dependencies: agents read skills, references and call the CLI; nothing depends on agents.

### library API of package `skills` — modified

`frontmatter.md` (`dependsOn` on `.story`, `grain` out), `headers.md`, `ubiquitous-language.md` (`dependsOn` of a story defined, `B-<INFIX>-n` and Grain out), routine, `commit`.

---

## Open Questions & Gaps

---

## Next Steps

- Run `rbc:storyman update drop-batches avec brainstorm` to: replace `codeman` by `codebot` and drop the `archiman` mention, drop Dep 2 and Dep 3 (met), add the proposed edge cases, adjust AC-6 and AC-8 per this challenge, and fold the resolved entries.
- designman: sketch of `State` per story and of the `Launch` outcomes.
- Order of delivery: Go test first (tddman), prose (codebot), epic migration last.
