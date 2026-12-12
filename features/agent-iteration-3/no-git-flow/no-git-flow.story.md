---
feature: no-git-flow
epic: agent-iteration-3
infix: NOGITFLOW
status: SUBMITTED
statusDate: '2026-12-12'
commit: 'c3973d8'
resolved: '2026-12-12'
---
# Story : RBC n'impose aucun flow Git

## Story

En tant que Nicolas, je veux que boss commite sur la branche courante, quelle qu'elle soit, et que RBC ne réintègre rien, afin de gérer mes branches, mes worktrees et mes merges comme je veux, sans que l'outil les devine.

## Context & goal

RBC imposait un flow : boss basculait sur `epic/<epic>` ou `feat/<story>`, et `boss … deliver` livrait. Nicolas a décidé que RBC n'impose aucun flow Git et ne réintègre rien : la branche courante est la seule branche de RBC, et `wk` reste un outil optionnel. La livraison est retirée; l'epic `harness-delivery` et son code Go restent à retirer lors d'un suivi.

## Delivered

### Requirements

- R-NOGITFLOW-01: Phase 1 has no branch step: boss computes no expected branch and never switches, creates or compares a branch, in rloq, atw and pmf.
- R-NOGITFLOW-02: Each step commits on the current branch; `main`, `master`, `develop` and a worktree opened by `wk` get no refusal and no specific rule.
- R-NOGITFLOW-03: On a detached HEAD, an rloq or atw run commits on HEAD and its Phase 8 header names `detached HEAD` in place of the branch; a pmf run is refused at launch by `harness write --preset pmf` (unchanged), since pmf pushes the current branch and a detached HEAD has none.
- R-NOGITFLOW-04: No run merges, rebases, syncs, tidies, opens a pull request, waits on a gate or arms an auto-merge: §Delivery is deleted, the last submit leads to Phase 8, and no agent calls `harness tidy`, `harness forge`, `harness check gate` or `harness check forge`.
- R-NOGITFLOW-05: pmf pushes the current branch only, `git push -u <remote> <branch>`, `<remote>` the upstream's remote else `origin`; unchanged.
- R-NOGITFLOW-06: The epic of a story is the folder above it holding a `*.epic.md`, read by Target, whatever the current branch; the branch name is never read for it. A story whose `epic` key names an epic no folder above it holds stops boss with the line of §Boundaries, nothing written. This is the story's case "story of an epic on a foreign branch, no epic named" (AC-NOGITFLOW-6).
- R-NOGITFLOW-07: wkbot keeps its behaviour; no `wk sync` exists and no boss step reads, opens or requires a worktree.
- R-NOGITFLOW-21: `deliver` in a boss request is refused with the line of §Boundaries, before Phase 1: nothing written, no state file, no commit.
- R-NOGITFLOW-22: `on <branch>` (or `sur <branche>`) in a run or resolve request is refused the same way; `resolve` accepts `[atw | all the way] <target>` only.
- R-NOGITFLOW-23: `settings.workBranch` disappears from the settings boss reads; a state that still carries it changes nothing.
- R-NOGITFLOW-24: `skills/compound-routine/SKILL.md` §boss proposes `boss atw <target>` alone, never with `on <branch>`.
- R-NOGITFLOW-41: `Settings.WorkBranch` is removed from the type, the defaults, the presets and the validation; a `settings.workBranch` key of any value is dropped on read and absent from every rewritten file.
- R-NOGITFLOW-42: `harness write` drops `--deliver`: the flag is an unknown argument, exit 1, nothing written.
- R-NOGITFLOW-43: A resume keeps emptying `delivery.branch` (`Launch`, unchanged): an old state carrying it starts no delivery.
- R-NOGITFLOW-61: `InProgress` returns the operations in progress (merge, rebase, cherry-pick, revert), detached HEAD excluded.
- R-NOGITFLOW-62: `harness check clean` without `--classify` prints one `unsafe <reason>` line per operation in progress before the path lines, exit 1.
- R-NOGITFLOW-63: Phase 1 turns an `unsafe` line into `boss refused: <reason>, finish or abort it, then relaunch.`, nothing written; the dirty-tree refusal is unchanged.
- R-NOGITFLOW-81: The epic lookup of `harness check gate` and `harness forge open-pr` needs `--epic`; without it, exit 5 `no epic given: pass --epic`, the branch never read.
- R-NOGITFLOW-101: The sentence `RBC imposes no Git flow and integrates nothing back.` appears once, in `README.md` §Boss, English rendering of the story's French sentence; no rule of `agents/`, `skills/` or `README.md` names `epic/<epic>` or `feat/<story>` as a branch of boss.

### Acceptance Criteria

- AC-NOGITFLOW-1 : Given une branche courante quelconque, When `boss <cible>` tourne, Then il commite chaque étape sur cette branche, sans la changer, la créer ni la comparer à une branche attendue.
- AC-NOGITFLOW-2 : Given les agents, le skill compound-routine et le README, When on les lit, Then aucune règle ne nomme `epic/<epic>` ou `feat/<story>` comme branche de boss, et la phrase « RBC n'impose aucun flow Git et ne réintègre rien » y figure une fois.
- AC-NOGITFLOW-3 : Given un run par défaut, When il se termine, Then rien n'est fusionné, rebasé ni synchronisé : la réintégration de la story reste à l'utilisateur.
- AC-NOGITFLOW-4 : Given `wk <nom>`, When l'utilisateur le lance, Then wkbot ouvre le worktree comme avant; aucune étape du pipeline ne l'exige et aucune commande `wk sync` n'existe.
- AC-NOGITFLOW-5 : Given le réglage `workBranch`, When boss lit l'état, Then aucun comportement ne dépend plus d'une branche attendue (le réglage est supprimé, la clé d'un ancien état est ignorée à la lecture); un ancien état portant `delivery.branch` est ignoré aussi et aucune phase de livraison ne tourne à la reprise.
- AC-NOGITFLOW-6 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : boss commite sur HEAD et le dit ; `main`, `master` ou `develop` : boss commite dessus sans refus ; arbre sale : le refus de Phase 1 reste ; rebase ou merge en cours de l'utilisateur : boss refuse comme un arbre sale et dit pourquoi ; story d'epic sur une branche étrangère sans epic nommée : boss s'arrête et demande l'epic ; worktree ouvert par `wk` : boss y commite comme ailleurs
- AC-NOGITFLOW-7 : Given `boss <cible> deliver` ou `boss <cible> on <branche>`, When il est lancé, Then boss refuse ces mots, rien n'est écrit : aucune phase de livraison (tidy, push, pull request, porte de merge, auto-merge) n'existe dans RBC; pmf pousse seulement la branche courante.

## Boundaries

Aucune API de bibliothèque touchée. Le contrat CLI `rbc harness` change : le réglage `workBranch` disparaît (clé ancienne ignorée), `--deliver` et la phase de livraison de boss sont retirés; boss refuse `deliver` et `on <branche>`. `resolveEpic` ne déduit plus l'epic de la branche sans le dire.

## Decisions

- 2026-12-11 — RBC n'impose aucun flow Git et ne réintègre rien; `wk sync` n'existe pas. Why: décisions de Nicolas sur OQ-WORKTREESYNC-1, OQ-WORKTREESYNC-2 et OQ-INTEGRATION-2.
- 2026-12-12 — `boss … deliver` est retiré, `boss <cible> on <branche>` est refusé, `workBranch` est supprimé. Why: livrer dépend du flow Git de chacun; ignorer `on <branche>` en silence commiterait ailleurs que là où l'utilisateur croit.
- 2026-12-12 — le code Go de livraison (`harness tidy`, `harness forge`, `check gate|forge`, `StateStore.Deliver`) reste sans point d'entrée dans boss. Why: son retrait appartient au suivi de l'epic `harness-delivery`.

## Documentation updates

- changed la branche attendue de Phase 1, le réglage `workBranch` et le mot `deliver` in `agents/boss.md`; supprimé `references/boss/delivery.md`
- changed la limite de branches de §boss et la ligne `on <branch>` in `skills/compound-routine/SKILL.md`
- changed la phrase des commits par étape in `README.md`, avec « RBC n'impose aucun flow Git et ne réintègre rien »
- changed la synopsis, la branche attendue, la section Delivery et §resolve in `docs/boss.md`
- changed `workBranch` et `--deliver` in `go/internal/harness/README.md`
- change les entrées `harness` (`workBranch`, `--deliver`, `check gate|forge`, `forge`) in `go/cmd/rbc/rbc.archi.md`, `go/go.archi.md` et `go/internal/harness/harness.archi.md` — docman n'écrit pas les `*.archi.md`
- aucun changement in `agents/wkbot.md`: ses rôles `feat/` et `epic/` ne sont pas une étape du pipeline
