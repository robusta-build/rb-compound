---
lastUpdate: '2026-11-29'
feature: modes-presets
infix: MODESPRESETS
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '6f8d973'
sources: '[story](./modes-presets.story.md), [brainstorm](./modes-presets.brainstorm.md), [epic](../harness-tuning.epic.md), [decisions](../decisions-and-questions.md), [atw-state-file design](../../harness-mechanics/atw-state-file/atw-state-file.design.md)'
---
# Design: ATW and PMF as two presets of the state file

Status note: validated by boss atw

## Goal

`harness write` becomes the only place a mode is set: a resume with another preset rewrites the preset-owned fields, and a PMF launch sets the local tag `pmf/<epic>/avant` in the same locked operation as the file write. `skills/boss-method/SKILL.md` reads each behaviour from the setting that commands it, and §pmf keeps only what a preset cannot say. Why: [story](./modes-presets.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  skill `boss-method` [modified: SKILL.md]
      │ CLI
      ↓
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: state.go, store.go, new rollback.go]
      ↑ library                          │
      │                                  └──→ git (process: symbolic-ref,
  package `internal/hook`                         rev-parse, check-ref-format,
      (push guard, code unchanged)                tag, tag -d, status)
```

`internal/hook` keeps its code: `pushGuardBinds` already lets a push through when `presets` holds `pmf` (D8). Its tests follow the new `Launch` signature. `Enforced()`, `TidyRun`, `TidyPush` (refused on `delivery.tidy` false, `TidyOff`) and the `forge` commands are unchanged.

### CLI API of package `cmd/rb-compound` (`rb-compound harness write`) — modified

Client code: skill `boss-method` (launch of an ATW or PMF run), Nicolas by hand.

```
rb-compound harness write --preset atw|pmf --batch <batch> [--epic <epic>] [--reset] [--deliver <branch>]
    --epic     required with pmf, refused with atw; names the tag pmf/<epic>/avant
    exit 0     stdout, in this order, the first line always:
                 fresh <batch> | resumed <batch> | reset <batch> | replaced <old> by <batch>
                 preset: <old> -> <new>                      a resume that switched
                 rollback: git reset --hard pmf/<epic>/avant the state ends in pmf
                 warning: uncommitted changes are outside the rollback
                                                             this call set the tag on a dirty tree
    exit 1     one stderr line `rb-compound harness: <reason>`, nothing written
               (no state file change, no tag, no info/exclude line):
                 missing --preset atw|pmf | --preset must be atw or pmf, got "<x>"
                 epic: required with --preset pmf | epic: refused with --preset atw
                 epic: "<x>" makes no valid tag name
                 detached HEAD: pmf needs a current branch
                 no commit on HEAD
                 tag pmf/<epic>/avant exists: git tag -d pmf/<epic>/avant to launch again
               a spent budget keeps today's line and writes the stop, as before
    exit 2     not a repository (unchanged); exit 4: write failure (unchanged)
```

The rollback line is valid for the local branch only. The refusal channel is stderr, as every `write` failure today (D12).

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`, tests of `internal/hook`.

Types:

```go
type LaunchRequest struct {   // new
	Preset Preset
	Batch  string
	Epic   string             // required with PMF, empty with ATW
	Reset  bool
}

type Launch struct {          // modified
	Outcome  LaunchOutcome
	OldBatch string           // set for Replaced
	Switched Preset           // the preset the file held before a switching resume; empty otherwise
	Rollback string           // the tag of a state that ends in PMF, set or kept; empty in ATW
	Dirty    bool             // this call set the tag with uncommitted tracked changes
}

type LaunchRefusalReason string   // new: "detached HEAD" | "no commit on HEAD" | "tag exists"

type LaunchRefusal struct {       // new, an error
	Reason LaunchRefusalReason
	Tag    string                 // set for "tag exists"
}
```

Interfaces:

```go
interface StateStore {
	// Launch creates, resumes, resets or replaces the state, sets the rollback tag of a PMF
	// state, and adds the git exclusion. A *FieldError (preset, epic) or a *LaunchRefusal
	// leaves the state file, the tags and info/exclude unchanged.
	Launch(req LaunchRequest) (Launch, error)
	// … Read, Deliver, Stop, Finish, Bump, Attempt, Update unchanged
}

// RollbackTag is the tag name of an epic: pmf/<epic>/avant.
func RollbackTag(epic string) string
```

Rules of `Launch`:

- The preset of a file is PMF when `presets` holds `pmf`, ATW otherwise. The preset-owned fields are `presets`, `settings.*` and `delivery.tidy`.
- Fresh, reset, replaced: the whole state from `newState`, as today.
- Resume with the same preset: no preset-owned field is rewritten; a hand edit survives.
- Resume with another preset: the preset-owned fields take the values of `newState(req.Preset, …)`; `batch`, `delivery.merge`, `budgets`, `counters` and `attempts` are kept; `stop`, `finished` and `delivery.branch` are cleared as on every resume.
- A state that ends in PMF needs the tag `RollbackTag(req.Epic)`:
  - tag absent: set on HEAD, lightweight;
  - tag present, kept and never moved, when the launch resumes, or when the file it replaces or resets already carries `pmf` (D14);
  - tag present otherwise, a fresh launch included: `*LaunchRefusal{"tag exists", tag}`.
- A state that ends in ATW never reads, sets or deletes a tag.
- Every refusal is decided before the first write. The tag is set before the state file; a failed state write deletes the tag this call created, never an older one.
- A resume that ends on a spent budget (`ErrBudgetExhausted`, stop motive 7, as today) sets no tag.

### library API of skill `boss-method` — modified

Client code: the Boss (`agents/boss.md`, which preloads `boss-method`), Nicolas through `boss atw`, `boss pmf`, `pmf on`, `pmf off`.

```ts
type Preset = "atw" | "pmf"   // PMF implies ATW: presets ["atw","pmf"]
```

Launch, one `harness write` per run, before the run's first commit:

- `boss atw <x>`: `harness write --preset atw --batch <Bn>` before Phase 1, as today.
- a run under `pmf on`: after Pick, before step 1, `harness write --preset pmf --epic <epic> --batch <Bn>`, `<Bn>` the current batch as §Phase 2 Batches reads it, the epic name when To do carries no `Batch Bn`. Exit 1: the run stops, the report carries the stderr line. A detached HEAD reaches the Boss as that refusal.
- `pmf on` and `pmf off` stay session words that write nothing (D6). The next run's `write` switches the preset.

Read: `harness read` at the start of each phase and after each sub-agent returns, as today. A run writes the file before it reads it; an rloq run neither writes nor reads it, and keeps the rloq rules. Each behaviour reads the setting that commands it, never the mode name:

- `settings.rloqAnswer`: `boss`, the Boss decides the RLOQs (`references/atw.md` §Decision protocol) and every sub-agent prompt carries `Mode: atw`; `human`, the rloq rule (Proposition kept, stop before code).
- `settings.stopRight`: `stop-list`, the stops are the motives of `references/stop-list.md`, read before the first stop decision; `free`, the closed list of rloq.
- `settings.workBranch`: `feature`, the expected-branch rules of Phase 1 step 4; `current`, the Boss commits on the current branch, whatever its name, and switches, creates and merges no branch.
- `settings.pullRequest`: `true`, with `delivery.branch`, `tidy push`, `check forge`, `forge open-pr`, the merge gate and `forge auto-merge` (§Delivery); `false`, none of them.
- `settings.review`: `full`, Phase 7 bis whole; `light`, no reviewman, no verdict, no `check report` (D15).
- `delivery.tidy`: `true`, `harness tidy run` before the review; `false`, no `tidy run`.

§Phase 7 bis and §Delivery lose their `(atw only)`: they run in every run that wrote the file, each step under its setting. The PMF run reaches §Delivery after its To do loop.

§pmf keeps:

- `pmf on` / `pmf off` and their two reply lines; the sentence "Nothing else sets it: no file, variable, argument or earlier session" goes.
- Pick, the To do loop (epicman and tddman only, `feat`/`docs`/`wip` commits), the push of the current branch, the report.
- The report adds, after `Pushed:` or `Not pushed:`, `Rollback: git reset --hard pmf/<epic>/avant — local branch only`, and when the run pushed, `pushed commits need a forced push by Nicolas; boss never forces`. A `warning:` line of `write` is copied as is.

§pmf drops what a setting now carries: the Branch paragraph (moved under `workBranch: current`), `atw` changes nothing (the state carries `rloqAnswer: boss`).

Sub-agents receive their mode through the `Mode: atw` line the Boss writes from `settings.rloqAnswer`; no sub-agent opens `.harness-state.json` (D13).

## Technical Constraints

- Tags live in the common git directory: every linked worktree of a repository sees `pmf/<epic>/avant`, so the second-worktree refusal needs no extra code. `git tag <name>` without `-f` fails on an existing tag: two worktrees racing past their own state file lock still get one winner.
- Lightweight tag only: `push.followTags` pushes annotated tags, never lightweight ones, and no harness command or Boss push names a tag.
- The tag name is checked with `git check-ref-format refs/tags/pmf/<epic>/avant`; HEAD with `git symbolic-ref --quiet HEAD` and `git rev-parse --verify HEAD`.
- Dirty means `git status --porcelain --untracked-files=no` non-empty: `git reset --hard` leaves untracked files alone, and the state file is excluded through `info/exclude`.
- `excludeFromGit` moves after the refusal checks, inside the same `Launch`: a refusal writes no `info/exclude` line.
- Every test that calls `Launch` with `PMF` needs a repository with one commit and an epic (`internal/harness` store tests, `internal/hook` push tests).

## Requirements

Values and switch:

- R-MODESPRESETS-01: `write --preset atw` writes `presets ["atw"]`, `rloqAnswer` boss, `stopRight` stop-list, `workBranch` feature, `pullRequest` true, `review` full, `delivery.tidy` true; `--preset pmf` writes `presets ["atw","pmf"]` with the same autonomy settings and `workBranch` current, `pullRequest` false, `review` light, `delivery.tidy` false.
- R-MODESPRESETS-02: a resume with another preset rewrites `presets`, `settings.*` and `delivery.tidy` only; `batch`, `delivery.merge`, `budgets`, `counters` and `attempts` are kept, and `write` prints `preset: <old> -> <new>`.
- R-MODESPRESETS-03: a resume with the same preset rewrites no preset-owned field.
- R-MODESPRESETS-04: `--epic` is required with `pmf` and refused with `atw`; an unknown preset is refused by the CLI and by `Launch`; each refusal writes nothing.

Rollback tag:

- R-MODESPRESETS-21: a state that ends in PMF has the lightweight local tag `pmf/<epic>/avant`; `Launch` sets it on HEAD when absent and never moves an existing one.
- R-MODESPRESETS-22: a detached HEAD, a HEAD without commit, an invalid tag name, or an existing tag outside the kept cases refuses the launch before any write: no state file change, no tag, no `info/exclude` line.
- R-MODESPRESETS-23: a state write that fails after the tag was set deletes the tag this call created.
- R-MODESPRESETS-24: `write` prints the one-line rollback for every state that ends in PMF, and the `warning:` line when it set the tag with uncommitted tracked changes.
- R-MODESPRESETS-25: a state that ends in ATW never touches a tag; a switch back to ATW keeps the tag.

Readers:

- R-MODESPRESETS-41: the push guard keeps testing `pmf` in `presets`, the only place the code branches on a preset name; a missing state file leaves the hooks inactive.
- R-MODESPRESETS-42: `boss-method` launches `write --preset atw` in a `boss atw` run and `write --preset pmf --epic <epic> --batch <Bn>` in a pmf run, before the run's first commit; `pmf on` and `pmf off` write nothing.
- R-MODESPRESETS-43: each behaviour of `boss-method` listed under its setting reads that setting from `harness read`, never the mode name; §Phase 7 bis and §Delivery run in every run that wrote the file.
- R-MODESPRESETS-44: §pmf keeps only Pick, the To do loop, the push of the current branch and the report, plus the rollback lines of the report; it loses "no file sets it".
- R-MODESPRESETS-45: the stop list, green tests before each commit and the decision register hold in both presets: both write `stopRight` stop-list and `rloqAnswer` boss, and no setting reaches the checker or the register.

## Acceptance Criteria

- AC-MODESPRESETS-1 : Given une épique prête, When Nicolas lance `boss atw <batch>` puis, dans un autre worktree, `boss pmf`, Then ATW écrit les réglages d'autonomie et `presets` vaut `["atw"]`, PMF écrit ceux d'ATW plus ceux de livraison (dont `delivery.tidy` false) et `presets` vaut `["atw","pmf"]`, rien d'autre
- AC-MODESPRESETS-2 : Given un fichier d'état en PMF, When le Boss déroule l'épique, Then les commits vont sur la branche courante, aucune pull request ni porte de merge, aucun rangement des commits, une revue légère, tests verts et registre maintenus, chaque comportement tenant au réglage qui le commande et à aucune consigne propre au mode
- AC-MODESPRESETS-3 : Given une épique en cours sous ATW avec des tentatives consommées, When Nicolas passe à PMF puis revient à ATW sur le même lot, Then à chaque passage seuls `presets`, `settings` et `delivery.tidy` changent, `pmf` entre puis sort de `presets`, compteurs, tentatives, budgets et `delivery.merge` sont conservés, aucun fichier du plugin n'est modifié, l'étiquette reste et le garde de push se referme au retour
- AC-MODESPRESETS-4 : Given un lancement en PMF, When l'épique démarre, Then l'étiquette `pmf/<epic>/avant` est posée sur le HEAD courant avant le premier commit, `write` affiche la commande de retour arrière en une ligne, valable pour la branche locale seulement, et le rapport dit que des commits déjà poussés demandent un push forcé de Nicolas (le Boss ne force jamais)
- AC-MODESPRESETS-6 : Given n'importe quel préréglage, When une épique se déroule, Then les arrêts sur l'irréversible et la sécurité tiennent, aucun commit ne part avec des tests rouges et chaque ruling est au registre de décisions
- AC-MODESPRESETS-7 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : lancement refusé ; étiquette déjà existante sur un nouveau lancement : refus nommant l'étiquette, sans l'écraser ni écrire ; reprise d'un run PMF interrompu sur le même lot : le run reprend, l'étiquette reste en place, aucun refus ; deuxième worktree PMF sur la même épique : refusé par l'étiquette ; worktree sale : l'étiquette est posée sur le dernier commit et le rapport avertit que les changements non commités sont hors du retour arrière ; fichier d'état absent : valeurs normales et hooks inactifs ; préréglage inconnu : refus sans écriture ; develop protégée : le push échoue et l'erreur remonte, Compound ne refuse pas avant
- AC-MODESPRESETS-8 : Given un fichier d'état en PMF puis un en ATW, When un hook voit un push de la branche courante, Then il le laisse passer en PMF et le bloque en ATW, d'après la présence de `pmf` dans `presets`

Edge cases to test:

- ATW, PMF, ATW, then PMF again on the same batch: the second switch to PMF keeps the tag of the first, no refusal.
- Resume with the same preset after a hand edit of `settings.review`: the edit survives.
- Second worktree launched in PMF on the same epic: refused, its state file is not created and the tag keeps its commit.
- A PMF run relaunched with `--reset`, or on a later batch, in the worktree whose state carries `pmf`: the tag is kept, no refusal.
- A state write that fails after the tag was set: no tag left, the next launch is not refused.
- Resume with a switch to PMF on a spent budget: exit 1, stop motive 7, no tag set.
- Push of the current branch with `develop` checked out: let through in PMF, blocked in ATW; on a feature branch the guard lets it through in both, it blocks only protected branches.

## Dependencies

- Depends on: atw-state-file (B6), branch-tidy (B10), merge-gate (B11), forge-auto-merge (B12), all delivered.
- Blocks: harness-replay (B13), which reads the preset of a replayed run from the state file.
