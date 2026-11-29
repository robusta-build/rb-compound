# Architecture: internal/harness

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The mechanics of the ATW harness for module `go`: the closed list of stop motives, the decision register reader, the state file `.harness-state.json` of a worktree with its fix attempts, the reintegration check of a story and the boundaries gate of an epic. It reads text, the state file, stories, brainstorms, epics, `roadmap.yaml` and git; it parses no command line (package `cmd/rb-compound` does) and registers no hook (package `internal/hook` does).

## Diagram

```
  cmd/rb-compound ──library──→ internal/harness ──library──→ internal/frontmatter
  internal/hook   ──library──→       │
                                     ├──→ .harness-state.json (file, lock)
                                     ├──→ roadmap.yaml, epic files (read)
                                     └──→ git (process)
```

## Boundaries

### library API of package `internal/harness`

Client code: `cmd/rb-compound`, `internal/hook`.

```go
type StopMotive int // 1..7
var ErrInvalidMotive error
IsValid(motive StopMotive) bool
Parse(text string) (StopMotive, error)

type Register struct { Rulings []Ruling; Problems []Problem }
ReadRegister(text string) Register // reads text, never a file

type State struct { Version int; Presets []string; Batch string; Settings Settings; Delivery Delivery; Budgets Budgets; Counters Counters; Attempts []Attempt; Stop *Stop; Finished bool } // Version 2
type Counters struct { FixRounds map[string]int; HookRelaunches int } // FixRounds: rounds spent per bug key
type Attempt struct { Bug string; Round int; Model, Changed, At string } // At: RFC 3339
(State) Enforced() bool
(State) Spent() []Counter // hookRelaunches only
type StateStore interface {
    Read() (State, error)
    Launch(preset Preset, batch string, reset bool) (Launch, error)
    Stop(stop Stop) error
    Finish() error
    Bump(counter Counter) (remaining int, err error) // refuses FixRounds and Minutes
    Attempt(bug, model, changed string) (remaining int, err error) // rounds left for bug
    Update(change func(*State) error) error
}
Open(dir string) (StateStore, error) // resolves the worktree root with git

type RefusalReason string // SameModelNoChange, BudgetExhausted
type SpentCounter struct { Counter Counter; Count, Budget int }
type Refusal struct { Reason RefusalReason; Spent []SpentCounter } // error of Attempt; Unwrap is ErrBudgetExhausted for BudgetExhausted

type ReintegrationReason string // NoReintegrationKey, UnreadableReintegrationKey, ReintegrationOlder, StoryUnchanged
type ReintegrationFailure struct { Story, Brainstorm string; Reason ReintegrationReason }
var ErrNotStory error
BrainstormPath(storyPath string) string
CheckReintegration(storyPath string) ([]ReintegrationFailure, error) // empty: pass

type BoundaryMode string // ReadOnly, ModifiableByThisEpic
type EpicBoundary struct { Title, Kind, Name string; Modes []string; Path string }
ReadEpicBoundaries(epic string) []EpicBoundary // reads text, never a file

type BoundaryReason string // NoMode, UnknownMode, ConflictingModes, NoPath, InvalidPath, UnknownModule, NoBoundary, RoadmapMissing, RoadmapUnreadable, NewModule, ReadOnlyTouched, UndeclaredTouched
type BoundaryFailure struct { Subject string; Reason BoundaryReason; Value string; Files []string }
type BoundariesInput struct { Dir, Epic, Base string }
var ErrNoEpic, ErrSeveralEpics, ErrNotEpic, ErrNoBase error
(BoundaryFailure) Line() string
CheckBoundaries(in BoundariesInput) ([]BoundaryFailure, error) // empty: pass
```

- `Attempt` counts one correction round of a bug in `Counters.FixRounds[bug]` and appends an `Attempt`. It refuses with a `*Refusal`: `BudgetExhausted` when `fixRounds` of the bug, `hookRelaunches` or the minutes without progress reached their budget (every spent counter listed), `SameModelNoChange` when the model repeats the previous round of the bug with an empty or identical `changed`. Minutes without progress run from the earliest attempt not older than the committer date of HEAD. A version 1 file is read with its integer `counters.fixRounds` dropped.
- `CheckReintegration` reads the story, its brainstorm in the same directory (`<name>.brainstorm.md`) and git; never the state file. No brainstorm: pass. The key `reintegration` is read from the story frontmatter; the brainstorm date is its `lastUpdate`. `StoryUnchanged` is reported on git proof only, every git doubt abstains.
- `CheckBoundaries` compares the diff of HEAD against the merge-base with `Base` (default `develop`, else `main`) with the `Mode` and `Path` lines of the epic `## Boundaries` section and the modules of `roadmap.yaml`. The epic is `Epic`, else the one of the branch `epic/<name>` under `features/`, `__done` excluded. Data facts (mode, path, module, roadmap) are reported first and hide the diff facts `ReadOnlyTouched`, `UndeclaredTouched`, `NewModule`. It writes nothing and never reads the state file. The failures are sorted; a missing or ambiguous epic, an unknown base or a non-repository is an error.
- The remaining types and constants (`Cost`, `Confidence`, `Reason`, `Ruling`, `Problem`, `Preset`, `Counter`, `Minutes`, `Stop`, `Settings`, `Delivery`, `Budgets`, `Launch`, `FieldError`, the errors of the state file) are listed in [go](../../go.archi.md).

## Dependencies

- Depends on: package `internal/frontmatter` (`Parse`, `Meta.Get`, `ReadMarker`, `Validate`), used by the reintegration check and the epic lookup of the boundaries gate; `go.yaml.in/yaml/v3`, to read `roadmap.yaml`; the Go standard library; the `git` executable; `skills/boss-method/references/stop-list.md`, read by its test.
- Used by: `cmd/rb-compound` (subcommand `harness`, `hook` passing `Open`), `internal/hook` (`StateStore`, `State.Enforced`, `Stop`, `IsValid`).
