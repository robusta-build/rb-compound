# Architecture: internal/hook

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The logic of the subcommand `hook` of module `go`. It reads the hook event once from stdin and dispatches on `hook_event_name`: `SessionStart` injects the body of `compound-routine` as session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards, which read the state file through package `internal/harness`. It is not the registration of the hooks (package `hooks`), nor the state file itself (package `internal/harness`).

## Diagram

```
  cmd/rb-compound ──library──→ internal/hook
                                   │
                  ┌────────────────┼─────────────────┐
                  ↓                ↓                 ↓
          SessionStart         ATW guards         internal/cli
          (hook.go,            (atw.go,           (Stdio)
           license.go)          status.go)
               │                   │
               ↓                   ↓
   skills/compound-routine   internal/harness
         /SKILL.md           (StateStore, via Deps.Open)
```

## Boundaries

### library API of package `internal/hook`

Client code: `cmd/rb-compound`.

```go
type Env func(key string) (value string, ok bool)
type Draw func() float64
type Deps struct { Env Env; Executable func() (string, error); Draw Draw; Open func(dir string) (harness.StateStore, error) }
Run(stdio cli.Stdio, deps Deps) int
```

- Stdin is the hook event; any other `hook_event_name`, a missing field or a stdin that is not JSON runs `SessionStart`.
- `SessionStart`: exit 0 with one JSON line `{systemMessage?, hookSpecificOutput}`, or exit 1 with one stderr line.
- `Stop`, `SubagentStop`: exit 0, stdout empty to let through, `{decision: "block", reason}` to send back.
- `PreToolUse`: exit 0, stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse.
- A guard that cannot read the state lets through, exit 0, one stderr line.

Internal guards, registered per event, the first block wins:

- `Stop`: `atwTurnEnd`
- `SubagentStop`: `atwTurnEnd`, `atwStatus`
- `PreToolUse`: `atwQuestion`, `atwStatus`, `atwTurnEnd`

## Dependencies

- Depends on: package `internal/cli` (`Stdio`); package `internal/harness` (`StateStore`, `State.Enforced`, `Stop`, `Bump`, `IsValid`); `skills/compound-routine/SKILL.md`; `skills/boss-method/references/stop-list.md` and `atw.md`, named in the reasons it writes.
- Used by: `cmd/rb-compound`, which passes `harness.Open` as `Deps.Open`.
