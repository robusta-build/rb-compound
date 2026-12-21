---
feature: modes-presets
infix: MODESPRESETS
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : ATW et PMF deviennent deux préréglages du fichier d'état

## Story

En tant que Nicolas, je veux qu'ATW et PMF ne soient plus que deux préréglages écrits dans le fichier d'état, afin de changer de mode sans réécrire de consignes et de savoir où lire chaque réglage.

## Context & goal

`harness write --preset atw|pmf` écrit seul les réglages d'un mode dans `.harness-state.json`. Une reprise avec un autre préréglage réécrit les champs du préréglage, et un lancement PMF pose l'étiquette locale `pmf/<epic>/avant`. Le Boss et les hooks lisent ce seul fichier ; `skills/boss-method/SKILL.md` §pmf ne garde que ce qu'un préréglage ne peut pas dire.

## Delivered

### Requirements

- R-MODESPRESETS-01 : `write --preset atw` writes `presets ["atw"]`, `rloqAnswer` boss, `stopRight` stop-list, `workBranch` feature, `pullRequest` true, `review` full, `delivery.tidy` true; `--preset pmf` writes `presets ["atw","pmf"]` with the same autonomy settings and `workBranch` current, `pullRequest` false, `review` light, `delivery.tidy` false.
- R-MODESPRESETS-02 : a resume with another preset rewrites `presets`, `settings.*` and `delivery.tidy` only; `batch`, `delivery.merge`, `budgets`, `counters` and `attempts` are kept, and `write` prints `preset: <old> -> <new>`.
- R-MODESPRESETS-03 : a resume with the same preset rewrites no preset-owned field.
- R-MODESPRESETS-04 : `--epic` is required with `pmf` and refused with `atw`; an unknown preset is refused by the CLI and by `Launch`; each refusal writes nothing.
- R-MODESPRESETS-21 : a state that ends in PMF has the lightweight local tag `pmf/<epic>/avant`; `Launch` sets it on HEAD when absent and never moves an existing one.
- R-MODESPRESETS-22 : a detached HEAD, a HEAD without commit, an invalid tag name, or an existing tag outside the kept cases refuses the launch before any write: no state file change, no tag, no `info/exclude` line.
- R-MODESPRESETS-23 : a state write that fails after the tag was set deletes the tag this call created.
- R-MODESPRESETS-24 : `write` prints the one-line rollback for every state that ends in PMF, and the `warning:` line when it set the tag with uncommitted tracked changes.
- R-MODESPRESETS-25 : a state that ends in ATW never touches a tag; a switch back to ATW keeps the tag.
- R-MODESPRESETS-41 : the push guard keeps testing `pmf` in `presets`, the only place the code branches on a preset name; a missing state file leaves the hooks inactive.
- R-MODESPRESETS-42 : `boss-method` launches `write --preset atw` in a `boss atw` run and `write --preset pmf --epic <epic> --batch <Bn>` in a pmf run, before the run's first commit; `pmf on` and `pmf off` write nothing.
- R-MODESPRESETS-43 : each behaviour of `boss-method` listed under its setting reads that setting from `harness read`, never the mode name; §Phase 7 bis and §Delivery run in every run that wrote the file.
- R-MODESPRESETS-44 : §pmf keeps only Pick, the To do loop, the push of the current branch and the report, plus the rollback lines of the report; it loses "no file sets it".
- R-MODESPRESETS-45 : the stop list, green tests before each commit and the decision register hold in both presets: both write `stopRight` stop-list and `rloqAnswer` boss, and no setting reaches the checker or the register.

### Acceptance Criteria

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

## Decisions

- 2026-11-29 — le garde de push des hooks teste `pmf` dans `presets`, seul branchement du code sur un nom de préréglage. Réf : OQ-MODESPRESETS-5
- 2026-11-29 — l'étiquette est posée avant le fichier d'état et supprimée si l'écriture échoue. Réf : OQ-MODESPRESETS-3

## Documentation updates

- changed §pmf in `skills/boss-method/SKILL.md`
- changed la section des modes in `README.md` (puces pmf, garde de push)
- changed la commande `write`, les valeurs des préréglages et l'étiquette in `go/internal/harness/README.md`
- le README du package hook n'existe pas : la section Hook de `README.md` porte le garde de push

## Dependencies

- Dep 1: atw-state-file (B6), lifted.
- Dep 2: branch-tidy et merge-gate (B10, B11), lifted.
