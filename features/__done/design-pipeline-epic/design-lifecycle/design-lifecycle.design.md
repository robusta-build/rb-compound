---
lastUpdate: '2026-08-11'
feature: design-lifecycle
infix: DESIGNSTATE
status: APPROVED
statusDate: '2026-08-11'
sources: '[design-lifecycle.story.md](design-lifecycle.story.md), [design-pipeline.epic.md](../design-pipeline.epic.md), [roadmap-skill.design.md](../roadmap-skill.design.md) (catch-up target). No brainstorm, no bulk for this epic.'
---
# Design: the design doc gains IMPLEMENTED

Status note: validated by the human

## Goal

Add a third value, IMPLEMENTED, to the `**Status:**` line of a `*.design.md`, so a document whose code exists stops being indistinguishable from one still waiting for its implementation. The state is written by the main agent after the implementation commit; `designman` keeps the body and never writes it.

This amends the epic decision of 2026-07-31 ("le design doc est un handoff figé dont `designman` est le seul propriétaire") without erasing it: the invariant survives, and it is the body that stays frozen — interfaces, R-/AC-, constraints. Only the status line changes hands. The why lives in the story; this document carries the contracts.

## Ubiquitous Language

This feature is instruction-layer: what it creates and modifies are prompt-file contracts and grep signals, not code APIs. Terms are those of `ubiquitous-language.md`, next to the repo README.

- Status — the header line that greps without opening the file. Today "binary", DRAFT then APPROVED; this feature makes it a three-rung ladder. The glossary entry is already scheduled for rewrite by the story's Documentation updates.
- IMPLEMENTED — new term: the design doc's state once the code exists. It is a state of the document, not of the story, and not a progress measure.
- land, done is a location, integrator — used unchanged. LANDED stays the story's status, `__done/` stays a place; neither joins this ladder.
- main agent — used as the story uses it, the non-delegated agent running the session. Absent from the glossary (Gap-DESIGNSTATE-1).

## Interfaces

Contracts here are lines of markdown that other agents read, plus the greps run over the `features/` tree. Real file paths and real current wording, so the edits land on the right lines.

### The `Status` line of a `*.design.md`

Exactly one such line per file, in the header block, on one line, never wrapped.

```
**Status:** DRAFT
**Status:** APPROVED (<YYYY-MM-DD> — validated by <who>)
**Status:** IMPLEMENTED (<YYYY-MM-DD>, commit <sha>)
```

- The state token comes first and alone, right after `**Status:** `, so `grep '^\*\*Status:\*\* IMPLEMENTED'` decides without opening the file. Anything else lives inside the parentheses, and the parenthetical never carries a state (that is exactly the defect this feature fixes).
- Ladder: DRAFT → APPROVED → IMPLEMENTED. One transition per rung, no return path inside a cycle, no fourth value.
- Writers: DRAFT by `designman`; APPROVED by the human, or by `boss` self-approving and logging it; IMPLEMENTED by the main agent, whichever sub-agent wrote the code.
- IMPLEMENTED carries its date, and the commit when it is known — it is normally written just after the implementation commit, so the sha exists. Date alone when the code did not land as one identifiable commit. No back-fill obligation.
- The line carries the current state only. Earlier states are git history, not header archaeology.
- What IMPLEMENTED does not carry: no percentage, no per-requirement table, no `⏳🧪✅`, no re-opened Progress section. The code is the reference.

### Ownership: body versus status line

- `designman` owns the body — Goal through Open Questions & Gaps — and the DRAFT value: the template is born DRAFT, and `designman update` resets to DRAFT when contracts change, which re-enters the ladder for a new cycle. `designman` never writes APPROVED and never writes IMPLEMENTED.
- The main agent owns the status line from APPROVED onward, and touches nothing else in the file. One line, one word plus its parenthesis.
- `tddman` and `codeman` write neither: unchanged on this point, per the 2026-07-31 decision.
- Same narrow-easing pattern as `storyman` → `ROADMAP.md` in land mode and `epicman` → `business-rules.md`: a single named file, a single named reason, written into the agent's own rules. The easing runs the other way here — not an agent gaining a second file, but the main agent gaining one line of a file an agent owns.

### `nxt` grep signals — `CLAUDE.md` §nxt behavior

Current signal line: `- Design docs: **Status:** DRAFT|APPROVED in *.design.md`.

- The signal lists the three states: `DRAFT|APPROVED|IMPLEMENTED`.
- Group 1 gains a reading: design IMPLEMENTED with an ACTIVE story beside it means implemented, awaiting user validation or `storyman land`. This is the signal group 1 was describing without being able to detect.
- Group 1 gains the soft net: a design doc still APPROVED whose feature directory already carries commits surfaces as a status not advanced. It is a suspicion, not a verdict — a commit on the directory may be the design doc itself.
- Group 2, ready to code, matches APPROVED only. IMPLEMENTED is excluded: token match, not prefix match.
- Cost: every signal stays a cheap grep except the soft net, which costs one `git log` per candidate feature. Accepted, arbitrated in the story.

### `skills/roadmap/SKILL.md` — status derivation

Current rule, evaluated after `on_hold:` and after the delivered branch: `- Story ACTIVE, or a .design.md present (DRAFT or APPROVED) → wip.`

- IMPLEMENTED with an ACTIVE story beside it → `wip`. The story is the pending part; the item is not delivered.
- IMPLEMENTED with no story beside it → delivered, joining `__done/` and story LANDED in that branch: removal proposed, never silent. This is the `roadmap-skill` case, delivered without a story.
- Story ACTIVE, or a `.design.md` in DRAFT or APPROVED → `wip`, unchanged.
- Branch order matters: `on_hold:` first, then delivered, then `wip`.

### `storyman land` — the check and its report

- Land reads the design doc's status alongside the R-/AC- it already reads there.
- IMPLEMENTED → nothing to report.
- Still APPROVED → one report line saying the design doc status was not advanced. Land proceeds: the check never blocks, exactly like the Documentation updates check of step 4.
- `storyman` does not write the design doc. Its single-file rule keeps its one exception, the `ROADMAP.md` removal.

### `agents/boss.md` — end of the implementation cycle

- Symmetric to Phase 4 step 2, where `boss` flips DRAFT → APPROVED and logs the self-approval.
- The flip to IMPLEMENTED happens after Phase 7, the commit — that is where the sha exists — and is logged the same way. A `wip(...)` commit for an incomplete implementation is not IMPLEMENTED.

### Catch-up: `features/design-pipeline-epic/roadmap-skill.design.md`

Line 6 today reads APPROVED, dated 2026-07-29, with "implemented the same day" trailing inside the same parenthesis.

- It becomes `**Status:** IMPLEMENTED (2026-07-31, commit d6f81ff)`. The date is the commit's, from git — "the same day" was inaccurate: approval was 2026-07-29, `feat(roadmap): turn the roadmap agent into a skill` is dated 2026-07-31.
- The implementation claim leaves the free-text parenthesis, which is the concrete instance of the gap this feature closes.

## Technical Constraints

- These are markdown prompt files read by an LLM. Every contract above is a convention carried by prose and by cheap greps, never by code: no hook, no schema, no CI validates a status line, and no tool can refuse a bad one.
- What that buys: zero infrastructure, an instant one-line diff, greppability from any shell, and portability to any project that copies the pipeline.
- What it cannot buy: a forgotten transition is a real and accepted failure mode. The two soft nets are mitigations, not guarantees, and neither blocks anything.
- The token-first grammar is the only thing standing between the ladder and a relapse into free text. It is a writing rule, so it needs to be stated where the writers read: `designman` template, Code Routine, `boss`.
- `git log` cost of the soft net: one subprocess per candidate feature, only inside the group-1 sweep of `nxt`, with false positives accepted by design.
- Language split of the files touched: `agents/designman.md` and `agents/storyman.md` are French and stay French; `agents/boss.md`, `skills/roadmap/SKILL.md` and `CLAUDE.md` are English. The state tokens are uppercase English everywhere, in both.

## Requirements

Each requirement names the file that carries it. No BR is cited: `business-rules.md` is bootstrapped empty and holds no validated rule to date.

- R-DESIGNSTATE-01: rule 6 of `agents/designman.md` declares the ladder DRAFT → APPROVED → IMPLEMENTED and drops "statut binaire … c'est le seul état du document" — `agents/designman.md`.
- R-DESIGNSTATE-02: `designman` writes DRAFT only — template born DRAFT, update mode resetting to DRAFT when contracts change — and never writes APPROVED or IMPLEMENTED — `agents/designman.md`.
- R-DESIGNSTATE-03: the status line grammar puts the state token first and alone, with an optional parenthesis; IMPLEMENTED carries its date and the commit when known — `agents/designman.md` (template), `CLAUDE.md`.
- R-DESIGNSTATE-04: IMPLEMENTED is the terminal rung of the cycle, with no percentage, no per-requirement table and no `⏳🧪✅` in any form; a later contract change re-enters at DRAFT through `designman update` — `agents/designman.md`.
- R-DESIGNSTATE-21: the ownership split is written black on white — `designman` owns the body, the main agent owns the status line — citing the `storyman`/`ROADMAP.md` and `epicman`/`business-rules.md` precedent — `agents/designman.md`.
- R-DESIGNSTATE-22: `agents/tddman.md` and `agents/codeman.md` stay unchanged on this point and keep not writing the design doc — no edit.
- R-DESIGNSTATE-23: the Code Routine places the transition after the implementation commit, status line carrying the date and the commit when known — `CLAUDE.md` §Code Routine.
- R-DESIGNSTATE-24: `boss` flips APPROVED → IMPLEMENTED at the end of its implementation cycle, once the commit exists, and logs it as it logs its self-approval — `agents/boss.md`.
- R-DESIGNSTATE-41: the design-doc signal of §nxt behavior lists the three states — `CLAUDE.md`.
- R-DESIGNSTATE-42: group 2 "ready to code" matches APPROVED only and excludes IMPLEMENTED — `CLAUDE.md`.
- R-DESIGNSTATE-43: group 1 reads design IMPLEMENTED with an ACTIVE story as implemented, awaiting validation or land — `CLAUDE.md`.
- R-DESIGNSTATE-44: group 1 surfaces a design APPROVED whose feature directory already carries commits as a status not advanced, at the cost of one `git log` per candidate and with false positives accepted — `CLAUDE.md`.
- R-DESIGNSTATE-61: the derivation reads IMPLEMENTED with an ACTIVE story as `wip`, and IMPLEMENTED with no story as delivered with removal proposed, never silent — `skills/roadmap/SKILL.md`.
- R-DESIGNSTATE-62: `storyman land` checks the design doc status and reports a status left at APPROVED without blocking the land and without writing the design doc — `agents/storyman.md`.
- R-DESIGNSTATE-81: the catch-up sets `roadmap-skill.design.md` to IMPLEMENTED with the commit date and sha, and the implementation claim leaves the APPROVED parenthesis — `features/design-pipeline-epic/roadmap-skill.design.md`.
- R-DESIGNSTATE-82: out of scope and untouched — `commands/concept.md` and `commands/migrate.md`, whose IMPLEMENTED comes from the abandoned PRD format and is tracked as epic items 4 and 7; LANDED and ARCHIVED do not join the ladder.

## Acceptance Criteria

Cast: Arabica implements, Moka designs, Ristretto runs `nxt`, Lungo lands, Kopi keeps the roadmap.

- AC-DESIGNSTATE-01: Given Moka greps `**Status:** IMPLEMENTED` over `features/`, when the sweep runs, then every implemented design doc matches on the first token of its status line and no file has to be opened.
- AC-DESIGNSTATE-02: Given Arabica opens a design doc after implementation, when she reads it end to end, then the document carries no percentage, no per-requirement table and no `⏳🧪✅` — only the status line moved.
- AC-DESIGNSTATE-21: Given Arabica has just committed the implementation of a feature whose design doc reads APPROVED, when she closes the implementation cycle, then the status line reads IMPLEMENTED with that date and that commit, and no other line of the file changed.
- AC-DESIGNSTATE-22: Given Moka runs `designman update` on an IMPLEMENTED design doc whose contracts changed, when `designman` rewrites the body, then the status returns to DRAFT, and `designman` has written neither APPROVED nor IMPLEMENTED anywhere.
- AC-DESIGNSTATE-41: Given Ristretto runs `nxt` on a repo holding an ACTIVE story whose design doc is IMPLEMENTED, when the signals are collected, then the feature appears in group 1 as implemented and awaiting validation or land, and never under ready to code.
- AC-DESIGNSTATE-42: Given Ristretto runs `nxt` on a feature whose design doc is still APPROVED while its directory already carries commits, when the signals are collected, then group 1 surfaces it as a status not advanced, worded as a suspicion.
- AC-DESIGNSTATE-61: Given Kopi runs `roadmap sync` on a feature whose design doc is IMPLEMENTED with no story beside it, when the derivation runs, then the item is reported delivered with a removal proposed rather than removed; with an ACTIVE story beside it, the item stays `wip`.
- AC-DESIGNSTATE-62: Given Lungo runs `storyman land` on a feature whose design doc is still APPROVED, when the land completes, then the story is LANDED, the report names the design doc left at APPROVED, and the design doc file is untouched.
- AC-DESIGNSTATE-81: Given Arabica reads `roadmap-skill.design.md` after the catch-up, when she looks at its header, then the status reads IMPLEMENTED with the commit date and sha, and no parenthesis smuggles an implementation claim into APPROVED.

## Open Questions & Gaps

- Gap-DESIGNSTATE-1: `main agent` is not a term of `ubiquitous-language.md` (§Actors defines agent, skill, command only), yet this design makes it the named owner of the status line.
- Proposition: add `main agent` to §Actors in the same pass docman already makes on that file for the Status entry — the non-delegated agent running the session, as opposed to a sub-agent called through the Task tool.
- Rationale: an ownership contract that names an undefined actor is unenforceable prose, and the file is already open for this feature.
- Resolution: lgtm, add it as UL

- Gap-DESIGNSTATE-2: `README.md:83` enumerates the delivery signals — "done is a location (`__done/`) and a story status (LANDED)" — while R-DESIGNSTATE-61 adds one: a design doc IMPLEMENTED with no story. The story's Documentation updates plan lists README §designman and `ubiquitous-language.md`, not this sentence.
- Proposition: add `README.md` §roadmap to the story's Documentation updates plan, one clause on the new derivation branch; `storyman refine` owns that edit, not this design doc.
- Rationale: the sentence becomes an incomplete enumeration the day the derivation ships, and an incomplete enumeration in the public description is how the last gap was born.
- Resolution: lgtm
