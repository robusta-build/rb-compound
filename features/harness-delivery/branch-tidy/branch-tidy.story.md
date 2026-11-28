# Story : Ranger la branche de feature avant la fusion

**Dernière mise à jour :** 2026-11-28
**Feature :** branch-tidy
**Infix :** BRANCHTIDY
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le Boss range les commits de la branche de feature en commits propres, un par story, et prouve que le code n'a pas bougé, afin que la CI, la revue et develop voient l'état rangé sans que je relise un rebase.

## Contexte & objectif

Batch B10 de l'épique `harness-delivery`, action 9 du plan, étapes 1 à 5. Le flux de Nicolas reste : 4 à 5 commits lisibles par feature gardés dans develop. Aujourd'hui rien ne range la branche, et un rebase qui perd du code ne se voit pas.

Principe de l'épique : le jugement est au Boss, l'exactitude au harnais.

- Prompt : pendant le travail, chaque correction est un commit fixup rattaché au commit qu'elle corrige ; avant la fusion, le Boss lance le rangement et pousse la branche de feature. Il écrit les consignes dans la section commits de `skills/boss-method/` et dans `skills/commit/`.
- Code : le rangement, le contrôle d'arbre identique et la garde du push sont des commandes de `harness/` appelées par le Boss. Le verdict du contrôle ne dépend jamais de son jugement. Les commandes git passent par `execFile`, sans shell.

## Acceptance Criteria

- AC-BRANCHTIDY-1 : Given une correction après un rejet de CI ou de revue, When le Boss la commit, Then c'est un commit fixup rattaché au commit de la story qu'il corrige, et la trace du rejet reste lisible dans l'historique avant rangement
- AC-BRANCHTIDY-2 : Given une branche de feature avec des commits fixup, When le Boss lance le rangement avant la fusion, Then la branche ne porte plus aucun fixup et un commit propre par story
- AC-BRANCHTIDY-3 : Given une branche rangée, When le contrôle d'arbre compare l'état d'avant et d'après, Then il passe seulement si les deux arbres sont identiques, sans diff
- AC-BRANCHTIDY-4 : Given un contrôle d'arbre qui échoue, When le Boss poursuit, Then rien n'est poussé, la branche revient à l'état d'avant rangement et l'échec nomme les fichiers qui diffèrent
- AC-BRANCHTIDY-5 : Given une branche rangée et contrôlée, When le Boss pousse, Then le push est forcé avec lease sur la branche de feature de l'épique, et jamais sur develop, main ni une autre branche
- AC-BRANCHTIDY-6 : Given un push de la branche rangée, When la CI et la revue finale démarrent, Then elles tournent sur l'état rangé, jamais sur celui d'avant
- AC-BRANCHTIDY-7 : Given les cas limites, When ils sont rejoués, Then la branche sans fixup passe sans réécriture ; un conflit de rebase est abandonné et la branche reste intacte ; un lease refusé (la branche distante a bougé) n'écrase rien et s'arrête ; un état d'épique en PMF (`tidy` faux) ne range ni ne pousse de force

## Boundaries

Zoom : les packages du plugin touchés. Les noms de commandes sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method` [modified: branch-tidy]
      │ CLI
      ↓
  package `harness` [modified: branch-tidy]

  Prose only, no arrow: `commit` (convention des commits fixup)
```

### CLI API of package `harness` — modified

Client code: `boss-method` (le Boss lance les commandes).

```
node harness/check.mjs tree --before <sha> --after <sha>   exit 0 pass, 1 fail; stdout: one path per differing file
node harness/tidy.mjs run --base <ref>                     exit 0 tidied (prints the sha before), 1 conflict (rebase aborted, branch untouched)
node harness/tidy.mjs push --branch <feature-branch>       exit 0 pushed, 1 refused (not the epic feature branch, or lease rejected)
```

## Open Questions & Gaps

- OQ-BRANCHTIDY-1: Sur quelle base le rangement s'appuie-t-il : le merge-base avec la branche d'intégration, ou une base passée par le Boss ?
- Proposition: le merge-base avec la branche d'intégration lue dans le CLAUDE.md du projet (`develop` sinon `main`), jamais une base qui déplacerait la branche.
- Rationale: le rangement ne doit pas rebaser sur du neuf, sinon l'arbre change et le contrôle ne prouve plus rien.
- Rloq: false
- Resolution: lgtm (storyman)

- OQ-BRANCHTIDY-2: Les commits fixup sont-ils exemptés de la convention `type(scope): description` du skill commit ?
- Proposition: oui, le sujet `fixup! <sujet>` est celui de git ; la convention vaut pour les commits propres qui restent après rangement.
- Rationale: autosquash reconnaît le sujet de git ; la convention s'applique à ce qui entre dans develop.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la section commits en ATW de `skills/boss-method/SKILL.md` — why: fixup pendant le travail, rangement et push de la branche de feature avant la fusion
- change la convention de `skills/commit/SKILL.md` — why: les commits fixup font exception, les commits propres restent soumis à la convention
- create la référence des commandes `tidy` et `check tree` dans la documentation du package `harness/` — why: le Boss et les hooks les appellent

## Dependencies

- Dep 1: atw-state-file (B6) — le fichier d'état porte `delivery.tidy` et la branche de feature ; batch B10 bloqué par B7.
- Dep 2: Gap-HARNESS-1 dans `features/harness/harness.epic.md` — le push de la branche de feature suit sa Proposition : autorisé par l'invocation `boss atw` avec livraison explicite, jamais develop ni main.
