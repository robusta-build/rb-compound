---
feature: branch-tidy
infix: BRANCHTIDY
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Ranger la branche de feature avant la fusion

## Story

En tant que Nicolas, je veux que le Boss range la branche de feature en absorbant les commits fixup dans les commits qu'ils corrigent, et prouve que le code n'a pas bougé, afin que la CI, la revue et develop voient l'état rangé sans que je relise un rebase.

## Contexte & objectif

Batch B10 de l'épique `harness-delivery`. Le jugement reste au Boss, l'exactitude au harnais : rangement (`tidy run`), contrôle d'arbre identique (`check tree`) et push forcé avec lease de la branche de feature (`tidy push`) sont des commandes Go de `rb-compound harness`. Le rangement absorbe les fixups et rien d'autre, sur la base `mergeBase` du harnais ; l'ordre de livraison est `tidy run`, `tidy push`, puis la revue de fusion.

## Livré

### Requirements

- R-BRANCHTIDY-01: `CheckTree` passes iff the two tree ids are equal, else returns the differing paths sorted; it writes nothing.
- R-BRANCHTIDY-02: `check tree --before --after` exits 0 on pass, 1 with one path per line, 5 on invalid use.
- R-BRANCHTIDY-21: `TidyRun` refuses with no rewrite when `delivery.tidy` is false, on develop, main or a detached HEAD, on a dirty worktree, and on a `squash!` or `amend!` commit in base..HEAD; no state file is `ErrAbsent`.
- R-BRANCHTIDY-22: The base is the harness `mergeBase` (develop, else main), with no flag.
- R-BRANCHTIDY-23: With no fixup in base..HEAD, `TidyRun` writes nothing and returns `After == Before`.
- R-BRANCHTIDY-24: Otherwise it runs one non-interactive `rebase -i --autosquash` onto the base, without `--rebase-merges`; the commits other than fixups keep their content and message.
- R-BRANCHTIDY-25: After the rebase, a differing tree or a fixup left resets HEAD to `Before`; a conflict aborts the rebase; each failure names its paths or commits.
- R-BRANCHTIDY-26: `tidy run` prints the sha before on exit 0, the failure lines on exit 1.
- R-BRANCHTIDY-41: `TidyPush` refuses, pushing nothing, when `delivery.tidy` is false, `delivery.branch` is empty, the current branch is develop, main, detached or not `delivery.branch`, or a fixup remains in base..HEAD; no state file is `ErrAbsent`.
- R-BRANCHTIDY-42: It pushes HEAD to the branch's upstream remote, else `origin`, with `--force-with-lease` set to the remote-tracking sha, empty when absent, never fetching and never `--force`.
- R-BRANCHTIDY-43: A rejected push exits 1 with git's line and leaves the remote unchanged.
- R-BRANCHTIDY-61: `harness write --deliver <branch>` sets `delivery.branch` through `StateStore.Deliver`; refused with `--preset pmf`, an empty name, develop or main.
- R-BRANCHTIDY-62: Every `Launch` writes `delivery.branch` empty; only `--deliver` on the same invocation sets it.
- R-BRANCHTIDY-81: `boss-method` commits a correction after a CI or review rejection as a fixup of the story's `feat` commit, the rejection reason in its body, one fixup per story.
- R-BRANCHTIDY-82: In atw, the delivery runs `tidy run`, then `tidy push` when `delivery.branch` is set, then the review; a correction goes back to `tidy run` and a full review.
- R-BRANCHTIDY-83: A `tidy run` or `tidy push` exit 1 stops the run on motive 7 with the stdout lines; `stop-list.md` names both.
- R-BRANCHTIDY-84: In atw the Boss pushes only through `tidy push`; the request word `deliver` passes `--deliver <expected branch>` to `harness write`.
- R-BRANCHTIDY-85: `commit` exempts the `fixup! <subject>` subject from `type(scope): description` and keeps the convention for every other commit.

### Acceptance Criteria

- AC-BRANCHTIDY-1 : Given une correction après un rejet de CI ou de revue, When le Boss la commit, Then c'est un commit fixup rattaché au commit `feat` de la story qu'il corrige, la raison du rejet dans son corps, lisible dans l'historique avant rangement
- AC-BRANCHTIDY-2 : Given une branche de feature avec des commits fixup, When le Boss lance le rangement avant la fusion, Then la branche ne porte plus aucun fixup, chaque correction est absorbée dans son commit cible, et les autres commits sont inchangés
- AC-BRANCHTIDY-3 : Given une branche rangée, When le contrôle d'arbre compare l'état d'avant et d'après, Then il passe seulement si les deux arbres sont identiques, sans diff
- AC-BRANCHTIDY-4 : Given un rangement qui échoue (conflit de rebase, arbre différent, fixup restant), When la commande s'arrête, Then la branche est revenue d'elle-même à l'état d'avant rangement, rien n'est poussé, et l'échec nomme les fichiers qui diffèrent
- AC-BRANCHTIDY-5 : Given une branche rangée et contrôlée, When le Boss pousse, Then le push est forcé avec lease sur la branche de feature de la livraison explicite (`delivery.branch` du fichier d'état), jamais sur develop, main ni une autre branche, et il est refusé sans fichier d'état ou sans livraison explicite
- AC-BRANCHTIDY-6 : Given la livraison, When le Boss enchaîne rangement, push puis revue de fusion, Then la CI et la revue finale tournent sur la tête rangée, et une correction après rejet repasse par le rangement et une revue complète
- AC-BRANCHTIDY-7 : Given les cas limites, When ils sont rejoués, Then la branche sans fixup, ou déjà rangée, passe sans réécriture et garde son sha de tête ; un fixup dont la cible est avant la base (déjà dans develop) fait échouer le rangement, branche intacte ; une branche avec un merge de develop est aplatie et l'arbre décide ; un worktree sale refuse le rangement sans rien toucher ; un lease refusé (la branche distante a bougé) n'écrase rien et s'arrête ; un état d'épique en PMF (`tidy` faux) ne range ni ne pousse de force

## Boundaries

Zoom : les packages touchés.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method` [modified: branch-tidy]
      │ CLI
      ↓
  package `harness` (Go) [modified: branch-tidy]

  Prose only, no arrow: `commit` (convention du sujet fixup)
```

### CLI API of package `harness` in module `rb-compound` — modified

Client code: `boss-method` (le Boss lance les commandes). La base et le fichier d'état sont lus par la commande.

```
rb-compound harness check tree --before <sha> --after <sha>
    exit 0 pass; 1 fail, stdout one path per differing file; 5 invalid use
rb-compound harness tidy run
    exit 0 tidied or nothing to do, stdout the sha before;
         1 refused or rolled back (conflict, tree differs, fixup left, orphan fixup, dirty worktree, delivery.tidy false), stdout the reason and the differing paths;
         5 invalid use, no state file
rb-compound harness tidy push
    exit 0 pushed; 1 refused (not delivery.branch, develop or main, no explicit delivery, lease rejected), stdout the reason; 5 invalid use
```

## Decisions

- 2026-11-29 — Le rangement absorbe les fixups et rien d'autre ; la base est le `mergeBase` du harnais, sans option. Why: les commits d'une story restent ceux du Boss, et aucune base ne doit déplacer la branche (Réf : Gap-BRANCHTIDY-1, Gap-BRANCHTIDY-2, D14, D15).
- 2026-11-29 — La commande restaure elle-même la branche à l'échec ; un rangement qui réécrit rend périmé un verdict antérieur, d'où l'ordre rangement, push, revue. Why: le Boss n'a rien à défaire (Réf : OQ-BRANCHTIDY-3, OQ-BRANCHTIDY-4).
- 2026-11-29 — Le champ du design `Lines` de `TidyFailure` est implémenté `Detail`. Why: il heurtait la méthode `Lines()`.

## Documentation updates

- changed `go/internal/harness/README.md` (commandes `check tree`, `tidy run`, `tidy push`, option `--deliver`)
- changed la section commits et la grammaire d'entrée (`deliver`) dans `skills/boss-method/SKILL.md`
- changed `skills/boss-method/references/stop-list.md` (motif 7)
- changed la convention de `skills/commit/SKILL.md` (sujet `fixup!`)
- changed `go/internal/harness/harness.archi.md`
- changed `go/cmd/rb-compound/rb-compound.archi.md`
- changed `rb-compound.archi.md`

## Dependencies

- Dep 1: atw-state-file (B6), lifted
- Dep 2: Gap-HARNESS-1 dans `features/harness/harness.epic.md`, lifted
- Dep 3: merge-review, lifted
