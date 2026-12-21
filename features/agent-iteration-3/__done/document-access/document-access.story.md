---
feature: document-access
epic: agent-iteration-3
infix: DOCUMENTACCESS
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---

# Story : chaque agent déclare ses documents et sa politique de resolve

## Story

En tant que Nicolas, je veux que chaque agent Compound déclare l'interface entre lui et ses documents, dans deux sections au texte identique d'un agent à l'autre, afin que boss remette chaque contenu au propriétaire du document concerné sans porter lui-même les cas particuliers.

## Contexte & objectif

Première moitié de la story `integration`, découpée d'elle (OQ-INTEGRATION-4). Chaque agent déclare `## Document access` (`Owns:`, `Edits:`, `Reads:`) et `## Resolve policy`, titres en sentence case d'un texte exact; un CLAUDE.md de projet peut redéfinir chaque section pour un agent, séparément. Un brainstorm, sans agent propriétaire, va à storyman.

## Livré

### Requirements

- R-DOCUMENTACCESS-01 : Each of the 14 `agents/*.md` carries `## Document access` once, immediately followed by `## Resolve policy` once.
- R-DOCUMENTACCESS-02 : `## Document access` holds the labels `Owns:`, `Edits:`, `Reads:`, each once, in that order, then the line pointing to `document-access.md`.
- R-DOCUMENTACCESS-03 : `Owns:` names at most one genre: storyman story, epicman epic, designman design doc, fixman fix; the 10 other agents `none`. No genre is owned by two agents.
- R-DOCUMENTACCESS-04 : In the plugin text, `Edits:` names one modification per genre and nothing else is written in that genre; the values are those of §Boundaries.
- R-DOCUMENTACCESS-05 : `Edits:` never lists the `Answer:` line; filling it follows `open-question` §Rules for every writer and every document.
- R-DOCUMENTACCESS-06 : `## Resolve policy` states what resolve does on the owned document for answers, brainstorm and feedback alike; an agent with `Owns: none` writes `none` and the owner the content goes to.
- R-DOCUMENTACCESS-07 : storyman's `Resolve policy` names the brainstorm; a brainstorm content is handed to storyman, never to bsman.
- R-DOCUMENTACCESS-21 : epicman writes in a story only its status keys in done mode. A `dependsOn` read from a "blocked by" and a fact or hand-off naming a written story are named in its report as `rbc:storyman update <feature> : <fact>`; §Facts and hand-offs, §The index and golden rule 2 of `agents/epicman.md` change accordingly.
- R-DOCUMENTACCESS-41 : `skills/compound-routine/references/document-access.md` states the redefinition format of §Boundaries and the rules below, once.
- R-DOCUMENTACCESS-42 : A valid redefinition replaces that section, for that agent alone; the other section and the other agents keep the plugin text.
- R-DOCUMENTACCESS-43 : A heading naming an agent with no `agents/<agent>.md`, or whose title differs from the plugin's in case or wording, is no redefinition: ignored and reported.
- R-DOCUMENTACCESS-44 : A redefinition with two `Owns:`, or an `Owns:` naming a genre another agent owns, is refused and reported; the plugin section stays.
- R-DOCUMENTACCESS-45 : A redefinition may give a genre a second modification in `Edits:`: the project states it, so it is accepted.
- R-DOCUMENTACCESS-46 : The agent that reads the CLAUDE.md reports what it ignored or refused about its own sections; boss, when it resolves, also reports the unknown agents and near-miss titles. Nothing is written in a file.
- R-DOCUMENTACCESS-61 : `ubiquitous-language.md` §Documents defines `document owner`: the agent whose `Owns:` names the genre of a document; a brainstorm and a bulk have none, and a brainstorm content goes to storyman.
- R-DOCUMENTACCESS-62 : `README.md` explains that a project CLAUDE.md may redefine either section of an agent by its exact title, and links `document-access.md`.
- R-DOCUMENTACCESS-81 : A Go test in `go/internal/harness` reads every `agents/*.md` and fails when a file misses a title or carries it twice, when the three labels are absent or out of order, when an agent has two `Owns:`, when two agents own the same genre, or when `Edits:` names a genre twice. It is a test-only file next to `register_test.go`, kept in the suite.

### Acceptance Criteria

- AC-DOCUMENTACCESS-1 : Given chaque définition d'agent Compound (`agents/*.md`), When on la lit, Then elle porte `## Document access` (`Owns:`, `Edits:`, `Reads:`, `none` valide, un seul `Owns:`) et `## Resolve policy`, au même texte de titre partout.
- AC-DOCUMENTACCESS-2 : Given un agent qui agit sur un document qu'il ne possède pas (epicman sur une story, storyman sur un brainstorm), When on lit son `Edits:`, Then chaque document édité porte une seule modification permise, nommée, et rien d'autre n'est écrit.
- AC-DOCUMENTACCESS-3 : Given un CLAUDE.md de projet qui redéfinit l'une de ces sections pour un agent, When boss résout ou que l'agent tourne, Then la version du projet l'emporte pour cet agent seul et pour cette section seule; l'autre section reste celle du plugin.
- AC-DOCUMENTACCESS-4 : Given les cas limites, When ils sont rejoués, Then une redéfinition visant un agent inconnu est ignorée et signalée; une redéfinition dont le titre diffère en casse ou en libellé est traitée de même; un agent avec `Owns: none` reste valide; deux `Owns:` dans un agent sont refusés; une redéfinition de `Owns:` vers un genre déjà possédé par un autre agent est refusée et signalée; une seconde modification ajoutée à `Edits:` sur un document n'est acceptée que si le projet l'énonce; un brainstorm sans agent propriétaire est remis à storyman, jamais à bsman.

## Boundaries

Prose du plugin seulement (`agents/*.md`, `ubiquitous-language.md`, `README.md`) et un test Go sans API (`go/internal/harness`): aucune API de code n'est touchée.

## Décisions

- 2026-12-12 — epicman n'écrit dans une story que ses clés de statut en mode done; `dependsOn` et les lignes Décisions passent à storyman par le rapport d'epicman. Pourquoi : un seul propriétaire par genre de document. (R-DOCUMENTACCESS-21)

## Documentation updates

- created `## Document access` et `## Resolve policy` in chaque `agents/*.md`
- changed `agents/epicman.md` (§Facts and hand-offs, §The index, golden rule 2)
- created `skills/compound-routine/references/document-access.md`
- created `document owner` in `skills/compound-routine/references/ubiquitous-language.md`
- changed la redéfinition de ces sections par CLAUDE.md in `README.md`

## Dependencies

- Bloque `integration` (`dependsOn: document-access`)
