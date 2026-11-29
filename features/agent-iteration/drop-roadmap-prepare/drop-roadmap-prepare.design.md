---
lastUpdate: '2026-11-29'
feature: drop-roadmap-prepare
infix: DROPROADMAP
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '3815651'
sources: '[story](./drop-roadmap-prepare.story.md), [brainstorm](./drop-roadmap-prepare.brainstorm.md), [epic](../agent-iteration.epic.md), [audit report](../audit-boss/audit-boss.report.md), [previous gate design](../../harness-mechanics/boundaries-gate/boundaries-gate.design.md)'
---
# Design: drop boss prepare, boss roadmap and the configuration files, require a clean tree

Status note: validated by boss atw

## Goal

`harness check boundaries` decides from the diff and the `Path :` lines of the epic alone: the `roadmap.yaml` read, the module zoom and five reasons leave package `internal/harness`. A new `harness check clean` lists the tracked files that differ from HEAD; the Boss calls it first and refuses a dirty tree. The `module` key leaves the frontmatter schema, and the prose drops `boss prepare`, `boss roadmap`, `roadmap.yaml`, `compound.yaml` and the module derivation. Why: [story](./drop-roadmap-prepare.story.md).

Split: the Go part (R-01 to R-44) test first by `rb-compound:tddman`; the prose part (R-61 to R-87) by `rb-compound:codeman`.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module go, plus the skill that calls it.

  skill boss-method [modified]
        │ CLI
        ↓
  cmd/rb-compound [modified] ──library──→ internal/frontmattercmd
        │ library                                │ library
        ↓                                        ↓
  internal/harness [modified] ──library──→ internal/frontmatter [modified]
        │
        └──→ git (process)

  Prose only, no arrow: agents/boss.md, skills epicman-method,
  storyman-method, boundaries, compound-routine, fixman-method [modified]
```

`internal/harness` stops importing `go.yaml.in/yaml/v3`; `go.mod` keeps it for `internal/frontmatter`. `internal/frontmattercmd` is unchanged: it reports what the schema says.

### CLI API of app `rb-compound` in module `go` — modified

Client code: skill `boss-method`, first command of every run; the fix loop and `check gate` for `check boundaries`.

```
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
    unchanged invocation and exit codes: 0 pass, stdout empty | 1 one line per failed fact | 5 invalid use
    reads the epic and git only; no file of the repository root

rb-compound harness check clean
    new; no argument, no option; writes nothing
    exit 0  every tracked file matches HEAD in the index and the worktree; stdout empty
    exit 1  stdout: one path per line, each once, byte order, relative to the worktree root
    exit 5  invalid use: an argument given, not a git repository, a git command that fails;
            stdout empty; stderr one line `rb-compound harness: <reason>`
```

Failure lines of `check boundaries` after the change, the closed list:

```
<boundary> has no mode
<boundary> has an unknown mode: <value>
<boundary> has conflicting modes
<boundary> has no path
<boundary> has an invalid path: <value>
<path> has conflicting modes
<epic path> has no boundary
<path> read-only touched: <files>
```

- `<boundary>`: the head line of the block without `### `. `<path>`: the cleaned `Path` value. Sorting and `<files>` rendering unchanged.
- Gone: `roadmap.yaml missing`, `roadmap.yaml unreadable: …`, `<module> unknown in roadmap.yaml`, `<folder> is a new module absent from roadmap.yaml`, `<module> touched, declared by no boundary: …`, and `<module>` as a subject.
- `check tree --before --after` is unchanged. The `check` usage line lists `harness check clean`.

Client code, the Boss at launch:

```
rb-compound harness check clean
# exit 1, stdout:
# features/x/x.epic.md
# go/a.go
→ boss refused: dirty working tree, commit or discard these paths, then relaunch.
  features/x/x.epic.md
  go/a.go
```

### library API of package `internal/harness` in module `go` — modified

Client code: `cmd/rb-compound`, `harness.go`; `CheckReport` and `CheckGate` in the same package call `CheckBoundaries`.

Types:

```go
// EpicBoundary is one `###` block of the epic's `## Boundaries` section, read as written.
type EpicBoundary struct {
	Title string   // head line without `### `
	Modes []string // every `Mode` line value, in order
	Path  string   // the `Path` line value, empty when absent
}
// Kind, Name and moduleZoom() leave: no block kind is exempt from `Path :`.

const (
	NoMode           BoundaryReason = "has no mode"
	UnknownMode      BoundaryReason = "has an unknown mode"
	ConflictingModes BoundaryReason = "has conflicting modes"
	NoPath           BoundaryReason = "has no path"
	InvalidPath      BoundaryReason = "has an invalid path"
	NoBoundary       BoundaryReason = "has no boundary"
	ReadOnlyTouched  BoundaryReason = "read-only touched"
)
// removed: RoadmapMissing, RoadmapUnreadable, UnknownModule, NewModule, UndeclaredTouched

type BoundaryFailure struct {
	Subject string // boundary title, cleaned path or epic path
	Reason  BoundaryReason
	Value   string   // the mode or path, for the reasons that carry one
	Files   []string // for ReadOnlyTouched, sorted
}
```

Functions:

```go
// CheckBoundaries returns the failed facts of the diff against the epic; empty means pass. Unchanged signature and errors.
func CheckBoundaries(in BoundariesInput) ([]BoundaryFailure, error)

// CheckClean lists the tracked paths that differ from HEAD, staged or not, unmerged included; empty: clean. Writes nothing.
func CheckClean(dir string) ([]string, error) // ErrNotRepository outside a repository
```

Rules of `CheckBoundaries`:

- Data facts first, as today: no block, no mode, unknown mode, conflicting modes inside a block, no path, invalid path, two blocks with the same cleaned path and different modes. Any data fact hides the diff facts.
- Touched files: the diff of HEAD and the worktree against the merge-base, renames as both paths, plus the untracked files git does not ignore.
- A touched file belongs to the block whose cleaned path is the longest one containing it. No block contains it: ignored. Its block is `read-only`: one `ReadOnlyTouched` line per path, files grouped.
- Nothing reads a build manifest: a new folder with a manifest is a file like any other.

Rules of `CheckClean`:

- Listed: a tracked file modified in the worktree, staged (added, modified, deleted, both sides of a rename) or unmerged. Each path once, byte order.
- Never listed: untracked files, ignored files (`.gitignore`, `info/exclude`), so the state file, `.harness-verdict.json` and `.harness-reports/` never count.

Client code, `cmd/rb-compound/harness.go`:

```go
paths, err := harness.CheckClean(c.dir())
if err != nil {
	return harnessFail(stdio, exitCheckUsage, err.Error())
}
for _, path := range paths {
	fmt.Fprintln(stdio.Out, path)
}
```

### library API of package `internal/frontmatter` in module `go` — modified

Client code: `internal/frontmattercmd` (`frontmatter check`, `frontmatter migrate`), `internal/harness` (`Parse`, `Meta.Get`, unchanged).

```go
func Keys() []string // 14 keys in writing order: `module` removed, `dependsOn` stays
func KeyPresence(kind DocKind, key, status string) Presence // ("epic", "module", "") == Unknown
// optionalKeys["epic"] == {"dependsOn"}; markerKeys loses "Module": a bold `Module` marker stays body text
```

A document carrying `module:` reads `unknown-key`, severity warning, through the existing path; nothing rewrites it.

### CLI API of skill `boss-method` in package `skills` — modified

Client code: the user, and the session that launches `rb-compound:boss`.

```
boss [atw | all the way] <target> [until <step>] [on <branch>] [deliver]   // unchanged
boss prepare …, boss roadmap        // removed: `prepare` and `roadmap` are no keyword any more
first command of every run, every mode (rloq, atw, pmf): harness check clean
    exit 0 → the run goes on: `harness write` (atw, pmf), Pick (pmf), Phase 1
    exit 1 → boss refused: dirty working tree, commit or discard these paths, then relaunch.
             <path>                 // one line per stdout line, as printed
    exit 5 → boss stopped: harness check clean: <stderr reason>.
    on 1 or 5: no branch switched, no file written, no state file
```

## Technical Constraints

- Go 1.23, no cgo; git through the package helpers (`runGit`, `rawGit`, `gitList`); no new dependency.
- `CheckClean` reads `git --no-optional-locks status --porcelain=v1 -z --no-renames --untracked-files=no` from the worktree top-level: `-z` keeps paths unquoted, `--no-renames` gives both sides of a staged rename, `--no-optional-locks` leaves the index untouched while another session works in the same repository.
- A linked worktree (`wk`) is checked on its own index and files only.
- Tests: one temporary repository per case with the package helpers (`repoDir`, `gitIn`, `commitAll`, `mkdirPut`). The repository is public: no home path, no other project name in fixtures.
- The Boss runs the committed binaries `go/bin/rb-compound*`: the Go commit rebuilds them with `cd go && go run ./cmd/build build`, and `go run ./cmd/build check` passes.

## Requirements

Gate on `Path :` only, `internal/harness`:

- R-DROPROADMAP-01: `CheckBoundaries` reads the epic and git, never a file of the repository root nor the merge-base's `roadmap.yaml`; `readRoadmap`, `parseRoadmap`, `roadmapModule`, `ownerOf`, `newModuleFailures`, `manifestNames` and the `--diff-filter=A` listing leave.
- R-DROPROADMAP-02: every block needs a `Path :` line whatever its kind; a module or app block without one fails `NoPath`, subject its head line. `EpicBoundary.Kind`, `EpicBoundary.Name` and `moduleZoom()` leave.
- R-DROPROADMAP-03: conflicting modes across blocks are keyed by cleaned path only.
- R-DROPROADMAP-04: a touched file is judged by the longest cleaned path containing it; under no path it is ignored; under a `read-only` path it fails `ReadOnlyTouched`, subject that path.
- R-DROPROADMAP-05: the reasons `RoadmapMissing`, `RoadmapUnreadable`, `UnknownModule`, `NewModule` and `UndeclaredTouched` leave, with their tests.
- R-DROPROADMAP-06: `internal/harness` imports no YAML package; the import guard of `state_test.go` allows `internal/frontmatter` only.
- R-DROPROADMAP-07: the kept tests of `boundaries_test.go`, `review_test.go` and `cmd/rb-compound/harness_test.go` run on fixtures without `roadmap.yaml`, every block with a `Path :` line; the review expectations `boundaries: roadmap.yaml missing` become the line the new gate prints for the same fixture.

Clean tree check:

- R-DROPROADMAP-21: `CheckClean(dir)` returns the tracked paths modified, staged, deleted, renamed (both sides) or unmerged, each once, sorted, relative to the worktree root.
- R-DROPROADMAP-22: untracked and ignored files are never listed.
- R-DROPROADMAP-23: `CheckClean` writes nothing, the index included.
- R-DROPROADMAP-24: outside a repository it returns `ErrNotRepository`.
- R-DROPROADMAP-25: `harness check clean` prints the paths, exit 0 or 1; any argument, a non-repository or a git failure is exit 5 with one stderr line; `checkUsage` lists it.
- R-DROPROADMAP-26: `harness check tree` keeps its name, arguments and output.
- R-DROPROADMAP-27: the binaries of `go/bin/` are rebuilt in the Go commit.

Frontmatter schema:

- R-DROPROADMAP-41: `module` leaves `keys` (14 keys, the `Keys` comment says so) and the optional keys of an epic; `dependsOn` stays.
- R-DROPROADMAP-42: an epic carrying `module:` gets the `unknown-key` warning from `frontmatter check`; no file is rewritten.
- R-DROPROADMAP-43: the bold marker `Module` leaves `markerKeys`: `frontmatter migrate` leaves a `**Module :**` line as body text: migrating it would write a key the check flags as unknown.
- R-DROPROADMAP-44: the frontmatter tests drop `module` from the expected key list, the epic presence table and the marker table.

Boss prose, `skills/boss-method/` and `agents/boss.md`:

- R-DROPROADMAP-61: the Boss runs `harness check clean` as the first command of every run in every mode, before `harness write`, Pick and Phase 1, and answers exit 1 and 5 as the `boss-method` block says. One place states it, at the head of Phase 1; the atw and pmf launch lines refer to it.
- R-DROPROADMAP-62: Phase 1 step 5, "A dirty working tree is fine: boss stages by explicit path and never stashes.", leaves; the sentence on a switch that fails on a conflict stays. The project root holds `features/` or `CLAUDE.md`.
- R-DROPROADMAP-63: `boss prepare` and `boss roadmap` leave §Input (syntax, examples, REJECT lines), the opening exception, §Pipeline Overview, Phase 1 and 2 (read-only pass, refusals, `nothing to prepare`), §References and §pmf; `references/prepare.md` and `references/roadmap.md` are deleted. No replacement command is named.
- R-DROPROADMAP-64: `references/atw.md` §Scope drops `boss prepare` and `boss roadmap`; `agents/boss.md` description drops both commands.

Other prose:

- R-DROPROADMAP-65: `skills/compound-routine/SKILL.md` §boss launches `boss <target>` and `boss atw <target>` only.
- R-DROPROADMAP-66: `skills/fixman-method/references/fix-loop.md` drops "A repository without `roadmap.yaml` fails the gate there too."
- R-DROPROADMAP-67: `skills/epicman-method/SKILL.md` and `skills/storyman-method/SKILL.md` each say once, where pending entries are described, that the human answers in the document, commits, then relaunches the Boss, which refuses a dirty tree.
- R-DROPROADMAP-81: `skills/epicman-method/SKILL.md`: steps 4 and 6 write `dependsOn` only; §Module and dependencies becomes §Dependencies, without the `module` bullet, the main-module rule and the `roadmap.yaml` guarantees; the report block keeps the two dependency lines under `Dependencies:` (`Dépendances :`); the Boundaries paragraph requires `Path :` on every block, module and app included.
- R-DROPROADMAP-82: `skills/epicman-method/assets/epic.template.md` drops the `module` key and its explanation, and requires `Path :` on every block.
- R-DROPROADMAP-83: `skills/boundaries/SKILL.md`: the module entry no longer refers to `roadmap.yaml`; `Path :` is required on every block.
- R-DROPROADMAP-84: `skills/compound-routine/references/ubiquitous-language.md` deletes the `roadmap.yaml` entry and rewrites the epic and module entries without `roadmap.yaml`, `boss roadmap` or the kinds it listed; the word module stays.
- R-DROPROADMAP-85: `skills/compound-routine/references/headers.md` deletes `moduleOmitted` and renames `moduleBlock` to `dependsBlock` (`Dépendances :` | `Dependencies:`); `skills/compound-routine/references/frontmatter.md` drops `module` from the one-line keys, the epic optional keys and the key order.
- R-DROPROADMAP-86: `features/harness/harness.epic.md`: the `compound.yaml` item of To do moves to Hors scope with a link to agent-iteration; the Boundaries sentence on the absent `roadmap.yaml` leaves; the dated decisions stay, outside the search of AC-DROPROADMAP-4.
- R-DROPROADMAP-87: the search of AC-DROPROADMAP-4 for `boss prepare`, `boss roadmap`, `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` returns nothing over `agents/`, `skills/`, `go/`, `hooks/`, `README.md`, `rb-compound.archi.md` and `features/harness/harness.epic.md` outside its dated decisions; the rest of `features/harness/` stays as it is. Split per the [story §Documentation updates](./drop-roadmap-prepare.story.md#documentation-updates): docman writes `README.md`, `rb-compound.archi.md` and the Go READMEs and archi files after the code; the prose files of R-64 and R-81 to R-86 are codeman's, docman only checks them.

## Acceptance Criteria

- AC-DROPROADMAP-1 : Given un dépôt sans `roadmap.yaml` et une épique dont chaque bloc Boundaries, module et app compris, porte une ligne `Path :`, When la porte boundaries tourne, Then elle ne lit aucun fichier de configuration et son verdict ne dépend que du diff et des lignes `Path :` ; un fichier touché sous aucun `Path :` (un document de `features/`, le README racine) est ignoré, seul un fichier touché sous un `Path :` en lecture seule échoue.
- AC-DROPROADMAP-2 : Given un bloc Boundaries sans ligne `Path :`, y compris un bloc module ou app d'une épique écrite avant cette story, When la porte tourne, Then elle échoue sur ce bloc, nommé, comme elle le fait aujourd'hui pour un chemin absent.
- AC-DROPROADMAP-3 : Given deux blocs dont les `Path :` sont imbriqués avec des modes différents (`go` en lecture seule, `go/internal/harness` modifiable) ou un nouveau dossier avec son manifeste de build ajouté par le lot, When un fichier du dossier intérieur est touché ou que le dossier apparaît, Then le chemin le plus long décide et la porte ne signale rien sur le nouveau dossier : seule une ligne `Path :` déclare un dossier.
- AC-DROPROADMAP-4 : Given le plugin vivant (`agents/`, `skills/`, `go/`, `hooks/`, `README.md`, `rb-compound.archi.md`, et dans `features/harness/` le seul `harness.epic.md` hors de ses décisions datées), When on cherche `boss prepare`, `boss roadmap`, `roadmap.yaml`, `compound.yaml` et `rooftop.yaml`, Then il n'y a aucune occurrence, `prepare.md` et `roadmap.md` n'existent plus, et les prose d'epicman et de storyman décrivent l'étape humaine « répondre, committer, relancer » sans commande de remplacement. L'épique `agent-iteration`, ce brainstorm, le rapport d'audit, les stories SUBMITTED, `decisions-and-questions.md`, `__done`, le reste de `features/harness/` (`plan-action-boss.md`, documents des stories SUBMITTED) et les décisions datées de `harness.epic.md` sont exclus de la recherche et restent tels quels.
- AC-DROPROADMAP-5 : Given le schéma frontmatter, epicman, le gabarit d'épique, le glossaire, `headers.md` et la skill boundaries, When on les lit, Then la clé frontmatter `module`, `moduleOmitted` et les phrases qui déduisent un module de `roadmap.yaml` n'y figurent plus (le mot `module` reste dans le vocabulaire) ; `dependsOn` reste ; un document d'un autre projet qui porte encore `module:` est signalé par `frontmatter check` comme clé inconnue, sans être réécrit.
- AC-DROPROADMAP-6 : Given un fichier suivi modifié, indexé, supprimé ou en conflit de fusion, ou un run arrêté en cours d'étape qui l'a laissé, ou une réponse saisie dans un document suivi, When le Boss démarre, Then `harness check clean` échoue, le Boss refuse avant `harness write` et avant la Phase 1 en listant chaque chemin une fois, rien n'est écrit et rien n'est repris : l'utilisateur committe ou annule, puis relance. Given un arbre dont seuls des fichiers non suivis ou exclus par `info/exclude` diffèrent (dossier d'un autre travail, fichier d'état), Then la vérification passe. Given un dossier qui n'est pas un dépôt git, Then l'appel est invalide (exit 5).
- AC-DROPROADMAP-7 : Given les restes de l'ancien comportement, When on relit le code et la prose, Then la phrase « A dirty working tree is fine » a disparu de `skills/boss-method/SKILL.md` ; `harness check tree` compare toujours deux commits et la nouvelle vérification porte un autre nom ; les raisons `RoadmapMissing`, `RoadmapUnreadable`, `UnknownModule`, `NewModule`, `UndeclaredTouched`, la lecture YAML et leurs tests sont supprimés ; l'item `compound.yaml` de `features/harness/harness.epic.md` passe en Hors scope avec renvoi à agent-iteration.

Edge cases to test:

- An epic written before this story, module and app blocks without `Path :`: one `has no path` line per block, named.
- A touched file under no `Path :` (`features/x/x.story.md`, the root README): no line.
- `go` read-only and `go/internal/harness` modifiable: a file of `go/internal/harness` passes, a file of `go/` outside it fails, subject `go`.
- A new folder with a `go.mod` outside every `Path :`: no line.
- A file moved out of a read-only path: the old path counts as touched.
- A file staged then modified again: listed once.
- A merge stopped on a conflict: the unmerged paths are listed.
- A staged deletion and a staged rename: the deleted path, both sides of the rename.
- A stopped run that left only the state file and `.harness-reports/`, excluded through `info/exclude`, plus an untracked folder of another work: clean, exit 0.
- An epic of another project carrying `module: go`: `unknown-key` warning, file unchanged.

## Dependencies

- Depends on: audit-boss (landed).
- Blocks: methods-into-agents (same files, less text to move).
