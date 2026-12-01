---
lastUpdate: '2026-11-29'
feature: boundaries-gate
infix: BOUNDARIESGATE
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '60cb16a'
sources: '[story](./boundaries-gate.story.md), [brainstorm](./boundaries-gate.brainstorm.md), [epic](../harness-mechanics.epic.md), [reintegration-check design](../reintegration-check/reintegration-check.design.md), [decision log](../decisions-and-questions.md), [roadmap](../../../skills/boss-method/references/roadmap.md)'
---
# Design: the boundaries gate

Status note: validated by boss atw

## Goal

`rb-compound harness check boundaries` compares the files the branch changed with the boundaries the epic declares, each carrying a mode, and prints one line per failed fact. The check lives in package `internal/harness` beside `CheckReintegration`, reads the epic, `roadmap.yaml` and git, and writes nothing. The Boss runs it once the epic carries a `Mode :` line and turns a failure into stop motive 5. Why: [story](./boundaries-gate.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module go, plus the skills that call or describe it.

  skill boss-method [modified]
        │ CLI
        ↓
  cmd/rb-compound, harness.go [modified]
        │ library
        ↓
  internal/harness [modified] ──library──→ internal/frontmatter
        │
        ├──→ go.yaml.in/yaml/v3 (roadmap.yaml)
        └──→ git (process)

  Prose only, no arrow: skills boundaries, epicman-method [modified]
```

`internal/frontmatter` is unchanged: `Parse` and `Meta.Get` read the `epic` key of an epic file. `internal/harness` imports `go.yaml.in/yaml/v3` directly for `roadmap.yaml`, already required by `go.mod`. The state file, `StateStore`, `Open` and `CheckReintegration` are not touched.

### CLI API of command `harness` — modified

Client code: `boss-method` (through its existing `allowed-tools: … rb-compound harness *`); merge-review and merge-gate later.

```
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
    --epic  the epic file; default: the epic of the branch epic/<name>
    --base  the diff starts at merge-base(HEAD, <ref>); default ref: develop, else main
    exit 0  no fact failed; stdout empty
    exit 1  at least one fact failed; stdout: one line per failed fact
    exit 5  invalid use; stdout empty; stderr: one line, rb-compound harness: <reason>
```

Failure lines, fixed strings, one fact per line:

```
<boundary> has no mode
<boundary> has an unknown mode: <value>
<boundary> has conflicting modes
<boundary> has no path
<boundary> has an invalid path: <value>
<module> has conflicting modes
<path> has conflicting modes
<module> unknown in roadmap.yaml
<epic path> has no boundary
roadmap.yaml missing
roadmap.yaml unreadable: <reason>
<folder> is a new module absent from roadmap.yaml
<module> read-only touched: <files>
<path> read-only touched: <files>
<module> touched, declared by no boundary: <files>
```

- `<boundary>`: the head line of the block, `### ` removed, as written in the epic.
- `<module>`: a module id of `roadmap.yaml`. `<path>`: the cleaned `Path` of a package-zoom boundary. `<folder>`: the folder of a build manifest the diff adds.
- `<files>`: repository-relative paths with `/`, byte order, joined by `, `.
- Lines sorted by subject (the text before the reason), then by reason, byte order. Two runs on the same tree print the same bytes.

Exit 5 reasons: unknown argument or missing value; not a git repository; HEAD not on a branch `epic/<name>` and no `--epic`; no epic, or several, for that name (paths named); `--epic` not an existing `*.epic.md` file; `--base` ref unknown, or neither `develop` nor `main` resolves; a git command that fails.

Rules:

- `check reintegration` and its codes are unchanged; `check` with no name or an unknown name stays exit 5. The `check` usage line lists both checks.
- A relative `--epic` resolves against `harnessCommand.Cwd`, the working directory when empty. Every other path is relative to the git top-level of that directory.

Client code, the Boss, after a story's code and before its commit:

```
rb-compound harness check boundaries --epic features/harness-mechanics/harness-mechanics.epic.md
# exit 1, stdout:
# go read-only touched: go/internal/frontmatter/read.go
rb-compound harness stop --motive 5 --detail "go read-only touched: go/internal/frontmatter/read.go"
```

The Boss always passes `--epic`: a batch can run on a branch named after a parent epic (`boss atw harness-mechanics` runs on `epic/harness`).

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`, `harness.go`; fixman-budgets later reads the declared scope through `ReadEpicBoundaries` (D22 of the [decision log](../decisions-and-questions.md)).

Types:

```go
type BoundaryMode string

const (
	ReadOnly             BoundaryMode = "read-only"
	ModifiableByThisEpic BoundaryMode = "modifiable-by-this-epic"
)

// EpicBoundary is one `###` block of the epic's `## Boundaries` section, read as written.
type EpicBoundary struct {
	Title string   // head line without `### `
	Kind  string   // the word before the first backticked name: module, app, package, skill…
	Name  string   // the first backticked name; a roadmap.yaml id at module zoom
	Modes []string // every `Mode` line value, in order
	Path  string   // the `Path` line value, empty when absent
}

type BoundaryReason string // the reason part of each failure line above

type BoundaryFailure struct {
	Subject string         // boundary title, module id, path, folder, epic path or "roadmap.yaml"
	Reason  BoundaryReason
	Value   string         // the mode, path or YAML error, for the reasons that carry one
	Files   []string       // for touched reasons, sorted
	// …
}

type BoundariesInput struct {
	Dir  string // any directory of the worktree
	Epic string // epic file path; empty: the epic of the branch
	Base string // ref; empty: develop, else main
}

var (
	ErrNoEpic       = errors.New("no epic for the branch")
	ErrSeveralEpics = errors.New("several epics for the branch")
	ErrNotEpic      = errors.New("not an epic")
	ErrNoBase       = errors.New("no base")
)
```

Interfaces:

```go
// ReadEpicBoundaries returns the blocks of the `## Boundaries` section; reads text, never a file.
func ReadEpicBoundaries(epic string) []EpicBoundary

// CheckBoundaries returns the failed facts of the diff against the epic; empty means pass.
// err is ErrNotRepository, ErrNoEpic, ErrSeveralEpics, ErrNotEpic or ErrNoBase, wrapped with
// the name, the paths or the ref; or a git or read error. Every err is an invalid use.
func CheckBoundaries(in BoundariesInput) ([]BoundaryFailure, error)

// Line renders one failure line of the CLI.
func (f BoundaryFailure) Line() string
```

Contract of the epic reading:

- The section runs from the line `## Boundaries` to the next `## ` line. Each `### ` line opens a block, closed by the next `###` or `##`. Lines inside fenced code blocks are neither heads nor fields.
- Field lines: `Mode`, then optional spaces, `:`, the value; same for `Path`. `Mode : read-only` and `Mode: read-only` both read. A value wrapped in backticks loses them; surrounding spaces are trimmed.
- Module zoom: `Kind` is `module` or `app`, `Name` is the module id. Path zoom: every other kind, skills and commands included; the block needs a `Path`, which guards nothing while it lies outside every module. A `Path` on a module-zoom block is ignored.
- `Path`: repository-relative, a folder or a file; `\` read as `/`, cleaned. Absolute, empty after cleaning, or starting with `..`: invalid.

Contract of the data facts, all reported, then the diff facts only when no data fact failed:

- No block: `has no boundary`. No `Mode` line: `has no mode`. A value outside the two modes: `has an unknown mode`. Two different valid values in one block: `<boundary> has conflicting modes`.
- Path zoom without `Path`: `has no path`; invalid `Path`: `has an invalid path`.
- Two module-zoom blocks on one id with different modes: `<module> has conflicting modes`. Two path-zoom blocks on one cleaned path with different modes: `<path> has conflicting modes`. Same mode twice is no conflict.
- `roadmap.yaml` at the git top-level: absent, `roadmap.yaml missing`; not YAML or without a `modules` key, `roadmap.yaml unreadable`. Only `id` and `path` of each entry are read; an entry missing either is skipped. A module-zoom `Name` absent from the ids: `unknown in roadmap.yaml`.

Contract of the diff facts:

- Touched files: `git diff --name-only --no-renames -z <merge-base>` (committed, staged and unstaged, a rename giving its old and its new path) plus `git ls-files --others --exclude-standard -z`.
- Modules: the entries of `roadmap.yaml` in the working tree, plus those of `roadmap.yaml` at the merge-base (`git show <merge-base>:roadmap.yaml`, skipped when absent or unreadable). An id whose path moved resolves through both paths.
- A file belongs to the module of the longest path equal to it or prefixing it followed by `/`. No module: the file does not count, whatever boundary covers it.
- Inside a module that a path-zoom boundary lies in, only path-zoom boundaries cover its files, the longest path first; the module-zoom block of that module covers nothing (the finest zoom the epic declares). Otherwise the module-zoom block covers the whole module.
- Covered by a `read-only` boundary: `read-only touched`, files grouped by module id or path. Covered by none: `touched, declared by no boundary`, grouped by module id. `modifiable-by-this-epic`: nothing.
- A build manifest the diff adds, named as in [roadmap.md](../../../skills/boss-method/references/roadmap.md) §Discovery, whose folder is not the root and lies under no module path: `is a new module absent from roadmap.yaml`.

Invariants:

- Reads the epic, `roadmap.yaml` (working tree and merge-base) and git; never `.harness-state.json`, never `Open`, no lock, no write. Two calls on the same tree return the same result: no memory of a previous failure.
- Never a pass by default: missing or conflicting data is a failure line, never a skipped block.

### library API of skill `boundaries` — modified

Client code: the epics, written by `epicman-method`; read by `ReadEpicBoundaries`.

Epic block, path zoom and module zoom:

```md
### CLI API of package `harness` — modified

Mode : modifiable-by-this-epic
Path : go/internal/harness

### library API of module `billing` — unchanged

Mode : read-only
```

- Every block of an epic's `## Boundaries` carries one `Mode` line under its head line, `read-only` or `modifiable-by-this-epic`. Story and design blocks carry none.
- A block whose kind is neither `module` nor `app` carries a `Path` line.
- `— unchanged` joins `— new | modified`, for a `read-only` block only, the one exception to "only what is new or modified". The gate does not check the suffix.

## Technical Constraints

- Go 1.23, standard library and `go.yaml.in/yaml/v3`, already in `go.mod`; no new dependency.
- `git` runs as a process, as `runGit` in `store.go`. Output read with `-z`: no quoting, paths with spaces intact. `runGit` trims line ends; NUL-separated output is split on `\x00`, empty parts dropped.
- Paths compare with `/` and package `path`, not `filepath`: git prints `/` on Windows too.
- Default base: `git rev-parse --verify --quiet develop^{commit}`, else the same on `main`, then `git merge-base HEAD <ref>`. An explicit `--base` goes through the same `merge-base`, which returns the ref itself for an ancestor commit.
- Default epic: `git symbolic-ref --short HEAD` gives `epic/<name>`; candidates are the `*.epic.md` files under `features/` outside any `__done` folder whose frontmatter `epic` equals `<name>`, or, without that key, whose file name is `<name>.epic.md`.
- Names: package `harness` already exports `Reason` (register) and `ReintegrationReason`; the new names carry `Boundary` or `Boundaries`.
- Exit codes in `harness.go`: `exitCheckFailed` (1) and `exitCheckUsage` (5) already exist and are reused.

## Requirements

Epic data:

- R-BOUNDARIESGATE-01: the gate reads only the `###` blocks of the epic's `## Boundaries` section; story and design boundaries are never read.
- R-BOUNDARIESGATE-02: each block carries one mode from `Mode : <value>` (`Mode:` accepted, backticks dropped); absent, unknown or two different values in one block each give their failure line.
- R-BOUNDARIESGATE-03: a block of kind `module` or `app` resolves its name in `roadmap.yaml`; every other kind needs a valid `Path` line, repository-relative, folder or file.
- R-BOUNDARIESGATE-04: two blocks giving one module id, or one cleaned path, different modes fail with `has conflicting modes`; an epic with no block fails with `has no boundary`.

Modules:

- R-BOUNDARIESGATE-21: `roadmap.yaml` at the git top-level is read with `go.yaml.in/yaml/v3`, keys `id` and `path` of `modules` only; absent → `roadmap.yaml missing`, unparsable or without `modules` → `roadmap.yaml unreadable`.
- R-BOUNDARIESGATE-22: a module-zoom name absent from the working-tree `roadmap.yaml` fails with `unknown in roadmap.yaml`.
- R-BOUNDARIESGATE-23: the modules are those of the working-tree `roadmap.yaml` plus those of the merge-base's; a file belongs to the longest module path containing it, none means it does not count.
- R-BOUNDARIESGATE-24: a build manifest added by the diff outside every module path, root excluded, fails with `is a new module absent from roadmap.yaml`.

Diff:

- R-BOUNDARIESGATE-41: the touched files are the committed, staged, unstaged and untracked (not ignored) changes from the merge-base, a rename counting both paths.
- R-BOUNDARIESGATE-42: within a module holding a path-zoom boundary, a file is covered by the longest such path only; otherwise by the module-zoom block.
- R-BOUNDARIESGATE-43: a file covered by a `read-only` boundary fails with `read-only touched`; a module file covered by no boundary fails with `touched, declared by no boundary`; one line per module or path, its files listed.
- R-BOUNDARIESGATE-44: the diff facts are computed only when no data fact failed.

CLI:

- R-BOUNDARIESGATE-61: `rb-compound harness check boundaries [--epic <path>] [--base <ref>]` exits 0 with an empty stdout when no fact fails, 1 with the sorted failure lines otherwise.
- R-BOUNDARIESGATE-62: exit 5 with one stderr line and an empty stdout for every invalid use listed in the CLI block, the epic of the branch absent or ambiguous included.
- R-BOUNDARIESGATE-63: `--base` defaults to `develop`, else `main`; the diff always starts at the merge-base of HEAD with the ref.
- R-BOUNDARIESGATE-64: the gate writes nothing and keeps nothing between calls; `check reintegration` and the other subcommands keep their codes.

Boss and notation (prompt part, written through the story's Documentation updates):

- R-BOUNDARIESGATE-81: the Boss runs `harness check boundaries --epic <epic path>` after each story's code and before its commit, only when the epic's `## Boundaries` section carries at least one `Mode :` line, read as the gate reads it; otherwise it skips the gate and its report says so. Exit 0 continues; exit 5 is its own invalid call, fixed in the call.
- R-BOUNDARIESGATE-82: on exit 1 with a state file, the Boss runs `harness stop --motive 5 --detail "<stdout as printed>"` and ends its turn; without a state file it writes no stop and its report carries the lines. It never judges a failure line.
- R-BOUNDARIESGATE-83: a story or design boundary that changes while the epic's hold is decided by the Boss alone: one register line with its cost, the design file updated through `rb-compound:designman update`, no question.
- R-BOUNDARIESGATE-84: `skills/boundaries` and `skills/epicman-method` state the `Mode` and `Path` lines and the `— unchanged` suffix of the notation block above.

## Acceptance Criteria

- AC-BOUNDARIESGATE-1 : Given une épique dont les boundaries portent chacune un mode, When le diff de la branche ne touche que des modules `modifiable-by-this-epic` ou des fichiers hors de tout module (features/, skills/, docs), Then `rb-compound harness check boundaries` sort en 0 sans sortie
- AC-BOUNDARIESGATE-2 : Given un diff, commité ou non, qui modifie, supprime ou ajoute un fichier d'un module `read-only`, When la porte tourne, Then elle sort en 1 et nomme sur une ligne le module et ses fichiers touchés
- AC-BOUNDARIESGATE-3 : Given un diff qui touche un fichier d'un module de `roadmap.yaml` couvert par aucune boundary de l'épique (module non déclaré, ou hors des packages déclarés), When la porte tourne, Then elle sort en 1 sans que le Boss ait à en juger
- AC-BOUNDARIESGATE-4 : Given une boundary de design file ou de story qui change alors que celles de l'épique tiennent, When le Boss la rencontre, Then il la tranche, la consigne au registre de décisions avec son coût et met à jour le design file, sans question
- AC-BOUNDARIESGATE-5 : Given une boundary d'épique sans mode ou avec un mode inconnu, une boundary package sans `Path`, un module absent de `roadmap.yaml`, un `roadmap.yaml` absent, une épique sans boundary, ou deux modes contradictoires sur un même module, When la porte tourne, Then elle échoue en nommant la donnée manquante ou en conflit, jamais un passage par défaut
- AC-BOUNDARIESGATE-6 : Given les cas limites, When ils sont rejoués, Then un fichier hors de tout module ne compte pas ; un module à la fois déclaré et touché par une seule ligne de test compte comme touché ; un module renommé ou déplacé dans le diff est résolu par son ancien et son nouveau chemin ; deux chemins imbriqués donnent le fichier au plus profond ; un module créé dans le diff, absent de `roadmap.yaml`, fait échouer la porte
- AC-BOUNDARIESGATE-7 : Given un échec de la porte, When le Boss s'arrête, Then il écrit le motif 5 avec les lignes de la porte telles quelles ; sans fichier d'état il n'écrit aucun arrêt et rapporte l'échec ; après correction, la porte repart de zéro, sans mémoire de l'échec

Edge cases to test:

- A file of a `read-only` module only deleted, or only added and untracked: the module counts as touched.
- A module folder moved in the diff, `roadmap.yaml` updated to the new path: the deleted old files resolve to the same id through the merge-base's `roadmap.yaml`.
- Nested module paths, a file under both: the deeper module owns it and its mode applies.
- A module declared by a package-zoom block only, a file of that module outside the package: `touched, declared by no boundary`.
- A build manifest added under an existing module path (a nested Maven module, a workspace package): no new-module line.
- A `go.mod` added in a new top folder, absent from `roadmap.yaml`: fails.
- Two blocks on the same package path, one `read-only`, one `modifiable-by-this-epic`: one `has conflicting modes` line, no diff line.
- `roadmap.yaml` absent and a block without mode: both data lines, no diff line.
- A `Mode` line inside a fenced code block of the section: not read, the block has no mode.
- No `--epic`, branch `epic/<name>` matching no epic file, or two: exit 5, stdout empty.

## Dependencies

- Depends on: atw-state-file (command `harness`, `harness stop`, commit 3d2483d), atw-stop-hook (stop motive 5 carried to the Boss, commit 6f6c07f), reintegration-check (`check` word, codes 1 and 5, commit 081c43a).
- Blocks: fixman-budgets (the epic's scope read from the modes, D22), merge-review (B9) and merge-gate (B11), which call the gate.
