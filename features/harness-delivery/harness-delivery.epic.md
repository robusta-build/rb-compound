# Epic : Relire, ranger et livrer une épique ATW dans develop sans Nicolas

**Dernière mise à jour :** 2026-11-28
**Epic :** harness-delivery
**Infix :** HARNESSDELIVERY
**Version :** MVP
**Depends on :** harness-mechanics, harness

## Epic

En tant que Nicolas, je veux que l'épique finie en mode ATW soit relue par un relecteur indépendant, rangée, puis fusionnée dans develop par la forge sans mon intervention, et qu'un push direct sur develop soit refusé, afin que la livraison ne repose ni sur la parole de l'agent ni sur ma présence.

Fini quand une épique ATW arrive dans develop sans action de Nicolas et qu'un push direct sur develop est refusé par la forge.

## Contexte & architecture cible

Troisième des quatre épiques issues du découpage de `harness` (2026-11-28) : vérification et déploiement du plan (actions 8 et 9). Le plan, le principe, les contraintes et les décisions structurantes de la famille restent dans [harness.epic.md](../harness/harness.epic.md) ; le plan source est [plan-action-boss.md](../harness/plan-action-boss.md).

Enchaînement des six stories :

```
  relecteur (B9)      rangement + garde de push (B10)
        \                    /
         porte de merge (B11)      check.mjs gate
                 |
     auto-merge demandé à la forge (B12)   retour arrière (B12)
```

- Le relecteur juge story, diff et tests, jamais le récit de l'auteur. Deux étages : contrôles mécaniques, puis revue adversariale en contexte neuf.
- Le rangement des commits et le contrôle d'arbre identique précèdent la porte : CI et revue tournent sur l'état rangé.
- Le Boss ne fusionne pas : il demande l'auto-merge, la forge fusionne quand ses règles sont satisfaites.
- Les arbitrages de l'épique racine qui touchent ces stories : Gap-HARNESS-1 (push de la branche de feature), Gap-HARNESS-2 (retour arrière), Gap-HARNESS-3 (cible forge), OQ-HARNESS-8 (modèle du relecteur), OQ-HARNESS-14 (relecteur : agent ou prompt). Ils restent dans `harness.epic.md`.

Attente des épiques voisines : `harness-mechanics` livre le fichier d'état, les hooks, le rapport d'exécution et la porte des boundaries (B6 à B8) ; `harness` livre la liste d'arrêts et le format du registre de décisions (B2), que la porte de merge lit.

## Stories de l'epic

- [merge-review](merge-review/merge-review.story.md) — relecteur en deux étages, verdicts conformité et qualité (B9) — à faire
- [branch-tidy](branch-tidy/branch-tidy.story.md) — commits rangés, contrôle d'arbre identique, push de la branche de feature (B10) — à faire
- [permission-guard](permission-guard/permission-guard.story.md) — refus du push direct sur develop et main, journal des refus, modèle de permissions (B10) — à faire
- [merge-gate](merge-gate/merge-gate.story.md) — porte de merge exécutable `check.mjs gate` (B11) — à faire
- [forge-auto-merge](forge-auto-merge/forge-auto-merge.story.md) — auto-merge demandé à la forge, réglages vérifiés (B12) — à faire
- [merge-rollback](merge-rollback/merge-rollback.story.md) — retour arrière d'une épique déjà fusionnée (B12) — à faire

## Boundaries

Zoom : les packages du module `rb-compound`, esquisse reprise de l'épique racine ; les noms sont fixés par designman. Aucun `roadmap.yaml` : pas de module déclaré.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `hooks`                      package `boss-method`
  [modified: permission-guard]         [modified: delivery phase,
      │                                 merge-review, merge-gate,
      │ CLI                             forge-auto-merge, merge-rollback,
      ↓                                 branch-tidy commits section]
  package `harness` [modified: check.mjs        │
   tree|gate|report|verdict|forge, tidy.mjs]←───┘ CLI

  agent `reviewer` [new, OQ-HARNESS-14] ── reads ──→ story, diff, tests

  Prose only, no arrow: `commit`
```

### CLI API of package `harness` — modified

Client code: `hooks/*.mjs`, `boss-method` (le Boss lance les commandes). Le package est créé par atw-state-file, dans `harness-mechanics`.

```
node harness/check.mjs report|verdict    merge-review
node harness/check.mjs tree              branch-tidy
node harness/check.mjs gate              merge-gate
node harness/check.mjs forge <github|gitlab>   forge-auto-merge
    exit 0 pass, 1 fail; stdout: one line per failed check
    (gate: exit 2 "en attente" proposé par OQ-MERGEGATE-2, ouverte)
node harness/tidy.mjs run|push           branch-tidy
```

### CLI API of package `hooks` — modified

Dans `hooks/hooks.json` : `PreToolUse` (garde de push, lit la commande entière) et `PermissionDenied` (journal des refus du classifieur). Sans fichier d'état, rien et exit 0.

### library API of skill `boss-method` — modified

La phase de livraison : rangement, appel du relecteur, porte de merge, demande d'auto-merge, procédure de retour arrière. La section commits change pour branch-tidy.

### Agent relecteur — new

Un agent mince, avec sa méthode en skill (OQ-HARNESS-14, ouverte dans `harness.epic.md`). Nom fixé par merge-review.

## Fait

Rien n'est livré.

## À faire

Ordre repris de l'épique racine. Les numéros de lots restent globaux : B9 à B12, jamais renumérotés, les stories les citent.

* Batch B9 — bloqué par B8 (harness-mechanics)
    - [merge-review](merge-review/merge-review.story.md) — story écrite. Relecteur en deux étages : contrôles mécaniques sur un modèle économique, revue adversariale de toute la branche en contexte neuf sur le modèle le plus capable. Deux verdicts, conformité et qualité. Ajoute `check.mjs report` et `check.mjs verdict`. Fini quand aucune épique ne passe la porte sur la seule parole de son auteur.

* Batch B10 — bloqué par B7 (harness-mechanics)
    - [branch-tidy](branch-tidy/branch-tidy.story.md) — story écrite. Commits fixup, `rebase -i --autosquash`, `check.mjs tree`, `push --force-with-lease` sur la branche de feature seulement. Ajoute `tidy.mjs run|push` et `check.mjs tree`.
    - [permission-guard](permission-guard/permission-guard.story.md) — story écrite. Hook `PreToolUse` qui refuse le push direct sur develop et main, hook `PermissionDenied` qui journalise, modèle de `permissions.allow` et `permissions.deny` et vérification en lecture seule.

* Batch B11 — bloqué par B9, B10
    - [merge-gate](merge-gate/merge-gate.story.md) — story écrite. `check.mjs gate` : CI verte, critères validés par le relecteur, boundaries, aucun ruling « touche l'extérieur ». Un échec renvoie à la boucle Fixman de `harness-mechanics`, sauf boundaries (motif 5) et « touche l'extérieur » (arrêt ; Gap-MERGEGATE-1, ouvert, propose le motif 3).

* Batch B12 — bloqué par merge-gate
    - [forge-auto-merge](forge-auto-merge/forge-auto-merge.story.md) — story écrite. Auto-merge demandé après le dernier push et redemandé après chaque correction ; réglages de la forge vérifiés par `check.mjs forge`. Fini quand une épique ATW arrive dans develop sans action de Nicolas et qu'un push direct sur develop est refusé.
    - [merge-rollback](merge-rollback/merge-rollback.story.md) — story écrite. Retour arrière d'une épique fusionnée (Gap-HARNESS-2, à arbitrer) ; scope ouvert tant que la procédure ne l'est pas.

## Décisions structurantes

- 2026-11-28 — L'épique `harness` (21 stories en 13 lots) est coupée en quatre épiques séquentielles, le long des lots existants : `harness` (B1 à B5), `harness-mechanics` (B6 à B8), `harness-delivery` (B9 à B12), `harness-tuning` (B13). Les numéros de lots restent globaux, car les stories les citent. `harness` reste la racine : plan, contraintes, décisions structurantes, questions ouvertes d'épique (décision de Nicolas).
- 2026-11-28 — Le Boss ne fusionne pas : il demande l'auto-merge, la forge fusionne quand ses règles sont satisfaites. La barrière côté forge est la seule qui ne dépend pas de l'agent (plan, action 9). Copiée de `harness`.
- 2026-11-28 — La fusion de l'épique dans develop est déléguée explicitement ; elle n'est donc pas un arrêt du motif 3. La release vers main reste à confirmer (OQ-HARNESS-6, dans `harness`). Copiée de `harness`.
- 2026-11-28 — Celui qui a fait le travail ne décide pas seul qu'il est bon. Le relecteur juge les pièces brutes, jamais le récit de l'auteur (plan, action 8). Copiée de `harness`.

## Hors scope

- La release vers main (OQ-HARNESS-6).
- Un relecteur d'un autre fournisseur, tant que OQ-HARNESS-8 n'est pas arbitrée.
