---
feature: document-access
infix: DOCUMENTACCESS
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '6e098c3'
sources: '[story](document-access.story.md), [brainstorm](document-access.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---
# Design: each agent declares its documents and its resolve policy

Status note: validated by boss atw

## Goal

Add `## Document access` and `## Resolve policy` to the 14 files of `agents/`, put the redefinition rules for a project CLAUDE.md in one reference of the routine skill, and guard the structure of the sections with a Go test. The why is in the [story](document-access.story.md); the story `integration` consumes the result.

## Boundaries

No code API touched: the change is plugin prose, plus one test-only Go file. The contract is the prose the client code reads: boss and the story `integration` read `Owns:` and `Resolve policy` to hand content to the document owner; a project CLAUDE.md redefines a section by its title.

- Section contract, in every `agents/<agent>.md`, `## Document access` immediately followed by `## Resolve policy`:

```md
## Document access

- Owns: <genre> | none
- Edits: none | one sub-bullet per genre:
  - <genre>: <the one modification allowed>
- Reads: <genre>, <genre> | none

Project redefinition: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/document-access.md`.

## Resolve policy

<prose, a few lines: what resolve does on the owned document for any integration content (answers, brainstorm, feedback); `none` with the owner to go to when Owns: is none>
```

- `<genre>` is a term of `ubiquitous-language.md` §Documents, verbatim: `story`, `epic`, `design doc`, `brainstorm`, `bulk`, `fix`. No other genre is written.
- `Edits:` is either `none` on one line or one sub-bullet per genre, each genre once.
- The `Answer:` line of an Open Questions & Gaps entry is never listed in `Edits:`: `open-question` §Rules governs who fills it, in every document, and `bulker resolve` writes it the same way.

- Values per agent, the contract `integration` relies on:
  - storyman — Owns: story. Edits: brainstorm: deletes an entry carried into the story; design doc: writes IMPLEMENTED at submit, the status keys and the removal of `## Progress` in the same edit. Resolve policy: carries the content into the story body (AC, context, Boundaries), deletes the entry, writes `resolved`; a brainstorm's content and answers are carried into the story, then its entry deleted from the brainstorm.
  - epicman — Owns: epic. Edits: story: status keys in done mode, nothing else (R-DOCUMENTACCESS-21). Resolve policy: a dated structuring decision ending `Ref: <key>`, the `## Boundaries` sketch updated when the content moves a boundary it draws.
  - designman — Owns: design doc. Edits: none. Resolve policy: carries the content into the body, deletes the entry, status back to DRAFT when a contract changes.
  - fixman — Owns: fix. Edits: none. Resolve policy: the content enriches the entry it names, head line, `Problem` and `Intended fix` never rewritten; a new bug opens an entry.
  - boss — Owns: none. Edits: design doc: status keys and `Status note:` at approval, `## Progress` during implementation, one modification: the part designman §Status ownership does not own, never the body.
  - tddman — Owns: none. Edits: design doc: appends a review RLOQ at the end of `## Open Questions & Gaps`; fix: stamps `- Fixed:` on its entry, `status` recomputed in the same edit.
  - bsman — Owns: none. Edits: brainstorm: writes it once, whole. Resolve policy: none, a brainstorm content goes to storyman.
  - donebot — Owns: none. Edits: epic: the story's line, link and status word `done`; story, design doc, brainstorm, fix: rewrites a path pointing into the moved directory; bulk: deleted with its archived epic.
  - codebot, checkbot, reviewbot, docman, bulkman, wkbot — Owns: none. Edits: none. bulkman writes no file: the `bulker` command does. docman's writes (`ubiquitous-language.md`, README, `docs/**`) are no document genre.
  - Reads: the genres the agent's method reads and never writes, `none` when it reads none.
  - Resolve policy of every agent with Owns: none, unless stated above: `none`, the content goes to the owner of the document it lands in.

- Redefinition contract, in a project CLAUDE.md:

```md
## storyman §Resolve policy

<replaces the whole section of agents/storyman.md, for storyman alone>
```

- A heading of any level whose text is exactly `<agent> §Document access` or `<agent> §Resolve policy`, `<agent>` the file stem of `agents/<agent>.md`. Its body, up to the next heading of the same or a higher level, replaces that section whole; the other section stays the plugin's.
- The rules (valid, ignored, refused, reported) live once in `skills/compound-routine/references/document-access.md`, never copied into the 14 agents; the agents point to it, boss reads it when it resolves.

## Technical Constraints

- A subagent receives the project CLAUDE.md in its context: an agent applies a redefinition of its own sections without reading another file. Unknown targets are detectable only by a reader of `agents/`, which is boss.
- The Go test reads the agent files by a path relative to its package (`../../../agents/*.md`), as `go/internal/harness/register_test.go` already does. It adds no exported symbol.
- Agent files stay in English; the section titles are byte-identical in all 14 files.

## Requirements

### Sections in every agent

- R-DOCUMENTACCESS-01: Each of the 14 `agents/*.md` carries `## Document access` once, immediately followed by `## Resolve policy` once.
- R-DOCUMENTACCESS-02: `## Document access` holds the labels `Owns:`, `Edits:`, `Reads:`, each once, in that order, then the line pointing to `document-access.md`.
- R-DOCUMENTACCESS-03: `Owns:` names at most one genre: storyman story, epicman epic, designman design doc, fixman fix; the 10 other agents `none`. No genre is owned by two agents.
- R-DOCUMENTACCESS-04: In the plugin text, `Edits:` names one modification per genre and nothing else is written in that genre; the values are those of §Boundaries.
- R-DOCUMENTACCESS-05: `Edits:` never lists the `Answer:` line; filling it follows `open-question` §Rules for every writer and every document.
- R-DOCUMENTACCESS-06: `## Resolve policy` states what resolve does on the owned document for answers, brainstorm and feedback alike; an agent with `Owns: none` writes `none` and the owner the content goes to.
- R-DOCUMENTACCESS-07: storyman's `Resolve policy` names the brainstorm; a brainstorm content is handed to storyman, never to bsman.

### epicman

- R-DOCUMENTACCESS-21: epicman writes in a story only its status keys in done mode. A `dependsOn` read from a "blocked by" and a fact or hand-off naming a written story are named in its report as `rbc:storyman update <feature> : <fact>`; §Facts and hand-offs, §The index and golden rule 2 of `agents/epicman.md` change accordingly.

### Project redefinition

- R-DOCUMENTACCESS-41: `skills/compound-routine/references/document-access.md` states the redefinition format of §Boundaries and the rules below, once.
- R-DOCUMENTACCESS-42: A valid redefinition replaces that section, for that agent alone; the other section and the other agents keep the plugin text.
- R-DOCUMENTACCESS-43: A heading naming an agent with no `agents/<agent>.md`, or whose title differs from the plugin's in case or wording, is no redefinition: ignored and reported.
- R-DOCUMENTACCESS-44: A redefinition with two `Owns:`, or an `Owns:` naming a genre another agent owns, is refused and reported; the plugin section stays.
- R-DOCUMENTACCESS-45: A redefinition may give a genre a second modification in `Edits:`: the project states it, so it is accepted.
- R-DOCUMENTACCESS-46: The agent that reads the CLAUDE.md reports what it ignored or refused about its own sections; boss, when it resolves, also reports the unknown agents and near-miss titles. Nothing is written in a file.

### Vocabulary and README

- R-DOCUMENTACCESS-61: `ubiquitous-language.md` §Documents defines `document owner`: the agent whose `Owns:` names the genre of a document; a brainstorm and a bulk have none, and a brainstorm content goes to storyman.
- R-DOCUMENTACCESS-62: `README.md` explains that a project CLAUDE.md may redefine either section of an agent by its exact title, and links `document-access.md`.

### Check

- R-DOCUMENTACCESS-81: A Go test in `go/internal/harness` reads every `agents/*.md` and fails when a file misses a title or carries it twice, when the three labels are absent or out of order, when an agent has two `Owns:`, when two agents own the same genre, or when `Edits:` names a genre twice. It is a test-only file next to `register_test.go`, kept in the suite.

## Acceptance Criteria

- AC-DOCUMENTACCESS-1 : Given chaque définition d'agent Compound (`agents/*.md`), When on la lit, Then elle porte `## Document access` (`Owns:`, `Edits:`, `Reads:`, `none` valide, un seul `Owns:`) et `## Resolve policy`, au même texte de titre partout.
- AC-DOCUMENTACCESS-2 : Given un agent qui agit sur un document qu'il ne possède pas (epicman sur une story, storyman sur un brainstorm), When on lit son `Edits:`, Then chaque document édité porte une seule modification permise, nommée, et rien d'autre n'est écrit.
- AC-DOCUMENTACCESS-3 : Given un CLAUDE.md de projet qui redéfinit l'une de ces sections pour un agent, When boss résout ou que l'agent tourne, Then la version du projet l'emporte pour cet agent seul et pour cette section seule; l'autre section reste celle du plugin.
- AC-DOCUMENTACCESS-4 : Given les cas limites, When ils sont rejoués, Then une redéfinition visant un agent inconnu est ignorée et signalée; une redéfinition dont le titre diffère en casse ou en libellé est traitée de même; un agent avec `Owns: none` reste valide; deux `Owns:` dans un agent sont refusés; une redéfinition de `Owns:` vers un genre déjà possédé par un autre agent est refusée et signalée; une seconde modification ajoutée à `Edits:` sur un document n'est acceptée que si le projet l'énonce; un brainstorm sans agent propriétaire est remis à storyman, jamais à bsman.

Edge cases to test:

- A CLAUDE.md redefines only `storyman §Resolve policy`: storyman's `Document access` stays the plugin's.
- A CLAUDE.md heading `foo §Resolve policy`, no `agents/foo.md`: ignored, named in boss's report.
- A CLAUDE.md heading `storyman §resolve policy` or `storyman §Resolve rules`: no redefinition, reported like an unknown target.
- A redefinition `epicman §Document access` with `Owns: story`: refused, storyman keeps the story, epicman keeps the plugin section.
- A redefinition giving storyman a second modification on the design doc: accepted.
- A brainstorm content handed over by boss: it goes to storyman, never to bsman.

## Dependencies

- Blocks: integration (`dependsOn: document-access`).
