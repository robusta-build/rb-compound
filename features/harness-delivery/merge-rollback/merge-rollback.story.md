# Story : Retour arrière d'une épique fusionnée dans develop

**Dernière mise à jour :** 2026-11-28
**Feature :** merge-rollback
**Infix :** MERGEROLLBACK
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le Boss prépare le retour arrière d'une épique déjà fusionnée dans develop, afin de défaire son effet en une pull request que je relis, sans improviser sous pression.

## Context & goal

Batch B12 de l'épique `harness-delivery` (Action 9, section « Ce qui manque » du plan). Après l'auto-merge, l'épique est dans develop et touche l'équipe : rien ne dit comment l'annuler, ni qui le déclenche. Sans procédure, le premier incident se règle à la main, avec des commandes git de mémoire.

Le scope reste ouvert tant que Gap-HARNESS-2 de `features/harness/harness.epic.md` n'est pas arbitré. La story suit sa Proposition : Nicolas décide, le Boss prépare un `git revert` du merge dans une pull request, jamais fusionnée par le Boss.

Partage prompt et code :

- Prompt (le jugement du Boss) : reconnaître la demande de retour arrière, expliquer le périmètre défait, consigner la décision et son coût au registre.
- Code (ce qui doit être exact) : trouver le commit de merge et son premier parent, produire le revert, contrôler que l'arbre obtenu est celui de develop avant le merge. Aucun nouveau script : le contrôle réutilise `node harness/check.mjs tree` de `branch-tidy`.

## Acceptance Criteria

- AC-MERGEROLLBACK-1 : Given une épique fusionnée dans develop et une demande explicite de Nicolas, When le Boss traite le retour arrière, Then une branche de revert et sa pull request existent, sans fusion ni demande d'auto-merge.
- AC-MERGEROLLBACK-2 : Given aucune demande de Nicolas, When la CI de develop échoue après le merge d'une épique, Then le Boss ne prépare aucun retour arrière de lui-même.
- AC-MERGEROLLBACK-3 : Given la branche de revert prête, When l'arbre est comparé à celui de develop juste avant le merge, Then le diff est vide ; sinon la pull request n'est pas ouverte et le Boss dit pourquoi.
- AC-MERGEROLLBACK-4 : Given un retour arrière préparé, When le Boss termine, Then le registre de l'épique porte une ligne avec ce qui est défait, pourquoi, et le coût « touche l'extérieur » : la fusion de la pull request reste l'acte de Nicolas.
- AC-MERGEROLLBACK-5 : Given des commits arrivés dans develop après le merge et qui dépendent de l'épique, When le Boss prépare le revert, Then il liste ces commits et s'arrête sans ouvrir la pull request (OQ-MERGEROLLBACK-1).
- AC-MERGEROLLBACK-6 : Given les cas limites, When ils sont rejoués, Then une épique non fusionnée est refusée ; une épique déjà annulée est signalée sans second revert ; une épique déjà publiée dans main est un arrêt motif 3 et aucune pull request vers main n'est préparée ; sans fichier d'état ni livraison déclarée, le Boss ne pousse rien.

## Boundaries

Zoom : le skill `boss-method`, seul touché. Le nom de la commande est une esquisse, fixé par designman.

### CLI API of skill `boss-method` — modified

Client code: Nicolas, en session.

```
boss rollback <epic>     prepares a revert branch and its pull request, never merges
```

Réutilisé sans changement, du package `harness` : `node harness/check.mjs tree <sha-avant> <sha-après>` (exit 0 : arbres identiques).

## Open Questions & Gaps

- OQ-MERGEROLLBACK-1: Si develop a avancé avec des commits qui dépendent de l'épique, le Boss s'arrête-t-il sans préparer de revert, ou prépare-t-il quand même une pull request partielle ?
- Proposition: il s'arrête, motif 4, et liste les commits dépendants ; Nicolas choisit entre revert complet à la main et correctif en avant.
- Rationale: un revert partiel ou en conflit produit un arbre que personne n'a validé, ce que la porte de merge cherche justement à éviter.
- Rloq: true
- Resolution:

## Documentation updates

- create the rollback procedure in `skills/boss-method/references/rollback.md` — why: le Boss la charge à la demande de Nicolas
- change the epic delivery phase in `skills/boss-method/SKILL.md` — why: renvoyer au retour arrière et dire que seul Nicolas le déclenche
- change the "Ce qui manque" note in `features/harness/plan-action-boss.md` — why: le plan ne garde plus ce point ouvert une fois la procédure arbitrée

## Dependencies

- Dep 1: Gap-HARNESS-2 de `features/harness/harness.epic.md`, à arbitrer ; la story le suit tant qu'il est vide.
- Dep 2: `merge-gate` (B11) et `forge-auto-merge` : le merge à défaire est celui que ces stories produisent.
- Dep 3: `branch-tidy` (B10) pour `node harness/check.mjs tree`.
- Dep 4: `modes-presets` (B13) pose l'étiquette Git avant l'épique ; en son absence le point de départ est le premier parent du commit de merge.
