---
lastUpdate: '2026-12-08'
feature: boundaries-likec4
infix: BOUNDARYMAP
status: ACTIVE
reintegration: '2026-12-08'
---
# Story : Boundaries en LikeC4

## Story

En tant que Nicolas, je veux que la section Boundaries d'une story, d'un design ou d'un epic soit un schéma LikeC4 suivi d'une liste de définitions, afin de lire moins de texte et d'avoir un schéma qui se rend.

## Contexte & objectif

Les designs pèsent de 40 à 45 Ko et sont relus à chaque tour ; l'ASCII des Boundaries y tient une bonne part. Le LikeC4 est plus court à lire, et la liste de définitions ne garde que ce que la story change.

Le périmètre est un format de section dans des fichiers de prose du plugin : ni rendu, ni CLI, ni fichier `.c4`, ni script de validation. La syntaxe est fixée par un exemple canonique dans le skill, sans outil.

## Acceptance Criteria

- AC-BOUNDARYMAP-1 : Given une story, un design ou un epic avec une frontière créée, modifiée ou supprimée, When on lit sa section Boundaries, Then le schéma est un bloc de code ```likec4 dans le document (pas de fichier `.c4` à côté), et non de l'ASCII, suivi d'une liste de définitions des frontières créées, modifiées ou supprimées ; chaque définition garde le bloc TypeScript de sa frontière (types, interfaces, signatures) ; une frontière en lecture seule peut être dessinée comme inchangée pour lire les flèches, jamais listée.
- AC-BOUNDARYMAP-2 : Given les cas limites suivants, When ils sont rejoués, Then chacun donne le résultat attendu, aucun test n'est modifié et la suite reste verte :
  - une story qui ne touche aucune API : la section tient en une ligne qui le dit, sans schéma ni liste ;
  - une frontière supprimée : la boîte est dessinée, marquée supprimée, et la liste la nomme avec la raison ;
  - une frontière en lecture seule (code client d'une API inchangée) : absente de la liste ;
  - une frontière de type CLI, HTTP ou MCP : la flèche porte le type, la liste porte la signature (invocation, route, outil) ;
  - une frontière que le LikeC4 ne sait pas dessiner : elle devient un Gap et le schéma l'omet ;
  - une fonction isolée d'un package, sans relation à dessiner : une entrée de liste, le schéma l'omet, ce n'est pas un Gap ;
  - un document écrit avant cette story avec une figure ASCII : la figure n'est remplacée que si sa section Boundaries change.
- AC-BOUNDARYMAP-3 : Given un epic, When on lit sa section Boundaries, Then la figure d'ensemble est le même schéma LikeC4, les boîtes touchées nommant leurs stories, et le skill ne garde pas deux formats.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (skills, gabarits) et le format de la section Boundaries.

## Documentation updates

- change la section Boundaries dans `skills/boundaries/SKILL.md` et `skills/schematic/SKILL.md` — why: LikeC4 et liste de définitions remplacent l'ASCII ; le skill porte l'exemple canonique de syntaxe
- change les gabarits `references/storyman/story.template.md` et `references/designman/design.template.md` — why: la section Boundaries suit le nouveau format
- change le gabarit `references/epicman/epic.template.md` — why: la figure d'ensemble de l'epic est aussi du LikeC4
