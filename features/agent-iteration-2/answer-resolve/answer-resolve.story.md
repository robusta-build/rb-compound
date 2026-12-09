---
lastUpdate: '2026-12-09'
feature: answer-resolve
infix: ANSWERRESOLVE
status: ACTIVE
reintegration: '2026-12-09'
---
# Story : Answer et resolve, un seul verbe

## Story

En tant que Nicolas, je veux que la ligne `Resolution:` devienne `Answer:` et qu'un seul verbe `resolve` vaille pour bulkman, storyman, designman, epicman et boss, afin de ne plus enchaîner `bulkman resolve` puis `boss update` pour traiter les questions d'une epic.

## Context & goal

Le mot « résolution » désigne la réponse ET l'action de la porter dans le document; trois verbes (`resolve`, `fold`, `update`) couvrent la même idée. `Answer` (A majuscule) entre dans le langage commun (`ubiquitous-language.md`) comme mot-clé. Version 0.1: le passé ne pèse pas, aucune compatibilité avec `Resolution:`.

Cycle d'une entrée de `## Open Questions & Gaps`:

- pending: `Answer:` vide
- answered: `Answer:` remplie, par Nicolas ou, en atw, par boss (`lgtm (boss atw)`)
- resolved: la réponse portée et intégrée par le bon document rbc, l'entrée retirée du document

Un seul verbe, une seule définition: resolve un document = porter chaque entrée answered de ce document là où elle va, puis la retirer du document. `fold` se fond dans cette définition; le nom d'acteur `integrator` disparaît, les agents sont nommés tels quels. « entrées résolues » au sens de « remplies » devient « entrées answered ».

Empreinte: `Resolution` apparaît dans une centaine de fichiers (agents, skills, references, README, package Go `bulker`, tests du harnais). Le parseur du bulker lit `Answer:`.

## Verbes resolve

- `bulkman resolve <epic>`: les Answers du bulk reviennent à leurs entrées sources, le bulk est reconstruit sans elles. Mécanique (`rbc bulker resolve`, nom inchangé).
- `storyman resolve <story|epic>`, `designman resolve <feature>`, `epicman resolve <epic>`: les entrées answered sont réécrites dans le corps du document puis supprimées. Jugement.
- `boss resolve <epic>`: résout les questions de l'epic et de toutes ses stories; `boss resolve <story>`: les questions de cette story. Une question answered est intégrée dans le bon document rbc: boss juge ce que la réponse y modifie. Une question vide: boss y répond, puis l'intègre de la même façon. Seule exception: hors atw, une RLOQ vide reste à l'ingénieur. Les Answers viennent du bulk s'il existe (boss lance bulker resolve lui-même, sans `bulkman resolve` séparé), sinon des documents rbc de l'epic, ce que son rapport indique. Remplace `boss update <target>` (story boss-update).
- Formes remplacées: `storyman update <epic>`, `storyman update <story>` en intégration seule, `designman update <feature> : fold the resolved entries`, `epicman update <epic> : fold the resolved entries`, `boss update <target>`.
- `update` garde son sens: une entrée venue de l'extérieur du document (événement, livraison, brainstorm): `storyman update <feature>`, `storyman update <story> with brainstorm`, `epicman update <epic> : <event>`, `designman update <feature> : <event>`.
- Inchangés: `bulkman <epic>` (gather), `submit`, `done`, `prepare`, `fixman reopen`.

## Acceptance Criteria

- AC-ANSWERRESOLVE-1 : Given une entrée d'Open Questions & Gaps, When un agent l'écrit ou le bulker la lit, Then la ligne s'appelle `Answer:` et `Resolution:` n'existe plus dans le plugin (agents, skills, references, README, Go, tests), et `Answer` figure dans le langage commun comme mot-clé. Seules exceptions: les documents sous `features/`, qui gardent leur historique, et la fixture de test d'ancien format qui prouve qu'une ligne `Resolution:` n'est pas une réponse (AC-ANSWERRESOLVE-7).
- AC-ANSWERRESOLVE-2 : Given une entrée, When elle passe de pending à answered à resolved, Then « answered » veut dire `Answer:` remplie, « resolved » veut dire réponse portée et entrée retirée, et `fold`, `integrator` et « entrées résolues » au sens de « remplies » ont disparu de la prose du plugin.
- AC-ANSWERRESOLVE-3 : Given un bulk avec des Answers, When `bulkman resolve <epic>` tourne, Then chaque Answer est copiée verbatim dans l'entrée source, le bulk est reconstruit sans elle, et une `Answer:` déjà remplie dans le document gagne sur le bulk.
- AC-ANSWERRESOLVE-4 : Given un document avec des entrées answered, When `storyman resolve`, `designman resolve` ou `epicman resolve` tourne, Then chaque réponse est réécrite dans le corps puis l'entrée est supprimée, et les entrées pending restent.
- AC-ANSWERRESOLVE-5 : Given une epic avec ou sans bulk, When `boss resolve <epic>` tourne, Then chaque question answered de l'epic et de ses stories est intégrée dans le bon document rbc, chaque question vide reçoit une réponse de boss puis est intégrée, sauf une RLOQ vide hors atw, laissée à l'ingénieur; les Answers du bulk sont prises s'il existe, sinon boss lit les Answers en place et le dit dans son rapport; `boss resolve <story>` ne traite que cette story.
- AC-ANSWERRESOLVE-6 : Given les anciennes formes, When on lit le plugin, Then `storyman update <epic>`, l'intégration seule de `storyman update`, `designman`/`epicman update : fold the resolved entries` et `boss update <target>` n'existent plus, et `update` ne désigne que l'entrée venue de l'extérieur du document.
- AC-ANSWERRESOLVE-7 : Given les cas limites, When ils sont rejoués, Then une story sans entrée answered ne change pas ; un document ancien portant `Resolution:` n'est pas lu comme une réponse ; une entrée `decide` signée `Answer: lgtm (<agent>)` se résout comme une réponse humaine ; une epic sans story answered résout seulement son propre document ; les tests Go du bulker et du harnais restent verts.
## Boundaries

### CLI API of package `internal/bulker` (module `go`) — modified

Client code: `bulkman`, `boss`.

- `rbc bulker resolve <epic>`: signature et codes de sortie inchangés; la forme de la sortie reste la même et son texte suit le renommage (`filled Answer`).
- Le format qu'il lit et écrit change: la ligne d'une entrée est `Answer:` au lieu de `Resolution:`.
- L'ancien label `Note:` reste lu par le bulker, sans changement.

Le reste du plugin (agents, skills, references) est de la prose, sans API.

## Documentation updates

- change `Resolution` en `Answer`, le cycle pending / answered / resolved et le verbe `resolve` dans `skills/open-question/SKILL.md`, `skills/relevant-oq/SKILL.md`, `skills/compound-routine/SKILL.md` — why: une seule définition du verbe et de la ligne
- change `Answer` (mot-clé), `resolve` et la fin de `fold` / `integrator` dans `skills/compound-routine/references/ubiquitous-language.md` — why: langage commun
- change les modes `resolve` et les formes remplacées dans `agents/storyman.md`, `agents/designman.md`, `agents/epicman.md`, `agents/bulkman.md`, `agents/boss.md` — why: un verbe par agent
- change `README.md` (commandes, cycle des entrées) et `go/internal/bulker/README.md` — why: le parseur lit `Answer:`
- change `Resolution` et `fold` dans `go/go.archi.md` et `rb-compound.archi.md` — why: les notes d'architecture décrivent le package `internal/bulker` et le cycle des entrées
- change `Resolution` et `fold` dans `references/designman/bulk.md`, `references/storyman/story.template.md`, `references/epicman/epic.template.md` — why: les gabarits et la référence du bulk écrivent la ligne d'une entrée
- change `Resolution` et `fold` dans `skills/brainstorm/SKILL.md` et `skills/compound-routine/references/frontmatter.md` — why: une seule définition de la ligne et du verbe
- change `Resolution` et `fold` dans `agents/bsman.md`, `agents/donebot.md`, `agents/fixman.md`, `agents/tddman.md` — why: ces agents lisent ou écrivent des entrées d'Open Questions & Gaps
