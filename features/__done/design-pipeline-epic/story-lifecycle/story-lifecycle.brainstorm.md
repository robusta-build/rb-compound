---
lastUpdate: '2026-09-27'
feature: story-lifecycle
infix: STORYLIFECYCLE
---
# Brainstorm : Story lifecycle, from READY to DONE

**Participants :** bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/design-pipeline-epic/story-lifecycle/story-lifecycle.story.md`. Epic: `design-pipeline.epic.md` (Infix DESIGNDOC).

This brainstorm follows the role the story gives it (AC-STORYLIFECYCLE-5): it challenges the story's Acceptance Criteria and proposes the missing business edge cases to storyman. It writes no `R-` — requirements belong to designman — and no BR.

---

## Acceptance Criteria challenge

The story's seven AC, read as the QA of the Three Amigos.

- AC-STORYLIFECYCLE-1 (ready): sound. Two holes: which documents "no open Gap" covers (see OQ-STORYLIFECYCLE-6), and whether "a design file" means any design file or an APPROVED one (see OQ-STORYLIFECYCLE-4).
- AC-STORYLIFECYCLE-2 (done): "signalé sans bloquer" reads two ways — the Status flips despite a failed check, or the Status stays and nothing downstream waits. See OQ-STORYLIFECYCLE-5. `develop` does not exist in this repository, see Gap-STORYLIFECYCLE-1.
- AC-STORYLIFECYCLE-3 (AC in the story): the story breaks its own rule. It carries 7 AC and none of them is the single AC that exposes the main business edge cases; each AC carries its own failure clause instead.
- AC-STORYLIFECYCLE-4 (designman cites): sound, and testable by grep (no `AC-` line in the design file that is not in the story).
- AC-STORYLIFECYCLE-5 (bsman as QA): sound. This brainstorm is its first run.
- AC-STORYLIFECYCLE-6 (bulkman ready/done): collides with bulkman's golden rules, see Gap-STORYLIFECYCLE-3.
- AC-STORYLIFECYCLE-7 (UL): a documentation outcome, already carried by the `ubiquitous-language.md` bullet of Documentation updates. As an AC it duplicates the plan; it also names states that do not exist (Gap-STORYLIFECYCLE-2).

Proposed to storyman:

- Drop AC-STORYLIFECYCLE-7 (the Documentation updates bullet covers it) and use the freed slot for the one edge-case AC, so the story passes its own AC-STORYLIFECYCLE-3.
- The edge-case AC gathers the business cases below: a story refined after READY goes back to ACTIVE when its scope or its AC change; a story coded without ever being READY lands unchanged; `storyman done` on a story that is not LANDED changes nothing and says so; a LANDED story whose commit sits on an unmerged branch is not DONE; a legacy story with a Definition of done and no AC is not READY, and "no AC" is what the output names.

---

## 1. Product Role

**Problème:** the story Status is binary; nothing tells "ready to code" nor "really finished".

**Décision (autonome):** storyman carries four states on the story's `**Status :**` line, and two new modes, `ready` and `done`, each checking one named list (the Definition of Ready and the Definition of Done). They inform; they never gate another step. It is not a workflow engine, not a permission system, and not a replacement for doneman's own checks.

**Rationale:** the header line already greps without opening the file; two more tokens cost nothing and feed `nxt` directly.

---

## 2. Target Audience

**Décision (autonome):** one persona, the Compound maintainer (Nicolas), reading `nxt` output and story headers; secondary readers are the agents that grep the Status (`nxt`, doneman, bulkman, epicman's story list).

**Rationale:** Compound is a single-maintainer framework; the agents are the heaviest readers of the Status line.

---

## 3. Core Problem

**Problème:** two blind spots. Before code: an ACTIVE story with an APPROVED design and one with nothing look the same. After land: land can precede push and merge, so LANDED does not mean the code is on the integration branch, tested and documented. A third problem rides along: the AC are born in the design file, while the norm gives them to the product owner.

**Décision (autonome):** solve the two blind spots with READY and DONE, and move the AC upstream into the story, designman citing them verbatim.

**Rationale:** each problem maps to one state or one ownership move; nothing else is needed.

---

## 4. Unique Value Proposition

**Options considérées:**
- A: states on the story (the story's choice).
- B: derive readiness and doneness on the fly in `nxt` from the other documents, no new state.

**Décision (autonome):** A.

**Rationale:** B recomputes the same checks on every `nxt` and leaves no dated trace; a state written once is cheaper to read and records when the check passed.

---

## 5. Functional Scope

**Décision (autonome):**

- In: the four states and their two new modes; AC moved into the story (3 to 7, Given/When/Then, business language, one edge-case AC, no Definition of done section); designman citing AC and listing business edge cases for tddman; bsman and the `brainstorm` skill as QA (no `R-`, BR only as an Open Question on a policy change); bulkman ready/done on an epic; doneman accepting a DONE story as well as a LANDED one; the four documentation locations of the story.
- Out: any migration sweep of existing stories. A story with a Definition of done converts to AC on its next `storyman refine`, the same way entry keys were added without a sweep.
- Out: making READY or DONE a precondition of anything. Code starts on an APPROVED design, not on a READY story.

The two paths to the code:

```
  Story Status. READY is a detour that informs, never a gate.

             storyman ready
  ACTIVE ──┬───────────────→ READY ──┐
           │                         ├──→ code ──→ LANDED ──→ DONE
           └─────────────────────────┘    storyman land  storyman done
                  (ready never run)

  refine changing scope or AC on READY, LANDED or DONE ──→ ACTIVE
```

**Rationale:** the story states that ready and done never block; the figure makes the optional branch explicit so no agent reads READY as mandatory.

---

## 6. Core Features

AC are the story's; they are cited, not rewritten. Each feature lists the edge case this brainstorm adds.

### Feature: `storyman ready`

**Capability:** checks the Definition of Ready (design file, AC, no open Gap) and flips ACTIVE → READY, or names what is missing.

**Acceptance Criteria:** AC-STORYLIFECYCLE-1, plus:
- Given a READY story, When `storyman refine` changes its scope or one of its AC, Then the Status returns to ACTIVE with a dated line in Décisions.
- Given a legacy story with a Definition of done and no AC section, When `storyman ready` runs, Then the Status stays ACTIVE and the output names "no Acceptance Criteria".

**Test Approach:** dry runs on the live stories of this epic (land-closure, design-lifecycle, this story), checked by grep on the Status line and on the output.

---

### Feature: `storyman done`

**Capability:** checks the Definition of Done (commit on the integration branch, tests green, documentation delivered, no open fix) and flips LANDED → DONE with the commit reference.

**Acceptance Criteria:** AC-STORYLIFECYCLE-2, plus:
- Given an ACTIVE or READY story, When `storyman done` runs, Then the Status does not move and the output says the story is not LANDED.
- Given a DONE story, When fixman opens a bug naming the feature, Then the story Status is not rewritten; DONE stays a dated observation, and doneman's own check sees the open fix.

**Test Approach:** runs on a LANDED story of this repo whose commit is on `main`, and on one whose commit only exists on a feature branch.

---

### Feature: AC in the story

**Capability:** storyman refine writes 3 to 7 AC in the story, in business language, one of them for the main edge cases; the Definition of done section disappears; land's Livré takes the AC from the story instead of the design file.

**Acceptance Criteria:** AC-STORYLIFECYCLE-3, plus:
- Given a story landed after this change, When land writes Livré, Then its Acceptance Criteria are the story's AC verbatim, and its Requirements still come from the design file.

**Test Approach:** refine on a fixture story, count of `AC-` lines, grep for the absence of `## Definition of done`.

---

### Feature: designman cites the AC

**Capability:** designman cites the story's AC verbatim, writes none, and lists the business edge cases tddman must test.

**Acceptance Criteria:** AC-STORYLIFECYCLE-4, plus:
- Given a story without an AC section, When designman writes the design file, Then it writes no AC and raises a Gap pointing at the story.

**Test Approach:** diff of the `AC-` lines between story and design file on one feature of this epic.

---

### Feature: bsman and the `brainstorm` skill as QA

**Capability:** the brainstorm challenges the story's AC and proposes missing edge cases; no `R-`; a BR only on a company policy change, always as an Open Question.

**Acceptance Criteria:** AC-STORYLIFECYCLE-5.

**Test Approach:** grep on the next brainstorm produced: zero `R-` line, zero `BR-` outside `## Open Questions & Gaps`.

---

### Feature: bulkman ready / done

**Capability:** runs ready or done over every story of an epic and reports story by story.

**Acceptance Criteria:** AC-STORYLIFECYCLE-6, plus:
- Given an epic where one story passes and another misses its design file, When bulk ready runs, Then the first flips to READY, the second stays ACTIVE, and the report names both.

**Test Approach:** depends on Gap-STORYLIFECYCLE-3; if it lands in `bulker`, vitest specs on fixture epics, as the existing `bulk-roundtrip.spec.ts`.

---

## 7. Critical Edge Cases

**Décision (autonome):** the business edge cases are listed in the AC challenge above and in Axis 6. Three more concern the pipeline itself:

- A feature with no story (the `roadmap-skill` precedent) has no lifecycle state at all; its design file's IMPLEMENTED is the only signal. ready and done do not apply and say so.
- A story in an epic's `__future/` is ignored by bulk ready/done, as epicman already ignores it.
- land on a READY story and land on an ACTIVE story behave the same; land does not check READY.

**Rationale:** these are the cases where a new state could be read as a gate; each one is closed by stating it does not apply.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Status grammar: the state token comes first on the first `**Status :**` line, alone, everything else in a parenthesis, as designman's grammar already does: `READY (2026-09-27)`, `DONE (2026-09-27, commit abc1234 on main)`. `grep -m1` stays decisive.
- Idempotence: running ready or done twice writes nothing the second time.
- No commit, ever; both modes propose nothing either, since they write one line.
- storyman keeps writing one file; ready and done touch only the story's Status line (and Décisions for a return to ACTIVE).

**Rationale:** the same constraints land already lives by; reusing them costs no new rule.

---

## 9. External Dependencies

**Décision (autonome):**

- git: `git branch --contains <sha>` against the integration branch for done.
- `checker` skill for "tests green"; it is project-specific, which is why done's test check cannot move into a TypeScript CLI (see Gap-STORYLIFECYCLE-3).
- `*.fix.md` files (fixman) for "no open fix": an entry naming the feature with an empty `Fixed:` field.
- land-closure must land first (the story's own dependency): ready and done rewrite storyman next to §land.

**Rationale:** everything is already in the repository; no new tool.

---

## 10. Major Risks

- Drift between three copies of the same list: storyman done, bulk done and doneman check the Definition of Done. The story accepts the doneman duplication; a third copy in `bulker` would be one too many unless storyman calls it. Mitigation: the lists are written once in `agents/storyman.md` §ready/§done, and doneman and bulker point to them.
- READY read as a gate by a future agent (boss, nxt): the "never blocks" rule must be written in the UL entry, not only in storyman.
- The AC move changes land's Livré source: a land run on a story written before the change finds its AC in the design file only. Land must accept both sources.
- Scope creep: seven AC over five agents, a CLI and two docs. The feature may deserve two stories (lifecycle states; AC ownership). Kept as one: the AC in the story are what ready checks, the two halves do not ship separately.

**Décision (autonome):** keep the story whole, write each checklist once.

**Rationale:** splitting would ship a ready mode that checks AC the story does not yet carry.

---

## 11. Boundaries

An agent's invocation is treated as a CLI API: invocation, outcome, output. Dependencies go one way: bulkman → bulker; storyman, doneman → git, checker, fix documents; nothing depends on `nxt`.

### CLI API of agent `storyman` — modified

- `storyman ready <feature>` · new — checks the Definition of Ready, flips ACTIVE → READY or names what is missing
- `storyman done <feature>` · new — checks the Definition of Done, flips LANDED → DONE with the commit, or names the failing checks
- `storyman refine` · modified — writes the AC section, no Definition of done; returns READY/LANDED/DONE to ACTIVE on a scope or AC change
- `storyman land` · modified — takes Livré's AC from the story; proposes `storyman done` next to `doneman`

### CLI API of app `bulker` — modified

Client code: agent `bulkman`.

- `bulker ready <target>` · new — runs the mechanical Definition of Ready on each story of the epic, edits each passing Status line, reports per story
- `bulker done <target>` · new — see Gap-STORYLIFECYCLE-3 for what it may and may not flip

### CLI API of agent `bulkman` — modified

- `bulkman ready <epic>` · new — resolves the epic, runs `bulker ready`, reads the report back
- `bulkman done <epic>` · new — same, with `bulker done`

### CLI API of agent `doneman` — modified

- `doneman <feature>` · modified — accepts a story `LANDED` or `DONE`; its check list stays its own

### CLI API of agent `designman` — modified

- `designman <story>` · modified — cites the story's AC verbatim, writes none, lists business edge cases for tddman

The two routes for bulk ready, which Gap-STORYLIFECYCLE-3 arbitrates:

```
  bulk ready on one epic: who edits each story's Status line.

  A  bulkman ──→ bulker ready <epic> ──→ one Status edit per story
                 deterministic checks, preflight, no agent called

  B  main agent ──→ storyman ready <story>, once per story ──→ edit
                    bulkman left out; one LLM run per story
```

---

## Open Questions & Gaps

- Gap-STORYLIFECYCLE-1: AC-STORYLIFECYCLE-2 looks for the commit on `develop`, but this repository only has `main`; the story names no rule for projects without `develop`.
- Proposition: done checks the integration branch — `develop` when it exists, otherwise `main`, otherwise `master` — and writes the branch name in the Status parenthesis.
- Rationale: the first project to run `storyman done` is this one, and a hardcoded `develop` would report every commit as missing.
- Resolution: lgtm ; may look into the CLAUDE.md ofthe current project

- Gap-STORYLIFECYCLE-2: AC-STORYLIFECYCLE-7 asks the UL to list the states of the epic and of the brainstorm, but neither document carries a Status line today (the epic header has Epic and Infix only; brainstorms have none).
- Proposition: the UL lists the states of the story and of the design file, and says in one line that the epic and the brainstorm have no Status: the epic reads its stories' states, the brainstorm is a one-shot.
- Rationale: inventing two statuses to satisfy a glossary line would create states no agent writes.
- Resolution: lgtm. We create a new paragraph Status

- Gap-STORYLIFECYCLE-3: AC-STORYLIFECYCLE-6 gives bulkman a ready and a done mode, but bulkman never writes a file and never calls another agent; flipping Status lines needs one or the other.
- Proposition: route A of the Axis 11 figure. `bulker` gains `ready` and `done` subcommands; `bulker ready` flips READY on the mechanical checks; `bulker done` checks commit, documentation and fixes, flips nothing, and lists the `storyman done <story>` runs that remain, because "tests green" needs the project's checker.
- Rationale: bulkman's two golden rules survive, `bulker` already edits source documents under a preflight, and a DONE flipped without running the tests would state something false.
- Resolution: Why `bulker` and not `bulkman` ? Changing only the status line is totally ok. Also it will make a report for each story

- OQ-STORYLIFECYCLE-4: does READY require the design file to be APPROVED, or only to exist?
- Proposition: APPROVED. A DRAFT design leaves the story ACTIVE, and the output names "design file DRAFT".
- Rationale: `nxt` will read READY as "ready to code", and implementation starts on APPROVED only; a READY story on a DRAFT design would be listed as codeable when it is not.
- Resolution: lgtm

- OQ-STORYLIFECYCLE-5: when a done check fails, does the Status flip to DONE with a warning, or stay LANDED?
- Proposition: it stays LANDED and the output names the failing checks. "Never blocks" means nothing downstream waits on DONE: doneman runs its own list.
- Rationale: it mirrors AC-STORYLIFECYCLE-1 for ready, and a DONE with red tests is a false header that `nxt` would trust.
- Resolution:  lgtm

- OQ-STORYLIFECYCLE-6: "no open Gap" for READY — in which documents?
- Proposition: the story and the design file; the brainstorm is excluded.
- Rationale: a brainstorm is never updated after the fact and its arbitrations flow downstream, so its Gaps never close; counting them would keep a story out of READY forever.
- Resolution: lgtm

---

## Next Steps

- Lift the dependency: `storyman land land-closure` first.
- `storyman refine story-lifecycle`: drop AC-STORYLIFECYCLE-7, add the edge-case AC proposed above.
- Arbitrate the six entries above, alone or through `bulkman refresh design-pipeline-epic`.
- `designman features/design-pipeline-epic/story-lifecycle/story-lifecycle.story.md` once the Gaps are arbitrated.
