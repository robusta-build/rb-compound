---
lastUpdate: '2026-08-11'
feature: design-progress
infix: DESIGNPROGRESS
status: APPROVED
statusDate: '2026-08-11'
sources: '[design-progress.story.md](design-progress.story.md), [design-pipeline.epic.md](../design-pipeline.epic.md), [design-lifecycle.design.md](../design-lifecycle/design-lifecycle.design.md) — the three-rung ladder this block sits on. No brainstorm, no bulk for this epic.'
---
# Design: the Progress block of a design doc under implementation

Status note: validated by lfg

## Progress — APPROVED 84%

```
 WIP  Requirements         ██████████████████░░  15/16
 WIP  Acceptance Criteria  █████████████░░░░░░░  6/9
```

## Goal

Give a design doc whose implementation has started one block that says, per group of Requirements, what is done and what is not — read at a glance on reopening, without opening the code or the tests. The block is an indicator with no authority: the code stays the reference, and the header `**Status:**` line stays the only state of the document.

This amends the epic decision of 2026-07-18 exactly as far as the story does and no further. What that decision killed stays dead: per-requirement state markers, a Progress table to resynchronise by hand, and the "Progress is truth" rule. What comes back is one derived view, on one document, while that document is being implemented. The why lives in the story; this document carries the rendering contract.

## Ubiquitous Language

Instruction-layer feature: what it creates are prompt-file contracts and a fixed-width rendering, not code APIs. Terms are those of `ubiquitous-language.md`, next to the repo README.

- Progress block — new term: the fenced, fixed-width, per-group view carried by a design doc under implementation, named after its `## Progress` heading. The story's Documentation updates already schedules its glossary entry in §States and locations, so it needs no Gap here.
- group — one row of the block: a `###` subsection of `## Requirements`, plus the trailing `Acceptance Criteria` row. The story's own wording ("groupe de Requirements"); it names a row, not a new pipeline artefact, so it stays out of the glossary.
- Status, DRAFT, APPROVED, IMPLEMENTED — used exactly as `design-lifecycle` defines them. The block is not a state and never stands in for that line.
- design doc, main agent, fold — used unchanged.

## Interfaces

Contracts here are lines of markdown that humans and LLMs read, plus the greps already run over the `features/` tree. The rendering is arbitrated (story OQ-DESIGNPROGRESS-1, resolved) and normative: it is a fixed-width block, so its column algebra is part of the contract.

### The section, and where it sits

A real `##` heading followed by exactly one fenced code block, placed between the header block and `## Goal`. The reader who reopens an interrupted document meets the status line, then the block, then the body.

````
## Progress — APPROVED 38%

```
      Registry                  ████████████████████  8/8    ✅
 WIP  F1 AMM Source UniV2       ██████████░░░░░░░░░░  2/4
 WIP  F2 CEX Orderbook Binance  █████░░░░░░░░░░░░░░░  1/4
 WIP  F3 Oracle Abstraction     ███████████████░░░░░  3/4
TODO  D2 Competition Detector   ░░░░░░░░░░░░░░░░░░░░  0/4
TODO  Acceptance Criteria       ░░░░░░░░░░░░░░░░░░░░  0/12
```
````

The rows are the arbitrated rendering, verbatim. Its heading read `ITERATING 42%` in the arbitrated sample: both values are legacy artefacts of the document it was lifted from. `ITERATING` is not a rung of the ladder in force — the ladder stays at three and this feature adds no fourth — and 42% was an unweighted mean of group percentages, which these counts do not produce — 14 items done of 36 is 38%.

The fence carries no language tag: a tag invites syntax highlighting, which recolours the gauge cells. A markdown table is excluded — §Large tables of the global `CLAUDE.md`, and the explicit request for a non-tabular visual.

The block lives exactly as long as the implementation does. It appears when implementation starts, which under the ladder in force means on an APPROVED document, and it disappears at IMPLEMENTED — deleted in the same edit that writes the status token, by the owner of the status line. At IMPLEMENTED every row would be closed and the block would repeat the status line at ten times the cost; and a frozen block on a document whose code keeps moving is precisely the stale table the 2026-07-18 decision removed. The historical snapshot git already keeps.

### The rows: one per group, in body order

- One row per `###` subsection of `## Requirements`, in the order those subsections appear in the body, then one final row labelled `Acceptance Criteria`.
- A `## Requirements` section with no subsections — the shape every design doc in this repo has today — yields a single row labelled `Requirements`, plus the `Acceptance Criteria` row.
- The label is the subsection heading text, verbatim, so a row is found in the body by searching its own label.
- `done` counts the `R-` entries of that subsection whose contract is implemented and whose tests pass, the same bar the implementer applies before proposing the commit; `total` counts the `R-` entries the subsection carries. The `Acceptance Criteria` row counts `AC-` entries the same way. The main agent evaluates that bar and refreshes the block right before proposing the commit, the moment where the information exists — `CLAUDE.md` §Code Routine step 6b.
- The block is the only place progress appears. No `R-` line, no `AC-` line, no heading in the body ever carries a state marker — the body stays the frozen handoff it has been since 2026-07-31.

### Row grammar: five columns, fixed width

Left to right, on every row:

- state prefix — 4 columns, right-aligned: `TODO` when `done` is 0, ` WIP` when `0 < done < total`, four spaces when the group is closed. Text, never an emoji (see Technical Constraints).
- two spaces.
- label — padded with spaces to the width of the longest label in the block.
- two spaces.
- gauge — exactly 20 cells, `█` (U+2588) filled and `░` (U+2591) empty.
- two spaces.
- count — `done/total`, padded to the width of the longest count string in the block.
- `✅` on closed groups only, after at least two more spaces. It is the one column with no alignment constraint against the rest: only closed rows carry it, so it aligns with the other closed rows and with nothing else.

No other marker anywhere on the row. The gauge already says "in progress" and "not started", so a second glyph for either would be noise; and there is no carry-over annotation (`R84 → V1`) — a requirement deferred to another scope leaves this document through `designman update`, not through a note in the margin.

### Gauge arithmetic

- Filled cells = `floor(done × 20 / total)`, then clamped to at least 1 when `done > 0`, and to at most 19 when `done < total`.
- 20 filled cells therefore mean closed, and 0 mean untouched — the two readings the eye takes first are exact, never a rounding artefact.
- Floor rather than round: a gauge that rounds up over-reports, and this view has no authority to over-report anything.

### The roll-up heading

`## Progress — <STATUS> <N>%`

- `<STATUS>` is the state token copied verbatim from the header `**Status:**` line, whatever that token is. The block prescribes nothing about the ladder, which stays at three rungs: a fourth one, if it is ever added, changes this line's content and not its contract.
- `<N>` = `floor(Σ done × 100 / Σ total)` over all rows, item-weighted, so a reader who adds the counts displayed below lands on the same number. 100% only when every group is closed.
- The heading is a copy, never a source. It is not a `**Status:**` line, so `grep -m1 '^\*\*Status:\*\*'` still decides the state without opening the file; if the two ever disagree, the header line wins and the block is stale.
- The percentage is the arithmetic of the counts shown under it and nothing else: no transition reads it, no check gates on it, no rule makes it true against the code.

### `agents/designman.md` — exclusions and template

- The hard exclusion of §"Le scope du design doc" currently bans progress tracking wholesale ("pas d'états ❌⏳✅, pas de tables Progress"). It gains the boundary: per-requirement states and Progress tables stay banned, the single Progress block is allowed while implementation runs.
- The normative render and the column grammar live in a dedicated §Bloc Progress section of the agent file. The template does not repeat them: it marks the block's place between the header and `## Goal` with a pointer to that section, since a document written by `designman` is a DRAFT and ships no block to render.
- Rule 6, which describes the IMPLEMENTED rung ("sans pourcentage, sans table par exigence, sans états `⏳🧪✅`"), stays true exactly as written and is not edited: the block is gone by the time that rung is reached. The exclusion above is the only line of the agent's contract this feature amends.
- A DRAFT never carries the block: nothing is implemented, every row would read `TODO 0/n`, and a block that says only "not started" costs context for no reading.
- `designman` never writes counts. When `designman update` resets a document to DRAFT because contracts changed, it deletes the block along with the cycle — group lists move with the contracts, and a block surviving a contract change is a stale block. Deleting is body ownership; counting belongs to the main agent.

### `CLAUDE.md` — §nxt behavior and §Code Routine

- §nxt behavior, design-doc signal: the block introduces a second place where a state token appears inside a design doc, so the signal states that the `## Progress — <STATUS> <N>%` heading is not a state, next to the clause already covering illustrative examples in the body. The grep is unchanged, groups 1 and 2 keep matching on the header line only.
- The block is deliberately not a `nxt` signal. `nxt` is the repo-wide view and already has one; the block is the single-document view, read after `nxt` has pointed at the document.
- §Code Routine carries the block on two steps, both owned by the main agent: 6b, between implementation and commit, where the block is refreshed while the implementation runs; and 7, where the edit that flips the status token to IMPLEMENTED deletes the block in the same pass. `designman`, `tddman` and `codeman` write neither.

### Files that do not change

- `agents/tddman.md` and `agents/codeman.md` are untouched. The block goes to the main agent, which already owns the status line right above it, so the downstream agents keep not writing the design doc and the decision of 2026-07-31 is not reopened.
- `commands/concept.md` and `commands/migrate.md` stay untouched, tracked as epic items 4 and 7. Their Progress tables, their six per-requirement states and their `ITERATING` are the abandoned format, and this block is not their return.
- `skills/roadmap/SKILL.md` and `agents/storyman.md`: nothing derives from the block. Delivery is still read on story LANDED, on `__done/`, and on the design doc's status line.

## Technical Constraints

- Fixed-width rendering. The state prefix is text because an emoji occupies two terminal columns where `WIP` occupies three: an emoji prefix shifts every following column by a different amount per row and the block stops aligning. This is the constraint that decided the form. `✅` is tolerated in the one position where nothing follows it to be misaligned, the end of a closed row.
- `█` and `░` are East Asian Ambiguous width: in a CJK locale a terminal may render them double-width. All 20 cells share that fate identically, so every row widens by the same amount and the alignment inside the block survives — the gauge is robust where an emoji prefix would not be.
- The block must survive a proportional-font renderer, hence the fence. Outside a fence, GitHub and most markdown viewers destroy the alignment that carries the whole reading.
- Context economy: one line per group, so the block costs six to ten lines. It stops paying for itself the day it costs more to read than the `## Requirements` section it summarises, which is the practical ceiling on how many groups a design doc should carry.
- These are markdown prompt files read by an LLM. No hook, no schema, no CI validates a row; a stale block is a real and accepted failure mode. That is precisely why the block is an indicator and never a contract, and why nothing downstream is allowed to read it.
- Language split of the files touched: `agents/designman.md` is French and stays French, `CLAUDE.md` is English. The block's tokens — `Progress`, `TODO`, `WIP` — are uppercase English everywhere, in both.

## Requirements

Each requirement names the file that carries it. No BR is cited: `business-rules.md` is bootstrapped empty and holds no validated rule to date.

- R-DESIGNPROGRESS-01: the view is one `## Progress` section holding a single untagged fenced block, placed between the header and `## Goal`, and it is the only place progress appears in the document — `agents/designman.md`.
- R-DESIGNPROGRESS-02: one row per `###` subsection of `## Requirements` in body order, plus a final `Acceptance Criteria` row; a flat `## Requirements` yields one `Requirements` row — `agents/designman.md`.
- R-DESIGNPROGRESS-03: the row grammar is the five fixed-width columns — 4-column right-aligned text prefix (`TODO`, ` WIP`, blank when closed), label padded to the block's widest, 20-cell gauge, count padded to the block's widest, `✅` on closed rows only — with two spaces between columns — `agents/designman.md`.
- R-DESIGNPROGRESS-04: the gauge fills `floor(done × 20 / total)` cells, clamped to at least 1 when anything is done and at most 19 while anything remains, so 20 filled means closed and 0 means untouched — `agents/designman.md`.
- R-DESIGNPROGRESS-05: the roll-up heading reads `## Progress — <STATUS> <N>%`, `<STATUS>` copied verbatim from the header status line whatever the token, `<N>` the item-weighted floor over all rows — `agents/designman.md`.
- R-DESIGNPROGRESS-06: the heading is a copy and never a source — it is not a `**Status:**` line, the header line remains the only state, and the block is stale rather than authoritative when the two disagree — `agents/designman.md`, `CLAUDE.md`.
- R-DESIGNPROGRESS-07: what does not come back is named where the writers read it — no "Progress is truth" rule, no per-requirement state marker, no markdown table, no carry-over annotation, no percentage with authority over the code — `agents/designman.md`.
- R-DESIGNPROGRESS-21: the hard exclusion of `agents/designman.md` draws the boundary instead of banning wholesale: per-requirement states and Progress tables stay banned, the single Progress block is allowed while implementation runs — `agents/designman.md`.
- R-DESIGNPROGRESS-22: a dedicated §Bloc Progress section carries the normative render and the column grammar, and the template marks the block's place between the header and `## Goal` with a pointer to it rather than a second copy of the render — `agents/designman.md`.
- R-DESIGNPROGRESS-23: a DRAFT never carries the block, and `designman` never writes counts; `designman update` deletes an existing block when it resets the document to DRAFT — `agents/designman.md`.
- R-DESIGNPROGRESS-41: the design-doc signal of §nxt behavior states that the `## Progress — <STATUS> <N>%` heading is not a state; the grep, group 1 and group 2 keep reading the header line only — `CLAUDE.md`.
- R-DESIGNPROGRESS-42: the block is not a `nxt` signal and adds no `nxt` cost — `CLAUDE.md`.
- R-DESIGNPROGRESS-43: the Code Routine names the main agent as the block's writer — step 6b refreshes it during implementation, before the commit is proposed, and step 7 deletes it in the same edit that writes IMPLEMENTED — `CLAUDE.md`.
- R-DESIGNPROGRESS-61: no edit — `agents/tddman.md` and `agents/codeman.md` stay unchanged and keep not writing the design doc, the block being routed to the main agent and the decision of 2026-07-31 left closed.
- R-DESIGNPROGRESS-62: the exclusion at `design-lifecycle.story.md:40` gains a cross-reference to this story instead of standing as a frontal contradiction; the edit goes through `storyman`, never through the implementer of this feature — `features/design-pipeline-epic/design-lifecycle/design-lifecycle.story.md`.
- R-DESIGNPROGRESS-63: out of scope and untouched — `commands/concept.md` and `commands/migrate.md` (epic items 4 and 7), `skills/roadmap/SKILL.md` and `agents/storyman.md`, which derive nothing from the block.

## Acceptance Criteria

Cast, unchanged from `design-lifecycle`: Arabica implements, Moka designs, Ristretto runs `nxt`, Lungo lands, Kopi keeps the roadmap.

- AC-DESIGNPROGRESS-01: Given Moka reopens a design doc left half-implemented three weeks ago, when she reads the Progress block alone, then she names which groups are closed, which are in progress and which are untouched, in the same order as the body, without opening the code or the tests.
- AC-DESIGNPROGRESS-02: Given a group holding 1 done requirement of 4, when its row renders, then the prefix reads ` WIP`, the gauge shows 5 filled cells of 20 and the count reads `1/4`.
- AC-DESIGNPROGRESS-03: Given a group holding 1 done requirement of 30, and another holding 29 of 30, when their rows render, then the first shows one filled cell and the second nineteen — neither reads as untouched, neither reads as closed.
- AC-DESIGNPROGRESS-04: Given Ristretto reads a block in a monospace terminal, when rows carry different prefixes and labels of different lengths, then every gauge starts on the same column, and no row carries an emoji anywhere before the end of a closed line.
- AC-DESIGNPROGRESS-05: Given Kopi greps `-m1 '^\*\*Status:\*\*'` across `features/` on a repo whose design docs carry Progress blocks, when the sweep runs, then each file answers on its header line and no `## Progress` heading matches.
- AC-DESIGNPROGRESS-06: Given a design doc whose header reads APPROVED, when its block renders, then the heading repeats APPROVED verbatim and the percentage equals the item-weighted total of the counts printed under it.
- AC-DESIGNPROGRESS-07: Given Arabica finishes a requirement and the main agent refreshes the view, when the diff is read, then only rows of the block changed — no `R-` line, no `AC-` line and no heading in the body carries a state marker.
- AC-DESIGNPROGRESS-08: Given Moka writes a design doc in DRAFT, when the file lands, then it carries no Progress block; and given `designman update` resets an implemented document to DRAFT because contracts changed, then the block is gone rather than stale.
- AC-DESIGNPROGRESS-09: Given Lungo lands the feature, when he reads the design doc, then nothing in the pipeline has read the block to decide anything — delivery is still read on the story status, on `__done/` and on the design doc's status line.

## Dependencies

- Depends on: `design-lifecycle` — this block sits on the three-rung ladder and quotes its token; the grep contract of that feature is the one invariant this design must not disturb.
- Blocks: nothing. No other document reads the block by design.
