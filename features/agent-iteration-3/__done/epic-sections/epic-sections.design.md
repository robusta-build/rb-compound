---
feature: epic-sections
infix: EPICSECTIONS
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '5aff215'
sources: '[story](epic-sections.story.md), [brainstorm](epic-sections.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---
# Design: two epic sections with strict names

Status note: validated by boss atw

## Goal

The epic template writes `## Feature Statement` and `## Context`, identical in both series; `headers.md` registers them as shared strings and keeps `## Epic`, `## Contexte & architecture cible` and `## Context & target architecture` as legacy titles, read and never written nor renamed. The why is in the [story](epic-sections.story.md).

## Boundaries

No API touched: three prose files change, `skills/compound-routine/references/headers.md`, `references/epicman/epic.template.md` and `agents/epicman.md`; the changed contract is the section titles of an epic document (R-EPICSECTIONS-01 to R-EPICSECTIONS-05). No Go code reads an epic section title today (`go/internal/harness/doc.go` knows story headers only); the old titles appear in Go only in `go/internal/bulker/testdata/**/design-pipeline.epic.md`.

## Technical Constraints

- Readers match a header on the whole line: `## Context` never matches the story header `## Context & goal`.
- Project language (`headers.md` §Project language) is settled by the first non-shared header. With both new titles shared, a new epic is settled by `## Fait` / `## Done`, a mandatory section, so detection keeps working; an old epic is still settled by its old context title.
- Agent and reference files stay in English. No file of `agents/`, `skills/`, `references/` names the program that reads the titles (AC-INTEGRATION-5): the rename is stated without its reason.

## Requirements

### headers.md

- R-EPICSECTIONS-01: §Shared lists `## Feature Statement` and `## Context`; `## Epic` leaves §Shared.
- R-EPICSECTIONS-02: §Epic loses the `contextArchitecture` line. §Epic §Legacy markers gains `epicStatement: `## Epic` | `## Epic`` and `contextArchitecture: `## Contexte & architecture cible` | `## Context & target architecture``, under one sentence: these titles are read, never written, and never migrated; an epic keeps them byte for byte. The line-status markers of that list keep their own migration rule.
- R-EPICSECTIONS-03: A reader takes the statement from `## Feature Statement`, else from `## Epic`; the context from `## Context`, else from either old context title. An epic carrying both an old and a new title is read on the new one; the section under the old title is kept as written, neither dropped nor merged.
- R-EPICSECTIONS-04: §Epic states the intended mix: in an epic of the French series, `## Feature Statement` and `## Context` are written in English, every other header in French.

### Epic template

- R-EPICSECTIONS-21: `references/epicman/epic.template.md` writes `## Feature Statement` in place of `## Epic` and `## Context` in place of `## Context & target architecture`; the mandatory list reads "Feature Statement, Boundaries, Done, To do, Structuring decisions"; `## Context` stays optional.
- R-EPICSECTIONS-22: The template's series sentence ("In a French project each header and label is written through the French series") excepts the headers `headers.md` lists in §Shared: they are copied verbatim, never translated.

### epicman

- R-EPICSECTIONS-41: Mode 1 step 3 of `agents/epicman.md` states in one sentence that `## Epic`, `## Contexte & architecture cible` and `## Context & target architecture` stay as written at restructure and at every pass of every mode.
- R-EPICSECTIONS-42: For the mandatory-section check, `## Epic` counts as `## Feature Statement`: epicman never adds a `## Feature Statement` next to an existing `## Epic`. Adding it would migrate the epic, which the story excludes.
- R-EPICSECTIONS-43: §Migration of `agents/epicman.md` does not list the three titles: they are not migrated.

### Chain

- R-EPICSECTIONS-61: After the change, a search for the three old titles in `agents/`, `skills/`, `references/`, `README.md` and `go/` finds only `headers.md` and the Go test data, AC-EPICSECTIONS-4 verbatim. Go code that reads the old titles tolerantly is not excepted here: bulker-yaml (frontmatter epic) carries that exception when it lands.
- R-EPICSECTIONS-62: The story headers `## Story`, `## Contexte & objectif` and `## Context & goal` are unchanged, in `headers.md`, the story template and `go/internal/harness/doc.go`.

## Acceptance Criteria

- AC-EPICSECTIONS-1 : Given epicman écrit ou restructure une epic, When il lit le gabarit, Then l'énoncé est sous `## Feature Statement` et le contexte sous `## Context`, en français comme en anglais, et la liste des sections obligatoires nomme `Feature Statement`.
- AC-EPICSECTIONS-2 : Given une epic écrite avec `## Epic`, `## Contexte & architecture cible` ou `## Context & target architecture`, When un agent la lit, Then il la lit comme avant, et epicman, à sa prochaine passe (restructuration ou livraison d'une story), laisse ces titres tels quels, octet pour octet, sans rien renommer.
- AC-EPICSECTIONS-3 : Given `skills/compound-routine/references/headers.md`, When on le lit, Then `## Feature Statement` et `## Context` figurent dans les chaînes identiques aux deux séries, et les trois anciens titres figurent comme marqueurs hérités, lus et jamais écrits.
- AC-EPICSECTIONS-4 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/`, When on cherche les anciens titres, Then aucun fichier ne les nomme sauf headers.md, comme marqueurs hérités, et les jeux d'essai Go qui servent à prouver la lecture tolérante.
- AC-EPICSECTIONS-5 : Given les cas limites, When ils sont rejoués, Then une epic qui porte à la fois `## Epic` et `## Feature Statement` est lue sur le nouveau titre sans perdre l'ancien contenu; une epic sans section de contexte reste valide (la section est optionnelle); dans une epic française neuve, `## Feature Statement` et `## Context` restent en anglais, les autres sections restent françaises (mélange voulu, énoncé dans headers.md); `## Story`, `## Context & goal` et `## Contexte & objectif` d'une story ne changent pas; `grep -ri "rooftop\|relay"` sur `agents/`, `skills/` et `references/` ne trouve rien.

Edge cases to test:

- An epic with both `## Epic` and `## Feature Statement`: the statement comes from the new title, the old section stays as written.
- An old epic with `## Epic` only, restructured by epicman: no `## Feature Statement` is added, the title is unchanged.
- An old epic with `## Contexte & architecture cible`, updated for a delivered story: only Done, To do and the decisions change; the context title stays byte for byte.
- An epic with no context section at all: valid.
- A new French epic: `## Feature Statement` and `## Context` in English, `## Fait`, `## À faire`, `## Décisions structurantes` in French; its language reads as French.

## Dependencies

- Depends on: integration, which rewords the ordinary words containing `relay` in `agents/boss.md`, `agents/bulkman.md` and `agents/storyman.md`; this story does not reword them.
