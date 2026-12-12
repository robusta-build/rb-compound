---
feature: epic-sections
epic: agent-iteration-3
infix: EPICSECTIONS
dependsOn: integration
status: ACTIVE
resolved: '2026-12-12'
---

# Story : Deux sections d'epic aux noms stricts

## Story

En tant que Nicolas, je veux que l'epic écrite par epicman porte les sections `## Feature Statement` et `## Context`, les mêmes dans les séries française et anglaise, afin qu'un programme extraie le titre, l'énoncé et le contexte d'une epic par des noms de section stricts.

## Contexte & objectif

Décision de Nicolas du 2026-12-11 (OQ-SKYWATCH-5 de l'epic `skyscraper-watch` du projet Rooftop). Rooftop suit les projets RBC et pousse un bulk par epic au relay. Ce bulk embarque le contexte de l'epic, extrait par code : le titre, la section « Feature Statement » et la section « Context ». L'extraction exige des noms de section stricts.

- `## Epic` devient `## Feature Statement`.
- `## Contexte & architecture cible` et `## Context & target architecture` deviennent `## Context`.
- Les deux noms neufs sont identiques dans les deux séries.
- RBC reste tolérant : les lecteurs acceptent les anciens noms, les epics déjà écrites restent lisibles. Rooftop est strict et signale les anciens noms; aucune epic existante n'est migrée par cette story. Epicman ne migre rien non plus : Nicolas migre ses epics à la main, hors du plugin.

Contrainte de la story `integration` (AC-INTEGRATION-5) : ni Rooftop ni le relay ne sont nommés dans `agents/`, `skills/` et `references/`. Les changements de documentation énoncent le renommage sans la raison.

## Acceptance Criteria

- AC-EPICSECTIONS-1 : Given epicman écrit ou restructure une epic, When il lit le gabarit, Then l'énoncé est sous `## Feature Statement` et le contexte sous `## Context`, en français comme en anglais, et la liste des sections obligatoires nomme `Feature Statement`.
- AC-EPICSECTIONS-2 : Given une epic écrite avec `## Epic`, `## Contexte & architecture cible` ou `## Context & target architecture`, When un agent la lit, Then il la lit comme avant, et epicman, à sa prochaine passe (restructuration ou livraison d'une story), laisse ces titres tels quels, octet pour octet, sans rien renommer.
- AC-EPICSECTIONS-3 : Given `skills/compound-routine/references/headers.md`, When on le lit, Then `## Feature Statement` et `## Context` figurent dans les chaînes identiques aux deux séries, et les trois anciens titres figurent comme marqueurs hérités, lus et jamais écrits.
- AC-EPICSECTIONS-4 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/`, When on cherche les anciens titres, Then aucun fichier ne les nomme sauf headers.md, comme marqueurs hérités, et les jeux d'essai Go qui servent à prouver la lecture tolérante.
- AC-EPICSECTIONS-5 : Given les cas limites, When ils sont rejoués, Then une epic qui porte à la fois `## Epic` et `## Feature Statement` est lue sur le nouveau titre sans perdre l'ancien contenu; une epic sans section de contexte reste valide (la section est optionnelle); dans une epic française neuve, `## Feature Statement` et `## Context` restent en anglais, les autres sections restent françaises (mélange voulu, énoncé dans headers.md); `## Story`, `## Context & goal` et `## Contexte & objectif` d'une story ne changent pas; `grep -ri "rooftop\|relay"` sur `agents/`, `skills/` et `references/` ne trouve rien.

## Boundaries

Prose du plugin seulement (`references/epicman/epic.template.md`, `skills/compound-routine/references/headers.md`, `agents/epicman.md`) : aucune API de code n'est touchée. Le Go ne lit aucun de ces titres; `harness check doc` ne contrôle que les stories et les designs.

## Documentation updates

- change la clé `contextArchitecture` de §Epic, `## Epic` de §Shared, et ajouter les anciens titres aux marqueurs hérités in `skills/compound-routine/references/headers.md` — why: deux noms neufs identiques dans les deux séries, anciens noms lus seulement
- change `## Epic` en `## Feature Statement`, `## Context & target architecture` en `## Context`, et la liste des sections obligatoires in `references/epicman/epic.template.md` — why: gabarit écrit par epicman
- change la phrase sur la série française in `references/epicman/epic.template.md`: elle dit que les titres listés en §Shared sont copiés tels quels — why: `## Feature Statement` et `## Context` restent en anglais dans une epic française
- change la règle des sections laissées telles quelles in `agents/epicman.md`: une phrase, les trois anciens titres restent comme écrits à la restructuration et à chaque passe — why: sans elle l'étape de restructuration les renommerait
- change toute autre mention de ces titres in `agents/`, `skills/`, `references/` et `README.md` (grep) — why: un seul nom par section
