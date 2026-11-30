---
lastUpdate: '2026-11-30'
feature: remove-boundaries-gate
infix: REMOVEGATE
status: ACTIVE
reintegration: '2026-11-30'
---
# Story : Retirer la porte des boundaries et les modes d'epic

## Story

En tant que Nicolas, je veux que `harness check boundaries` et les lignes `Mode :` et `Path :` des epics disparaissent du plugin, afin de ne plus porter une porte prématurée : on n'a pas le niveau de maturité qu'elle demande.

## Contexte & objectif

La story boundaries-gate (commit 73e6dd5) a introduit la porte et la notation `Mode : read-only | modifiable-by-this-epic` ; fixman-budgets (commit b1d479d) y a accroché la boucle de correction. L'idée d'un arrêt par dépassement des boundaries reste bonne mais trop incertaine : elle reviendra plus tard, depuis `features/__future/boundaries-gate/` (déplacement déjà indexé, gardé tel quel).

On garde le chapitre `## Boundaries` des epics, stories et designs, et la notation des API du skill `boundaries`. Seuls partent la porte, les modes, `— unchanged` (qui n'existait que pour les blocs `read-only`) et les lignes `Path :`, que seule la porte lit.

Sans ligne `Mode :`, la boucle de correction tourne toujours en atw ; un bug est dans le périmètre de l'epic sauf quand sa correction exige de changer le code d'une autre epic. Le motif 5 d'arrêt reste, réduit à ce cas, jugé par le Boss sans référence à la porte ; la numérotation des sept motifs ne bouge pas.

## Ce qui part

- Go : `rbc harness check boundaries` (`go/internal/harness/boundaries.go`, `boundaries_epic.go`, `boundaries_test.go`, sa branche dans `go/cmd/rbc/harness.go` et `harness_test.go`) ; la raison `boundaries` de `harness check report` (`review.go`) et la ligne `boundaries:` de `harness check gate` (`gate.go`), avec leurs tests ; les en-têtes `Design:` qui pointent vers le design de boundaries-gate ;
- notation : `skills/boundaries/SKILL.md` (section « In an epic only… »), `agents/epicman.md`, `references/epicman/epic.template.md` ;
- Boss : `agents/boss.md` Phase 6 étapes 4 et 5, §Stop list motifs 5 et 7 ;
- boucle de correction : `skills/compound-routine/references/fix-loop.md` (condition d'entrée sur `Mode :`, périmètre par les blocs `modifiable-by-this-epic`, `check boundaries` après chaque tentative) ;
- livraison : `references/boss/delivery.md` (lignes `boundaries:`, conditions sur `Mode :`) ;
- recherche de l'epic : `resolveEpic`, `epicsNamed` et `relativeTo`, que `review.go` et `gate.go` appellent, passent de `boundaries.go` à un fichier `epic.go` avant sa suppression ;
- `harness-mechanics.epic.md` (simple tâche, sans AC propre) : la ligne « Les hooks lancent `node` sans shell… » devient l'exécutable Go (`hooks/hooks.json` → `rbc hook`) ; les deux `//TODO:` partent une fois traités ; la modification non commitée de Nicolas est gardée.

Hors périmètre : la ligne `Mode: atw` des prompts, le « read-only » de docman, d'archiman et des agents en lecture seule, `__done/`, `__future/`, les bulks, et les autres documents de features/ qui décrivent la porte ou les modes : ils ne sont pas réécrits, un problème de migration sera traité quand il se présentera.

## Acceptance Criteria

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

## Documentation updates

- change `README.md` (boucle de correction) — why : plus de périmètre `Mode :` déclaré
- change `go/internal/harness/README.md`, `harness.archi.md`, `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md` — why : `check boundaries` et les lignes `boundaries:` retirées

## Dependencies

- Dep 1 : drop-batches modifie aussi `agents/boss.md` (Phase 6, liste d'arrêt) et la boucle de correction ; les deux ne s'implémentent pas en parallèle.
- Dep 2 : submit-with-fix réécrit le motif 7, la Phase 6 étape 5 et l'échelle de `fix-loop.md` ; l'ordre est à fixer par l'epic.
- Dep 3 : agent-levels renomme des agents dans les mêmes fichiers (`agents/`, routine).
- Dep 4 : definition-of-done touche les agents et la livraison ; à séquencer avec cette story.
