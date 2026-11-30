---
lastUpdate: '2026-08-09'
feature: fixman
infix: FIXMAN
status: IMPLEMENTED
statusDate: '2026-08-09'
sources: '[story](fixman.story.md), [ubiquitous-language.md](../../ubiquitous-language.md), [storyman](../../agents/storyman.md), [epicman](../../agents/epicman.md), [docman](../../agents/docman.md), [design-pipeline epic](../../design-pipeline-epic/design-pipeline.epic.md), [open-question skill](../../skills/open-question/SKILL.md). No brainstorm — the story goes straight to design.'
---
# Design: fixman — the bugfix agent and the fix document

Status note: validated by the instruction to implement

## Goal

Create `agents/fixman.md`, the agent that owns the fix document. What is designed here is not code but three contracts: the agent's invocation surface, the shape of a `*.fix.md` and how one of its entries opens, is enriched and closes, and the boundary with `storyman fix`. Why a bug needs a document of its own is in the [story](fixman.story.md).

## Ubiquitous Language

Used as the glossary defines them, with no local variant: fix, Grain, Status, edit, write, step, entry key, fold, registrar, integrator, preflight, land, refine, and done as a location. fixman is neither an integrator nor the registrar — it folds nothing and writes no registry.

Two identities this design needs are absent from the glossary and are proposed for registration in Gap-FIXMAN-2: the fix document's Status values, and the `FIX-<INFIX>-n` entry key. The `entry` overload the fix document introduces is already scheduled by the story's Documentation updates and is not re-raised here.

One word carries no vocabulary: a bug is the defect itself, ordinary prose. The fix is the document, and the artefact is never called a ticket or an issue.

## Interfaces

### agents/fixman.md (created)

Frontmatter, the whole routing contract, family shape:

```yaml
---
name: fixman
description: "<one paragraph + <example> blocks routing capture and close>"
model: opus
color: red
tools: Read, Write, Glob, Grep, Bash
---
```

No `Skill` tool: fixman loads none. Fix entries are not Open Questions, it cites no Business Rule and it never touches the registry, so the three skills its siblings load have nothing to do here.

Two modes, no more:

- `fixman [capture] <bug description | path | feature | epic>` — the default. Resolves the owner, creates the fix document if it is absent, otherwise appends an entry or enriches one. Reads the current conversation for the material an entry wants: the reproduction, the trace, the suspect commit, the hypotheses already ruled out.
- `fixman close <target> : <FIX-INFIX-n> [commit]` — stamps a shipped fix in place: the entry's `Fixed` field takes the date and the commit, and the document's Status flips when the last open entry closes.

Enrichment over replacement: a capture naming an existing entry key appends to that entry's `Context` and leaves the rest byte-identical. A capture naming no key appends a new entry and says so in the report — fixman never guesses that two prose descriptions are the same bug.

### Path resolution

One step, run before anything is written:

- Owner: the epic when the target belongs to one, the feature otherwise.
- Location: the fix document sits next to its owner document and reuses that file's stem, not the directory name. `features/design-pipeline-epic/` owns `design-pipeline.epic.md`, so its fix document is `features/design-pipeline-epic/design-pipeline.fix.md`. A feature owns `features/<feature>/<feature>.fix.md`, next to its story.
- No owner resolves: the run is a preflight failure. Nothing is written, no directory is created, no catch-all document is invented, and the report names the missing owner plus the exact path it would have used.

That last rung is written against the Resolution of `OQ-FIXMAN-3` in the story, which storyman has not folded yet (Gap-FIXMAN-1). If it were arbitrated back to its Proposition instead, one rung returns: a repo-level `features/harness/harness.fix.md`, and the abort becomes a create.

### The fix document (created and updated)

Header, five lines, in this order. The field labels are the story's French ones because the document sits in the same family and `nxt` greps the same shape:

```markdown
# Fix : <short title — the owner, or the bug when Grain is SINGLE>

**Dernière mise à jour :** AAAA-MM-JJ
**Owner :** <relative path to <owner>.epic.md or <owner>.story.md>
**Infix :** <the owner's Infix, verbatim>
**Status :** OPEN
**Grain :** BATCH
```

`Owner` replaces the story's `**Feature :**` line: one greppable field carries either rung of the ladder and makes the resolution auditable in the file. The Infix is inherited verbatim, never minted — a document whose owner carries no `**Infix :**` is the subject of OQ-FIXMAN-4.

An entry, one per bug:

```markdown
## FIX-<INFIX>-1 — <one-line statement of what is wrong> (P2)

- Broken: <the expected behaviour and the actual one, one sentence>
- Observed: <reproduction, failing test, trace — verbatim when short>
- Context: <resolution material so far: suspect commit, hypotheses ruled out, the file or function under suspicion>
- Fixed:
```

- The key is the entry's identity. `close` addresses it, a later capture finds it again, and the `storyman fix` follow-up cites it. Numbers are monotone within the document, never reused, never renumbered — the same discipline as an entry key.
- Priority is a suffix on the head line, P0 to P5. Two anchors are fixed and the rest is the caller's judgement: P0 blocks work right now, P5 is cosmetic. fixman records the priority it is given and never re-prioritises on its own.
- `Fixed` empty is the open state, and the only one — `- Fixed:$` greps the open entries. `close` fills it with `AAAA-MM-JJ, commit abc1234`.
- Status is OPEN while at least one entry has an empty `Fixed`, CLOSED otherwise. A capture on a closed document appends an entry and returns it to OPEN.
- A fix document carries no `## Open Questions & Gaps` section: fix entries are not doubt entries, so nothing here reaches a bulk. An arbitration a complex bug needs belongs to its brainstorm or its design doc, downstream.

### Grain, and how two batches on one owner coexist

- BATCH — `<owner-stem>.fix.md`, at most one per owner, updated in place forever. A second batch reuses the same document rather than spawning `<owner>-2.fix.md`, for the reason the epic already gave the design doc: one file per subject, git does the versioning. Closed entries stay as the local trace; `/archive` moves the whole feature when the time comes.
- SINGLE — named after its bug, `<bug-slug>.fix.md` in the owner's directory, so a second complex bug does not evict the first and so `<bug-slug>.brainstorm.md` and `<bug-slug>.design.md` can sit beside it. This deviates from the story's literal path (OQ-FIXMAN-3 below).
- Grain is written explicitly on every document, BATCH included, and fixman never flips the Grain of an existing one.
- SINGLE is a legitimate input for bsman and designman; BATCH is not, and goes straight to implementation.

### Boundary with storyman fix

Split by time, not by subject:

- fixman owns the bug before the fix — discovery, context, batch, and the closing stamp. It writes `*.fix.md` and nothing else.
- `storyman fix` owns the one-line journal entry inside a LANDED story, after the fact, citing the commit.
- fixman names that follow-up in its report, verbatim and ready to run — `storyman fix <feature> : <correctif>, commit abc1234` — and never runs it. It never writes someone else's document.
- The follow-up is owed only when the fix is traceable to a feature whose story is LANDED. A defect in a feature still ACTIVE is implementation work, and fixman says so instead of proposing a journal line.
- A correction that changes a contract is not a fix: the report routes it to a storyman refine and a designman pass, and no entry is captured for it.

Never written, in any mode: `.story.md`, `.design.md`, `.epic.md`, `.brainstorm.md`, `<epic>.bulk.md`, `business-rules.md`, `ubiquitous-language.md`, `ROADMAP.md`, and no git commit.

## Technical Constraints

Agent-platform mechanics, and what they cost here:

- The definition is markdown plus YAML frontmatter under `agents/`. Discovery is `name` and `description` only, so the `<example>` blocks carry the routing for both modes; nothing else is loaded before invocation.
- The agent runs in its own context window and returns a report. Nothing survives the run but the file it wrote, which is why the `storyman fix` follow-up must be in the report — there is no other channel.
- Capture happens mid-conversation, so the run stays cheap: read the owner header, read the fix document if it exists, write once. No repo-wide scan, no `git log` archaeology; the material comes from the conversation the agent was called in.
- Exactly one file written per run, created or updated. A run that cannot resolve an owner writes nothing at all — the preflight decides before the first byte.
- The Status line is a grep target for `nxt` over `*.fix.md`, excluding `__done/`. It stays on its own header line, with the family's spaced colon.

## Requirements

- R-FIXMAN-01: `agents/fixman.md` exists with the family frontmatter — routing `description` carrying `<example>` blocks, `model: opus`, a colour free of the family's, `tools: Read, Write, Glob, Grep, Bash`.
- R-FIXMAN-02: the agent is autonomous — no dialogue, no question — and never calls another agent.
- R-FIXMAN-03: it exposes exactly two modes, `capture` (default) and `close`.
- R-FIXMAN-04: the agent definition carries the fix document template verbatim: the five header lines, `**Grain :**` fifth with its two values, and the entry shape with its P0 to P5 priority.
- R-FIXMAN-05: a run writes at most one `*.fix.md` and nothing else — never a story, design doc, epic, brainstorm, bulk, registry, glossary or roadmap, and never a commit.
- R-FIXMAN-21: the header holds five lines in order — date, Owner, Infix, Status, Grain.
- R-FIXMAN-22: Grain is always written, BATCH included; no value is ever implied by an absent field.
- R-FIXMAN-23: Status is OPEN or CLOSED, on its own header line, so `nxt` greps it without opening the file.
- R-FIXMAN-24: an entry carries the key `FIX-<INFIX>-n`, a one-line title, a priority from P0 to P5, and the four fields Broken, Observed, Context, Fixed.
- R-FIXMAN-25: entry numbers are monotone within their document, never reused and never renumbered.
- R-FIXMAN-26: the Infix is inherited verbatim from the owner document; fixman never mints one.
- R-FIXMAN-27: an entry is open while its Fixed field is empty; the document reads CLOSED when no entry is open, and returns to OPEN when a capture appends one.
- R-FIXMAN-28: a fix document carries no `## Open Questions & Gaps` section, so no fix entry ever reaches a bulk.
- R-FIXMAN-41: the owner is the epic when the target belongs to one, the feature otherwise.
- R-FIXMAN-42: the document sits next to its owner document and reuses that file's stem, never the directory name.
- R-FIXMAN-43: at most one BATCH document per owner, updated in place; a second batch reuses it rather than creating a second file.
- R-FIXMAN-44: a SINGLE document is named after its bug, in the owner's directory.
- R-FIXMAN-45: no owner resolves → nothing is written, no directory created, no catch-all document, and the report names the missing owner and the path it would have used.
- R-FIXMAN-46: fixman never changes the Grain of an existing document.
- R-FIXMAN-61: a SINGLE document is accepted as input by bsman and designman; a BATCH document goes straight to implementation.
- R-FIXMAN-62: a capture naming an existing entry key enriches that entry's Context and leaves the others byte-identical; a capture naming no key appends a new entry and reports it.
- R-FIXMAN-63: a closed fix on a feature whose story is LANDED is reported as a ready-to-run `storyman fix` follow-up, never executed.
- R-FIXMAN-64: a correction that changes a contract is reported as a storyman refine, not captured as a fix.

## Acceptance Criteria

- AC-FIXMAN-01: Given Moka mid-conversation on a defect in a feature whose story carries an Infix and which owns no fix document, when she runs `fixman`, then the document is created next to the story with its five header lines, Grain BATCH, Status OPEN and one entry keyed `FIX-<INFIX>-1`, and nothing else on disk changed.
- AC-FIXMAN-02: Given a fix document holding three open entries, when Ristretto captures a fourth bug, then the entry is appended with the next free number and the three existing entries are byte-identical.
- AC-FIXMAN-03: Given an entry whose Context already lists two ruled-out hypotheses, when Moka captures a third one on that key, then the entry gains the line and loses nothing.
- AC-FIXMAN-04: Given the epic whose directory reads `design-pipeline-epic` while its file reads `design-pipeline.epic.md`, when a bug of that epic is captured, then the document written is `design-pipeline.fix.md` in that directory.
- AC-FIXMAN-05: Given a bug in `hooks/compound-session-name.sh`, which belongs to no feature and no epic, when Lungo runs `fixman`, then no file is written and the report names the missing owner and the path it would have used.
- AC-FIXMAN-06: Given a document whose last open entry has just shipped, when Ristretto runs `fixman close` with the commit, then that entry's Fixed field carries the date and the commit and the header Status reads CLOSED.
- AC-FIXMAN-07: Given that closed document and a new unrelated bug on the same owner, when Moka captures it, then the same file gains an entry and returns to OPEN, and no second document is created.
- AC-FIXMAN-08: Given a fix closed on a feature whose story is LANDED, when the run ends, then the report carries the exact `storyman fix` line to run and the story file is untouched.
- AC-FIXMAN-09: Given a complex bug Moka wants to take through brainstorm and design, when she captures it with Grain SINGLE, then a `<bug-slug>.fix.md` is created in the owner's directory and the owner's BATCH document is untouched.
- AC-FIXMAN-10: Given a defect whose repair would change a delivered contract, when Lungo runs `fixman`, then no entry is captured and the report routes the work to a storyman refine.

## Dependencies

- Depends on: `OQ-FIXMAN-3` of the story being folded by storyman — the ladder's last rung is written against its Resolution (Gap-FIXMAN-1).
- Blocks: the first batch waiting — the three `statusline.sh` defects — also needs `features/statusline/statusline.story.md` to carry an `**Infix :**` before it can be captured (OQ-FIXMAN-4).

## Open Questions & Gaps

### Gaps

- Gap-FIXMAN-1: `OQ-FIXMAN-3` in the story now carries a filled Resolution ("fail loud") that storyman has not folded yet, and it names only the feature path while the story body asserts epic ownership — two readings of the same ladder.
- Proposition: read it as removing the last rung only — owner ladder epic then feature, and a preflight failure where the harness catch-all used to be; storyman folds it into the story body on its next pass.
- Rationale: the sentence answers the fallback the question was about, and the epic rung is asserted outside that question.
- Resolution:

- Gap-FIXMAN-2: the glossary carries no Status values for a fix document and no `FIX-<INFIX>-n` under Identifiers, so the two identities this design leans on rest on nothing durable.
- Proposition: epicman, as registrar, adds OPEN and CLOSED to the `Status` entry and `FIX-<INFIX>-n` to Identifiers, in the same pass as the `entry` disambiguation the story already plans.
- Rationale: registrar work, and it rides an edit already scheduled on the same file.
- Resolution:

### Open Questions

- OQ-FIXMAN-3: should a SINGLE document be named after its bug rather than after its owner, where the story writes `features/<epic>/<epic>.fix.md` for every fix document?
- Proposition: yes, name it after the bug.
- Rationale: one document per owner is a BATCH rule; a SINGLE document is dedicated to one bug and carries a pipeline downstream, so a second complex bug on the same owner would otherwise evict the first.
- Resolution:

- OQ-FIXMAN-4: what does a capture do when the owner document carries no `**Infix :**` — the case of `features/statusline/statusline.story.md`, which owns the first batch waiting?
- Proposition: fail loud like a missing owner, naming the repair (a storyman refine that adds the Infix).
- Rationale: an entry key minted from an invented Infix is worse than a one-line detour, and no agent in the family invents an Infix.
- Resolution:
