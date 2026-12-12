---
feature: document-access
epic: agent-iteration-3
infix: DOCUMENTACCESS
status: ACTIVE
resolved: '2026-12-12'
---

# Story : chaque agent déclare ses documents et sa politique de resolve

## Story

En tant que Nicolas, je veux que chaque agent Compound déclare l'interface entre lui et ses documents, dans deux sections au texte identique d'un agent à l'autre, afin que boss remette chaque contenu au propriétaire du document concerné sans porter lui-même les cas particuliers.

## Context & goal

Première moitié de la story `integration`, découpée d'elle (OQ-INTEGRATION-4): boss ne peut remettre un contenu au propriétaire que si chaque agent déclare sa `Resolve policy`. Ce chantier se livre et se valide seul, avant la grammaire de boss.

Aujourd'hui la frontière agent / document est floue: epicman agit sur l'epic, mais aussi sur la story et le design; storyman sur la story, mais aussi sur le brainstorm et le design. Les deux sections la rendent lisible.

Interface décidée, non rouverte. Les titres sont en sentence case, d'un texte exact dans chaque agent: un CLAUDE.md de projet les cite par leur texte (« storyman §Resolve policy »).

- `## Document access`: trois libellés fixes, dans cet ordre. `Owns:` le genre de document que le langage ubiquitaire donne à cet agent, au plus un; `none` quand le langage ubiquitaire ne lui en donne aucun (boss, tddman, bsman, codebot, checkbot, reviewbot, donebot, wkbot, docman), sans inventer de genre. `Edits:` chaque document d'un autre propriétaire, avec une seule modification permise par document (storyman: brainstorm, supprime une entrée reportée; design, écrit IMPLEMENTED au submit; epicman: story, clés de statut en mode done). `Reads:` les documents lus seulement.
- `## Resolve policy`: ce que resolve fait sur les documents de cet agent, pour tout contenu d'intégration (réponses, brainstorm, retour). Un document sans agent propriétaire (un brainstorm) va à l'agent dont `Edits:` ou `Resolve policy` le nomme (storyman), jamais à bsman.
- Un CLAUDE.md de projet peut redéfinir chacune de ces sections pour un agent, séparément; il la cite par son texte exact. Les deux sections restent de la prose: `rbc.yaml` ne porte que des valeurs typées (story `project-config`).
- Une redéfinition ignorée ou refusée est signalée dans le rapport de l'agent ou de boss qui a lu le CLAUDE.md, jamais dans un fichier.

## Acceptance Criteria

- AC-DOCUMENTACCESS-1 : Given chaque définition d'agent Compound (`agents/*.md`), When on la lit, Then elle porte `## Document access` (`Owns:`, `Edits:`, `Reads:`, `none` valide, un seul `Owns:`) et `## Resolve policy`, au même texte de titre partout.
- AC-DOCUMENTACCESS-2 : Given un agent qui agit sur un document qu'il ne possède pas (epicman sur une story, storyman sur un brainstorm), When on lit son `Edits:`, Then chaque document édité porte une seule modification permise, nommée, et rien d'autre n'est écrit.
- AC-DOCUMENTACCESS-3 : Given un CLAUDE.md de projet qui redéfinit l'une de ces sections pour un agent, When boss résout ou que l'agent tourne, Then la version du projet l'emporte pour cet agent seul et pour cette section seule; l'autre section reste celle du plugin.
- AC-DOCUMENTACCESS-4 : Given les cas limites, When ils sont rejoués, Then une redéfinition visant un agent inconnu est ignorée et signalée; une redéfinition dont le titre diffère en casse ou en libellé est traitée de même; un agent avec `Owns: none` reste valide; deux `Owns:` dans un agent sont refusés; une redéfinition de `Owns:` vers un genre déjà possédé par un autre agent est refusée et signalée; une seconde modification ajoutée à `Edits:` sur un document n'est acceptée que si le projet l'énonce; un brainstorm sans agent propriétaire est remis à storyman, jamais à bsman.

## Boundaries

Prose du plugin seulement (`agents/*.md`, `ubiquitous-language.md`, `README.md`): aucune API de code n'est touchée.

## Documentation updates

- create `## Document access` et `## Resolve policy` in chaque `agents/*.md` — why: interface agent / documents, titres identiques
- change `agents/epicman.md` (§Facts and hand-offs, §The index, golden rule 2) — why: epicman n'écrit dans une story que ses clés de statut en mode done; `dependsOn` et les lignes Decisions passent à storyman par son rapport (`rbc:storyman update <feature> : <fait>`)
- create `skills/compound-routine/references/document-access.md` — why: les règles de redéfinition par CLAUDE.md, écrites une fois et pointées par chaque agent
- create `document owner` in `skills/compound-routine/references/ubiquitous-language.md` — why: terme nouveau
- change la redéfinition de ces sections par CLAUDE.md in `README.md` — why: le projet peut adapter l'interface
