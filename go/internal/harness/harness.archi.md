# Architecture: internal/harness

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The mechanics of the ATW harness for module `go`: the closed list of stop motives, the decision register reader, the state file `.harness-state.json` of a worktree, and the reintegration check of a story. It reads text, the state file, stories, brainstorms and git; it parses no command line (package `cmd/rb-compound` does) and registers no hook (package `internal/hook` does).

## Diagram

```
  cmd/rb-compound ──library──→ internal/harness ──library──→ internal/frontmatter
  internal/hook   ──library──→       │
                                     ├──→ .harness-state.json (file, lock)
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

type State struct { Version int; Presets []string; Batch string; Settings Settings; Delivery Delivery; Budgets Budgets; Counters Counters; Stop *Stop; Finished bool }
(State) Enforced() bool
(State) Spent() []Counter
type StateStore interface {
    Read() (State, error)
    Launch(preset Preset, batch string, reset bool) (Launch, error)
    Stop(stop Stop) error
    Finish() error
    Bump(counter Counter) (remaining int, err error)
    Update(change func(*State) error) error
}
Open(dir string) (StateStore, error) // resolves the worktree root with git

type ReintegrationReason string // NoReintegrationKey, UnreadableReintegrationKey, ReintegrationOlder, StoryUnchanged
type ReintegrationFailure struct { Story, Brainstorm string; Reason ReintegrationReason }
var ErrNotStory error
BrainstormPath(storyPath string) string
CheckReintegration(storyPath string) ([]ReintegrationFailure, error) // empty: pass
```

- `CheckReintegration` reads the story, its brainstorm in the same directory (`<name>.brainstorm.md`) and git; never the state file. No brainstorm: pass. The key `reintegration` is read from the story frontmatter; the brainstorm date is its `lastUpdate`. `StoryUnchanged` is reported on git proof only, every git doubt abstains.
- The remaining types and constants (`Cost`, `Confidence`, `Reason`, `Ruling`, `Problem`, `Preset`, `Counter`, `Stop`, `Settings`, `Delivery`, `Budgets`, `Counters`, `Launch`, `FieldError`, the errors of the state file) are listed in [go](../../go.archi.md).

## Dependencies

- Depends on: package `internal/frontmatter` (`Parse`, `Meta.Get`, `ReadMarker`, `Validate`), used by the reintegration check only; the Go standard library; the `git` executable; `skills/boss-method/references/stop-list.md`, read by its test.
- Used by: `cmd/rb-compound` (subcommand `harness`, `hook` passing `Open`), `internal/hook` (`StateStore`, `State.Enforced`, `Stop`, `IsValid`).
