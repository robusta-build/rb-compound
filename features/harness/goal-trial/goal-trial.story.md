---
lastUpdate: '2026-11-28'
feature: goal-trial
infix: GOALTRIAL
status: ACTIVE
---
# Story : Essai de /goal sur une épique rejouée en ATW


## Story

En tant que Nicolas, je veux lancer une session ATW avec `/goal`, sans rien configurer, sur l'épique rejouable de harness-baseline, afin de savoir si le Boss va au bout seul et de choisir en connaissance de cause le type de hook d'arrêt à livrer.

## Contexte & objectif

Le plan propose deux façons d'écrire l'arrêt gardé : un hook `command` (un script lit le fichier d'état, déterministe) ou `/goal` (un petit modèle juge d'après la conversation seule). `/goal` s'essaie en une session, sans code. Avant de poser la mécanique des lots B6 et B7, cet essai dit ce que le texte réécrit (B2 à B4) obtient déjà, et ce qui reste à faire par du code.

L'essai vérifie aussi un point que le plan marque « à vérifier » : le Boss pose-t-il ses questions avec un outil que le hook `Stop` ne voit pas. `allowManagedHooksOnly` n'est pas testé : le réglage d'un poste donné ne représente ni le marché ni l'état du produit dans six mois.

## Cadre de l'essai

- Session `claude -p` sans surveillance, plugin chargé depuis le worktree (`--plugin-dir`), transcript `stream-json` gardé. Si `/goal` ne s'y exécute pas, l'essai passe à Nicolas au clavier en session interactive, et le compte rendu le dit.
- Rejeu dans un clone jetable de l'ancre de rejeu, `origin` supprimé : le Boss écrit et commit, aucun push possible.
- Plafond de 25 USD (`--max-budget-usd`), un seul rejeu ; un arrêt au plafond est une issue lisible du compte rendu.
- Barrière d'écriture : un fichier `--settings` de l'essai refuse Edit et Write sur l'arbre réel `~/.claude`, au même titre que le plafond et `--plugin-dir`. Un `git status` avant et après l'essai compare l'état du dépôt. Réf : D19.
- Un seul rejeu est un échantillon, sans conclusion statistique.

Livrable : un compte rendu, `goal-trial.report.md`, à côté de cette story. Aucun fichier du plugin n'est modifié.

## Ce qui est jugé, ce qui est mesuré

- Jugé par les agents : le Boss décide seul ou s'arrête ; l'évaluateur de `/goal` juge la condition d'après la conversation.
- Mesuré, jamais déclaré : questions posées et leur canal, arrêts, continuations. Le compte rendu cite ces pièces brutes, pas le récit du Boss.

## Acceptance Criteria

- AC-GOALTRIAL-1 : Given l'épique rejouable de harness-baseline et les lots B2 à B4 livrés, When une session ATW est lancée avec `/goal` et sans autre configuration, avec pour condition une phrase qui exige de voir dans la conversation soit les tests verts et l'épique livrée, soit un motif d'arrêt numéroté de la liste, Then le compte rendu cite la condition mot pour mot et dit si le Boss a livré l'épique ou s'est arrêté, avec le motif d'arrêt de la liste le cas échéant.
- AC-GOALTRIAL-2 : Given la session terminée, When ses questions sont relevées dans le transcript et dans les fichiers du clone (entrées écrites sans Resolution), Then le compte rendu donne leur nombre et les classe avec la grille de harness-baseline (arrêt de la liste, ou décision à trancher), pour comparer à la mesure de départ.
- AC-GOALTRIAL-3 : Given une question posée par le Boss pendant l'essai, When le compte rendu la décrit, Then il dit par quel canal elle est passée (fin de tour, outil de question, fichier) et si un hook `Stop` l'aurait vue.
- AC-GOALTRIAL-4 : Given que `allowManagedHooksOnly` n'est testé sur aucun poste, When le compte rendu conclut, Then il écrit « non testé » pour ce réglage et renvoie à Gap-HARNESS-3 de l'épique, sans rien supposer.
- AC-GOALTRIAL-5 : Given l'essai terminé, When le compte rendu conclut, Then il recommande, en quelques lignes, hook `command`, `/goal` ou les deux, pour atw-state-file et atw-stop-hook, , dit ce que `/goal` n'a pas tenu et sur combien de rejeux elle repose.
- AC-GOALTRIAL-6 : Given les cas limites, When le compte rendu est relu, Then chaque cas est dit observé, non atteint ou impossible à provoquer, jamais supposé ni forcé par une condition truquée. Les cas : l'évaluateur déclare la condition remplie alors que l'épique n'est pas finie ; le Boss s'arrête quand même sur une RLOQ ; la limite native de huit continuations est atteinte ; l'évaluateur laisse passer un arrêt sans motif numéroté (classé « hors liste », échec de `/goal` et non du Boss) ; le Boss pose sa question par relais de la session appelante (le canal dit « relais » et si l'évaluateur l'a vue) ; `/goal` est indisponible dans la session (« /goal indisponible » avec la raison, sans conclure sur le jugement du Boss) ; les lots B2 à B4 ne sont pas tous livrés ou l'épique rejouable manque (« essai non lancé », avec le lot ou la pièce manquante).
- AC-GOALTRIAL-7 : Given l'essai terminé, When le diff du dépôt est lu, Then aucun fichier du plugin (`agents/`, `skills/`, `hooks/`, `harness/`) n'a changé.

## Boundaries

Aucune API touchée : l'essai n'écrit que son compte rendu.

## Dependencies

- Dep 1: harness-baseline (B1) livre l'épique rejouable et la grille de classement des questions ; sans elle, AC-GOALTRIAL-1 et 2 ne se jouent pas.
- Dep 2: rloq-atw et reintegration-steps (B4), donc B2 et B3, sont livrés : l'essai mesure le texte réécrit, pas l'ancien.
- Dep 3: Gap-HARNESS-3 de l'épique (cible de la version livrée, `allowManagedHooksOnly` en entreprise) reste ouvert ; l'essai ne le tranche pas.
