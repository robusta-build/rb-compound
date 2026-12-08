---
lastUpdate: '2026-12-08'
feature: boundaries-likec4
infix: BOUNDARYMAP
status: ACTIVE
---
# Story : Boundaries en LikeC4

## Story

En tant que Nicolas, je veux que la section Boundaries d'une story ou d'un design soit un schéma LikeC4 suivi d'une liste de définitions, afin de lire moins de texte et d'avoir un schéma qui se rend.

## Contexte & objectif

Les designs pèsent de 40 à 45 Ko et sont relus à chaque tour ; l'ASCII des Boundaries y tient une bonne part. Le LikeC4 est plus court à lire, et la liste de définitions ne garde que ce que la story change.

## Critères d'acceptation

- AC-BOUNDARYMAP-1 : Given une story ou un design avec une frontière créée, modifiée ou supprimée, When on lit sa section Boundaries, Then le schéma est du LikeC4 et non de l'ASCII, suivi d'une liste de définitions des frontières créées, modifiées ou supprimées ; les usages en lecture seule n'y figurent pas.
- AC-BOUNDARYMAP-2 : Given les cas limites, When ils sont rejoués, Then aucune frontière en lecture seule n'entre dans la liste ; une frontière que le LikeC4 ne sait pas dessiner devient un Gap ; aucun test n'est modifié et la suite reste verte.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (skills, gabarits) et le format de la section Boundaries.

## Open Questions & Gaps

- OQ-BOUNDARYMAP-1 : Où vit le LikeC4 : un bloc de code dans le document, ou un fichier `.c4` à côté ?
- Proposition: un bloc de code ```likec4 dans le document.
- Rationale: un seul fichier à lire et à tenir, comme l'ASCII qu'il remplace.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la section Boundaries dans `skills/boundaries/SKILL.md` et `skills/schematic/SKILL.md` — why: LikeC4 et liste de définitions remplacent l'ASCII
- change les gabarits `references/storyman/story.template.md` et `references/designman/design.template.md` — why: la section Boundaries suit le nouveau format
