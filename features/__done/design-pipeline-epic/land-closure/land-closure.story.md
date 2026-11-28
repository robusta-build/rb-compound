# Story : `storyman land` devient la séquence de clôture d'une feature

**Dernière mise à jour :** 2026-08-11
**Feature :** land-closure
**Infix :** LANDCLOSURE
**Status :** ACTIVE

## Story

En tant que mainteneur du pipeline Compound, je veux qu'une seule invocation enchaîne toute la clôture d'une feature implémentée — documentation, statut du design doc, land, epic, proposition de commit — afin de ne plus dépendre de ma mémoire pour cinq étapes qui n'ont de sens qu'ensemble.

## Contexte & objectif

La douleur est mesurée, pas supposée. Le groupe 1 de `§nxt behavior` (CLAUDE.md), censé remonter des blocages, est aujourd'hui presque entièrement constitué d'états de clôture non faits : doc encore due, design doc resté APPROVED alors que la feature porte des commits, design IMPLEMENTED avec story encore ACTIVE. Ces états existent parce que la clôture est éparpillée sur les étapes 7 à 11 de la Code Routine — chacune juste isolément, aucune n'appelant la suivante.

Deux cas vivants dans ce repo : `features/design-pipeline-epic/design-lifecycle/` est implémentée depuis le commit `3ba3e8b`, son design doc est resté APPROVED et sa story ACTIVE ; `features/design-pipeline-epic/design-progress/` vient d'être commitée (`916ab7d`) et sa clôture tient en trois actions distinctes, aucune faite. Une clôture oubliée ne fait aucun bruit — c'est ce qui la rend chère.

Deux décisions sont déjà prises. `storyman` gagne l'outil `Task` et orchestre sa propre séquence : `agents/boss.md` appelle déjà storyman, designman, codeman et docman, l'imbrication est un chemin éprouvé. C'est de la délégation, pas de l'absorption — storyman continue de n'écrire que `<feature>.story.md`, docman écrit les docs, epicman écrit l'epic et le registre, la règle « un seul fichier » survit intacte. Et le commit ne fait pas partie de la séquence : elle se termine sur une proposition, exécutée plus tard sur demande explicite, parce que le CLAUDE.md global interdit tout commit implicite et que `docman` est déjà écrit pour proposer sans jamais committer.

`/archive` reste hors séquence : landé et archivé sont deux moments différents — une story landée est encore lue, une story archivée est rangée.

## La séquence de clôture

- Vérifier que l'implémentation a atterri : un commit sur le dossier de la feature. Sinon on s'arrête — le refus actuel sur une implémentation non validée par l'utilisateur est conservé.
- `docman` : exécuter le plan `Documentation updates` de la story.
- Le design doc passe APPROVED → IMPLEMENTED, avec date et sha, et son bloc `## Progress` est supprimé dans la même édition — couplage livré par `916ab7d` (`agents/designman.md` §Bloc Progress), qui sera oublié s'il ne vit pas dans la séquence.
- `storyman land` tel qu'il existe : Livré R-/AC-, Décisions, purge des OQ résolues, contrôle que la doc listée est livrée, Status LANDED, retrait de l'item du `ROADMAP.md` via la skill `roadmap`.
- `epicman update` si la feature appartient à une epic.
- Proposer un commit de clôture, sans l'exécuter.

## Definition of done

- Une invocation unique enchaîne les six étapes ci-dessus et rend un compte-rendu qui dit, étape par étape, ce qui a été fait et ce qui ne l'a pas été.
- `agents/storyman.md` porte `Task` dans son frontmatter `tools:` et décrit la séquence dans son §land ; la règle « un seul fichier écrit » y est réaffirmée telle quelle.
- Les agents appelés — `agents/docman.md`, `agents/epicman.md` — gardent leur périmètre inchangé : ils sont appelés, pas absorbés.
- `CLAUDE.md` (§Code Routine) cesse de présenter les étapes 7 à 11 comme cinq actions indépendantes à enchaîner de mémoire.
- Le groupe 1 de `§nxt behavior` reste inchangé : la séquence vide ces états, elle ne les redéfinit pas.
- Aucun commit exécuté par la séquence, dans aucun cas.
- Ne couvre ni `/archive`, ni un mode nouveau chez `docman` ou `epicman`.
- Aucune Business Rule créée.

## Open Questions & Gaps

- OQ-LANDCLOSURE-1: la ligne `**Status:** IMPLEMENTED` appartient au main agent (`agents/designman.md` §Propriété du statut, story `design-lifecycle`) — l'étape 3 la lui prend-elle, ou s'arrête-t-elle pour la lui rendre ?
- Proposition: land gagne une exception étroite et nommée sur cette seule ligne, sur le patron `storyman` → `ROADMAP.md` et `epicman` → `business-rules.md`.
- Rationale: une séquence qui s'interrompt pour faire écrire une ligne par son appelant n'est plus une séquence, et le précédent d'exception nommée existe déjà deux fois dans le pipeline ; à charge contre : la décision de propriété date de quelques jours et fut explicite.
- Resolution: land écrit IMPLEMENTED, à la condition que la feature soit vraiment implémentée — et la documentation fait partie de cette condition, pas de la suite. D'où l'ordre de la séquence : `docman` d'abord, le flip ensuite. Le motif est le but même de cette action : ce qui pourrit dans ce pipeline n'est jamais le code, c'est tout ce qui l'entoure, parce que l'opérateur est un codeur — il livre le code et s'arrête. La séquence existe pour clôturer ce qui n'est pas du code. Conséquence à porter : les étapes 7 et 8 de la Code Routine sont aujourd'hui dans l'ordre inverse (commit → IMPLEMENTED → docman) et s'inversent.

- OQ-LANDCLOSURE-2: que fait la séquence quand une étape échoue ou refuse au milieu — elle s'arrête, elle continue et signale, elle rejoue ?
- Proposition: arrêt à la première étape qui refuse, compte-rendu nommant l'étape atteinte et celles restées à faire ; rien de déjà passé n'est défait, et relancer la séquence est sans danger.
- Rationale: une clôture à moitié faite est pire que pas de clôture parce qu'elle est invisible ; nommer le point d'arrêt la rend visible, et chaque étape sait déjà reconnaître un travail déjà fait.
- Resolution: lgtm

- OQ-LANDCLOSURE-3: `agents/boss.md` termine son pipeline sur les docs et le commit — doit-il désormais finir par appeler cette séquence ?
- Proposition: oui sur le principe, non dans cette story : boss commit sans validation humaine, sa clôture ne joue pas avec les mêmes règles et mérite son propre passage.
- Rationale: brancher la séquence sur boss maintenant réimporterait la question du commit implicite dans une story qui l'a explicitement écartée.
- Resolution: lgtm

## Documentation updates

- change l'entrée `land` de `ubiquitous-language.md` — why: elle définit land comme la seule condensation de la story, ce qui devient faux dès qu'il orchestre.
- change le pipeline de `README.md` (§The pipeline in plain English) — why: il s'arrête au commit, la clôture n'y a aucune existence publique.

## Dependencies

- OQ-LANDCLOSURE-1 : l'arbitrage sur la propriété de la ligne de statut décide de l'étape 3. Le brainstorm et le design peuvent avancer sans, l'implémentation non.
- `design-lifecycle` et `design-progress` : les deux briques de l'étape 3 (état IMPLEMENTED, suppression du bloc Progress) sont livrées — dépendance levée.
