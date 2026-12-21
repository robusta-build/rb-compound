# Headers — the French and English series

**Last updated:** 2026-12-12

Design: `features/compound-plugins-epic/agents-english/agents-english.design.md`; `features/agent-iteration-3/__done/epic-sections/epic-sections.design.md` (R-EPICSECTIONS-01, R-EPICSECTIONS-02, R-EPICSECTIONS-03, R-EPICSECTIONS-04). The plugin is written in English. Compound documents exist in two series of markers, French and English. A writer picks a series by project language; a reader accepts both, with no conversion. The metadata of a document is its frontmatter, see `frontmatter.md`. The date labels, the composite statuses (`doneStatus`, `submittedStatus`, `onBranch`) and the shared bold markers below are read in fallback, mapped to keys by `frontmatter.md` §Markers to keys, and edited only on a document without a block.

Line grammar: one marker per line, `- <key>: `<fr>` | `<en>``. Keys are unique across the file. A marker with two French forms gets two lines with distinct keys. The French column is copied byte for byte from the documents written before the English series existed.

## Project language

The language of a project is read in this order, the first source that settles it winning:

1. The documents of the feature: its story, then its epic. The series of its first non-shared header settles it; the date label no longer counts. No key carries the language.
2. The epic of the feature, when the feature has no story yet.
3. The README of the project: the language of its prose.
4. The request: its language. A project with no README and no document takes the language of the request.

Brainstorms and designs never count: a brainstorm is English with labels in the project language, a design is English in every project. The shared headers (`## Boundaries`, `## Open Questions & Gaps`…) decide nothing.

A mixed document is read section by section, each header in either series. A writer adds an entry in the series of the section it extends, a new section in the language of the document, and never rewrites an existing header.

A header no reader knows is ordinary prose: the section is kept as found and no reader stops on it.

## Story

- contextGoal: `## Contexte & objectif` | `## Context & goal`
- delivered: `## Livré` | `## Delivered`
- decisions: `## Décisions` | `## Decisions`
- decisionLine: `- AAAA-MM-JJ — <décision>. Pourquoi : <rationale courte>.` | `- YYYY-MM-DD — <decision>. Why: <short rationale>.`
- reopened: `réouverte : <pourquoi>` | `reopened: <why>`
- ref: `Réf : <clé>` | `Ref: <key>`
- lifted: `levée` | `lifted`
- doneStatus: `DONE (AAAA-MM-JJ, commit abc1234 sur <branche>)` | `DONE (YYYY-MM-DD, commit abc1234 on <branch>)`
- submittedStatus: `SUBMITTED (AAAA-MM-JJ, commit abc1234)` | `SUBMITTED (YYYY-MM-DD, commit abc1234)`
- onBranch: `sur <branche>` | `on <branch>`
- statement: `En tant que <rôle>, je veux <capacité> afin de <bénéfice>` | `As a <role>, I want <capability> so that <benefit>`
- proposition: `- Proposition :` | `- Proposition:`
- rationale: `- Rationale :` | `- Rationale:`
- rloq: `- Rloq :` | `- Rloq:`
- storyTitle: `<Titre court et parlant>` | `<Short, telling title>`
- optionalSection: `<Section métier optionnelle>` | `<Optional business section>`

## Epic

- done: `## Fait` | `## Done`
- todo: `## À faire` | `## To do`
- structuringDecisions: `## Décisions structurantes` | `## Structuring decisions`
- todoWord: `À faire` | `To do`
- outOfScope: `## Hors scope` | `## Out of scope`
- epicTitle: `<Titre court et parlant>` | `<Short, telling title>`
- epicVersion: `<POC | MVP | V1 | V2 — version en cours de l'epic>` | `<POC | MVP | V1 | V2 — current version of the epic>`
- dependsOmitted: `<ids d'epics séparés par des virgules — ligne omise sans dépendance>` | `<epic ids separated by commas — line omitted without a dependency>`
- dependsBlock: `Dépendances :` | `Dependencies:`

In an epic of the French series, `## Feature Statement` and `## Context` stay in English (§Shared); every other header is French. A reader takes the statement from `## Feature Statement`, else from the legacy `epicStatement`; the context from `## Context`, else from `contextArchitecture`. An epic carrying an old and a new title is read on the new one, the old section kept as written.

### Legacy markers

The two titles below are read, never written, never migrated: an epic keeps them byte for byte. `epicStatement` decides no language, its two forms being identical: the reader skips it for §Project language.

- epicStatement: `## Epic` | `## Epic`
- contextArchitecture: `## Contexte & architecture cible` | `## Context & target architecture`

The line markers below are read only (migration by epicman, boss Pick on an old epic), never written; the six line statuses of §Shared replace them.

- storiesOfEpic: `## Stories de l'epic` | `## Stories of the epic`
- blockedBy: `— bloqué par` | `— blocked by`
- storyToWrite: `story à écrire` | `story to write`
- storyWritten: `story écrite` | `story written`
- storyStates: `en cours / prête / landed / done / à faire / archivée` | `in progress / ready / landed / done / to do / archived`
- implementedAwaiting: `implémenté, en attente de validation` | `implemented, awaiting validation`
- storyWrittenNotStarted: `story écrite, pas commencée` | `story written, not started`
- blockedByX: `bloqué par X` | `blocked by X`

## Brainstorm

- movedQuestions: `## Questions reportées` | `## Moved questions`
- autonomousDecision: `**Décision (autonome):**` | `**Decision (autonomous):**`
- decision: `**Décision:**` | `**Decision:**`
- problem: `**Problème:**` | `**Problem:**`
- optionsConsidered: `**Options considérées:**` | `**Options considered:**`
- consequencesIfNothing: `**Conséquences si on ne fait rien:**` | `**Consequences if nothing is done:**`
- switchAuto: `passe en automatic` | `switch to automatic`
- switchAutoShort: `passe en auto` | `switch to auto`
- continueAlone: `continue tout seul` | `continue alone`
- continueAloneShort: `continue seul` | `continue on your own`
- finishAlone: `finis tout seul` | `finish alone`
- finishAloneShort: `finis seul` | `finish on your own`

## Arguments and replies

Invocation arguments, either form with the same meaning. Documentation and launches write the English form; `bulker` still prints `avec brainstorm`.

- withBrainstorm: `avec brainstorm` | `with brainstorm`
- withBrainstorms: `avec brainstorms` | `with brainstorms`
- untilStep: `jusqu'au <step>` | `until <step>`
- untilTheStep: `jusqu'à la <step>` | `until <step>`

Refusals another agent matches are fixed strings, written in English whatever the language of the request. The French forms are read only.

- epicmanRefusal: `en attente de validation utilisateur — rien journalisé` | `awaiting user validation — nothing logged`
- storymanTicketRefusal: `ticket manquant — rien soumis` | `missing ticket — nothing submitted`
- storymanRefusal: `en attente de validation utilisateur — rien soumis` | `awaiting user validation — nothing submitted`

## Shared

Strings identical in both series. The bold markers are read in fallback only, as above.

- `# Story :`
- `# Epic :`
- `# Fix :`
- `**Feature :**`
- `**Infix :**`
- `**Status :**`
- `**Epic :**`
- `**Version :**`
- `**Depends on :**`
- `**Owner :**`
- `## Story`
- `## Feature Statement`
- `## Context`
- `## Acceptance Criteria`
- `## Boundaries`
- `## Open Questions & Gaps`
- `## Documentation updates`
- `## Dependencies`
- `### Requirements`
- `### Acceptance Criteria`
- `ACTIVE`, `SUBMITTED`, `DONE`, `LANDED`, `READY`
- `- Arbitrage (<user>, <date>) :`
- `- Fixed:`
- Epic line statuses, never translated, identical in both series: `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`; line `- [<slug>](<path>) — <goal, 20 words at most> — <status>`
