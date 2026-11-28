---
lastUpdate: '2026-11-28'
feature: atw-state-file
infix: ATWSTATEFILE
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '3d2483d'
sources: '[story](./atw-state-file.story.md), [brainstorm](./atw-state-file.brainstorm.md), [epic](../harness-mechanics.epic.md), [root epic](../../harness/harness.epic.md)'
---
# Design: the ATW harness state file

Status note: validated by boss atw

## Goal

`rb-compound harness` writes, reads and updates `.harness-state.json` at the root of the worktree: presets, batch, settings, delivery, budgets, counters, stop and end marker. The Go package `internal/harness` owns the schema, the validation, the locked atomic write and the git exclusion; the Boss drives it through the CLI, the hooks of the next stories through the library. Why: [story](./atw-state-file.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`, plus the two plugin clients.

  skill `boss-method`             package `hooks` (atw-stop-hook, later)
  [modified: SKILL.md]                 │
      │ CLI                            │ CLI (`rb-compound hook`)
      ↓                                ↓
  cmd/rb-compound [modified: harness.go, main.go]
      │                   │                 internal/hook (later)
      │ library           │ library               │ library
      ↓                   ↓                       ↓
  internal/cli      internal/harness [modified: state.go, store.go]
```

The story's figure draws `internal/cli` above `internal/harness`. In the code `internal/cli` is a leaf (dispatch only): `cmd/rb-compound` depends on both, as it does for `hook`. `internal/harness` imports nothing of the repository; it runs `git` through `os/exec`.

### CLI API of module `go` — modified

Client code: skill `boss-method`; a hook may run `bump` too (AC-ATWSTATEFILE-7). Implemented by `harnessCommand` in `cmd/rb-compound/harness.go`, registered after `bulker`.

```
rb-compound harness write --preset atw|pmf --batch <batch> [--reset]
    exit 0   stdout one line: fresh <batch> | resumed <batch> | reset <batch>
                              | replaced <old> by <batch>
    exit 1   usage, or resume on a spent budget: stop motive 7 recorded,
             stderr "budget exhausted: <counter> <n>/<n>; relaunch with --reset"
rb-compound harness stop --motive <1..7> --detail "<text>"
    exit 0   stop recorded (replaces a previous stop)
    exit 1   refused, stderr names `motive` or `detail`, file unchanged
rb-compound harness finish
    exit 0   end marker set
rb-compound harness read
    exit 0   stdout the state, indented JSON, defaults filled in
    exit 1   unreadable or out of schema, stderr names the field
    exit 3   absent (no file, or outside a git repository)
rb-compound harness bump hookRelaunches
    exit 0   stdout the remaining relaunches, one integer
    exit 1   budget exhausted, counter unchanged, stderr "budget exhausted: hookRelaunches 3/3"

common exits:
    1   usage error (unknown command, flag or counter, missing value)
    2   outside a git repository (write, stop, finish, bump)
    3   no state file (stop, finish, bump)
    4   write failure: disk, lock not acquired, exclude file not writable
```

- Error lines on stderr start with `rb-compound harness: `, as `frontmatter` and `bulker` do. A field is named by its JSON path: `stop.motive`, `budgets.fixRounds`, `settings.review`.
- `--motive` goes through `harness.Parse`: exactly one ASCII digit 1 to 7. `--detail` is refused when empty after trimming spaces.
- `bump` accepts `hookRelaunches` only; `fixRounds` is counted by `attempt` (fixman-budgets).

### file format of `.harness-state.json` — new

Client code: the Boss (`harness read`), Nicolas reading or diffing it, every reader of the library.

```json
{
  "version": 1,
  "presets": ["atw"],
  "batch": "B6",
  "settings": { "rloqAnswer": "boss", "stopRight": "stop-list", "workBranch": "feature", "pullRequest": true, "review": "full" },
  "delivery": { "branch": "", "merge": "none", "tidy": true },
  "budgets": { "fixRounds": 5, "hookRelaunches": 3, "minutes": 15 },
  "counters": { "fixRounds": 0, "hookRelaunches": 0 },
  "stop": null,
  "finished": false
}
```

- Written with two-space indent, keys in the order above, one trailing newline. `read` prints the same layout.
- Required: `version`, `presets`, `batch`. Every other field missing from a file takes its default: the values above, `stop` null, `finished` false. A `version` above 1 is refused, naming `version`; an unknown field is refused, naming it.
- `settings` carries the five settings of action 10 not tied to delivery, `delivery` the other one (`tidy`) plus what the Boss may push. Closed values: `rloqAnswer` `human|boss`, `stopRight` `free|stop-list`, `workBranch` `feature|current`, `review` `full|light`, `merge` `none|auto-to-develop`. This story always writes `branch: ""` and `merge: "none"`: no push is authorized until harness-delivery adds the explicit delivery (Gap-HARNESS-1 in `features/harness/harness.epic.md`).
- Preset values, the only place a label is read:
  - `atw`: `presets ["atw"]`, `boss`, `stop-list`, `feature`, `pullRequest true`, `full`, `tidy true`.
  - `pmf`: `presets ["atw","pmf"]`, `boss`, `stop-list`, `current`, `pullRequest false`, `light`, `tidy false`. PMF implies ATW (OQ-HARNESS-4 in `features/harness/harness.epic.md`): pmf keeps the ATW autonomy values (`rloqAnswer`, `stopRight`) and changes the others.
- Budgets and counters are integers ≥ 0. A counter may exceed its budget after a hand edit: it reads as spent. `minutes` has no counter here; fixman-budgets measures it.
- `stop.motive` is an integer 1 to 7, `stop.detail` non-empty. No secret goes in `detail` (README).
- git ignores the file, its lock and its temporary file through one line `/.harness-state.json*` in the exclude file given by `git rev-parse --git-path info/exclude`, appended by `write` when the line is absent. In a linked worktree that file is the common one: the name is reserved in every worktree of the repository. `.gitignore` is never touched, no commit is made.

### library API of package `internal/harness` in module `go` — modified

Client code: `cmd/rb-compound` now; `internal/hook` (atw-stop-hook) and the checks later. Existing and unchanged: `StopMotive`, `IsValid`, `Parse`, `ReadRegister`.

Types:

```go
const StateFile = ".harness-state.json"

type Preset string  // ATW "atw", PMF "pmf"
type Counter string // FixRounds "fixRounds", HookRelaunches "hookRelaunches"

type Stop struct {
  Motive StopMotive
  Detail string
}

type State struct {
  Version  int
  Batch    string
  Settings Settings
  Stop     *Stop // nil: no stop
  Finished bool  // end marker
  // … Presets []string, Delivery, Budgets, Counters
}

type LaunchOutcome string // Fresh, Resumed, Reset, Replaced

type Launch struct {
  Outcome  LaunchOutcome
  OldBatch string // set for Replaced
}

type FieldError struct {
  Field  string // JSON path: "stop.detail"
  Reason string
}
```

`Settings`, `Delivery`, `Budgets` and `Counters` are plain structs with the fields of the file format, JSON tags in camelCase.

Interfaces:

```go
// Open resolves the worktree root of dir with git; ErrNotRepository outside a repository.
func Open(dir string) (StateStore, error)

type StateStore interface {
  // Read returns the state with defaults filled; ErrAbsent, or a *FieldError for an invalid file.
  Read() (State, error)
  // Launch creates, resumes or replaces the state and adds the git exclusion.
  // Same batch: counters kept, stop and end marker cleared; a spent budget
  // records stop motive 7 naming --reset and returns ErrBudgetExhausted.
  Launch(preset Preset, batch string, reset bool) (Launch, error)
  Stop(stop Stop) error          // *FieldError for motive or detail, file unchanged
  Finish() error                 // sets the end marker
  Bump(counter Counter) (remaining int, err error) // ErrBudgetExhausted, counter unchanged
  // Update is the locked read-modify-write the other methods use; an error
  // from change, or a state that fails validation, leaves the file unchanged.
  Update(change func(*State) error) error
}

// Enforced is true when the state binds the Boss: not finished and stopRight is stop-list.
// Hooks act only then; they never read Presets.
func (s State) Enforced() bool

// Spent lists the counters that reached their budget.
func (s State) Spent() []Counter
```

Errors and guarantees:

- `ErrAbsent`, `ErrNotRepository`, `ErrBudgetExhausted`, `ErrLocked` are sentinel errors tested with `errors.Is`; `*FieldError` with `errors.As`. An invalid file is never reported as `ErrAbsent`.
- Every write goes through `Update`: lock, read, change, validate, write to `.harness-state.json.tmp` in the same directory, `Sync`, rename over the target, unlock. A failure at any step leaves the previous file valid.
- Lock: `.harness-state.json.lock`, created with `O_CREATE|O_EXCL`, holding the pid and the time; retried every 50 ms for 2 s, then `ErrLocked` naming the lock path. A lock older than 10 s is removed as abandoned, once per attempt: a holder needs milliseconds, 2 s stays under the 10 s hook timeout, 10 s cannot hit a live holder. `Read` takes no lock.
- `Launch`: no file or `reset` → fresh state, `Fresh` or `Reset`; another batch → fresh state, `Replaced` with the old batch; same batch → `Resumed`, unless `Spent` is not empty, then the stop becomes motive 7 with a detail naming the spent counters and `--reset`, and `ErrBudgetExhausted` is returned. Every `Launch` clears `Finished`.
- `Bump`: `counter == budget` before the increment → `ErrBudgetExhausted`, nothing written. Otherwise the counter grows by one and `remaining = budget - counter`.
- Two worktrees resolve two roots, so two files.

Client code, in the future `Stop` hook of `internal/hook`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

store, err := harness.Open(input.Cwd)
if err != nil {
  return 0 // outside a git repository: the hook does nothing
}
state, err := store.Read()
if errors.Is(err, harness.ErrAbsent) || (err == nil && !state.Enforced()) {
  return 0
}
remaining, err := store.Bump(harness.HookRelaunches)
```

### prompt of skill `boss-method` — modified

Client code: the Boss in an atw run.

- `SKILL.md` frontmatter gains `allowed-tools: Bash(${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound harness *), PowerShell(& ${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe harness *)`, the pattern of `bulkman-method`.
- The atw path of `SKILL.md` gains a few lines: at launch, `harness write --preset atw --batch <batch>` (the batch of the run's report header), `--reset` only when Nicolas wrote it; exit 1 → stop and report the stderr line. At the start of each phase and after each sub-agent returns, `harness read`, and the file wins over the conversation. A stop is recorded by `harness stop --motive <n> --detail "<text>"` before the turn ends; the normal end of the run, batch delivered, by `harness finish`.

## Technical Constraints

- Go 1.23, standard library only (`encoding/json`, `os`, `os/exec`), no cgo, five platforms. `git` is run by `os/exec` with an argument list, never a shell; `git` on the PATH is already required by the Boss.
- Decoding uses `json.Decoder` with `DisallowUnknownFields`; a non-integer number lands in an `int` field as an `*json.UnmarshalTypeError`, whose `Field` becomes the `FieldError` path. Defaults are applied by decoding into a state pre-filled with them.
- `git rev-parse --show-toplevel` prints forward slashes on Windows: `filepath.FromSlash`. `--git-path info/exclude` may print a path relative to `dir`: joined with `dir`. The `info/` directory is created when missing.
- Rename: `os.Rename` replaces the target on every platform. On Windows it fails while a reader holds the file open; the writer retries it inside the lock window before returning a write failure. The directory is synced after the rename on macOS and Linux only; Windows cannot open a directory for sync.
- The lock wait (2 s) stays under the 10 s timeout of the plugin's hooks.
- Tests create repositories with `git init` in `t.TempDir()`; a linked worktree test uses `git worktree add`. The interrupted write is tested by a failure injected between the temporary write and the rename, never by killing a process.
- `go run ./cmd/build check` fingerprints the Go sources: the five executables are rebuilt (`go run ./cmd/build build`) and committed with the change.
- The entry file of the package keeps the `rb-compound:code-comments` header and adds this design and its requirements.
- fixman-budgets reshapes `counters` (rounds per bug) and adds `attempts`: a type change bumps `version` to 2 there; this story only fills missing fields.

## Requirements

State file and schema:

- R-ATWSTATEFILE-01: The state lives in `.harness-state.json` at the root given by `git rev-parse --show-toplevel`, one file per worktree.
- R-ATWSTATEFILE-02: The file carries `version`, `presets`, `batch`, `settings`, `delivery`, `budgets`, `counters`, `stop` and `finished`, in that order, two-space indented.
- R-ATWSTATEFILE-03: The `atw` and `pmf` presets write the same fields and differ only by their values; `presets` is a label no reader of the library decides on.
- R-ATWSTATEFILE-04: Default budgets are 5 fix rounds, 3 hook relaunches and 15 minutes; counters start at 0, `stop` at null, `finished` at false.
- R-ATWSTATEFILE-05: A field missing from a file of version 1 or lower takes its default; `version`, `presets` and `batch` are required.
- R-ATWSTATEFILE-06: An unknown field, a version above 1, a value outside its closed set, a negative or non-integer budget or counter, a motive outside 1 to 7 or an empty detail is refused with a `FieldError` naming the field.
- R-ATWSTATEFILE-07: `delivery` is written with `branch: ""` and `merge: "none"` by every preset of this story.

Lifecycle:

- R-ATWSTATEFILE-21: `Launch` without a file or with `reset` writes a fresh state; with another batch it writes a fresh state and returns the old batch.
- R-ATWSTATEFILE-22: `Launch` on the same batch keeps the counters and clears the stop and the end marker.
- R-ATWSTATEFILE-23: `Launch` on the same batch with a spent counter records stop motive 7 with a detail naming the spent counters and `--reset`, and returns `ErrBudgetExhausted`.
- R-ATWSTATEFILE-24: `Stop` validates motive and detail before writing; a refusal leaves the file byte-identical. A new stop replaces the previous one.
- R-ATWSTATEFILE-25: `Finish` sets `finished`; `Enforced` is false on a finished state and on a state whose `stopRight` is `free`.
- R-ATWSTATEFILE-26: `Bump` increments a counter below its budget and returns the remaining count; at the budget it returns `ErrBudgetExhausted` and writes nothing.
- R-ATWSTATEFILE-27: `Read` returns `ErrAbsent` when the file does not exist and never for an invalid file; `Read` writes nothing.

Write safety and git:

- R-ATWSTATEFILE-41: Every write is a locked read-modify-write: exclusive lock file, temporary file in the same directory, sync, rename over the target.
- R-ATWSTATEFILE-42: An interrupted write leaves the previous file valid.
- R-ATWSTATEFILE-43: A writer finding the lock retries for 2 s, removes a lock older than 10 s, then fails with `ErrLocked` naming the lock path; no write is lost between two concurrent writers.
- R-ATWSTATEFILE-44: `Launch` appends `/.harness-state.json*` to the exclude file of `git rev-parse --git-path info/exclude` when the line is absent, and touches neither `.gitignore` nor the index.
- R-ATWSTATEFILE-45: Outside a git repository, `Open` returns `ErrNotRepository`.
- R-ATWSTATEFILE-46: `internal/harness` uses the standard library only and imports no other package of the repository.

CLI:

- R-ATWSTATEFILE-61: `rb-compound harness` offers `write`, `stop`, `finish`, `read` and `bump hookRelaunches` with the arguments, stdout lines and exit codes of §Boundaries.
- R-ATWSTATEFILE-62: `read` maps `ErrAbsent` and `ErrNotRepository` to exit 3 and an invalid file to exit 1; the other commands map `ErrNotRepository` to 2, `ErrAbsent` to 3, a write failure or `ErrLocked` to 4.
- R-ATWSTATEFILE-63: Each error is one stderr line starting with `rb-compound harness: ` and naming the faulty field or flag.
- R-ATWSTATEFILE-64: The five executables are rebuilt and committed with the sources.

Boss (prompt):

- R-ATWSTATEFILE-81: `boss atw <target>` runs `harness write --preset atw --batch <batch>` before its first phase, and stops on exit 1 with the stderr line as detail.
- R-ATWSTATEFILE-82: The Boss runs `harness read` at the start of each phase and after each sub-agent returns, and takes presets, batch, budgets, counters and stop from it, not from the conversation.
- R-ATWSTATEFILE-83: The Boss records each stop with `harness stop` before ending its turn, and the normal end of the run with `harness finish`.
- R-ATWSTATEFILE-84: The `allowed-tools` line of `boss-method` carries the `Bash` and `PowerShell` patterns of `rb-compound harness`.

## Acceptance Criteria

- AC-ATWSTATEFILE-1 : Given un worktree sans fichier d'état, When Nicolas lance `boss atw <batch>`, Then un fichier JSON existe à la racine du worktree avec le préréglage, le batch, la livraison, les réglages, les budgets par défaut (5 tours de correction, 3 relances, 15 minutes sans avancée), des compteurs à zéro et aucun arrêt, et git l'ignore
- AC-ATWSTATEFILE-2 : Given une session longue dont le contexte est compacté, When le Boss reprend une étape, Then il retrouve préréglage, batch, budgets, compteurs et arrêt en relisant le seul fichier, sans question à Nicolas
- AC-ATWSTATEFILE-3 : Given un fichier d'état, When le Boss inscrit un arrêt avec un motif de 1 à 7 et un détail, Then l'arrêt est lu tel quel par tout lecteur ; Given un motif hors de 1 à 7 ou un détail vide, Then la commande échoue, nomme le champ fautif et le fichier reste inchangé
- AC-ATWSTATEFILE-4 : Given un fichier écrit par `boss atw`, When on compare avec celui d'un préréglage pmf, Then les deux portent les mêmes champs et ne diffèrent que par les valeurs : passer d'un mode à l'autre ne demande aucune migration ; Given un état dont le droit de s'arrêter est libre, When le Boss termine son tour, Then aucun hook ne le bloque, quelle que soit son étiquette, car les hooks lisent les réglages et jamais l'étiquette
- AC-ATWSTATEFILE-5 : Given un fichier d'état existant, When Nicolas relance `boss atw` sur le même batch, Then le Boss reprend avec ses compteurs et n'efface que l'arrêt traité ; seul `--reset` remet tout à zéro, et un autre batch écrit un état neuf en nommant l'ancien batch ; Given un arrêt de motif 7 et des budgets épuisés, When Nicolas relance sans `--reset`, Then le Boss s'arrête aussitôt avec un détail qui nomme `--reset`
- AC-ATWSTATEFILE-6 : Given les cas limites, When ils sont rejoués, Then fichier absent : lecteurs informés « absent », jamais une erreur, les hooks ne font rien ; fichier illisible ou hors schéma : erreur qui nomme le champ, jamais traité comme absent ; fichier d'une version plus ancienne : le champ manquant prend sa valeur par défaut, rien n'est refusé ; écriture interrompue : l'ancien fichier reste valide ; deux écrivains simultanés (le Boss et un hook) : aucune écriture perdue, sinon une erreur claire après une courte reprise ; deux worktrees : deux fichiers distincts ; budget ou compteur négatif ou non entier : refusé
- AC-ATWSTATEFILE-7 : Given un run terminé normalement (batch livré), When le Boss lance `harness finish`, Then le fichier porte une marque de fin, plus aucun hook ne repousse une session ordinaire de ce worktree au travail, et un nouveau `write` efface la marque ; Given 3 relances autorisées, When un hook lance `harness bump hookRelaunches` trois fois, Then chaque appel compte et indique les relances restantes, et le quatrième sort en budget épuisé, le compteur restant à 3

AC-ATWSTATEFILE-2 is a prompt behaviour: checked by a replay read in the run log, the code part being `read` returning the whole state. The second clause of AC-ATWSTATEFILE-4 and the hook clause of AC-ATWSTATEFILE-7 are checked here through `Enforced`; the hooks themselves are atw-stop-hook's.

Edge cases to test:

- Same batch relaunched after a stop motive 3: counters kept, stop cleared, `finished` cleared.
- Same batch relaunched with `hookRelaunches` at 3/3 and no stop: stop motive 7 written, its detail names `hookRelaunches` and `--reset`.
- Batch B7 launched over a B6 state with spent counters: fresh state, `replaced B6 by B7`.
- A hand-edited file with `"budgets": {"fixRounds": 2.5}` or `-1`: refused, naming `budgets.fixRounds`, never read as absent.
- A version 1 file without `settings` nor `counters`: read with defaults, nothing refused, nothing rewritten.
- The Boss's `stop` and a hook's `bump` racing on the same file: both changes present afterwards.
- A lock left by a killed process: removed after 10 s, the write goes through.
- A linked worktree: its own file, the exclude line written once in the common directory.
- `write` run twice: the exclude line appears once.
- A pmf state: `Enforced` true; the same state with `stopRight: free`, `presets` unchanged: `Enforced` false.

## Dependencies

- Depends on: stop-list (B2), `StopMotive` and `Parse`, already in `go/internal/harness/stopmotive.go`; goal-trial (B5), hook of type `command` (Dep 1 of the story).
- Blocks: atw-stop-hook and reintegration-check (B7), fixman-budgets, run-report and boundaries-gate (B8).

