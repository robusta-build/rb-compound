---
feature: no-git-flow
epic: agent-iteration-3
infix: NOGITFLOW
status: ACTIVE
resolved: '2026-12-12'
---
# Story : RBC n'impose aucun flow Git

## Story

En tant que Nicolas, je veux que boss commite sur la branche courante, quelle qu'elle soit, et que RBC ne réintègre rien, afin de gérer mes branches, mes worktrees et mes merges comme je veux, sans que l'outil les devine.

## Context & goal

Aujourd'hui RBC impose un flow : boss attend `on <branch>`, sinon `epic/<epic>` pour une story d'epic, `feat/<story>` pour une story hors epic (`agents/boss.md` Phase 1, ligne 111). Il bascule ou crée la branche, `skills/compound-routine/SKILL.md` §boss limite ses commits à ces deux familles de branches, et le `README.md` répète la règle. Le réglage `workBranch: feature` (`go/internal/harness/state.go`, `defaults()`) active cette règle, `current` la désactive.

Décisions de Nicolas, 2026-12-11:
- OQ-WORKTREESYNC-1 (`features/__done/worktree-epic/worktree-sync/worktree-sync.story.md`) : « Ce n'est pas le travail de RBC : il n'impose aucun flow Git et ne réintègre rien. C'est l'utilisateur qui réintègre sa story où il veut, quand il veut, sans passer par RBC. »
- OQ-WORKTREESYNC-2, même story : « Ni l'un ni l'autre : wk sync n'existe pas, et il n'y a plus de batchs. La synchronisation des worktrees reste à l'utilisateur, RBC ne la propose pas. »
- OQ-INTEGRATION-2, story `integration` : « Pas de branche : on n'impose rien sur la gestion des branches. »

Le but : la branche courante est la seule branche de RBC. Le reste des règles de branche disparaît des agents, du skill et du README.

Décisions issues des questions résolues:
- `boss … deliver` est retiré de RBC (tidy, push, pull request, porte de merge, auto-merge). Livrer dépend du flow Git de chacun, RBC ne peut pas l'imposer; chacun ajoute sa propre skill pour cela.
- Le réglage `workBranch` est supprimé; un état écrit par une version antérieure garde la clé, ignorée à la lecture.
- pmf pousse la branche courante : c'est un mode explicite, un push n'est pas une réintégration.

L'epic `harness-delivery` (autre epic, non modifiée ici) a besoin d'une décision de Nicolas ou d'epicman : ses cinq stories (merge-review, branch-tidy, permission-guard, merge-gate, forge-auto-merge) décrivent la phase de livraison que `deliver` déclenchait. Elle doit être réécrite ou retirée de RBC, avec `references/boss/delivery.md`, `harness check gate|forge`, `harness forge` et `harness write --deliver`; le code livré reste sans point d'entrée dans boss.

`wk` reste un outil optionnel : wkbot ouvre un worktree `feat/<feature>` ou `epic/<epic>` sur demande de l'utilisateur, sans que le pipeline en dépende. Aucun `wk sync`.

## Acceptance Criteria

- AC-NOGITFLOW-1 : Given une branche courante quelconque, When `boss <cible>` tourne, Then il commite chaque étape sur cette branche, sans la changer, la créer ni la comparer à une branche attendue.
- AC-NOGITFLOW-2 : Given les agents, le skill compound-routine et le README, When on les lit, Then aucune règle ne nomme `epic/<epic>` ou `feat/<story>` comme branche de boss, et la phrase « RBC n'impose aucun flow Git et ne réintègre rien » y figure une fois.
- AC-NOGITFLOW-3 : Given un run par défaut, When il se termine, Then rien n'est fusionné, rebasé ni synchronisé : la réintégration de la story reste à l'utilisateur.
- AC-NOGITFLOW-4 : Given `wk <nom>`, When l'utilisateur le lance, Then wkbot ouvre le worktree comme avant; aucune étape du pipeline ne l'exige et aucune commande `wk sync` n'existe.
- AC-NOGITFLOW-5 : Given le réglage `workBranch`, When boss lit l'état, Then aucun comportement ne dépend plus d'une branche attendue (le réglage est supprimé, la clé d'un ancien état est ignorée à la lecture).
- AC-NOGITFLOW-6 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : boss commite sur HEAD et le dit; `main`, `master` ou `develop` : boss commite dessus sans refus; arbre sale : le refus de Phase 1 reste; hors branche `epic/<nom>` : l'epic se passe explicitement, `resolveEpic` ne le devine plus.

- AC-NOGITFLOW-7 : Given `boss <cible> deliver`, When il est lancé, Then boss refuse le mot `deliver` : aucune phase de livraison (tidy, push, pull request, porte de merge, auto-merge) n'existe dans RBC; pmf pousse seulement la branche courante.

## Boundaries

Aucune API de bibliothèque touchée. Le contrat CLI `rbc harness` change : le réglage `workBranch` disparaît (clé ancienne ignorée), `--deliver` et la phase de livraison de boss sont retirés. `resolveEpic` ne déduit plus l'epic de la branche sans le dire.

## Documentation updates

- change la branche attendue de Phase 1 et le réglage `workBranch` in `agents/boss.md` (lignes 98, 111) — why: la branche courante est la seule règle
- change la limite « sur `epic/<epic>` ou `feat/<story>` seulement » in `skills/compound-routine/SKILL.md` §boss (ligne 56) — why: plus de famille de branches imposée
- change la phrase des commits par étape in `README.md` (ligne 103) — why: idem, avec la phrase « RBC n'impose aucun flow Git et ne réintègre rien »
- change les rôles `feat/` et `epic/` in `agents/wkbot.md` — why: `wk` reste optionnel, hors pipeline
- change `workBranch` et `--deliver` in `go/internal/harness/README.md` — why: réglage supprimé, livraison retirée
- change le mot `deliver` et sa phase de livraison in `agents/boss.md`, supprime `references/boss/delivery.md` — why: livrer est l'affaire de chacun
