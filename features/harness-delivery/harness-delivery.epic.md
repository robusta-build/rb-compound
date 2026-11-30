---
lastUpdate: '2026-11-29'
epic: harness-delivery
infix: HARNESSDELIVERY
version: MVP
dependsOn: harness-mechanics, harness
---
# Epic : Relire, ranger et livrer une épique ATW dans develop sans Nicolas


## Epic

En tant que Nicolas, je veux que l'épique finie en mode ATW soit relue par un relecteur indépendant, rangée, puis fusionnée dans develop par la forge sans mon intervention, et qu'un push direct sur develop soit refusé, afin que la livraison ne repose ni sur la parole de l'agent ni sur ma présence.

Fini quand une épique ATW arrive dans develop sans action de Nicolas et qu'un push direct sur develop est refusé par la forge.

## Contexte & architecture cible

Troisième des quatre épiques issues du découpage de `harness` (2026-11-28) : vérification et déploiement du plan (actions 8 et 9). Le plan, le principe, les contraintes et les décisions structurantes de la famille restent dans [harness.epic.md](../harness/harness.epic.md) ; le plan source est [plan-action-boss.md](../harness/plan-action-boss.md).

Enchaînement des cinq stories :

```
  relecteur (B9)      rangement + garde de push (B10)
        \                    /
         porte de merge (B11)      rb-compound harness check gate
                 |
     auto-merge demandé à la forge (B12)
```

- Le relecteur juge story, diff et tests, jamais le récit de l'auteur. Deux étages : contrôles mécaniques, puis revue adversariale en contexte neuf.
- Le rangement des commits et le contrôle d'arbre identique précèdent la porte : CI et revue tournent sur l'état rangé.
- Le Boss ne fusionne pas : il demande l'auto-merge, la forge fusionne quand ses règles sont satisfaites.
- Les arbitrages de l'épique racine qui touchent ces stories : Gap-HARNESS-1 (push de la branche de feature), Gap-HARNESS-3 (cible forge), OQ-HARNESS-8 (modèle du relecteur), OQ-HARNESS-14 (relecteur : agent ou prompt). Ils restent dans `harness.epic.md`.

Attente des épiques voisines : `harness-mechanics` livre le fichier d'état, les hooks, le rapport d'exécution et la porte des boundaries (B6 à B8) ; `harness` livre la liste d'arrêts et le format du registre de décisions (B2), que la porte de merge lit.

## Stories de l'epic

- [merge-review](merge-review/merge-review.story.md) — relecteur en deux étages, verdicts conformité et qualité (B9) — landed
- [branch-tidy](branch-tidy/branch-tidy.story.md) — commits rangés, contrôle d'arbre identique, push de la branche de feature (B10) — landed
- [permission-guard](permission-guard/permission-guard.story.md) — refus du push direct sur develop et main, journal des refus, modèle de permissions (B10) — landed
- [merge-gate](merge-gate/merge-gate.story.md) — porte de merge exécutable `rb-compound harness check gate` (B11) — landed
- [forge-auto-merge](forge-auto-merge/forge-auto-merge.story.md) — auto-merge demandé à la forge, réglages vérifiés (B12) — landed

## Boundaries

Zoom : les packages du module `rb-compound`, esquisse reprise de l'épique racine ; les noms sont fixés par designman. Le harnais est en Go : sous-commande `rb-compound harness …`, code dans `go/internal/harness` (D3 et D31 de `harness-mechanics`). Aucun `roadmap.yaml` : pas de module déclaré.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `hooks`                      package `boss-method`
  [delivered: permission-guard]         [modified: delivery phase,
      │                                 merge-review, merge-gate,
      │ CLI                             forge-auto-merge,
      ↓                                 branch-tidy commits section]
  package `harness` (Go) [modified: check          │
   report|verdict|tree|gate|forge, tidy]←──────────┘ CLI

  agent `reviewman` [delivered] ── reads ──→ story, diff, tests

  Prose only, no arrow: `commit`
```

### CLI API of package `harness` — modified

Package Go `go/internal/harness`, exposé par la sous-commande `rb-compound harness`. Client code: les hooks de `hooks/hooks.json`, `boss-method` (le Boss lance les commandes). Le package est créé dans `harness-mechanics`.

```
rb-compound harness check report|verdict         merge-review [delivered]
rb-compound harness verdict write                merge-review [delivered]
rb-compound harness check tree                   branch-tidy
rb-compound harness check gate                   merge-gate [delivered]
rb-compound harness check forge <github|gitlab>  forge-auto-merge [delivered]
rb-compound harness forge open-pr|auto-merge [--cancel]  forge-auto-merge [delivered]
    exit 0 pass, 1 fail; stdout: one line per failed check
    (gate: exit 0 pass, 1 fail, 2 en attente, 5 arrêt ; CIReader, port avec adaptateurs GitHub sur gh et GitLab sur glab)
rb-compound harness tidy run|push                branch-tidy
```

Les noms de sous-commandes sont des esquisses, fixées par designman ; la commande de rangement peut porter un autre nom.

### CLI API of package `hooks` — modified

Dans `hooks/hooks.json` : `PreToolUse` (garde de push, lit la commande entière) et `PermissionDenied` (journal des refus du classifieur). Sans fichier d'état, rien et exit 0.

### library API of skill `boss-method` — modified

La phase de livraison : rangement, appel du relecteur, porte de merge, demande d'auto-merge, procédure de retour arrière. La section commits change pour branch-tidy.

### Agent relecteur — delivered

Livré : agent `reviewman` (`agents/reviewman.md`), méthode dans `skills/reviewman-method`.

## Fait

- 2026-11-29 — merge-review (B9), commit 4b775ae : agent `reviewman` avec sa méthode `reviewman-method`, `rb-compound harness check report|verdict` et écriture du verdict (`verdict write`), nouvelle étape de livraison du Boss en mode ATW. Voir [merge-review](merge-review/merge-review.story.md) et son [design](merge-review/merge-review.design.md).
- 2026-11-29 — branch-tidy (B10), commit a0e6ab0 : commits fixup, `rebase -i --autosquash`, contrôle d'arbre identique (`rb-compound harness check tree`), `tidy run|push` avec `push --force-with-lease` sur la branche de feature seulement, livraison explicite. Voir [branch-tidy](branch-tidy/branch-tidy.story.md) et son [design](branch-tidy/branch-tidy.design.md).
- 2026-11-29 — permission-guard (B10), commit db5c8be, validé par l'utilisateur : hook `PreToolUse` qui refuse le push direct sur une branche protégée, journal des refus (`PermissionDenied`), vérification en lecture seule des permissions. Story SUBMITTED, design IMPLEMENTED. AC-PERMISSIONGUARD-6 : le tableau a tourné sur macOS ; le passage sous Windows reste à Nicolas (D23). Voir [permission-guard](permission-guard/permission-guard.story.md) et son [design](permission-guard/permission-guard.design.md).

- 2026-11-29 — merge-gate (B11), commit 44528b4, validé par l'utilisateur : `rb-compound harness check gate` (CI, relecteur, boundaries, registre de décisions ; exit 0/1/2/5), port `CIReader` avec adaptateur GitHub sur `gh`, phase de livraison et liste d'arrêts de `boss-method` mises à jour. Story SUBMITTED, design IMPLEMENTED. Voir [merge-gate](merge-gate/merge-gate.story.md) et son [design](merge-gate/merge-gate.design.md).

- 2026-11-29 — forge-auto-merge (B12), commit 4d34987, validé par l'utilisateur : `rb-compound harness check forge`, `harness forge open-pr|auto-merge [--cancel]`, lecteur CI GitLab derrière `CIReader` (un `CIReader` nil de merge-gate désigne le lecteur de la forge détectée), phase de livraison et liste d'arrêts de `boss-method` mises à jour. Story SUBMITTED, design IMPLEMENTED. AC-FORGEAUTOMERGE-4 et -6, les sorties réelles de `gh`/`glab` et le rapport de mesure du classifieur restent à un rejeu réel (D45 de `decisions-and-questions.md`). B12 clôt les lots de l'épique. Voir [forge-auto-merge](forge-auto-merge/forge-auto-merge.story.md) et son [design](forge-auto-merge/forge-auto-merge.design.md).

## À faire

Ordre repris de l'épique racine. Les numéros de lots restent globaux : B9 à B12, jamais renumérotés, les stories les citent. Tous les lots de l'épique sont livrés, voir Fait.

* Hors batch
    - AC-PERMISSIONGUARD-6 sous Windows — à faire par Nicolas (D23) ; le tableau a déjà tourné sur macOS.
    - Rejeu réel de forge-auto-merge (D45) — à faire par Nicolas : livraison sur un dépôt GitHub aux réglages en place, AC-FORGEAUTOMERGE-4 et -6, mesure du classifieur avec et sans règle `allow` (rapport à écrire), passage GitLab 17.7+ au travail, sorties réelles de `gh`/`glab`.

## Décisions structurantes

- 2026-11-28 — L'épique `harness` (21 stories en 13 lots) est coupée en quatre épiques séquentielles, le long des lots existants : `harness` (B1 à B5), `harness-mechanics` (B6 à B8), `harness-delivery` (B9 à B12), `harness-tuning` (B13). Les numéros de lots restent globaux, car les stories les citent. `harness` reste la racine : plan, contraintes, décisions structurantes, questions ouvertes d'épique (décision de Nicolas).
- 2026-11-28 — Le Boss ne fusionne pas : il demande l'auto-merge, la forge fusionne quand ses règles sont satisfaites. La barrière côté forge est la seule qui ne dépend pas de l'agent (plan, action 9). Copiée de `harness`.
- 2026-11-28 — La fusion de l'épique dans develop est déléguée explicitement ; elle n'est donc pas un arrêt du motif 3. La release vers main reste à confirmer (OQ-HARNESS-6, dans `harness`). Copiée de `harness`.
- 2026-11-29 — Le retour arrière d'une épique fusionnée sort de l'épique : la story merge-rollback est retirée, son dossier supprimé. Le Boss ne prépare ni ne déclenche de revert (Gap-HARNESS-2 de `harness`, Nicolas, 2026-11-28 ; D2 de `decisions-and-questions.md`).
- 2026-11-29 — Le harnais est en Go : sous-commande `rb-compound harness …`, code dans `go/internal/harness`, non des scripts Node. Le modèle du relecteur est un palier (`high`), lu dans le `model:` du frontmatter de l'agent jusqu'à la livraison de `compound.yaml` (OQ-HARNESS-8 de `harness` ; D3 et D31 de `harness-mechanics` ; D3 de `decisions-and-questions.md`).
- 2026-11-28 — Celui qui a fait le travail ne décide pas seul qu'il est bon. Le relecteur juge les pièces brutes, jamais le récit de l'auteur (plan, action 8). Copiée de `harness`.

- 2026-11-29 — Le relecteur est l'agent `reviewman`, sa méthode est en skill (OQ-HARNESS-14 de `harness`). Le périmètre relu est la branche entière depuis le merge-base avec develop, sans option `--base` : l'auteur ne rétrécit jamais ce qui est relu. Le verdict est lié au sha de HEAD et écrit dans `.harness-verdict.json`, exclu de git ; `check verdict` lit ce fichier, sans argument d'épique. merge-gate lira ce verdict (D8, D9 de [merge-review.design.md](merge-review/merge-review.design.md)).
- 2026-11-29 — Une épique dont des fichiers ont été committés avant les rapports d'exécution, ou modifiés à la main, échoue à l'étage 1 (`Unreported`) : `epic/harness` n'est pas relue par `reviewman` et est fusionnée par l'humain.
- 2026-11-29 — Le Boss ouvre la pull request et demande l'auto-merge à la forge (GitHub sur `gh`, GitLab sur `glab`) ; les réglages de la forge sont vérifiés par `rb-compound harness check forge`. Le lecteur CI est un adaptateur de `CIReader` ; un `CIReader` nil dans merge-gate désigne le lecteur de la forge détectée. Le rejeu réel est laissé à Nicolas (D45 de `decisions-and-questions.md`, même logique que D41 de `harness-mechanics`).

## Hors scope

- La release vers main (OQ-HARNESS-6).
- Le retour arrière d'une épique déjà fusionnée : hors du Boss (Gap-HARNESS-2, décision du 2026-11-28 dans [harness.epic.md](../harness/harness.epic.md)).
- Un relecteur d'un autre fournisseur, tant que OQ-HARNESS-8 n'est pas arbitrée.
