---
feature: version-key
epic: agent-iteration-3
infix: VERSIONKEY
status: SUBMITTED
statusDate: '2026-12-12'
commit: '5a83486'
resolved: '2026-12-12'
---

# Story : la clé `rbc`, version de RB Compound en tête des documents YAML

## Story

En tant que Nicolas, je veux que tout document YAML écrit par RB Compound porte en tête une clé `rbc` avec la version qui l'a écrit, afin qu'un outil comme Rooftop sache lire un document ancien et le migrer, sans que le plugin vérifie quoi que ce soit.

## Contexte & objectif

Gap-BULKERYAML-3 a tranché: pas de clé `bulkFormat`, une clé `rbc` en minuscules en tête de tout document YAML, avec la version de RB Compound qui l'a écrit. Cette story généralise la règle au-delà du bulk: une seule clé, une seule source de version, le dernier tag git sans le `v` (`0.1.0-rc.3`), injecté à la construction par `cmd/build` dans l'exécutable. Le Go écrit la clé, jamais un agent; aucun lecteur ne la vérifie.

## Livré

### Requirements

- R-VERSIONKEY-01: `rbcversion.Current()` returns the version linked by `cmd/build`, `0.0.0-dev` when none; never an empty string.
- R-VERSIONKEY-02: `cmd/build build` reads the tag per §Technical Constraints, drops its leading `v` and injects it into the `cmd/rbc` executables; the launcher `rbc.exe` receives nothing.
- R-VERSIONKEY-03: without a reachable tag, `cmd/build build` injects nothing and succeeds; the executables report `0.0.0-dev`.
- R-VERSIONKEY-04: `cmd/build` reads the tag through a substitutable function, like `compileFunc`, so its tests run without tags.
- R-VERSIONKEY-21: `rbc version` prints `rbc <os>/<arch> <Current()> <sources prefix>`, the prefix cut at 12 characters as today.
- R-VERSIONKEY-41: `rbc` is the 13th known key, first in writing order, optional on `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` with any status, any one-line value valid; `check` reports no finding on it.
- R-VERSIONKEY-42: `Migrate` sets `rbc` to its `version` argument on each document it changes, replacing the previous value whatever it was, a value the tool does not understand included; a document it does not change keeps its block byte for byte, `rbc` included. The "conservée telle quelle" of AC-VERSIONKEY-5 covers the third-party keys, and `rbc` on every path that writes nothing: read, `check`, a `migrate` without effect.
- R-VERSIONKEY-43: a `rbc` line written by hand elsewhere in the block comes out first, once; a repeated `rbc` line follows the existing repeated-key repair (first value read, one line written).
- R-VERSIONKEY-44: `rbc frontmatter migrate` is the only Go writer of a Markdown frontmatter today; `bulker resolve` writes an `Answer:` line in the body and never touches the block (story §Decisions: the key is guaranteed on the bulk, `rbc.yaml` and the passes of `rbc frontmatter`).
- R-VERSIONKEY-61: every whole YAML file the Go writes opens with `rbcversion.Key: rbcversion.Current()`: the bulk YAML (story `bulker-yaml`) and the `rbc.yaml` written by `rbc config init` (story `project-config`).
- R-VERSIONKEY-62: a Go reader of a whole YAML file of RB Compound (`rbc config check`, the bulk reader) knows `rbc` as a top-level key, accepts any value and its absence, and never compares it.
- R-VERSIONKEY-63: no Go code writes a `bulkFormat` key; the audit journal lines carry `v: Current()` and no `rbc` key.

### Acceptance Criteria

- AC-VERSIONKEY-1 : Given un fichier YAML entier, ou le frontmatter d'un document Markdown créé ou réécrit, écrit par le Go de l'exécutable `rbc`, When il est écrit, Then sa première clé est `rbc`, en minuscules, avec la version de RB Compound qui l'écrit, au format `0.1.0-rc.3`.
- AC-VERSIONKEY-2 : Given `rbc version`, When la commande tourne sur un exécutable construit par `go run ./cmd/build build`, Then elle affiche `rbc <os>/<arch> <version> <hash des sources>`, la version étant celle de la clé `rbc`.
- AC-VERSIONKEY-3 : Given un projet qui mélange des documents sans clé `rbc` (les documents existants, jamais migrés) et des documents de versions différentes, When les agents et le harness les lisent, Then aucun ne refuse, ne corrige ni ne signale la version; `rbc config check` accepte un `rbc.yaml` sans la clé.
- AC-VERSIONKEY-4 : Given un document YAML déjà écrit, When RB Compound le réécrit, Then la clé `rbc` porte la version du réécrivant et le reste du document n'est pas modifié.
- AC-VERSIONKEY-5 : Given les cas limites, When ils sont rejoués, Then une clé `rbc` écrite à la main ailleurs qu'en tête passe en première position, une seule fois, sans autre changement; une valeur de clé que l'outil ne comprend pas est conservée telle quelle; un document réécrit par une version plus ancienne reçoit la version du réécrivant, sans garde contre le recul; un document créé par un agent n'a pas de clé tant que le Go ne l'a pas touché; le journal d'audit garde son champ `v` sans clé `rbc`; aucune clé `bulkFormat` n'est écrite.
- AC-VERSIONKEY-6 : Given un exécutable construit hors d'un tag git (clone sans tags compris), When il écrit un document, Then la version est `0.0.0-dev`, jamais une chaîne vide; construit après le tag `0.1.0-rc.3` avec des commits en plus, il écrit `0.1.0-rc.3`, sans suffixe.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  user = external 'Nicolas, Rooftop'
  go = module 'go (rbc)' {
    #modified
    description 'version-key'
  }
  user -> go 'CLI'
}
```

- CLI API of module `go` (`rbc version`) — modified

```
rbc version   exit 0   stdout: rbc <os>/<arch> <version de RB Compound> <préfixe de hash des sources>
```

Le package `go/internal/rbcversion` (`Current()`, `Key`, `Dev`) est nouveau; `frontmatter.Migrate(kind, text, version)` prend la version en paramètre.

Les documents YAML et les frontmatters Markdown écrits par le Go sont un format que d'autres programmes lisent: la clé `rbc` en première position en est le contrat.

## Décisions

- 2026-12-12 — `Keys()` renvoie 14 clés avec `rbc`, pas 13: le "13th" de R-VERSIONKEY-41 et le "13 clés" des Documentation updates comptent mal, il y avait déjà 13 clés avec `ticket`. Why: décision de tddman, constatée à l'implémentation.
- 2026-12-12 — Hors tag git la version est `0.0.0-dev`; après le dernier tag elle reste celle du tag, sans suffixe de commit; `rbc version` garde le préfixe de hash des sources après la version. Why: Réf : OQ-VERSIONKEY-2, OQ-VERSIONKEY-3, OQ-VERSIONKEY-4.
- 2026-12-12 — La clé n'est garantie que sur les documents que le Go écrit ou réécrit; un document créé par un agent n'en a pas tant que le Go ne l'a pas touché. Why: Réf : Gap-VERSIONKEY-1.

## Documentation updates

- changed la règle du fichier YAML et le schéma du frontmatter dans `skills/compound-routine/references/frontmatter.md` (14 clés, `rbc` en première position, aucun outil ne la vérifie)
- created le terme "version key" (clé `rbc`) dans `skills/compound-routine/references/ubiquitous-language.md`
- changed `README.md` §Versions: l'ordre d'une release, et `rbc config init` ouvre le modèle par `rbc` (Réf : Gap-VERSIONKEY-6)
- change `rbc version` dans `go/cmd/rbc/rbc.archi.md` — why: la commande affiche la version de RB Compound (docman n'écrit pas les fichiers archi)
- change `go/internal/frontmatter/frontmatter.archi.md` — why: 14 clés et la nouvelle signature de `Migrate`
- change `go/go.archi.md` — why: le nouveau package `internal/rbcversion` et la sortie de `rbc version`
