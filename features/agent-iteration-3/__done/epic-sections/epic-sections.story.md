---
feature: epic-sections
epic: agent-iteration-3
infix: EPICSECTIONS
dependsOn: integration
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---

# Story : Deux sections d'epic aux noms stricts

## Story

En tant que Nicolas, je veux que l'epic écrite par epicman porte les sections `## Feature Statement` et `## Context`, les mêmes dans les séries française et anglaise, afin qu'un programme extraie le titre, l'énoncé et le contexte d'une epic par des noms de section stricts.

## Contexte & objectif

Décision de Nicolas du 2026-12-11 : un programme extrait par code le titre, l'énoncé et le contexte d'une epic, ce qui exige des noms de section stricts. `## Epic` devient `## Feature Statement`; `## Contexte & architecture cible` et `## Context & target architecture` deviennent `## Context`. RBC reste tolérant : les anciens titres sont lus, jamais écrits ni migrés. Contrainte de la story `integration` (AC-INTEGRATION-5) : les changements de documentation énoncent le renommage sans la raison.

## Livré

### Requirements

- R-EPICSECTIONS-01: §Shared lists `## Feature Statement` and `## Context`; `## Epic` leaves §Shared.
- R-EPICSECTIONS-02: §Epic loses the `contextArchitecture` line. §Epic §Legacy markers gains `epicStatement: `## Epic` | `## Epic`` and `contextArchitecture: `## Contexte & architecture cible` | `## Context & target architecture``, under one sentence: these titles are read, never written, and never migrated; an epic keeps them byte for byte. The line-status markers of that list keep their own migration rule.
- R-EPICSECTIONS-03: A reader takes the statement from `## Feature Statement`, else from `## Epic`; the context from `## Context`, else from either old context title. An epic carrying both an old and a new title is read on the new one; the section under the old title is kept as written, neither dropped nor merged.
- R-EPICSECTIONS-04: §Epic states the intended mix: in an epic of the French series, `## Feature Statement` and `## Context` are written in English, every other header in French.
- R-EPICSECTIONS-21: `references/epicman/epic.template.md` writes `## Feature Statement` in place of `## Epic` and `## Context` in place of `## Context & target architecture`; the mandatory list reads "Feature Statement, Boundaries, Done, To do, Structuring decisions"; `## Context` stays optional.
- R-EPICSECTIONS-22: The template's series sentence ("In a French project each header and label is written through the French series") excepts the headers `headers.md` lists in §Shared: they are copied verbatim, never translated.
- R-EPICSECTIONS-41: Mode 1 step 3 of `agents/epicman.md` states in one sentence that `## Epic`, `## Contexte & architecture cible` and `## Context & target architecture` stay as written at restructure and at every pass of every mode.
- R-EPICSECTIONS-42: For the mandatory-section check, `## Epic` counts as `## Feature Statement`: epicman never adds a `## Feature Statement` next to an existing `## Epic`. Adding it would migrate the epic, which the story excludes.
- R-EPICSECTIONS-43: §Migration of `agents/epicman.md` does not list the three titles: they are not migrated.
- R-EPICSECTIONS-61: After the change, a search for the three old titles in `agents/`, `skills/`, `references/`, `README.md` and `go/` finds only `headers.md` and the Go test data, AC-EPICSECTIONS-4 verbatim. Go code that reads the old titles tolerantly is not excepted here: bulker-yaml (frontmatter epic) carries that exception when it lands.
- R-EPICSECTIONS-62: The story headers `## Story`, `## Contexte & objectif` and `## Context & goal` are unchanged, in `headers.md`, the story template and `go/internal/harness/doc.go`.

### Acceptance Criteria

- AC-EPICSECTIONS-1 : Given epicman écrit ou restructure une epic, When il lit le gabarit, Then l'énoncé est sous `## Feature Statement` et le contexte sous `## Context`, en français comme en anglais, et la liste des sections obligatoires nomme `Feature Statement`.
- AC-EPICSECTIONS-2 : Given une epic écrite avec `## Epic`, `## Contexte & architecture cible` ou `## Context & target architecture`, When un agent la lit, Then il la lit comme avant, et epicman, à sa prochaine passe (restructuration ou livraison d'une story), laisse ces titres tels quels, octet pour octet, sans rien renommer.
- AC-EPICSECTIONS-3 : Given `skills/compound-routine/references/headers.md`, When on le lit, Then `## Feature Statement` et `## Context` figurent dans les chaînes identiques aux deux séries, et les trois anciens titres figurent comme marqueurs hérités, lus et jamais écrits.
- AC-EPICSECTIONS-4 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/`, When on cherche les anciens titres, Then aucun fichier ne les nomme sauf headers.md, comme marqueurs hérités, et les jeux d'essai Go qui servent à prouver la lecture tolérante.
- AC-EPICSECTIONS-5 : Given les cas limites, When ils sont rejoués, Then une epic qui porte à la fois `## Epic` et `## Feature Statement` est lue sur le nouveau titre sans perdre l'ancien contenu; une epic sans section de contexte reste valide (la section est optionnelle); dans une epic française neuve, `## Feature Statement` et `## Context` restent en anglais, les autres sections restent françaises (mélange voulu, énoncé dans headers.md); `## Story`, `## Context & goal` et `## Contexte & objectif` d'une story ne changent pas; `grep -ri "rooftop\|relay"` sur `agents/`, `skills/` et `references/` ne trouve rien.

## Boundaries

Prose du plugin seulement (`references/epicman/epic.template.md`, `skills/compound-routine/references/headers.md`, `agents/epicman.md`) : aucune API de code n'est touchée. Le Go ne lit aucun de ces titres; `harness check doc` ne contrôle que les stories et les designs.

## Décisions

- 2026-12-12 — les trois anciens titres restent lus, jamais écrits ni migrés par epicman. Pourquoi : Nicolas migre ses epics à la main, hors du plugin.

## Documentation updates

- changed `contextArchitecture` and `## Epic` entries, and added the legacy markers, in `skills/compound-routine/references/headers.md`
- changed `## Feature Statement`, `## Context`, the mandatory list and the series sentence in `references/epicman/epic.template.md`
- changed the rule of sections left as written in `agents/epicman.md`

## Dependencies

- integration: lifted
