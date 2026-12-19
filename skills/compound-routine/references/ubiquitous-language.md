# Ubiquitous Language — Compound

The words Compound uses, with one meaning each. A term defined here means the same thing in a story, in a design doc, in an agent definition, in the code and in conversation; a document does not coin a synonym for a term already named below.

A term earns an entry when it names something the pipeline acts on. `docman` adds it, from the "Documentation updates" plan of the story that introduces it.

## Acting on files and code

- edit — a bounded change to an existing file: a line replaced, a block removed, a line appended. This is the unit a command counts when it promises to do a fixed number of things and no others, as `bulker resolve` does with one edit per entry, the empty `Answer:` line receiving the answer. The code already carries the word: `go/internal/bulker/edit.go`.
- write — putting bytes on disk, and the half of the read/write contrast that matters for safety. "`bulkman <epic>` never opens a source for writing" is a claim about write, not about edit.
- step — a named stage of the pipeline with a single owner: submit writes IMPLEMENTED on the design doc, docman executes the documentation plan. A step has an owner; an edit has a target. When two documents claim the same step, that is a defect to arbitrate, not a redundancy to tolerate.
- rbc.yaml — the file at the project root that overrides, per agent, the model and effort, and the harness defaults (budgets, settings, delivery, replay). Read and validated by `rbc config`; an agent absent from it runs on the session's model and effort. Evidence: `go/internal/config/config.go`.
- rbc-audit — the folder `rbc-audit/` under the plugin data folder, holding one `<AAAA-MM>.jsonl` journal per month, all projects mixed; a line names its project in `project`. Written only when `rbc.yaml` sets `audit: true`. Evidence: `go/internal/audit/audit.go`.
- gesture is banned, a calque of the French *geste*. Every occurrence resolves to edit, write or step, or to nothing: "submit carries the IMPLEMENTED gesture" becomes "submit owns writing IMPLEMENTED".

## Documents

- story — `<feature>.story.md`. The heartbeat: one feature, one story. Owner `storyman`. Its frontmatter may declare `dependsOn`: the feature slugs of the stories that must be SUBMITTED before its code starts; a story waits on those and on none other. An epic's `dependsOn` may name it.
- epic — `<epic>.epic.md`. Optional, and only when several stories form one larger body of work. Its frontmatter declares what it waits for, the `dependsOn` key: epic ids or story slugs. Owner `epicman`.
- design doc — `<feature>.design.md`. The engineering handoff: ubiquitous language, interfaces created or modified, platform constraints. Frozen once written: the code is the reference. Owner `designman`. It is not a PRD; a legacy `.prd.md` reads as a design doc.
- brainstorm — `<feature>.brainstorm.md`. A disposable one-shot capturing decisions and reasoning, never requirements, and never updated after the fact; what it decides moves into the story and the design doc.
- bulk — the one-pass arbitration worklist of an epic, in two forms: the YAML form `<epic>.bulk.yaml`, format 0.2, the base form, read by client tools (`go/internal/bulker/BULK-FORMAT.md`), and the Markdown form `<epic>.bulk.md`, edited by hand. The `bulker` command writes the forms named by `--yaml` and `--markdown`. A productivity tool, not a source of truth: the source document owns the question and the Answer, the bulk carries an Answer until it is copied.
- fix — `<epic>.fix.md`, next to its epic, at the same level as the bulk. The bugfix document: one entry per bug. The story receives a one-line journal entry once the right one is found. Owner `fixman`.
- document owner — the agent whose `Owns:` (`## Document access` of its file in `agents/`) names the genre of a document. A brainstorm and a bulk have none: a brainstorm content goes to storyman.
- version key — the `rbc` key, first in the frontmatter or the YAML document, holding the semver of the RB Compound version that wrote it (`0.1.0-rc.3`). Written by the Go only. Evidence: `go/internal/frontmatter/schema.go:98`.
- archi file — `*.archi.md`. A curated summary next to the code it describes; no agent maintains it.
- paperwork: all the document modifications needed to correctly pass from one status to another. Changing the status in frontmatter, commit, `epicman/storyman update`, calling docman, update the `Progress` block, etc. 

## Identifiers

- Infix — the human-readable uppercase tag inside every identifier: uppercase words joined by single underscores, none leading, trailing or doubled; at least 5 letters, at most 18 characters underscores included; never initials. The slug of the document's files is the infix in lowercase with `_` turned into `-`, and back (`CRANE_WATCH`, `crane-watch`). Each document carries the infix of its own slug; a brainstorm, design, bulk or fix carries its owner's. An existing document keeps its frontmatter `infix`, even when it does not match its slug. Epics and stories carry an explicit `infix` key; a brainstorm quotes its story's.
- `R-<INFIX>-n` — a Requirement at the story's Infix. Deliberately untyped: functional, business or technical makes no difference to the identifier.
- `AC-<INFIX>-n` — an Acceptance Criterion, born in the story at the story's Infix, written Given/When/Then in business language. The product owner's call: bsman challenges it, designman cites it verbatim and never writes one. A removed number is never reused.
- entry key — `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, the identity an Open Questions & Gaps entry carries in its own head line. One sequence shared by both types within a document.
- run-trace — the audit journal lines of one `boss` run, linked by its run id: sub-agent starts and ends, hook decisions, running sub-agents, shell and test calls. Evidence: `go/internal/trace/trace.go`.

## Doubt and arbitration

- Gap — something missing or contradictory upstream: an absent rule, an undefined term, two requirements that disagree.
- Open Question — a real choice to arbitrate, or a call made autonomously and signed `lgtm (<agent>)`.
- RLOQ — relevant Open Question: an entry `relevant-oq` sorts for an arbitration, because its answer steers the feature. It carries `Rloq: true` and an Answer born empty, answered by the human or, in atw and pmf, by boss (`lgtm (boss atw)[ : <option>]`). The other entries are sorted `decide` and signed by their agent.
- Proposition, Rationale, Rloq, Route, Answer — the fields of an entry. Rloq is the author's `relevant-oq` sort, `true` for `RLOQ`, `false` for `decide`, absent read false, written once with the entry and never rewritten. Route, optional, is read and copied as is; its value routes nothing. Answer is born empty; three writers fill it (`open-question` §Rules): the human; boss in atw or pmf, on an RLOQ, `lgtm (boss atw)[ : <option>]`; the entry's writer, on a `decide` choice, `lgtm (<agent>)`. The meaning of an Answer value is defined in `open-question` §Rules.
- preflight — the pass a command runs over everything it would touch before writing anything, aborting the whole run rather than writing partially.
- Mode: atw — line 1 of the prompt sent to storyman, bsman, designman or tddman in an ATW run, pmf included.
- Concerns — line 2 of a sub-agent's final message, `Concerns: <key>, <key>`, after `Status: DONE_WITH_CONCERNS`. It lists the RLOQ keys the Boss decides.
- DONE_WITH_CONCERNS — sub-agent status: the work is done and the run wrote at least one `Rloq: true` entry.
- objection — a point of a Review, with its evidence (`<path>:<line>`), that tddman answers, by a correction or an argument. Kept after two answers, it becomes a review RLOQ.
- grave — the mark reviewbot puts after the judgement of an objection that shows an AC not met, a data loss or corruption, or a security flaw (`O2 quality grave kept: …`). An unmarked objection is not grave. A grave objection still kept reaches Nicolas in the final report of boss, without stopping the run.

## States and locations

- Status — the `status` key of the frontmatter, the marker in fallback (`frontmatter.md`, §Frontmatter of `compound-routine`). Three ladders:
  - story ACTIVE → SUBMITTED → DONE, or `cancelled` (abandoned: `storyman cancel` from ACTIVE or READY, `epicman cancel` from any status except DONE). Ready to code reads ACTIVE with an APPROVED design doc. DONE informs and never gates. A legacy LANDED reads SUBMITTED, a legacy READY reads ACTIVE.
  - design doc DRAFT → APPROVED → IMPLEMENTED: implementation starts on APPROVED only, and `storyman submit` alone writes IMPLEMENTED.
  - fix document OPEN → CLOSED: OPEN while one entry has an empty `Fixed:`.
  - An epic has no Status of its own: it reads the Status of its stories, except `cancelled`, the only value its block may carry. A brainstorm has none either: it is disposable.
- Definition of Done — the single list of criteria that moves a story to DONE, common to every story: `agents/donebot.md` §1 Finished and tested, read by storyman done and epicman done, applied by donebot. Distinct from the Acceptance Criteria, which are the story's own and gate submit. A story carries no Definition of done section.
- done is a location — `__done/`, legacy spelling `_done/`. Distinct from DONE, the story state: `donebot` moves a DONE (or SUBMITTED) story's directory there. Never a filename suffix: documents keep their name forever and the directory move is the marker. `__cancelled/` is the same for abandoned work: `cancelled` is a status of a story or an epic, `donebot` moves it to `__cancelled/`. `__chore/` (the worktree init script, the worktree story) and `__future/` (stories or epics set aside) are locations too, neither a feature nor an epic. Agents skip all four when they scan `features/`.

## Workflow verbs

`<agent> <target>` creates, `<agent> update <target>` iterates; the other verbs move a Status or carry a decision.

- create — `<agent> <target>`, run by the human or `boss`: `storyman <feature>`, `designman <feature>`, `epicman <epic>`. A story is born ACTIVE, a design doc DRAFT. On an existing document, same as update.
- update — `<agent> update <target> [: event]`, run by the human or a calling agent, names only an entry coming from outside the document: an event, a delivery, a brainstorm. A story whose scope or contracts change returns to ACTIVE, a design doc to DRAFT. Hidden alias: `refine`.
- approve — no command: the human, or `boss`, writes `status: APPROVED` and `statusDate` on the design doc.
- submit — `storyman submit <feature>`, run by the human or `boss` on a committed, user-validated feature. Story → SUBMITTED, design doc → IMPLEMENTED. Push and merge request stay human; in pmf, boss pushes the current branch. Hidden alias: `land`.
- prepare — `boss prepare [<target>] [with <path>, …]`: makes the repository ready for boss runs, by committing the dirty Compound documents per owner, then updating the target.
- submitted with fix — a SUBMITTED story whose `## Decisions` name an open entry of its owner's fix document (`submitted with fix <key>`, English whatever the language). DONE waits for that entry's `- Fixed:`; `rbc harness check fixes` lists the open keys.
- done — `storyman done <feature>`, run by the human, merged or not; `epicman done <epic>` across an epic, which ends on `Launch: rbc:donebot <epic>`. Story SUBMITTED → DONE, then `donebot` archives it into `__done/`. cancel — `storyman cancel <story>`, `epicman cancel <epic>`: `cancelled` written without Definition of Done, then `donebot` archives into `__cancelled/`.
- `fixman <target>` — run by the human or the main agent: captures a bug into `<owner>.fix.md`, document OPEN. tddman stamps `Fixed:`, and the last stamp flips it CLOSED.
- `fixman reopen <target> : <key> : <why>` — a fix that did not hold: `Fixed:` emptied, document back to OPEN.
- `bulkman <epic>` — run by the human: gathers the epic's pending entries into the Markdown form of the bulk, `<epic>.bulk.md`. No Status moves. Hidden alias: `refresh`.
- resolve — carry each answered entry (`Answer:` filled, `lgtm (<agent>)` included) where it goes, then delete it from the document; pending entries stay, a document with no answered entry is not written. Defined once in `open-question` §Lifecycle. One mode per owner: `storyman resolve <story|epic>`, `designman resolve <feature>`, `epicman resolve <epic>` (judgement); `bulkman resolve <epic>`, run by the human or by `boss` (`rbc bulker resolve --if-exists`), copies each filled Answer into its source then rebuilds each form of the bulk on disk (mechanical); `boss resolve <integration-source>` (an epic, a story, several epics, or a source the main agent read) chains them and answers the empty entries. No Status moves.
- integration source — what `boss resolve` integrates: an epic, a story, several epics, or a source (a tool server, a URL, a document path) whose content the main agent passes. Answers land in their entry; any other content goes to the owner of its landing document.
- current epic — the epic a source integrates into when the request names none: the epic of the last commit touching an epic folder, else the epic the main agent names, else asked for. Defined once in `agents/boss.md` §Resolve.

## Actors

- agent — a definition under `agents/`, called deliberately, running in its own context window.
- boss — the agent that runs the whole pipeline on a feature or an epic and launches the others. Its name carries no suffix.
- `*man` — an agent of one step of the pipeline, with judgement: epicman, storyman, bsman, designman, tddman, docman, bulkman, fixman.
- `*bot` — an agent of a mechanical task or of an independent check, run in a fresh context, never asking a question: codebot (code first), donebot (archiving), checkbot (compile, format, lint, tests, no judgement), reviewbot (the qualitative review), wkbot (worktree). The criterion: it can be launched by hand with the same prompt and gives the same result. A `*bot` whose caller has no Agent tool is returned to it as a call to launch (`Launch: rbc:checkbot after <paths>`), never run in the context of the agent that wrote the code.
- reviewbot — the independent qualitative review of a story, run in a fresh context from the story path. Its final message holds the Review: four judgements, conformity, quality, security and performance, each with its objections.
- workflow agent — an agent that makes up a step of the pipeline, from a closed list: boss, the `*man` and the `*bot` above. Every other agent is a utility agent: Explore, naming, general-purpose, scriptman, toolman…
- principal — whoever issues a request, authorizes its effects and answers for the delivered work: the human, or boss within a run the human launched, in any mode (rloq, atw, pmf). The user is always the human.
- skill — a procedure under `skills/`, loaded into the caller's context rather than delegated.
- command — a slash entry under `commands/`.
- plugin — a Claude Code package of skills, agents, hooks and commands, installed from a marketplace. Its skills are listed as `<plugin>:<skill>`.
- marketplace — a catalogue of plugins that a machine adds once, then updates. `robusta-build` is the repository `robusta-build/rb-compound`, its catalogue in `.claude-plugin/marketplace.json`.
- `rbc` — the plugin of Compound, in the private repository `robusta-build/rb-compound`, under PolyForm Noncommercial 1.0.0. It carries every workflow agent, each with its method as body, the skills `brainstorm`, `compound-routine` and `commit`, the shared skills and the command `/rbc:start`.

Work whose artefacts do not survive the subagent belongs in a skill; work that must be called on purpose rather than fired from any caller's context is an agent.

## Code structure

- app — a directory with its own build manifest (`package.json`, `pom.xml`) that is run, not depended on: a CLI, a server, a web front. An app depends on modules; nothing depends on an app.
- module — a unit the repository builds, with its own build manifest, that apps or other modules depend on. It is built and tested as one. Never a single JS file: that is a file.
- package — a directory inside an app or a module that groups code around one responsibility: the Java package, the TypeScript folder. It exposes an API to the other packages and hides its internal code, as Java's package-private does.
- component is banned as a Compound term. It keeps its native meaning only, the React component; everywhere else it resolves to app, module or package.

## Boundaries

- API — everything client code may depend on in an app, a module or a package, and nothing else. Always qualified by its kind: library API (exported signatures), CLI API (invocation, exit codes, stdout), HTTP API (endpoints), MCP API (tools).
- signature — one entry of an API, without a body: name, inputs, outputs, errors.
- client code — code outside an app, a module or a package that uses only its API. The client of ISP and Design by Contract.
- internal code — everything in an app, a module or a package that is not its API. It may change without notice; client code that reaches it is a defect.
- interface — the `interface` keyword of Java or TypeScript. Never a synonym for API.

## Writing in French

Compound's shipped markdown is entirely English. French remains in the examples of `deslop` and in the recognised markers of `references/headers.md`. When a French word names something this glossary already names, it refers to that term and carries no meaning of its own:

- geste — edit, write, refactor, step...  depending on which is meant. Never "gesture" in English.
- gabarit — template.
- dossier durable — the submitted story.
- arbitrage, trancher — arbitration, to arbitrate.
- filet idempotent — idempotent safety net.
- périmètre — scope.
- brique, composant — app, module or package, depending on which is meant.
- code client — client code.
- code interne — internal code.

A French word with no entry here is ordinary prose, not vocabulary. The reverse also holds: if a French document needs a word that names a new pipeline thing, the term is added here in English first.
