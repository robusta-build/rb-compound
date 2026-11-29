---
lastUpdate: '2026-11-29'
feature: modes-presets
infix: MODESPRESETS
status: ACTIVE
---
# Story : ATW et PMF deviennent deux préréglages du fichier d'état


## Story

En tant que Nicolas, je veux qu'ATW et PMF ne soient plus que deux préréglages écrits dans le fichier d'état, afin de changer de mode sans réécrire de consignes et de savoir où lire chaque réglage.

## Context & goal

Aujourd'hui ATW est un paragraphe et PMF une section entière de `skills/boss-method/SKILL.md` : chaque mode porte ses propres consignes, et les sous-agents et les hooks ne les voient pas. Le harnais Go (`harness write --preset atw|pmf`, `go/internal/harness/README.md`) écrit déjà `presets`, `settings` (`rloqAnswer`, `stopRight`, `workBranch`, `pullRequest`, `review`) et `delivery` dans `.harness-state.json`. Reste à faire ce qui suit.

- Valeurs : ATW règle l'autonomie (`rloqAnswer` boss, `stopRight` stop-list) ; PMF cumule ATW et règle la livraison (`workBranch` current, `pullRequest` false, `review` light, `delivery.tidy` false). `boss pmf` écrit `presets: ["atw","pmf"]`. Réf : OQ-HARNESS-4
- Écriture : `pmf on` et `pmf off` restent des mots de session qui n'écrivent rien. Un run du Boss sous PMF écrit `harness write --preset pmf --epic <epic> --batch <Bn>` avant son premier commit, un run `boss atw` écrit `--preset atw` ; `epic` est obligatoire avec pmf. Réf : Gap-MODESPRESETS-1
- Changement de préréglage sur un lot en cours, dans les deux sens : `presets`, `settings.*` et `delivery.tidy` sont réécrits ; compteurs, tentatives, budgets et `delivery.merge` restent. Même préréglage : rien n'est réécrit, une retouche à la main survit. Réf : OQ-MODESPRESETS-2
- PMF garde les tests verts et le registre de décisions ; il retire la revue adversariale et la porte de merge.
- PMF reste possible sur develop, sans contrôle de Compound : une branche protégée fait échouer le push et l'erreur remonte. Réf : OQ-HARNESS-5
- Étiquette Git locale `pmf/<epic>/avant`, jamais poussée, posée par `write` sur le HEAD courant avant le premier commit PMF, dans la même opération que l'écriture du fichier : un refus n'écrit rien. Sur une épique déjà lancée sous ATW, elle est posée au HEAD du passage, et le retour arrière n'annule que la partie PMF. Réf : OQ-MODESPRESETS-3, OQ-MODESPRESETS-4
- Lecture : le Boss et les hooks lisent ce seul fichier ; le Boss écrit `Mode: atw` dans le prompt de chaque sous-agent d'après `settings.rloqAnswer`, aucun sous-agent n'ouvre `.harness-state.json` ; `skills/boss-method/SKILL.md` §pmf se réduit à ce que le préréglage ne peut pas dire (choix de l'épique, boucle du To do, push de la branche courante, rapport) et perd la phrase « aucun fichier ne l'active ». Le garde de push des hooks teste le nom `pmf` dans `presets` : c'est le seul endroit où le code se branche sur un nom de préréglage, documenté, sans nouveau champ. Réf : OQ-MODESPRESETS-5, Gap-MODESPRESETS-2

Ce qui ne change dans aucun mode : les arrêts sur l'irréversible et la sécurité, les tests verts avant chaque commit, le registre de décisions.

## Acceptance Criteria

- AC-MODESPRESETS-1 : Given une épique prête, When Nicolas lance `boss atw <batch>` puis, dans un autre worktree, `boss pmf`, Then ATW écrit les réglages d'autonomie et `presets` vaut `["atw"]`, PMF écrit ceux d'ATW plus ceux de livraison (dont `delivery.tidy` false) et `presets` vaut `["atw","pmf"]`, rien d'autre
- AC-MODESPRESETS-2 : Given un fichier d'état en PMF, When le Boss déroule l'épique, Then les commits vont sur la branche courante, aucune pull request ni porte de merge, aucun rangement des commits, une revue légère, tests verts et registre maintenus, chaque comportement tenant au réglage qui le commande et à aucune consigne propre au mode
- AC-MODESPRESETS-3 : Given une épique en cours sous ATW avec des tentatives consommées, When Nicolas passe à PMF puis revient à ATW sur le même lot, Then à chaque passage seuls `presets`, `settings` et `delivery.tidy` changent, `pmf` entre puis sort de `presets`, compteurs, tentatives, budgets et `delivery.merge` sont conservés, aucun fichier du plugin n'est modifié, l'étiquette reste et le garde de push se referme au retour
- AC-MODESPRESETS-4 : Given un lancement en PMF, When l'épique démarre, Then l'étiquette `pmf/<epic>/avant` est posée sur le HEAD courant avant le premier commit, `write` affiche la commande de retour arrière en une ligne, valable pour la branche locale seulement, et le rapport dit que des commits déjà poussés demandent un push forcé de Nicolas (le Boss ne force jamais)
- AC-MODESPRESETS-6 : Given n'importe quel préréglage, When une épique se déroule, Then les arrêts sur l'irréversible et la sécurité tiennent, aucun commit ne part avec des tests rouges et chaque ruling est au registre de décisions
- AC-MODESPRESETS-7 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : lancement refusé ; étiquette déjà existante sur un nouveau lancement : refus nommant l'étiquette, sans l'écraser ni écrire ; reprise d'un run PMF interrompu sur le même lot : le run reprend, l'étiquette reste en place, aucun refus ; deuxième worktree PMF sur la même épique : refusé par l'étiquette ; worktree sale : l'étiquette est posée sur le dernier commit et le rapport avertit que les changements non commités sont hors du retour arrière ; fichier d'état absent : valeurs normales et hooks inactifs ; préréglage inconnu : refus sans écriture ; develop protégée : le push échoue et l'erreur remonte, Compound ne refuse pas avant
- AC-MODESPRESETS-8 : Given un fichier d'état en PMF puis un en ATW, When un hook voit un push de la branche courante, Then il le laisse passer en PMF et le bloque en ATW, d'après la présence de `pmf` dans `presets`

## Boundaries

Zoom : les packages du module `rb-compound`.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method`  [modified: modes-presets]
      │ CLI
      ↓
  package `harness`      [modified: modes-presets]   (go/internal/harness)
```

### CLI API of package `harness` — modified

Client code: `boss-method` (le Boss lance les commandes).

```
rb-compound harness write --preset atw|pmf --batch <Bn> [--epic <epic>] [--reset] [--deliver <branch>]
    new: --epic, required with pmf, names the tag pmf/<epic>/avant
    exit 0, prints fresh | resumed | reset | replaced; writes the settings of the preset
    (a resume with another preset rewrites the preset-owned fields only);
    pmf writes presets ["atw","pmf"], sets the local tag on HEAD before the first
    commit (skipped on a resume whose tag exists) and prints the one-line rollback
    exit 1, stderr: one line `rb-compound harness: <reason>` (detached HEAD, existing
    tag named, unknown preset); nothing is written
```

### library API of skill `boss-method` — modified

Le Boss lit les réglages du fichier d'état à chaque étape et les transmet aux sous-agents par la ligne `Mode: atw` de leur prompt ; `§pmf` ne décrit plus que le préréglage.

```ts
type Preset = "atw" | "pmf"   // PMF implies ATW
```

## Documentation updates

- change §pmf in `skills/boss-method/SKILL.md` — why: réduit à un préréglage lu dans le fichier d'état
- change la section des modes in `README.md` — why: ATW règle l'autonomie, PMF cumule ATW et règle la livraison
- change la section State file et la commande `write` in `go/internal/harness/README.md` — why: valeurs de chaque préréglage, `--epic`, bascule de préréglage, étiquette `pmf/<epic>/avant`, refus
- change le README du package hook — why: le garde de push teste `pmf` dans `presets`, seul branchement sur un nom de préréglage

## Dependencies

- Dep 1: atw-state-file (B6), livré : le fichier d'état, son schéma, `--preset`, `presets`, `settings` et `delivery`.
- Dep 2: branch-tidy et merge-gate (B10, B11), dont PMF désactive le rangement et la porte ; le lot B13 suit B12.
- Dep 3: aucune ; le cumul `boss pmf` = ATW + livraison est décidé (OQ-HARNESS-4, D5 de harness-mechanics).
- Dep 4: aucune ; PMF sur develop n'est pas refusé par Compound (OQ-HARNESS-5).
