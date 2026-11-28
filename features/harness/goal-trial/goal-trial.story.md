# Story : Essai de /goal sur une épique rejouée en ATW

**Dernière mise à jour :** 2026-11-28
**Feature :** goal-trial
**Infix :** GOALTRIAL
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux lancer une session ATW avec `/goal`, sans rien configurer, sur l'épique rejouable de harness-baseline, afin de savoir si le Boss va au bout seul et de choisir en connaissance de cause le type de hook d'arrêt à livrer.

## Contexte & objectif

Le plan propose deux façons d'écrire l'arrêt gardé : un hook `command` (un script lit le fichier d'état, déterministe) ou `/goal` (un petit modèle juge d'après la conversation seule). `/goal` s'essaie en une session, sans code. Avant de poser la mécanique des lots B6 et B7, cet essai dit ce que le texte réécrit (B2 à B4) obtient déjà, et ce qui reste à faire par du code.

L'essai vérifie aussi deux points que le plan marque « à vérifier » : `allowManagedHooksOnly` bloque-t-il les hooks d'un plugin, et le Boss pose-t-il ses questions avec un outil que le hook `Stop` ne voit pas.

Livrable : un compte rendu, `goal-trial.report.md`, à côté de cette story. Aucun fichier du plugin n'est modifié.

## Ce qui est jugé, ce qui est mesuré

- Jugé par les agents : le Boss décide seul ou s'arrête ; l'évaluateur de `/goal` juge la condition d'après la conversation.
- Mesuré, jamais déclaré : questions posées et leur canal, arrêts, continuations, trace d'exécution des hooks de plugin. Le compte rendu cite ces pièces brutes, pas le récit du Boss.

## Acceptance Criteria

- AC-GOALTRIAL-1 : Given l'épique rejouable de harness-baseline et les lots B2 à B4 livrés, When une session ATW est lancée avec `/goal` et sans autre configuration, Then le compte rendu dit si le Boss a livré l'épique ou s'est arrêté, avec le motif d'arrêt de la liste le cas échéant.
- AC-GOALTRIAL-2 : Given la session terminée, When ses questions sont relevées, Then le compte rendu donne leur nombre et les classe avec la grille de harness-baseline (arrêt de la liste, ou décision à trancher), pour comparer à la mesure de départ.
- AC-GOALTRIAL-3 : Given une question posée par le Boss pendant l'essai, When le compte rendu la décrit, Then il dit par quel canal elle est passée (fin de tour, outil de question, fichier) et si un hook `Stop` l'aurait vue.
- AC-GOALTRIAL-4 : Given un poste où `allowManagedHooksOnly` est actif, When un hook de plugin est déclaré, Then le compte rendu dit, trace d'exécution à l'appui, si ce hook tourne et si `/goal` reste disponible.
- AC-GOALTRIAL-5 : Given l'essai terminé, When le compte rendu conclut, Then il recommande, en quelques lignes, hook `command`, `/goal` ou les deux, pour atw-state-file et atw-stop-hook, et dit ce que `/goal` n'a pas tenu.
- AC-GOALTRIAL-6 : Given les cas limites rejoués, When le compte rendu est relu, Then il couvre : l'évaluateur déclare la condition remplie alors que l'épique n'est pas finie ; le Boss s'arrête quand même sur une RLOQ ; la limite native de huit continuations est atteinte ; l'épique rejouable manque (essai non lancé, dit tel quel) ; `allowManagedHooksOnly` n'est pas testable sur le poste (écrit « non testé », jamais supposé).
- AC-GOALTRIAL-7 : Given l'essai terminé, When le diff du dépôt est lu, Then aucun fichier du plugin (`agents/`, `skills/`, `hooks/`, `harness/`) n'a changé.

## Boundaries

Aucune API touchée : l'essai n'écrit que son compte rendu.

## Open Questions & Gaps

- OQ-GOALTRIAL-1: Quelle condition donner à `/goal` : « épique livrée ou arrêt motivé d'un numéro de la liste », ou une condition plus étroite par story ?
- Proposition: la première, écrite en une phrase, qui exige de voir dans la conversation soit les tests verts et l'épique livrée, soit un motif numéroté.
- Rationale: l'évaluateur ne lit ni fichiers ni commandes ; une condition par story multiplie les évaluations sans rien apprendre de plus.
- Rloq: false
- Resolution: lgtm (storyman)

- OQ-GOALTRIAL-2: Le test de `allowManagedHooksOnly` se fait sur la machine du boulot : qui le lance, et le résultat peut-il rester « non testé » à la fin de l'essai ?
- Proposition: Nicolas le lance au boulot avec un hook témoin ; sans accès, le compte rendu l'écrit « non testé » et le point reste dans Gap-HARNESS-3 de l'épique.
- Rationale: seule la machine du boulot porte le réglage managé, hors du dépôt.
- Rloq: true
- Resolution: peu importe ma machine, ce ne sera pas representatif du marché ni du futur dans 6 mois

## Dependencies

- Dep 1: harness-baseline (B1) livre l'épique rejouable et la grille de classement des questions ; sans elle, AC-GOALTRIAL-1 et 2 ne se jouent pas.
- Dep 2: rloq-atw et reintegration-steps (B4), donc B2 et B3, sont livrés : l'essai mesure le texte réécrit, pas l'ancien.
- Dep 3: Gap-HARNESS-3 de l'épique (cible de la version livrée, `allowManagedHooksOnly` en entreprise) reste ouvert ; l'essai l'alimente et ne le tranche pas.
