---
lastUpdate: '2026-11-30'
feature: remove-boundaries-gate
infix: REMOVEGATE
status: IMPLEMENTED
statusDate: '2026-11-30'
commit: '96d29e2'
sources: '[story](remove-boundaries-gate.story.md), [brainstorm](remove-boundaries-gate.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: Remove the boundaries gate and the epic modes

Status note: validated by boss atw

## Goal

Delete `rbc harness check boundaries`, its `boundaries` reason in `check report` and its `boundaries:` line in `check gate`, and every rule that reads a `Mode :`, `Path :` or `— unchanged` line of an epic. The epic lookup the gate shared with `report`, `gate` and `forge` survives in its own file. In atw the fix loop always runs; motive 5 keeps its number and narrows to a fix that must change another epic's code. Why: [story](remove-boundaries-gate.story.md).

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

Client code: `agents/boss.md`, `references/boss/delivery.md`, `skills/compound-routine/references/fix-loop.md`.

```
rbc harness check boundaries [any argument]
    // removed. Falls to the unknown-check branch: exit 5, stdout empty,
    // stderr `rbc harness: unknown check "boundaries"`
rbc harness check
    // usage line without `harness check boundaries ...`; exit 5 unchanged
rbc harness check report [--epic <path>]
    // exit 0 pass, 1 a line printed, 5 invalid use: unchanged
    // stdout: the groups empty review, report, diff, story, AC, in this order; no `boundaries:` group
rbc harness check gate [--epic <path>] [--wait <seconds>]
    // evaluates ci, reviewer, registry, in this order; no `boundaries:` line
    // exit codes unchanged
```

Guarantees:

- `report` and `gate` find the epic exactly as today: `--epic` when given, else the single `*.epic.md` of `features/` outside `__done` whose `epic` key, or file name, matches the branch `epic/<name>`.
- An epic body is never parsed for `Mode :` or `Path :` lines: such lines are prose, and an epic carrying them gives the same output as one without.
- Errors unchanged: no epic, several epics, `--epic` not an epic, no base ref, not a repository; same exit codes, same stderr lines.

### library API of package `harness` in module `go` — modified

Client code: package `main` in `go/cmd/rbc`.

Removed, with their tests:

```ts
// CheckBoundaries(in: BoundariesInput): BoundaryFailure[]
// type BoundariesInput, BoundaryFailure, BoundaryReason, BoundaryMode, EpicBoundary
// ReadEpicBoundaries(epic: string): EpicBoundary[]
```

Kept, narrowed:

```ts
type GateCheck = "ci" | "reviewer" | "registry"          // GateBoundaries removed
type ReviewReason = EmptyReview | ReportMissing | ReportInvalid | ReportedUnchanged
  | Unreported | StoryNoInfix | StoryNoAC | ACNotCited   // BoundariesFailed removed
type StopMotive = 1 | 2 | 3 | 4 | 5 | 6 | 7              // unchanged; 5 keeps BrokenEpicBoundary

interface Harness {
  CheckReport(in: ReviewInput): ReviewFailure[]     // signature unchanged
  CheckGate(in: GateInput): Gate                    // signature unchanged
  OpenPullRequest(in: ForgeInput): ForgeResult      // signature unchanged, same epic lookup
}
// errors kept: ErrNoEpic, ErrSeveralEpics, ErrNotEpic, ErrNoBase
```

Client code, in `go/cmd/rbc/harness.go`:

```ts
import { harness } from "internal/harness";

const gate = harness.CheckGate({ Dir: dir, Epic: flags["--epic"], CI: null, Wait: wait });
gate.Lines.forEach(line => print(line.String()));   // never a `boundaries:` line
```

### library API of package `skills` — modified

Client code: epicman, storyman, designman, archiman (notation); boss and fixman (fix loop).

```ts
// skills/boundaries/SKILL.md: one head line grammar for every document
type BlockHead = `### ${Kind} API of ${Owner} \`${string}\` — ${"new" | "modified"}`
// epic, story and design blocks alike: no `Mode :`, no `Path :`, no `— unchanged`
// the overview figure stays mandatory in an epic

// skills/compound-routine/references/fix-loop.md
interface FixLoopEntry {
  /** every ATW run; no condition on the epic's text */
  runs(): true
  /** in scope unless the correction must change another epic's code; reading it keeps it in scope */
  inScope(bug: Bug): boolean
}
```

### library API of package `references` — modified

Client code: epicman (template), boss (delivery).

```ts
// references/epicman/epic.template.md: the Boundaries placeholder without the Mode / Path sentence
// references/boss/delivery.md:
//   check report exit 1: every line is a review failure, one fix entry per line
//   review failure, `ci: failed`, `reviewer: fail`: the fix loop, no `Mode :` condition
//   gate stop lines: `registry: touches-outside` 3; malformed, duplicates, `ci: unreadable`, `ci: no run for` 7
```

### library API of package `agents` — modified

Client code: the boss run, the epicman runs.

```ts
// boss.md Phase 6 step 4: the gate is gone; the sentence on a story or design boundary change stays
// boss.md Phase 6 step 5: in atw, red tests after the two retries enter the fix loop, no condition
// boss.md Stop list, motive 5: "a fix that requires changing another epic's code, not one that only reads it"
// boss.md Stop list, motive 7 rule: no branch on a `Mode :` line
// epicman.md: the paragraph on Mode / Path / `— unchanged` deleted
```

## Technical Constraints

- `go run ./cmd/build check`, run from `go/`, is the green bar (build, vet, tests).
- `TestStopListFileMatchesConstants` reads `agents/boss.md` §Stop list: seven lines `N. <title> — <description>`, numbered 1 to 7. Motive 5 keeps its title and this shape.
- The test helpers of `boundaries_test.go` (`mkdirPut`, `wantLines`, `newScene`, `epicText`, `block`, `scene`) are used by `gate_test.go`, `review_test.go`, `forge_test.go`, `tidy_test.go` and `verdict_test.go`: they leave with the file only after moving.
- The run that implements this story applies the old Phase 6 step 4 with the installed `rbc`. Its gate passes on this diff: the agent-iteration epic declares `agents`, `references`, `skills` and `go` modifiable, and `features/` sits under no `Path :`.

## Requirements

Module `go`:

- R-REMOVEGATE-01: `harness check` routes no `boundaries` argument; `check boundaries` falls to the unknown-check error (exit 5), and `checkUsage` no longer names it.
- R-REMOVEGATE-02: `boundaries.go`, `boundaries_epic.go` and `boundaries_test.go` are deleted, with `CheckBoundaries`, `BoundariesInput`, `BoundaryFailure`, `BoundaryReason`, `BoundaryMode`, `EpicBoundary`, `ReadEpicBoundaries`, `epicCarriesMode` and the `checkBoundaries` method of `go/cmd/rbc/harness.go` and its tests.
- R-REMOVEGATE-03: a new file `go/internal/harness/epic.go` holds, with unchanged behaviour, the epic lookup (`resolveEpic`, `epicsNamed`, `relativeTo`), the git helpers still called elsewhere (`mergeBase` by review and tidy, `gitList` by review, `uniqueSorted` by tidy) and the errors `ErrNoEpic`, `ErrSeveralEpics`, `ErrNotEpic`, `ErrNoBase`. `resolveEpic` takes the directory and the `--epic` value instead of a `BoundariesInput`; `review.go`, `gate.go` and `forge.go` call it that way.
- R-REMOVEGATE-04: `CheckReport` loses `BoundariesFailed` and `boundariesFacts`; its other lines and their order do not change.
- R-REMOVEGATE-05: `CheckGate` loses `GateBoundaries` and the epic read that only served it; it evaluates `ci`, `reviewer`, `registry` in this order.
- R-REMOVEGATE-06: the shared test helpers and the lookup tests (`--epic` not an epic, several epics, no epic, off an epic branch, not a repository, no base, develop preferred to main) move to `epic_test.go`, driven through `resolveEpic` and `mergeBase`.
- R-REMOVEGATE-07: the `Design:` entries pointing at the boundaries-gate design leave `go/cmd/rbc/harness.go`, `go/cmd/rbc/main.go` and `go/internal/harness/stopmotive.go`; `stopmotive.go` and `harness.go` cite this design and its requirements instead.
- R-REMOVEGATE-08: `StopMotive` stays 1 to 7, `BrokenEpicBoundary` = 5; a state file or a decision register written before the removal reads unchanged.

Notation:

- R-REMOVEGATE-21: `skills/boundaries/SKILL.md` loses its section "In an epic only…": no mode, no path, no `— unchanged`. The overview figure rule ("An epic always carries one") stays.
- R-REMOVEGATE-22: `agents/epicman.md` loses its paragraph on `Mode :`, `Path :`, `— unchanged` and `rbc harness check boundaries`; the Boundaries placeholder of `references/epicman/epic.template.md` loses its Mode / Path sentence and keeps the rest.

Boss:

- R-REMOVEGATE-41: Phase 6 step 4 keeps only its last sentence, the story or design boundary change that boss decides alone; the step numbering does not move.
- R-REMOVEGATE-42: Phase 6 step 5: in atw, tests still red after the two retries enter the fix loop instead of stopping, with no condition on the epic; nothing in the report names a skipped gate.
- R-REMOVEGATE-43: motive 5 reads `5. Unplanned epic boundary that breaks — a fix that requires changing another epic's code, not one that only reads it`, without the delivery `boundaries:` clause.
- R-REMOVEGATE-44: the motive 7 rule drops both `Mode :` branches: in ATW, red tests and a failed review enter the fix loop and stop on motive 7 once its budget is exhausted; the nicolas rung, an agent BLOCKED, the design check still failing and a submit that stops remain motive 7.

Fix loop:

- R-REMOVEGATE-61: `fix-loop.md` loses its On and Off rules: the loop runs in every ATW run.
- R-REMOVEGATE-62: entry: a bug is in scope unless its correction must change another epic's code, judged by the Boss; tests still red after the Phase 6 relaunches, any line of a failed `harness check report` and a gap line of a `fail` verdict are bugs in scope.
- R-REMOVEGATE-63: the `check boundaries` call after each attempt is deleted; the out-of-scope rule ends with "a correction that requires changing another epic's code is motive 5, never one more attempt".

Delivery:

- R-REMOVEGATE-81: `references/boss/delivery.md` step 1: every line of a failed `check report` is a review failure, one fix entry per line; no `boundaries:` line stops the run.
- R-REMOVEGATE-82: a review failure, `ci: failed` and `reviewer: fail` enter the fix loop with no `Mode :` condition; gate rule 1 loses `boundaries:` 5; the motive 7 paragraph loses its "epic without a `Mode :` line" branch.

Epic harness-mechanics:

- R-REMOVEGATE-101: in `features/harness-mechanics/harness-mechanics.epic.md`, the line "Les hooks lancent `node` sans shell…" says the hooks launch the Go executable `rbc hook` (`hooks/hooks.json`), without shell or dependency, on Windows, macOS and Linux; both `//TODO:` lines are deleted; nothing else in the file changes.
- R-REMOVEGATE-102: unchanged: `Mode: atw` on prompt line 1, the "read-only" of docman, archiman and the read-only agents, `__done/`, `__future/boundaries-gate/`, the bulks, and every features/ document other than `harness-mechanics.epic.md`.

Search (D19):

- R-REMOVEGATE-121: the AC-REMOVEGATE-5 search reads the epic line formats, not the bare literals: `Mode :` or `Path :` at line start, `— unchanged` on a `###` head line, `modifiable-by-this-epic`, `check boundaries`. A Go identifier such as `byPath :=` is not a match.
- R-REMOVEGATE-122: the Go test fixtures that model a legacy epic for AC-REMOVEGATE-1 and AC-REMOVEGATE-6 keep their `Mode : read-only` and `Path :` lines written whole, and the search exempts them.

## Acceptance Criteria

- AC-REMOVEGATE-1 : Given l'exécutable `rbc`, When on lance `rbc harness check boundaries`, Then la sous-commande n'existe plus ; `harness check report` et `harness check gate` n'écrivent plus de ligne `boundaries:` et trouvent toujours l'epic de la branche, y compris une epic qui porte encore des lignes `Mode : read-only`, sans erreur.
- AC-REMOVEGATE-2 : Given une epic écrite ou mise à jour par epicman, When on lit sa section `## Boundaries`, Then ses blocs ont la forme de ceux d'une story : ni `Mode :`, ni `Path :`, ni `— unchanged`, et la figure d'ensemble reste.
- AC-REMOVEGATE-3 : Given un run du Boss sur une epic, When le code d'une story est terminé, Then aucune porte boundaries ne tourne et le rapport ne mentionne plus de porte sautée faute de ligne `Mode :`.
- AC-REMOVEGATE-4 : Given un run atw aux tests rouges après les relances, à la revue ou à la CI en échec, When le Boss choisit entre la boucle de correction et l'arrêt, Then la boucle de correction tourne toujours, sans condition sur une ligne `Mode :` ; elle s'arrête au motif 5 quand la correction exige de changer le code d'une autre epic, pas quand elle ne fait que le lire.
- AC-REMOVEGATE-5 : Given le plugin vivant, When on cherche `modifiable-by-this-epic`, `Mode : read-only`, `Path :`, `— unchanged`, `check boundaries` ou une condition sur une ligne `Mode :` dans `agents/`, `skills/`, `references/`, `go/`, `README.md` et les fichiers archi, Then rien ne reste, et `go run ./cmd/build check` est vert.
- AC-REMOVEGATE-6 : Given les cas limites, When ils sont rejoués, Then une epic qui porte encore des lignes `Mode :` ou `Path :` se lit sans erreur, ces lignes étant de la prose ; un run commencé avant le retrait reprend sans erreur avec son registre de décisions, la numérotation des motifs ne bougeant pas ; `Mode: atw` et le « read-only » des agents sont inchangés ; `__done/`, `__future/boundaries-gate/`, les bulks et les documents de features/ hors `harness-mechanics.epic.md` ne bougent pas.

Edge cases to test:

- An epic whose Boundaries carry `Mode : read-only` and `Path : go` blocks, with a committed change under `go/`: `check report` and `check gate` find it, print no `boundaries:` line, no error.
- `rbc harness check boundaries`, bare and with `--epic` or `--base`: exit 5, stdout empty.
- A state file holding a motive 5 stop and a decision register citing motive 5, written before the removal: read without error.
- A correction that reads another epic's code but changes only this epic's: fix loop, no stop. One that must change another epic's code: motive 5.

## Dependencies

- Blocks: agent-levels (batch B7 of the epic), then the stories that edit the same Boss and fix-loop lines (story Dep 1 to 4: drop-batches, submit-with-fix, definition-of-done), sequenced after this one by the epic batch plan.
- Documentation: the archi files and `go/internal/harness/README.md` still name `check boundaries`, `BoundariesInput` and the `boundaries:` gate line; AC-REMOVEGATE-5 holds only once docman has run the story's Documentation updates.
