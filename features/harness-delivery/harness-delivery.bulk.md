# Epic FORGEAUTOMERGE

**Last update:** 2026-11-28
**Epic:** harness-delivery

6 entries across 5 documents: 1 gap, 5 open questions.
0 filled Resolutions ready for `bulker resolve`, 6 pending.

## Story FORGEAUTOMERGE

### Story OQ (forge-auto-merge/forge-auto-merge.story.md)

Open Questions:

- OQ-FORGEAUTOMERGE-1: Quand la vérification des réglages de forge échoue, le Boss s'arrête-t-il (motif 3, effet hors du worktree) ou poursuit-il sans auto-merge ?
- Proposition: arrêt motif 3, avec la liste des réglages manquants dans le détail.
- Rationale: seul Nicolas peut poser ces réglages ; poursuivre ferait arriver l'épique sans barrière de forge.
- Rloq: true
- Resolution:

## Story MERGEGATE

### Story OQ (merge-gate/merge-gate.story.md)

Gaps:

- Gap-MERGEGATE-1: L'épique renvoie tout échec de la porte à la boucle Fixman, mais un ruling « touche l'extérieur » est un arrêt, sans numéro de motif : lequel ?
- Proposition: arrêt motif 3 (effet de bord hors du worktree non délégué), le ruling nommé dans le détail de l'arrêt.
- Rationale: un ruling qui touche l'extérieur sort du périmètre de l'épique ; Fixman ne le corrige pas, et le motif 5 est déjà pris par les boundaries.
- Rloq: true
- Resolution:

Open Questions:

- OQ-MERGEGATE-2: Une CI encore en cours doit-elle sortir avec un code distinct de l'échec, pour que le Boss attende au lieu d'ouvrir Fixman ?
- Proposition: oui, code 2 « en attente », distinct du code 1 ; seul le code 1 ouvre Fixman.
- Rationale: le Boss lit ce code ; sans lui, une CI lente déclenche des corrections inutiles qui brûlent le budget.
- Rloq: true
- Resolution:

## Story MERGEREVIEW

### Story OQ (merge-review/merge-review.story.md)

Open Questions:

- OQ-MERGEREVIEW-1: Où le verdict du relecteur est-il écrit et sous quel format, puisque `merge-gate` le lira ?
- Proposition: un fichier JSON à côté de l'épique, portant le sha du dernier commit relu ; le verdict d'un autre sha est périmé.
- Rationale: format lu par un autre programme (`merge-gate`) ; le sha rend le verdict périmé dès qu'un commit s'ajoute.
- Rloq: true
- Resolution:

## Story MERGEROLLBACK

### Story OQ (merge-rollback/merge-rollback.story.md)

Open Questions:

- OQ-MERGEROLLBACK-1: Si develop a avancé avec des commits qui dépendent de l'épique, le Boss s'arrête-t-il sans préparer de revert, ou prépare-t-il quand même une pull request partielle ?
- Proposition: il s'arrête, motif 4, et liste les commits dépendants ; Nicolas choisit entre revert complet à la main et correctif en avant.
- Rationale: un revert partiel ou en conflit produit un arbre que personne n'a validé, ce que la porte de merge cherche justement à éviter.
- Rloq: true
- Resolution:

## Story PERMISSIONGUARD

### Story OQ (permission-guard/permission-guard.story.md)

Open Questions:

- OQ-PERMISSIONGUARD-1: La commande de vérification vit-elle dans `hooks/` avec le garde, ou dans `harness/check.mjs` à côté des autres contrôles ?
- Proposition: dans `hooks/permission-guard.mjs verify`, pour rester dans le périmètre annoncé par l'épique (`hooks/hooks.json` et un script de `hooks/`).
- Rationale: elle ne lit que des réglages, pas l'état d'une épique ; la déplacer dans `harness/` est possible plus tard.
- Rloq: true
- Resolution:
