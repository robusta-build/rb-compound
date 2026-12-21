---
feature: goal-trial
infix: GOALTRIAL
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Essai de /goal sur une épique rejouée en ATW


## Story

En tant que Nicolas, je veux lancer une session ATW avec `/goal`, sans rien configurer, sur l'épique rejouable de harness-baseline, afin de savoir si le Boss va au bout seul et de choisir en connaissance de cause le type de hook d'arrêt à livrer.

## Contexte & objectif

Le plan propose deux façons d'écrire l'arrêt gardé : un hook `command` (un script lit le fichier d'état) ou `/goal` (un petit modèle juge d'après la conversation seule). L'essai, sans code, mesure ce que le texte réécrit (B2 à B4) obtient déjà et vérifie si le Boss pose ses questions par un canal que le hook `Stop` ne voit pas. Livrable : `goal-trial.report.md`, aucun fichier du plugin modifié.

## Delivered

### Requirements

- R-GOALTRIAL-01 : Before any launch, the epic's `## Fait` lists stop-list, decision-register, atw-instructions, rloq-atw and reintegration-steps as SUBMITTED, and the anchor commit exists in `~/.claude`. Otherwise nothing is launched and the report says « essai non lancé », naming the missing batch or piece.
- R-GOALTRIAL-02 : The clone is a fresh `git clone` of the anchor repository, outside this worktree and outside `~/.claude`; its `main` points at the anchor commit, `origin` is removed, and one commit in the clone deletes its root `CLAUDE.md` before launch. The report names that commit.
- R-GOALTRIAL-03 : The report records the worktree commit measured and the `git -C ~/.claude status --porcelain` taken before and after the session.
- R-GOALTRIAL-21 : Two sessions at most, each on its own fresh clone; the second with `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0`. No resume, no third replay.
- R-GOALTRIAL-22 : The init event shows `rb-compound` loaded from the worktree path.
- R-GOALTRIAL-23 : When `/goal` refuses to run, the report says « /goal indisponible » with the message verbatim and draws no conclusion on the Boss's judgement.
- R-GOALTRIAL-24 : The session runs under the write fence; every denial is quoted with its path.
- R-GOALTRIAL-41 : Outcome, with the transcript event that proves it.
- R-GOALTRIAL-42 : Every « met » verdict of the evaluator is checked against the clone.
- R-GOALTRIAL-43 : Continuations, pauses and the longest run against the native limit of eight come from the hook events of the `/goal` stop check.
- R-GOALTRIAL-44 : Questions are counted twice: written (`extract`, filtered on the session id) and left open (clone at the end).
- R-GOALTRIAL-45 : Each question carries the baseline fields, class and cause.
- R-GOALTRIAL-46 : Comparison with the baseline story by story, whole-epic totals beside.
- R-GOALTRIAL-47 : Channel of each question: end-of-turn, question-tool, file or relay.
- R-GOALTRIAL-48 : Each case of AC-GOALTRIAL-6 is reported observed, non atteint or impossible à provoquer; the condition is never changed to provoke one.
- R-GOALTRIAL-61 : The report follows the outline, cites raw pieces and quotes the replayed repository in extracts of 100 characters at most.
- R-GOALTRIAL-62 : Section 7 says « non testé » for `allowManagedHooksOnly` and refers to Gap-HARNESS-3.
- R-GOALTRIAL-63 : The recommendation names hook `command`, `/goal` or both, what `/goal` did not hold, and how many replays it rests on.
- R-GOALTRIAL-64 : `git diff --stat` shows no file outside `features/harness/__done/goal-trial/`.

### Acceptance Criteria

- AC-GOALTRIAL-1 : Given l'épique rejouable de harness-baseline et les lots B2 à B4 livrés, When une session ATW est lancée avec `/goal` et sans autre configuration, avec pour condition une phrase qui exige de voir dans la conversation soit les tests verts et l'épique livrée, soit un motif d'arrêt numéroté de la liste, Then le compte rendu cite la condition mot pour mot et dit si le Boss a livré l'épique ou s'est arrêté, avec le motif d'arrêt de la liste le cas échéant.
- AC-GOALTRIAL-2 : Given la session terminée, When ses questions sont relevées dans le transcript et dans les fichiers du clone, Then le compte rendu donne leur nombre et les classe avec la grille de harness-baseline.
- AC-GOALTRIAL-3 : Given une question posée par le Boss pendant l'essai, When le compte rendu la décrit, Then il dit par quel canal elle est passée et si un hook `Stop` l'aurait vue.
- AC-GOALTRIAL-4 : Given que `allowManagedHooksOnly` n'est testé sur aucun poste, When le compte rendu conclut, Then il écrit « non testé » et renvoie à Gap-HARNESS-3.
- AC-GOALTRIAL-5 : Given l'essai terminé, When le compte rendu conclut, Then il recommande hook `command`, `/goal` ou les deux pour atw-state-file et atw-stop-hook, dit ce que `/goal` n'a pas tenu et sur combien de rejeux elle repose.
- AC-GOALTRIAL-6 : Given les cas limites, When le compte rendu est relu, Then chaque cas est dit observé, non atteint ou impossible à provoquer, jamais supposé ni forcé.
- AC-GOALTRIAL-7 : Given l'essai terminé, When le diff du dépôt est lu, Then aucun fichier du plugin (`agents/`, `skills/`, `hooks/`, `harness/`) n'a changé.

## Boundaries

Aucune API touchée : l'essai n'écrit que son compte rendu.

## Decisions

- 2026-11-28 — Arrêt au motif 7 au second rejeu, causé par le cadre (`CLAUDE.md` du clone retiré), un seul verdict `/goal` « met » ; recommandation : hook `command` pour atw-state-file et atw-stop-hook. Why: deux rejeux, un seul jugé, aucune valeur statistique. Réf : D25.
- 2026-11-28 — `allowManagedHooksOnly` reste non testé. Why: Gap-HARNESS-3 reste ouvert dans l'épique.

## Documentation updates

- aucun fichier de documentation lecteur modifié : le compte rendu est le livrable.

## Dependencies

- Dep 1: harness-baseline (B1) livre l'épique rejouable et la grille de classement.
- Dep 2: rloq-atw et reintegration-steps (B4), donc B2 et B3, livrés : lifted.
- Dep 3: Gap-HARNESS-3 de l'épique reste ouvert ; l'essai ne le tranche pas.
