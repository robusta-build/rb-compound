# Story : Le cycle de vie d'une story, de READY à DONE

**Dernière mise à jour :** 2026-09-27
**Feature :** story-lifecycle
**Infix :** STORYLIFECYCLE
**Status :** LANDED (2026-09-27, commit 85fda95)

## Story

En tant que mainteneur du pipeline Compound, je veux que storyman porte tout le cycle de vie d'une story, ACTIVE → READY → LANDED → DONE, et que les Acceptance Criteria vivent dans la story, afin de savoir d'un coup d'œil ce qui est prêt à coder et ce qui est vraiment fini.

## Contexte & objectif

Le Status d'une story était binaire (ACTIVE, LANDED) et les AC étaient écrits par designman. storyman porte désormais la Definition of Ready et la Definition of Done (modes `ready` et `done`, seule définition des critères), les AC naissent dans la story, bsman et la skill `brainstorm` jouent le QA, designman les cite. READY et DONE renseignent, ils ne bloquent jamais.

## Livré

### Acceptance Criteria

- AC-STORYLIFECYCLE-1 : Given une story au design file APPROVED, ou sans design file et sans API touchée, avec des AC et aucun Gap ouvert dans la story ni le design file, When on lance `storyman ready`, Then elle passe à READY ; sinon le Status ne bouge pas et la sortie nomme ce qui manque (par exemple « design file DRAFT »).
- AC-STORYLIFECYCLE-2 : Given une story LANDED, When on lance `storyman done`, Then elle passe à DONE avec le commit et la branche d'intégration où il est trouvé ; un contrôle en échec la laisse LANDED et la sortie nomme les contrôles en échec.
- AC-STORYLIFECYCLE-3 : Given une story écrite par storyman, When on la lit, Then elle porte de 3 à 7 Acceptance Criteria en Given/When/Then et en langage métier, dont un seul expose les principaux cas limites métier, et plus de section Definition of done.
- AC-STORYLIFECYCLE-4 : Given une story et ses AC, When designman écrit le design file, Then il cite les AC verbatim, n'en écrit aucun, et liste les cas limites à tester pour tddman : des cas métier, jamais une erreur de saisie.
- AC-STORYLIFECYCLE-5 : Given une story, When bsman ou la skill `brainstorm` la travaille, Then les AC ressortent challengés, avec les cas limites métier manquants proposés à storyman, sans aucun `R-`, et sans BR sauf changement de politique métier de l'entreprise, toujours en Open Question.
- AC-STORYLIFECYCLE-6 : Given une epic, When on lance `epicman ready` ou `epicman done`, Then chaque story qui remplit les critères de storyman passe à READY ou DONE, seule sa ligne Status change, une story dépendant d'une story non LANDED reste ACTIVE, et le rapport liste les problèmes story par story.
- AC-STORYLIFECYCLE-8 : Given les cas limites du cycle de vie, When on les rejoue, Then une story READY dont `storyman refine` change le périmètre ou un AC repasse à ACTIVE avec une ligne datée en Décisions ; une story codée sans jamais passer par READY se lande normalement ; `storyman done` sur une story non LANDED ne change rien et le dit ; une story LANDED dont le commit n'est que sur une branche non mergée ne passe pas à DONE ; une ancienne story à Definition of done et sans AC ne passe pas à READY, et la sortie nomme « pas d'Acceptance Criteria ».

## Décisions

- 2026-09-27 — Livrée sans design file. Pourquoi : décision utilisateur, la story et le brainstorm ont suffi.
- 2026-09-27 — `epicman ready|done` applique les critères à l'epic, pas bulkman ; bulkman et `bulker` n'écrivent jamais de Status. Pourquoi : READY et DONE demandent une analyse qu'un outil automatique ne fait pas.
- 2026-09-27 — La branche d'intégration se lit dans le CLAUDE.md du projet, sinon `develop`, puis `main`, puis `master`, et figure dans le Status DONE. Pourquoi : `develop` en dur ne vaut pas pour tous les projets.
- 2026-09-27 — AC-STORYLIFECYCLE-7 (Status dans `ubiquitous-language.md`) descopé en AC, porté par Documentation updates ; son numéro n'est pas réattribué.
- 2026-09-27 — Aucun balayage des stories existantes : une story à Definition of done passe aux AC à son prochain `storyman refine`.
- 2026-09-27 — `agents/agents.archi.md` supprimé volontairement et à ne pas recréer. Pourquoi : Claude Code le lirait comme une définition d'agent.
- 2026-09-27 — Landée alors que sa dépendance land-closure est encore ACTIVE. Pourquoi : land demandé par l'utilisateur, le §land de storyman était déjà en place.

## Documentation updates

- changed le tour du pipeline dans `README.md`
- changed §Code Routine du CLAUDE.md global (étapes 5b ready et 8b done)
- changed §nxt behavior du CLAUDE.md global (stories READY d'abord, LANDED non DONE à proposer)
- created le paragraphe Status dans `ubiquitous-language.md`
- changed `AC-<INFIX>-n` et « done is a location » dans `ubiquitous-language.md`
- changed `agents/storyman.md` (modes ready et done)
- changed `agents/epicman.md` (modes ready et done sur toute l'epic)
