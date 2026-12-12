# The agents

RB Compound, the plugin `rbc`, holds thirteen agents and boss. This page details each agent and its commands; [boss.md](boss.md) details boss. Back to the [README](../README.md).

![epicman, storyman, bsman, designman, tddman and docman, from the epic to the docs](../assets/agents.png)

## Calling an agent

Type the agent's name and its arguments in a Claude Code session, with or without the `rbc:` prefix: `storyman insert-speed` or `rbc:storyman insert-speed`. The session launches the agent `rbc:<agent>` with the request as typed. An agent or a skill of the same name in your own folders is listed beside the plugin's and keeps the bare name.

Every agent runs on `sonnet` with effort `medium`, except designman, boss and reviewbot, on `opus` with effort `high`, and docman, on `haiku` with effort `low`.

Three levels, read from the name:

- boss runs the pipeline on a story or an epic, see [boss.md](boss.md).
- A `*man` does one step of the pipeline, with judgement, called by you or by boss: epicman, storyman, bsman, designman, tddman, docman, fixman, bulkman.
- A `*bot` does a mechanical task or an independent check in a fresh context and asks no question. A `*man` or boss launches it, and you can call it by hand: codebot, checkbot, reviewbot, donebot, wkbot.

## The routine

A story is one feature: `features/<epic>/<feature>/<feature>.story.md`, or `features/<feature>/` outside any epic.

1. Story: `storyman <feature>` writes it ACTIVE, with its acceptance criteria (AC).
2. Brainstorm: `bsman <feature>`, or `/rbc:brainstorm` with you, then `storyman update <feature> with brainstorm`.
3. Design: `designman <feature>` writes `<feature>.design.md` in DRAFT. Code starts on APPROVED only: set its `status` key to `APPROVED` and add `statusDate`.
4. Code: tddman, test-first, or codebot, code-first.
5. Commit: yours.
6. Submit: `storyman submit <feature>` runs docman, sets the design IMPLEMENTED and the story SUBMITTED, updates the epic, and proposes a closing commit.
7. Push and merge: yours.
8. Done, merged or not: `storyman done <feature>`, or `epicman done <epic>` for every submitted story of an epic. Refused while a criterion of the Definition of Done fails; donebot then archives the feature into `__done/`. `epicman done` archives the finished stories of the epic, then the epic. To abandon, `storyman cancel <story>` or `epicman cancel <epic>`: `cancelled` is written without checkbot nor Definition of Done, and donebot archives into `__cancelled/`.

Every document is optional. The brainstorm and the bulk are throwable.

## Documents

- `<epic>.epic.md`: an index. Its Done and To do hold one line per story, `[<slug>](<path>) — <goal> — <status>`, a story still to write without link. The status, derived from the story, is `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted` or `done`. Its `dependsOn` key lists the epics and stories it waits for.
- `<feature>.story.md`: what the feature must do, its AC, its Boundaries, its dependencies and its Documentation updates plan. Status ACTIVE, SUBMITTED or DONE.
- `<feature>.brainstorm.md`: the challenge of the story.
- `<feature>.design.md`: the ubiquitous language, the Boundaries, the technical constraints, the requirements `R-<INFIX>-n`, the story's AC cited verbatim and the edge cases to test. No implementation. Status DRAFT, APPROVED or IMPLEMENTED.
- `<owner>.fix.md`: the bugs of a delivered feature, one entry per bug.
- `<epic>.bulk.md`: the open entries of an epic, gathered to answer them in one place.

Each document but the bulk opens on a YAML frontmatter. `/rbc:frontmatter` migrates the bold markers of older documents into it.

Stories and epics follow the language of the project, French or English; designs are always in English. `skills/compound-routine/references/headers.md` maps the two marker series.

## The pipeline agents

### epicman

Writes and maintains `<epic>.epic.md`: the statement, Done, To do, the structuring decisions.

- `epicman <epic>`: creates the epic, or puts an existing one back in shape.
- `epicman update <epic> : <event>`: logs a validated delivery or a decision. A submit moves the story's line to Done.
- `epicman resolve <epic>`: turns the answered entries of the epic into dated structuring decisions.
- `epicman done <epic>`: moves the SUBMITTED stories of the epic to DONE, each once it passes the Definition of Done, then returns one `Launch: rbc:donebot <epic>`.
- `epicman cancel <epic>`: writes `cancelled` on the stories neither DONE nor cancelled, on the epic and on its To do lines, then returns `Launch: rbc:donebot <epic>`.

### storyman

Writes and maintains `<feature>.story.md`, short and actionable, without dialogue.

- `storyman <feature | path | text>`: creates the story, ACTIVE. On an existing story, same as update.
- `storyman update <feature> [with brainstorm] [: <event>]`: evolves the story. `with brainstorm` brings the challenged AC and edge cases of the brainstorm into it. An update that changes the scope of a SUBMITTED story reopens it, ACTIVE.
- `storyman resolve <feature | epic>`: carries the answered entries into the body; for an epic, one pass per story that carries one.
- `storyman submit <feature>`: closes an implemented and validated feature: docman, design IMPLEMENTED, story SUBMITTED, `epicman update`. It proposes a closing commit and runs none.
- `storyman done <feature>`: launches checkbot, checks the Definition of Done, writes DONE, then launches donebot.
- `storyman cancel <story>`: writes `cancelled` on an ACTIVE or READY story, then launches donebot; refused on a DONE, SUBMITTED or LANDED story.

### bsman

`bsman <feature>` brainstorms the story alone on eleven axes, ten product axes and the boundaries the feature crosses, and writes `<feature>.brainstorm.md`. It never asks. For an interactive brainstorm with a product expert, type `/rbc:brainstorm`.

### designman

Writes `<feature>.design.md` in DRAFT from the story and its brainstorm, against the real code.

- `designman <feature>`: writes the design.
- `designman update <feature> : <event>`: surgical update; a changed contract sends it back to DRAFT.
- `designman resolve <feature>`: carries the answered entries into the body.

### tddman

`tddman <feature> LFG` implements an APPROVED design test-first: it writes the types and interfaces of the Boundaries, sees each new test fail, then writes the code that makes it pass. `LFG fast` skips the pause where you review the tests.

It launches `checkbot before` on the tree before any code, then `checkbot after` and reviewbot on its story, and answers the objections of the review in a loop. A signature of the design that cannot hold stops it on a Gap: the design belongs to designman.

### docman

Launched by `storyman submit`. It executes the story's `## Documentation updates` plan, or derives a minimal one, and rewrites the docs to state what is in place, pruning rather than adding. It never commits.

- `docman <feature>`: updates the docs of a feature.
- `docman check [<feature> | <path>]`: reports drift and slop, writes nothing.

## The other agents

### codebot

`codebot <feature> LFG` implements code first, tests only where they pay: for a story without design, or an API not yet clear enough for test-first. It starts from the design's Boundaries when there is one. `LFG fast` skips the review pause. It returns the `checkbot after` call to its caller.

### checkbot

Compile, format, lint and tests, without judgement, in a fresh context. It never asks and never commits.

- `checkbot before`: on a clean tree, before the code.
- `checkbot after <paths>`: once the code is written.

### reviewbot

`reviewbot <story path> [Base: <ref>]` reads the story, its design and the story's diff, runs no test, writes nothing, and returns its Review: four judgements, conformity to the AC, quality, security and performance, each objection with its evidence. tddman launches it in its loop; a second call reads tddman's answers and keeps or withdraws each objection.

### fixman

Captures a bug of a delivered feature into `<owner>.fix.md`: problem, reproducing context, intended fix, priority P0 to P5.

- `fixman <bug>`: captures it.
- `fixman reopen <target> : <FIX-INFIX-n> : <why>`: reopens a fix that did not hold.

The fix cycle: fixman captures the entry, you arbitrate it in the fix document, tddman implements it behind a red test reproducing the bug, codebot only when no test runner covers the files or when you force it without test; `Fixed:` is stamped once checkbot is green, then docman rewrites the doc lines reported stale.

### bulkman

Runs `bulker`, a subcommand of the `rbc` executable: nothing to install. bulkman never writes a file itself.

- `bulkman <epic>`: gathers the open entries of the epic and of its stories into `<epic>.bulk.md`.
- `bulkman resolve <epic>`: copies the filled Answers back to their documents and resyncs the bulk. `storyman resolve <epic>` then carries them into the stories.

The bulk format is in `go/internal/bulker/README.md`.

### donebot

Launched by `storyman done`, `storyman cancel`, or on the `Launch: rbc:donebot <epic>` line of `epicman done` and `epicman cancel`. On a feature it checks the Definition of Done, moves it into `__done/` (a cancelled one into `__cancelled/`, without the check) and rewrites every path pointing into it. On an epic it archives each finished story with its brainstorm, design file and fix documents, then the epic when no story retains it and its To do is empty: into `__done/`, or `__cancelled/` when no story is DONE. It never commits.

The Definition of Done: the story SUBMITTED, its status commit merged into the integration branch, every design IMPLEMENTED, every Documentation updates bullet delivered, no open entry in the story or the design, the story's line in the epic's Done, and no open fix.

### wkbot

Opens, resumes or closes the long-lived worktree of a feature (`feat/<feature>`) or an epic (`epic/<epic>`), through herdr when herdr is usable, git otherwise, then runs the project's `features/__chore/setup.sh` (`setup.ps1` on Windows).

- `wk <name>` or `wk open <name>`: opens or resumes the worktree.
- `wk close <name>`: removes it.

It never switches, merges, rebases, commits, prunes or forces.

## Open questions

Everything an agent cannot or must not settle alone goes into one `## Open Questions & Gaps` section at the end of its document. The body stays assertive.

- A Gap is something missing or contradictory upstream: an absent rule, an unknown interface, two requirements that clash.
- An Open Question is a real choice: two viable options, or a call the agent made that you could override.

Gaps come first, then the Open Questions. Each entry carries a key, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, one sequence per document:

```
- OQ-BENCH-3: Which algorithms go into the first comparison?
- Proposition: an array, a linked list and a balanced tree.
- Rationale: the three classic costs of an insertion.
- Rloq: true
- Answer:
```

- `Rloq: true` marks a relevant open question, one that would change the direction of the feature. `Rloq: false` is a call the agent made and signed `lgtm (<agent>)`.
- `Answer:` is born empty. You fill it, in the document or in the bulk: `lgtm` takes the Proposition, any other text is your arbitration. boss fills it too, `lgtm (boss)` on an entry the Proposition settles, `lgtm (boss atw)` on an RLOQ in atw.
- The owner agent resolves its document at every run: each answered entry goes into the body, then leaves the section. An empty Answer stays pending and blocks nothing; under boss, a pending RLOQ stops its story before the code.
- An answer the body cannot absorb, or text that redirects the work, resolves nothing: the entry stays and the agent's report names it.

## Commands

- `wk <name>`, `wk open <name>`, `wk close <name>`: see [wkbot](#wkbot).
- `pmf on|off`: see [boss.md](boss.md#pmf).
- `LFG`, `LFG fast`: argument of tddman and codebot.

## Skills

- compound-routine: the routine, pmf mode, the boss launch and its exception for commits. The `SessionStart` hook injects it into every main session; its rules apply on an explicit call only: `boss`, `pmf on|off`, `wk`, the name of an agent or of `/start`, a story, epic, brainstorm, design, fix or bulk document. Its references:
  - `references/ubiquitous-language.md`: the glossary.
  - `references/progress.md`: the grammar of a design's `## Progress` block, written by the main agent during implementation.
  - `references/fix-loop.md`: the correction loop, read by fixman and boss.
  - `references/headers.md`: the French and English marker series, and how the language of a project is read.
- brainstorm: the interactive product brainstorm, `/rbc:brainstorm`. bsman is its autonomous variant.
- frontmatter: migrates the bold markers of the documents into their YAML frontmatter and checks a project against the schema, `/rbc:frontmatter`.
- commit: the commit convention `type(scope): description` and the precommit checklist, `/rbc:commit`. boss loads it before its first commit, Claude when you ask for a commit.
- Shared skills, loaded by the agents:
  - boundaries: names the boundaries between apps, modules and packages, and shows each API as types, interfaces and client code.
  - code-comments: rules for comments in code.
  - deslop: rules against AI slop in technical writing, English and French.
  - open-question: the format of the `## Open Questions & Gaps` section.
  - relevant-oq: sorts a doubt into `RLOQ`, `decide` or nothing before it is written.
  - schematic: ASCII schematics in markdown, 80 columns.

Agents name every skill `rbc:<skill>`. An agent file holds its header and its method; its side files, such as the templates of epicman, storyman and designman, sit under `references/<agent>/`.

## /rbc:start

`/rbc:start` reads `README.md` and `ubiquitous-language.md` at the root of the project, loads the routine only when the hook did not inject it, then prints the purpose of the project. It reads nothing in `features/`. A missing file is named on one line and not created.
