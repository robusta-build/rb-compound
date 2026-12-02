---
lastUpdate: '2026-12-02'
feature: epic-story-deps
infix: EPICSTORYDEPS
status: SUBMITTED
statusDate: '2026-12-02'
commit: '843782d'
reintegration: '2026-12-02'
---

# Story : Le dependsOn d'une epic accepte des stories

## Story

En tant que Nicolas, je veux qu'une epic puisse attendre une story d'une autre epic, afin que l'epic B parte dès que la partie de A dont elle a besoin est SUBMITTED, sans attendre la fin de A ni lister sept stories.

## Contexte & objectif

Le `dependsOn` d'une epic n'acceptait que des ids d'epic : B n'était débloquée que lorsque A était entièrement faite. Il accepte désormais des slugs de story, résolus comme ceux du `dependsOn` d'une story, et satisfaits à SUBMITTED, LANDED, DONE ou archivés. Risque accepté : si l'humain livre les stories de A dans le désordre, B peut partir trop tôt.

## Livré

### Requirements

- R-EPICSTORYDEPS-01 : An item of an epic `dependsOn` is an epic id or a story slug; the epic lookup runs first, and a match reads as the epic.
- R-EPICSTORYDEPS-02 : Without an epic match, the story lookup covers `features/`, `__done/` and `__future/`; one file outside `__done/` decides, several outside `__done/` read ambiguous, files only under `__done/` read archived, none reads not found.
- R-EPICSTORYDEPS-03 : A story item is satisfied when archived or SUBMITTED, LANDED or DONE; otherwise waiting; the To do order of the other epic is never checked.
- R-EPICSTORYDEPS-04 : A story item adds an edge to the epic whose folder holds the story, for cycle detection; a story under no epic adds none.
- R-EPICSTORYDEPS-05 : epicman's `Dependencies:` report names a story not written yet, an ambiguous story, an archived story and a `dependsOn` of more than 2 items, one line each.
- R-EPICSTORYDEPS-21 : An epic is unblocked when it is not done, on no cycle, and every item, epic or story, is satisfied.
- R-EPICSTORYDEPS-22 : `boss refused:` and `pmf: no unblocked epic` name the unsatisfied items in `dependsOn` order, suffixed `(not found)` or `(ambiguous)` when so.
- R-EPICSTORYDEPS-23 : Pick reads once per run; a reopened story never stops an epic already running.
- R-EPICSTORYDEPS-41 : In an epic `dependsOn` and in the Proposition of an Open Question on a dependency, epicman writes one item per other epic: its last needed story in that epic's To do order, or the epic id. At most 2 items; more only when more than 2 other epics remain, all written and reported.
- R-EPICSTORYDEPS-42 : The 2-item limit is a writing rule: `rbc frontmatter check` keeps accepting any list of items without space or comma, mixed kinds and more than 2 items included.
- R-EPICSTORYDEPS-61 : Module `go` is unchanged; the only Go addition is a `schema_test.go` case pinning an epic `dependsOn` of 3 mixed items as valid.

### Acceptance Criteria

- AC-EPICSTORYDEPS-1 : Given une epic B dont le `dependsOn` nomme une story de l'epic A, When Pick cherche l'epic suivante, Then B est débloquée dès que cette story est SUBMITTED, LANDED ou DONE, même si A compte encore des items À faire.
- AC-EPICSTORYDEPS-2 : Given une epic B qui attend une story de A encore ACTIVE, ou rouverte après avoir été SUBMITTED, When Pick cherche l'epic suivante, Then B est bloquée et le message nomme la story attendue ; une B déjà lancée n'est pas arrêtée.
- AC-EPICSTORYDEPS-3 : Given une story attendue introuvable dans le dépôt, ou dont le slug est porté par deux fichiers story hors `__done`, When Pick la résout, Then B se lit bloquée, et le message nomme l'ambiguïté dans le second cas.
- AC-EPICSTORYDEPS-4 : Given un `dependsOn` d'epic mêlant ids d'epic et slugs de story, When `rbc frontmatter check` le lit, Then il est valide, y compris au-delà de 2 items.
- AC-EPICSTORYDEPS-5 : Given epicman écrit le `dependsOn` d'une epic, ou la Proposition d'une OQ sur une dépendance, When B n'a besoin que d'une chaîne de stories de A, Then il écrit au plus 2 items et nomme la dernière story nécessaire, dans l'ordre de À faire de A.
- AC-EPICSTORYDEPS-6 : Given un item qui est à la fois un id d'epic et un slug de story, When il est résolu, Then il se lit comme l'epic ; un item sans id d'epic correspondant et avec un slug de story se lit comme cette story.
- AC-EPICSTORYDEPS-7 : Given les cas limites, When ils sont rejoués, Then une story de A livrée dans le désordre débloque B sans contrôle de l'ordre ; une story attendue archivée sous `__done` ou rangée sous `__future` est résolue par son statut ; un `dependsOn` qui mêle l'id de A et une story de A reste bloqué tant que A n'est pas faite (les deux items doivent tenir) ; un cycle entre epics via des stories, y compris B qui attend une story de B, se lit comme un cycle `dependsOn`.

## Boundaries

Aucune API de code touchée : le texte des agents (`agents/epicman.md` §Dependencies, `agents/boss.md` Pick) et des références change. Le schéma Go accepte déjà tout item sans espace ni virgule ; seul un cas de `schema_test.go` le fige.

## Décisions

- 2026-12-02 — Un item story est satisfait à SUBMITTED, LANDED, DONE ou archivé, sans contrôle de l'ordre de À faire de l'autre epic. Why: risque accepté par Nicolas.
- 2026-12-02 — La limite de 2 items est une règle d'écriture, pas une erreur de `rbc frontmatter check`. Why: le schéma ne lit pas la nature des items.
- 2026-12-02 — Un id à la fois d'epic et de slug de story se lit comme l'epic. Why: sens actuel de la clé.

## Documentation updates

- changed la ligne `dependsOn` de `.epic` in skills/compound-routine/references/frontmatter.md
- changed les entrées story et epic in skills/compound-routine/references/ubiquitous-language.md
- changed §Dependencies in agents/epicman.md
- changed Pick (pmf) in agents/boss.md
- changed la ligne `boss` seul in README.md

## Dependencies

Aucune.
