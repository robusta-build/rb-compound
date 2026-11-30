---
lastUpdate: '2026-11-29'
feature: boundaries-gate
infix: BOUNDARIESGATE
status: SUBMITTED
statusDate: '2026-11-29'
commit: '60cb16a'
---
# Story : Porte des boundaries d'épique

## Story

En tant que Nicolas, je veux que le diff d'une épique soit comparé mécaniquement aux boundaries que l'épique déclare, afin qu'un agent ne « répare » jamais en modifiant l'autre côté d'un contrat sans que le Boss s'arrête.

## Context & goal

Action 7 du plan, batch B8 de l'épique `harness-mechanics`. Le mode de chaque boundary d'épique est une donnée lisible, et `rb-compound harness check boundaries` compare le diff de la branche à ces modes ; un échec devient l'arrêt motif 5 du Boss, sans son jugement.

## Delivered

### Requirements

- R-BOUNDARIESGATE-01 : the gate reads only the `###` blocks of the epic's `## Boundaries` section; story and design boundaries are never read.
- R-BOUNDARIESGATE-02 : each block carries one mode from `Mode : <value>` (`Mode:` accepted, backticks dropped); absent, unknown or two different values in one block each give their failure line.
- R-BOUNDARIESGATE-03 : a block of kind `module` or `app` resolves its name in `roadmap.yaml`; every other kind needs a valid `Path` line, repository-relative, folder or file.
- R-BOUNDARIESGATE-04 : two blocks giving one module id, or one cleaned path, different modes fail with `has conflicting modes`; an epic with no block fails with `has no boundary`.
- R-BOUNDARIESGATE-21 : `roadmap.yaml` at the git top-level is read with `go.yaml.in/yaml/v3`, keys `id` and `path` of `modules` only; absent → `roadmap.yaml missing`, unparsable or without `modules` → `roadmap.yaml unreadable`.
- R-BOUNDARIESGATE-22 : a module-zoom name absent from the working-tree `roadmap.yaml` fails with `unknown in roadmap.yaml`.
- R-BOUNDARIESGATE-23 : the modules are those of the working-tree `roadmap.yaml` plus those of the merge-base's; a file belongs to the longest module path containing it, none means it does not count.
- R-BOUNDARIESGATE-24 : a build manifest added by the diff outside every module path, root excluded, fails with `is a new module absent from roadmap.yaml`.
- R-BOUNDARIESGATE-41 : the touched files are the committed, staged, unstaged and untracked (not ignored) changes from the merge-base, a rename counting both paths.
- R-BOUNDARIESGATE-42 : within a module holding a path-zoom boundary, a file is covered by the longest such path only; otherwise by the module-zoom block.
- R-BOUNDARIESGATE-43 : a file covered by a `read-only` boundary fails with `read-only touched`; a module file covered by no boundary fails with `touched, declared by no boundary`; one line per module or path, its files listed.
- R-BOUNDARIESGATE-44 : the diff facts are computed only when no data fact failed.
- R-BOUNDARIESGATE-61 : `rb-compound harness check boundaries [--epic <path>] [--base <ref>]` exits 0 with an empty stdout when no fact fails, 1 with the sorted failure lines otherwise.
- R-BOUNDARIESGATE-62 : exit 5 with one stderr line and an empty stdout for every invalid use listed in the CLI block, the epic of the branch absent or ambiguous included.
- R-BOUNDARIESGATE-63 : `--base` defaults to `develop`, else `main`; the diff always starts at the merge-base of HEAD with the ref.
- R-BOUNDARIESGATE-64 : the gate writes nothing and keeps nothing between calls; `check reintegration` and the other subcommands keep their codes.
- R-BOUNDARIESGATE-81 : the Boss runs `harness check boundaries --epic <epic path>` after each story's code and before its commit, only when the epic's `## Boundaries` section carries at least one `Mode :` line, read as the gate reads it; otherwise it skips the gate and its report says so. Exit 0 continues; exit 5 is its own invalid call, fixed in the call.
- R-BOUNDARIESGATE-82 : on exit 1 with a state file, the Boss runs `harness stop --motive 5 --detail "<stdout as printed>"` and ends its turn; without a state file it writes no stop and its report carries the lines. It never judges a failure line.
- R-BOUNDARIESGATE-83 : a story or design boundary that changes while the epic's hold is decided by the Boss alone: one register line with its cost, the design file updated through `rb-compound:designman update`, no question.
- R-BOUNDARIESGATE-84 : `skills/boundaries` and `skills/epicman-method` state the `Mode` and `Path` lines and the `— unchanged` suffix of the notation block above.

### Acceptance Criteria

- AC-BOUNDARIESGATE-1 : Given une épique dont les boundaries portent chacune un mode, When le diff de la branche ne touche que des modules `modifiable-by-this-epic` ou des fichiers hors de tout module (features/, skills/, docs), Then `rb-compound harness check boundaries` sort en 0 sans sortie
- AC-BOUNDARIESGATE-2 : Given un diff, commité ou non, qui modifie, supprime ou ajoute un fichier d'un module `read-only`, When la porte tourne, Then elle sort en 1 et nomme sur une ligne le module et ses fichiers touchés
- AC-BOUNDARIESGATE-3 : Given un diff qui touche un fichier d'un module de `roadmap.yaml` couvert par aucune boundary de l'épique (module non déclaré, ou hors des packages déclarés), When la porte tourne, Then elle sort en 1 sans que le Boss ait à en juger
- AC-BOUNDARIESGATE-4 : Given une boundary de design file ou de story qui change alors que celles de l'épique tiennent, When le Boss la rencontre, Then il la tranche, la consigne au registre de décisions avec son coût et met à jour le design file, sans question
- AC-BOUNDARIESGATE-5 : Given une boundary d'épique sans mode ou avec un mode inconnu, une boundary package sans `Path`, un module absent de `roadmap.yaml`, un `roadmap.yaml` absent, une épique sans boundary, ou deux modes contradictoires sur un même module, When la porte tourne, Then elle échoue en nommant la donnée manquante ou en conflit, jamais un passage par défaut
- AC-BOUNDARIESGATE-6 : Given les cas limites, When ils sont rejoués, Then un fichier hors de tout module ne compte pas ; un module à la fois déclaré et touché par une seule ligne de test compte comme touché ; un module renommé ou déplacé dans le diff est résolu par son ancien et son nouveau chemin ; deux chemins imbriqués donnent le fichier au plus profond ; un module créé dans le diff, absent de `roadmap.yaml`, fait échouer la porte
- AC-BOUNDARIESGATE-7 : Given un échec de la porte, When le Boss s'arrête, Then il écrit le motif 5 avec les lignes de la porte telles quelles ; sans fichier d'état il n'écrit aucun arrêt et rapporte l'échec ; après correction, la porte repart de zéro, sans mémoire de l'échec

## Boundaries

Zoom : les packages du module `rb-compound`. Livré : commande `harness check boundaries` et `CheckBoundaries` du package `go/internal/harness` ; les noms exacts sont dans le design file.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  ──CLI──→  command `harness` [modified: boundaries-gate]
  [modified: boundaries-gate]    package `go/internal/harness`
                                     │ reads
                                     ↓
                            `roadmap.yaml`, epic boundaries

  Prose only, no arrow: skills `boundaries`, `epicman-method`
```

### CLI API of command `harness` — modified

Client code: `boss-method` (le Boss lance la porte, sans hook), `merge-gate` plus tard.

```
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
    exit 0 pass, no stdout
    exit 1 failed check; stdout: one line per failed check, sorted by module then file
        <module> read-only touched: <files>
        <module> touched, declared by no boundary
        <boundary> has no mode
        <boundary> has an unknown mode: <value>
        <boundary> has no path
        <module> has conflicting modes
        <module> unknown in roadmap.yaml
        roadmap.yaml missing
    exit 5 invalid use (no epic or several for the branch); stderr: one line
```

Les autres sous-commandes et leurs codes de sortie ne changent pas.

### library API of skill `boundaries` — modified

Chaque boundary d'épique porte un mode.

```ts
type Mode = "read-only" | "modifiable-by-this-epic"
type EpicBoundary = { module: string; mode: Mode; path?: string }  // path: package zoom
```

Le suffixe de titre `— unchanged` s'ajoute à `— new | modified`, pour un bloc `read-only` seulement.

## Decisions

- 2026-11-29 — Implémentation validée par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 60cb16a. Why: porte livrée en Go dans `internal/harness`, vérifications vertes.

## Documentation updates

- changed la notation `Mode :`, `Path :` et le suffixe `— unchanged` dans `skills/boundaries/SKILL.md` (livré au commit 60cb16a)
- changed la rédaction des boundaries d'épique dans `skills/epicman-method/SKILL.md`
- changed le chemin ATW de `skills/boss-method/SKILL.md`
- changed `go/internal/harness/README.md` : commande `check boundaries`, codes de sortie 0, 1 et 5
- not changed `skills/boss-method/references/roadmap.md` : le champ `path` y est déjà défini et c'est lui que la porte lit

## Dependencies

- Dep 1: atw-stop-hook (B7), sur le fichier d'état et `harness stop --motive 5` que la porte alimente
- Dep 2: atw-state-file (B6), package `go/internal/harness` et son schéma
- Dep 3: merge-review et merge-gate (B9, B11) appellent la porte ; ils attendent cette story, non l'inverse
