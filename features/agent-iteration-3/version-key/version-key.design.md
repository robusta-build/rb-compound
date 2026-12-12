---
feature: version-key
infix: VERSIONKEY
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '5a83486'
sources: '[story](./version-key.story.md), [brainstorm](./version-key.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: the `rbc` key, version of RB Compound at the head of the YAML documents

Status note: validated by boss atw

## Goal

A new package `internal/rbcversion` holds the version of RB Compound of the executable, injected by `cmd/build` from the last git tag. `rbc version` prints it, and every Go writer of a YAML document (whole file or Markdown frontmatter) writes it as the first key, `rbc`. No reader checks it. Why: [story](./version-key.story.md).

## Boundaries

Zoom: the packages of module `go`. `cmd/build` has no arrow: it sets the version at link time, without a code call.

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  user = external 'Nicolas, Rooftop'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  cmdBuild = package 'cmd/build' {
    #modified
  }
  frontmattercmd = package 'internal/frontmattercmd' {
    #modified
  }
  frontmatter = package 'internal/frontmatter' {
    #modified
  }
  rbcversion = package 'internal/rbcversion' {
    #new
  }
  user -> cmdRbc 'CLI'
  cmdRbc -> frontmattercmd 'library'
  cmdRbc -> rbcversion 'library'
  frontmattercmd -> frontmatter 'library'
  frontmattercmd -> rbcversion 'library'
}
```

- CLI API of package `cmd/rbc` — modified

```
rbc version   exit 0   stdout: rbc <os>/<arch> <version> <first 12 characters of the sources hash>
              example: rbc darwin/arm64 0.1.0-rc.3 3f9a0c1d2e4b
              outside cmd/build: rbc darwin/arm64 0.0.0-dev dev
```

`rbc frontmatter migrate|check`: invocation, exit codes and stdout unchanged; a document `migrate` writes carries `rbc`, `check` never reports it.

- library API of package `internal/rbcversion` in module `go` — new

Types:

```ts
type Version = string; // semver without the v of the tag: "0.1.0-rc.3"; "0.0.0-dev" outside a tag
const Key = "rbc";       // name of the key, lowercase
const Dev = "0.0.0-dev";
```

Interfaces:

```ts
interface RbcVersion {
  /** the version cmd/build linked in; Dev when none; never empty, constant for the executable, no I/O */
  Current(): Version;
}
```

Link-time contract with `cmd/build`: `-X github.com/robusta-build/rb-compound/go/internal/rbcversion.version=<Version>`, beside the existing `-X main.sources=`. The package imports nothing of the module.

Client code, in package `internal/frontmattercmd`:

```ts
import { Current } from 'internal/rbcversion';
import { Migrate } from 'internal/frontmatter';

const m = Migrate(d.kind, text, Current());
if (m.Changed) planned.push({ file: d.path, text: m.Text });
```

Later client code, owned by other stories: the bulk YAML writer of `internal/bulker` (story `bulker-yaml`), `rbc config init` (story `project-config`), the `v` field of the audit journal (story `audit-journal`).

- library API of package `internal/frontmatter` in module `go` — modified

```ts
type DocKind, Migration, Version; // unchanged; Version of rbcversion, passed as a string

interface Frontmatter {
  /** was Migrate(kind, text); on a document it changes, sets rbc to version; an unchanged document is returned as read */
  Migrate(kind: DocKind, text: string, version: Version): Migration;
  /** 13 keys, "rbc" first */
  Keys(): string[];
  /** "rbc": Optional for the five kinds, whatever the status */
  KeyPresence(kind: DocKind, key: string, status: string): Presence;
  /** "rbc": ok for any one-line value */
  Validate(kind: DocKind, key: string, value: string): [Reason, boolean];
}
```

Errors: unchanged, `*LineError` only. Guarantees: `Stringify` writes `rbc` once, first line of the block; the package still imports nothing of the module, the version comes in as a parameter.

Format contract read by other programs (Rooftop, Skyscraper): a YAML document the Go writes, whole file or Markdown frontmatter, opens with `rbc: <Version>`, plain scalar. A reader of RB Compound accepts the key with any value, and its absence.

## Technical Constraints

- Go 1.23. `-X` sets only a package-level `string` variable with a constant initializer or none: `var version = Dev` works, a variable set by a function call is silently ignored.
- `cmd/build` compiles with `-trimpath -buildvcs=false`: `runtime/debug.ReadBuildInfo` carries no VCS data, the tag comes only from `git` at build time. The shipped executable never calls `git`.
- `git describe --tags --abbrev=0 --match 'v[0-9]*'` in the repository root: the last tag reachable from HEAD, commits after it ignored. It fails without a reachable tag (repository without tags, shallow clone).
- `go/bin/fingerprint.txt` stays as is: the version is not a line of the record, `check` does not see it. Same sources and same tag give the same bytes.
- The committed executables carry the tag reachable when they were built. Release order, in README §Releases: tag the release commit locally, run `go run ./cmd/build build`, commit `go/bin`, move the local tag onto that commit, then push the tag. `cmd/build` does not change for it.
- `0.1.0-rc.3` and `0.0.0-dev` are strings for YAML 1.1 and 1.2 parsers as plain scalars: `rbc` is not added to the always-quoted keys.

## Requirements

Version source:

- R-VERSIONKEY-01: `rbcversion.Current()` returns the version linked by `cmd/build`, `0.0.0-dev` when none; never an empty string.
- R-VERSIONKEY-02: `cmd/build build` reads the tag per §Technical Constraints, drops its leading `v` and injects it into the `cmd/rbc` executables; the launcher `rbc.exe` receives nothing.
- R-VERSIONKEY-03: without a reachable tag, `cmd/build build` injects nothing and succeeds; the executables report `0.0.0-dev`.
- R-VERSIONKEY-04: `cmd/build` reads the tag through a substitutable function, like `compileFunc`, so its tests run without tags.

Command:

- R-VERSIONKEY-21: `rbc version` prints `rbc <os>/<arch> <Current()> <sources prefix>`, the prefix cut at 12 characters as today.

Markdown frontmatter:

- R-VERSIONKEY-41: `rbc` is the 13th known key, first in writing order, optional on `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` with any status, any one-line value valid; `check` reports no finding on it.
- R-VERSIONKEY-42: `Migrate` sets `rbc` to its `version` argument on each document it changes, replacing the previous value whatever it was, a value the tool does not understand included; a document it does not change keeps its block byte for byte, `rbc` included. The "conservée telle quelle" of AC-VERSIONKEY-5 covers the third-party keys, and `rbc` on every path that writes nothing: read, `check`, a `migrate` without effect.
- R-VERSIONKEY-43: a `rbc` line written by hand elsewhere in the block comes out first, once; a repeated `rbc` line follows the existing repeated-key repair (first value read, one line written).
- R-VERSIONKEY-44: `rbc frontmatter migrate` is the only Go writer of a Markdown frontmatter today; `bulker resolve` writes an `Answer:` line in the body and never touches the block (story §Decisions: the key is guaranteed on the bulk, `rbc.yaml` and the passes of `rbc frontmatter`).

Whole YAML files:

- R-VERSIONKEY-61: every whole YAML file the Go writes opens with `rbcversion.Key: rbcversion.Current()`: the bulk YAML (story `bulker-yaml`) and the `rbc.yaml` written by `rbc config init` (story `project-config`).
- R-VERSIONKEY-62: a Go reader of a whole YAML file of RB Compound (`rbc config check`, the bulk reader) knows `rbc` as a top-level key, accepts any value and its absence, and never compares it.
- R-VERSIONKEY-63: no Go code writes a `bulkFormat` key; the audit journal lines carry `v: Current()` and no `rbc` key.

## Acceptance Criteria

- AC-VERSIONKEY-1 : Given un fichier YAML entier, ou le frontmatter d'un document Markdown créé ou réécrit, écrit par le Go de l'exécutable `rbc`, When il est écrit, Then sa première clé est `rbc`, en minuscules, avec la version de RB Compound qui l'écrit, au format `0.1.0-rc.3`.
- AC-VERSIONKEY-2 : Given `rbc version`, When la commande tourne sur un exécutable construit par `go run ./cmd/build build`, Then elle affiche `rbc <os>/<arch> <version> <hash des sources>`, la version étant celle de la clé `rbc`.
- AC-VERSIONKEY-3 : Given un projet qui mélange des documents sans clé `rbc` (les documents existants, jamais migrés) et des documents de versions différentes, When les agents et le harness les lisent, Then aucun ne refuse, ne corrige ni ne signale la version; `rbc config check` accepte un `rbc.yaml` sans la clé.
- AC-VERSIONKEY-4 : Given un document YAML déjà écrit, When RB Compound le réécrit, Then la clé `rbc` porte la version du réécrivant et le reste du document n'est pas modifié.
- AC-VERSIONKEY-5 : Given les cas limites, When ils sont rejoués, Then une clé `rbc` écrite à la main ailleurs qu'en tête passe en première position, une seule fois, sans autre changement; une valeur de clé que l'outil ne comprend pas est conservée telle quelle; un document réécrit par une version plus ancienne reçoit la version du réécrivant, sans garde contre le recul; un document créé par un agent n'a pas de clé tant que le Go ne l'a pas touché; le journal d'audit garde son champ `v` sans clé `rbc`; aucune clé `bulkFormat` n'est écrite.
- AC-VERSIONKEY-6 : Given un exécutable construit hors d'un tag git (clone sans tags compris), When il écrit un document, Then la version est `0.0.0-dev`, jamais une chaîne vide; construit après le tag `0.1.0-rc.3` avec des commits en plus, il écrit `0.1.0-rc.3`, sans suffixe.

Edge cases to test:

- A hand-written `rbc` in the middle of a block: after `migrate`, first line of the block, once, the other keys in their usual order.
- A document stamped `0.2.0` rewritten by an executable at `0.1.0-rc.3`: it receives `0.1.0-rc.3`.
- A document with `rbc: banana` and header markers: `migrate` writes the version of the executable; `check` on it reports nothing about `rbc`.
- A document with an older `rbc` and no header marker: `migrate` leaves it byte for byte.
- A project mixing documents without the key, with `0.1.0-rc.1` and with `0.1.0-rc.3`: `check` reports no `rbc` finding, exit unchanged.
- A document created by an agent and never migrated: no `rbc` key.
- `cmd/build` in a repository without tags: build succeeds, `rbc version` prints `0.0.0-dev`; two commits after `v0.1.0-rc.3`: prints `0.1.0-rc.3`.
- A third-party key (`project`, `module`, `lastUpdate`) beside `rbc`: kept byte for byte.

## Dependencies

- Depends on: none; the frontmatter and `rbc version` parts are implementable now.
- Blocks: story `bulker-yaml` (writes `rbc` from `rbcversion`; its `0.1` default with a warning for a source without `rbc` conflicts with AC-VERSIONKEY-3, which stands: bulker-yaml is not updated in this epic and reconciles at its own design, in the frontmatter epic), story `project-config` (`rbc config init` writes `rbc` first, `rbc config check` accepts it per R-VERSIONKEY-62), story `audit-journal` (`v` from `rbcversion.Current()`). Whichever of these stories lands after this one applies R-VERSIONKEY-61 to 63 in its own code; landing before, this story brings them in.
