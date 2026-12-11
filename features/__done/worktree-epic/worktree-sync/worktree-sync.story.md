---
feature: worktree-sync
infix: WORKTREESYNC
status: ACTIVE
---
# Story : wk sync propose d'intégrer la branche longue dans main


## Story

**En tant que** développeur Compound sur un repo projet, **je veux** taper `wk sync <feature|epic>` pour obtenir les commandes qui intègrent la branche du worktree dans `main`, **afin de** livrer au fil des batches sans laisser la branche longue dériver, tout en gardant la main sur chaque merge, rebase et commit.

## Contexte & objectif

Story (b) de l'epic `worktree-epic`. La story (a) ouvre et ferme un worktree long par feature ou par epic (`feat/<feature>`, `epic/<epic>`). Sur plusieurs semaines, la branche s'éloigne de `main` : il faut la réintégrer régulièrement, typiquement à la fin de chaque batch.

Décision de l'epic (2026-10-13) : ni l'IA ni Compound ne mergent, ne rebasent ou ne commitent automatiquement. `wk sync` lit l'état des deux branches et propose : un fast-forward quand il est possible, sinon les commandes de rebase ou de merge. Il n'en exécute aucune. Seule exception, hors de cette story : boss peut commiter.

Le rappel vient du cycle Compound : `epicman update` propose `wk sync <epic>` quand un batch se ferme, `storyman land` propose `wk sync <feature>` pour une feature hors epic. La règle ROADMAP « modifiée sur `main` seulement » est hors périmètre.

## Acceptance Criteria

- AC-WORKTREESYNC-1 : Given une branche `feat/ma-feat` en avance sur `main` qui n'a pas bougé, When je tape `wk sync ma-feat`, Then le rapport annonce qu'un fast-forward est possible et donne la commande à lancer depuis le checkout principal ; `main` n'a pas bougé.
- AC-WORKTREESYNC-2 : Given `main` et la branche ont divergé, When je tape `wk sync ma-feat`, Then le rapport le dit, donne les commandes de rebase et celles de merge, et ne lance aucune des deux ; les deux branches sont intactes.
- AC-WORKTREESYNC-3 : Given un epic avec la branche `epic/mon-epic`, When je tape `wk sync mon-epic`, Then la proposition porte sur `epic/mon-epic` vers `main`, selon les mêmes règles.
- AC-WORKTREESYNC-4 : Given un batch d'un epic qui se ferme, When `epicman update` le journalise, Then son compte-rendu propose `wk sync <epic>` ; Given une feature hors epic, When `storyman land` se termine, Then son compte-rendu propose `wk sync <feature>`. Aucun des deux ne l'exécute.
- AC-WORKTREESYNC-5 : Given les cas limites, When on les rejoue, Then une branche déjà intégrée dans `main` donne « rien à intégrer » ; un worktree avec des modifications non commitées est signalé, sans autre proposition que de commiter d'abord ; une feature ou un epic sans branche est refusé avec un message court ; `wk sync` sur `<claude-config>` est refusé ; aucun hook ne propose `wk sync` quand la feature ou l'epic n'a pas de branche longue.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  agents epicman, storyman [modified]
       │
       │ CLI (proposes, never runs)
       ↓
  skill `worktree` [modified] ──CLI──→ git
```

### CLI API of skill `worktree` — modified

- `wk sync <feature|epic>` : rapport court sur stdout. Branche, état face à `main` (déjà intégrée, fast-forward possible, divergée), puis les commandes proposées.
- N'exécute jamais merge, rebase ni commit. Aucune écriture dans le repo.
- Arrêt avec message sur un cas refusé : pas de branche, `<claude-config>`.

### CLI API of agent `epicman` (mode update) — modified

- Quand l'événement ferme un batch et que l'epic a une branche longue, le compte-rendu propose `wk sync <epic>`.

### CLI API of agent `storyman` (mode land) — modified

- Pour une feature hors epic qui a une branche longue, l'étape 5 propose `wk sync <feature>` à côté du commit de clôture.

## Open Questions & Gaps

- OQ-WORKTREESYNC-1 : Une story qui a son propre worktree dans un epic (`wk` sur la story, AC-WORKTREE-4) s'intègre-t-elle dans `epic/<epic>` ou dans `main` ?
- Proposition : dans `epic/<epic>` quand cette branche existe, sinon dans `main`.
- Rationale : l'epic reste la branche longue de référence ; sauter vers `main` contournerait son intégration par batch.
- Resolution: Ce n'est pas le travail de RBC : il n'impose aucun flow Git et ne réintègre rien. C'est l'utilisateur qui réintègre sa story où il veut, quand il veut, sans passer par RBC.

- OQ-WORKTREESYNC-2 : `storyman land` d'une story dans un epic propose-t-il aussi `wk sync`, ou seul `epicman update` en fin de batch ?
- Proposition : seul `epicman update`, en fin de batch.
- Rationale : un sync par story morcelle l'intégration et contredit le découpage en batches.
- Resolution: Ni l'un ni l'autre : wk sync n'existe pas, et il n'y a plus de batchs. La synchronisation des worktrees reste à l'utilisateur, RBC ne la propose pas.

## Documentation updates

- change le mode sync in la doc de la skill `worktree` — why: nouveau mode, propose sans exécuter.
- change le compte-rendu de `update` in `agents/epicman.md` — why: proposer `wk sync` à la fermeture d'un batch.
- change l'étape 5 de §land in `agents/storyman.md` — why: proposer `wk sync` pour une feature hors epic.
- change les étapes 8 et 8b de §Code Routine in `CLAUDE.md` — why: `wk sync` avant le merge sur la branche d'intégration.

## Dependencies

- Dep 1: story `worktree` (a) — la skill `worktree`, ses conventions de branche et la reprise via `git worktree list`.
