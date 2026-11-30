---
lastUpdate: '2026-11-30'
feature: remove-boundaries-gate
infix: REMOVEGATE
status: SUBMITTED
statusDate: '2026-11-30'
commit: '96d29e2'
reintegration: '2026-11-30'
---
# Story : Retirer la porte des boundaries et les modes d'epic

## Story

En tant que Nicolas, je veux que `harness check boundaries` et les lignes `Mode :` et `Path :` des epics disparaissent du plugin, afin de ne plus porter une porte prématurée : on n'a pas le niveau de maturité qu'elle demande.

## Contexte & objectif

La porte `harness check boundaries` et les modes d'epic (story boundaries-gate) sont retirés ; l'idée reviendra depuis `features/__future/boundaries-gate/`. Le chapitre `## Boundaries` et la notation du skill `boundaries` restent. Sans ligne `Mode :`, la boucle de correction tourne toujours en atw ; le motif 5 d'arrêt se réduit à une correction qui exige de changer le code d'une autre epic.

## Livré

### Exigences

- R-REMOVEGATE-01: `harness check` routes no `boundaries` argument; `check boundaries` falls to the unknown-check error (exit 5), and `checkUsage` no longer names it.
- R-REMOVEGATE-02: `boundaries.go`, `boundaries_epic.go` and `boundaries_test.go` are deleted, with `CheckBoundaries`, `BoundariesInput`, `BoundaryFailure`, `BoundaryReason`, `BoundaryMode`, `EpicBoundary`, `ReadEpicBoundaries`, `epicCarriesMode` and the `checkBoundaries` method of `go/cmd/rbc/harness.go` and its tests.
- R-REMOVEGATE-03: a new file `go/internal/harness/epic.go` holds, with unchanged behaviour, the epic lookup (`resolveEpic`, `epicsNamed`, `relativeTo`), the git helpers still called elsewhere (`mergeBase` by review and tidy, `gitList` by review, `uniqueSorted` by tidy) and the errors `ErrNoEpic`, `ErrSeveralEpics`, `ErrNotEpic`, `ErrNoBase`. `resolveEpic` takes the directory and the `--epic` value instead of a `BoundariesInput`; `review.go`, `gate.go` and `forge.go` call it that way.
- R-REMOVEGATE-04: `CheckReport` loses `BoundariesFailed` and `boundariesFacts`; its other lines and their order do not change.
- R-REMOVEGATE-05: `CheckGate` loses `GateBoundaries` and the epic read that only served it; it evaluates `ci`, `reviewer`, `registry` in this order.
- R-REMOVEGATE-06: the shared test helpers and the lookup tests (`--epic` not an epic, several epics, no epic, off an epic branch, not a repository, no base, develop preferred to main) move to `epic_test.go`, driven through `resolveEpic` and `mergeBase`.
- R-REMOVEGATE-07: the `Design:` entries pointing at the boundaries-gate design leave `go/cmd/rbc/harness.go`, `go/cmd/rbc/main.go` and `go/internal/harness/stopmotive.go`; `stopmotive.go` and `harness.go` cite this design and its requirements instead.
- R-REMOVEGATE-08: `StopMotive` stays 1 to 7, `BrokenEpicBoundary` = 5; a state file or a decision register written before the removal reads unchanged.
- R-REMOVEGATE-21: `skills/boundaries/SKILL.md` loses its section "In an epic only…": no mode, no path, no `— unchanged`. The overview figure rule ("An epic always carries one") stays.
- R-REMOVEGATE-22: `agents/epicman.md` loses its paragraph on `Mode :`, `Path :`, `— unchanged` and `rbc harness check boundaries`; the Boundaries placeholder of `references/epicman/epic.template.md` loses its Mode / Path sentence and keeps the rest.
- R-REMOVEGATE-41: Phase 6 step 4 keeps only its last sentence, the story or design boundary change that boss decides alone; the step numbering does not move.
- R-REMOVEGATE-42: Phase 6 step 5: in atw, tests still red after the two retries enter the fix loop instead of stopping, with no condition on the epic; nothing in the report names a skipped gate.
- R-REMOVEGATE-43: motive 5 reads `5. Unplanned epic boundary that breaks — a fix that requires changing another epic's code, not one that only reads it`, without the delivery `boundaries:` clause.
- R-REMOVEGATE-44: the motive 7 rule drops both `Mode :` branches: in ATW, red tests and a failed review enter the fix loop and stop on motive 7 once its budget is exhausted; the nicolas rung, an agent BLOCKED, the design check still failing and a submit that stops remain motive 7.
- R-REMOVEGATE-61: `fix-loop.md` loses its On and Off rules: the loop runs in every ATW run.
- R-REMOVEGATE-62: entry: a bug is in scope unless its correction must change another epic's code, judged by the Boss; tests still red after the Phase 6 relaunches, any line of a failed `harness check report` and a gap line of a `fail` verdict are bugs in scope.
- R-REMOVEGATE-63: the `check boundaries` call after each attempt is deleted; the out-of-scope rule ends with "a correction that requires changing another epic's code is motive 5, never one more attempt".
- R-REMOVEGATE-81: `references/boss/delivery.md` step 1: every line of a failed `check report` is a review failure, one fix entry per line; no `boundaries:` line stops the run.
- R-REMOVEGATE-82: a review failure, `ci: failed` and `reviewer: fail` enter the fix loop with no `Mode :` condition; gate rule 1 loses `boundaries:` 5; the motive 7 paragraph loses its "epic without a `Mode :` line" branch.
- R-REMOVEGATE-101: in `features/harness-mechanics/harness-mechanics.epic.md`, the line "Les hooks lancent `node` sans shell…" says the hooks launch the Go executable `rbc hook` (`hooks/hooks.json`), without shell or dependency, on Windows, macOS and Linux; both `//TODO:` lines are deleted; nothing else in the file changes.
- R-REMOVEGATE-102: unchanged: `Mode: atw` on prompt line 1, the "read-only" of docman, archiman and the read-only agents, `__done/`, `__future/boundaries-gate/`, the bulks, and every features/ document other than `harness-mechanics.epic.md`.
- R-REMOVEGATE-121: the AC-REMOVEGATE-5 search reads the epic line formats, not the bare literals: `Mode :` or `Path :` at line start, `— unchanged` on a `###` head line, `modifiable-by-this-epic`, `check boundaries`. A Go identifier such as `byPath :=` is not a match.
- R-REMOVEGATE-122: the Go test fixtures that model a legacy epic for AC-REMOVEGATE-1 and AC-REMOVEGATE-6 keep their `Mode : read-only` and `Path :` lines written whole, and the search exempts them.

### Acceptance Criteria

- AC-REMOVEGATE-1 : Given l'exécutable `rbc`, When on lance `rbc harness check boundaries`, Then la sous-commande n'existe plus ; `harness check report` et `harness check gate` n'écrivent plus de ligne `boundaries:` et trouvent toujours l'epic de la branche, y compris une epic qui porte encore des lignes `Mode : read-only`, sans erreur.
- AC-REMOVEGATE-2 : Given une epic écrite ou mise à jour par epicman, When on lit sa section `## Boundaries`, Then ses blocs ont la forme de ceux d'une story : ni `Mode :`, ni `Path :`, ni `— unchanged`, et la figure d'ensemble reste.
- AC-REMOVEGATE-3 : Given un run du Boss sur une epic, When le code d'une story est terminé, Then aucune porte boundaries ne tourne et le rapport ne mentionne plus de porte sautée faute de ligne `Mode :`.
- AC-REMOVEGATE-4 : Given un run atw aux tests rouges après les relances, à la revue ou à la CI en échec, When le Boss choisit entre la boucle de correction et l'arrêt, Then la boucle de correction tourne toujours, sans condition sur une ligne `Mode :` ; elle s'arrête au motif 5 quand la correction exige de changer le code d'une autre epic, pas quand elle ne fait que le lire.
- AC-REMOVEGATE-5 : Given le plugin vivant, When on cherche `modifiable-by-this-epic`, `Mode : read-only`, `Path :`, `— unchanged`, `check boundaries` ou une condition sur une ligne `Mode :` dans `agents/`, `skills/`, `references/`, `go/`, `README.md` et les fichiers archi, Then rien ne reste, et `go run ./cmd/build check` est vert.
- AC-REMOVEGATE-6 : Given les cas limites, When ils sont rejoués, Then une epic qui porte encore des lignes `Mode :` ou `Path :` se lit sans erreur, ces lignes étant de la prose ; un run commencé avant le retrait reprend sans erreur avec son registre de décisions, la numérotation des motifs ne bougeant pas ; `Mode: atw` et le « read-only » des agents sont inchangés ; `__done/`, `__future/boundaries-gate/`, les bulks et les documents de features/ hors `harness-mechanics.epic.md` ne bougent pas.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ CLI
      └───────────────→ package `harness` in module `go`  [modified]
```

### CLI API of package `harness` in module `go` — modified

```
rbc harness check boundaries [--epic <path>] [--base <ref>]   // removed, with its tests
rbc harness check report [--epic <path>]   // no `boundaries:` line, epic lookup kept
rbc harness check gate                     // evaluates ci, reviewer, registry; no `boundaries:` line
```

### library API of package `skills` — modified

`skills/boundaries/SKILL.md` : plus de mode, de chemin ni de `— unchanged` ; `fix-loop.md` : entrée toujours ouverte en atw, périmètre borné au code de l'epic.

### library API of package `agents` — modified

```ts
// boss Phase 6 steps 4-5, Stop list motives 5 and 7: no `Mode :` condition, no boundaries gate
// epicman: epic Boundaries blocks without `Mode :` nor `Path :`
```

## Décisions

- 2026-11-30 — Les fonctions de recherche d'epic (`resolveEpic`, `epicsNamed`, `relativeTo`) vivent dans `go/internal/harness/epic.go`. Pourquoi : `review.go`, `gate.go` et `forge.go` les appellent encore après la suppression de `boundaries.go`.

## Documentation updates

- changé `README.md` (boucle de correction) : plus de périmètre `Mode :` déclaré
- changé `go/internal/harness/README.md`, `harness.archi.md`, `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md` : `check boundaries` et les lignes `boundaries:` retirées

## Dependencies

- Dep 1 : drop-batches modifie aussi `agents/boss.md` (Phase 6, liste d'arrêt) et la boucle de correction ; les deux ne s'implémentent pas en parallèle.
- Dep 2 : submit-with-fix réécrit le motif 7, la Phase 6 étape 5 et l'échelle de `fix-loop.md` ; l'ordre est à fixer par l'epic.
- Dep 3 : agent-levels renomme des agents dans les mêmes fichiers (`agents/`, routine).
- Dep 4 : definition-of-done touche les agents et la livraison ; à séquencer avec cette story.
