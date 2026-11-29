---
lastUpdate: '2026-11-29'
feature: branch-tidy
infix: BRANCHTIDY
status: ACTIVE
---
# Story : Ranger la branche de feature avant la fusion

## Story

En tant que Nicolas, je veux que le Boss range la branche de feature en absorbant les commits fixup dans les commits qu'ils corrigent, et prouve que le code n'a pas bougé, afin que la CI, la revue et develop voient l'état rangé sans que je relise un rebase.

## Contexte & objectif

Batch B10 de l'épique `harness-delivery`, action 9 du plan, étapes 1 à 5. Le flux de Nicolas reste : 4 à 5 commits lisibles par feature gardés dans develop. Aujourd'hui rien ne range la branche, et un rebase qui perd du code ne se voit pas.

Principe de l'épique : le jugement est au Boss, l'exactitude au harnais.

- Prompt : pendant le travail, chaque correction après un rejet de CI ou de revue est un commit fixup rattaché au commit `feat` de la story qu'elle corrige, la raison du rejet dans le corps. Avant la fusion, le Boss lance le rangement, puis pousse la branche de feature. Il écrit les consignes dans la section commits de `skills/boss-method/` et dans `skills/commit/`.
- Code : le rangement, le contrôle d'arbre identique et la garde du push sont des commandes Go de `rb-compound harness`, appelées par le Boss. Le verdict du contrôle ne dépend jamais de son jugement. Les commandes git passent par `exec` sans shell.

Décisions intégrées :

- Le rangement absorbe les fixups et rien d'autre : les commits d'une story (`docs`, `feat`, commit de clôture du submit) restent tels que le Boss les a faits. Écarté : un commit par story, que rien dans l'historique ne délimite. Réf : Gap-BRANCHTIDY-1, D14
- La base est le `mergeBase` du harnais (develop, sinon main), le même que `check report` et `check boundaries` : pas d'option, pas de lecture du CLAUDE.md, jamais une base qui déplacerait la branche. Réf : Gap-BRANCHTIDY-2, D15
- Ordre de la livraison : `tidy run`, `tidy push`, puis la revue de fusion (`check report`, reviewman, `check verdict`). Un rangement qui réécrit change le sha de tête, donc un verdict antérieur lit `stale`. Réf : OQ-BRANCHTIDY-3
- La commande restaure elle-même la branche quand le rangement échoue ; le Boss n'a rien à défaire. Réf : OQ-BRANCHTIDY-4
- Le sujet `fixup! <sujet>` est celui de git, exempté de la convention `type(scope): description` ; la convention vaut pour les commits propres qui restent. Réf : OQ-BRANCHTIDY-2

## Acceptance Criteria

- AC-BRANCHTIDY-1 : Given une correction après un rejet de CI ou de revue, When le Boss la commit, Then c'est un commit fixup rattaché au commit `feat` de la story qu'il corrige, la raison du rejet dans son corps, lisible dans l'historique avant rangement
- AC-BRANCHTIDY-2 : Given une branche de feature avec des commits fixup, When le Boss lance le rangement avant la fusion, Then la branche ne porte plus aucun fixup, chaque correction est absorbée dans son commit cible, et les autres commits sont inchangés
- AC-BRANCHTIDY-3 : Given une branche rangée, When le contrôle d'arbre compare l'état d'avant et d'après, Then il passe seulement si les deux arbres sont identiques, sans diff
- AC-BRANCHTIDY-4 : Given un rangement qui échoue (conflit de rebase, arbre différent, fixup restant), When la commande s'arrête, Then la branche est revenue d'elle-même à l'état d'avant rangement, rien n'est poussé, et l'échec nomme les fichiers qui diffèrent
- AC-BRANCHTIDY-5 : Given une branche rangée et contrôlée, When le Boss pousse, Then le push est forcé avec lease sur la branche de feature de la livraison explicite (`delivery.branch` du fichier d'état), jamais sur develop, main ni une autre branche, et il est refusé sans fichier d'état ou sans livraison explicite
- AC-BRANCHTIDY-6 : Given la livraison, When le Boss enchaîne rangement, push puis revue de fusion, Then la CI et la revue finale tournent sur la tête rangée, et une correction après rejet repasse par le rangement et une revue complète
- AC-BRANCHTIDY-7 : Given les cas limites, When ils sont rejoués, Then la branche sans fixup, ou déjà rangée, passe sans réécriture et garde son sha de tête ; un fixup dont la cible est avant la base (déjà dans develop) fait échouer le rangement, branche intacte ; une branche avec un merge de develop est aplatie et l'arbre décide ; un worktree sale refuse le rangement sans rien toucher ; un lease refusé (la branche distante a bougé) n'écrase rien et s'arrête ; un état d'épique en PMF (`tidy` faux) ne range ni ne pousse de force

## Boundaries

Zoom : les packages touchés. Les noms de commandes sont des esquisses, fixés par designman.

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

## Documentation updates

- change la section commits en ATW de `skills/boss-method/SKILL.md` — why: fixup pendant le travail, ordre `tidy run`, `tidy push`, revue ; la règle « jamais de push » devient : push par `tidy push` seulement, ou en PMF
- change la convention de `skills/commit/SKILL.md` — why: les commits fixup font exception, les commits propres restent soumis à la convention
- change la grammaire d'entrée de `skills/boss-method/SKILL.md` — why: le mot de requête `deliver` (`boss atw <epic> deliver`) fait écrire `delivery.branch` par `harness write --deliver` ; sans lui, le rangement tourne mais rien n'est poussé. Réf : D20
- change `skills/boss-method/references/stop-list.md` — why: un `tidy run` refusé ou annulé, ou un `tidy push` refusé, arrête le run sur le motif 7 (ligne du motif 7). Réf : D21
- create la référence des commandes `tidy` et `check tree` dans la documentation du package `harness/` — why: le Boss et les hooks les appellent

## Dependencies

- Dep 1: atw-state-file (B6) — le fichier d'état porte `delivery.tidy` et la branche de feature ; batch B10 bloqué par B7.
- Dep 2: Gap-HARNESS-1 dans `features/harness/harness.epic.md` — le push de la branche de feature suit sa Proposition : autorisé par l'invocation `boss atw` avec livraison explicite, jamais develop ni main.
- Dep 3: merge-review — la règle du verdict `stale` (sha de tête) fonde l'ordre rangement puis revue.
