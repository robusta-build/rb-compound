# Architecture: internal/hook

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The logic of the subcommand `hook` of module `go`. It reads the hook event once from stdin and dispatches on `hook_event_name`: `SessionStart` injects the body of `compound-routine` as session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards, which read the state file through package `internal/harness`; `SubagentStart`, `SubagentStop` and `PreToolUse` run the run report guards, which time each sub-agent run and require its report through the `ReportStore` of package `internal/harness`. It is not the registration of the hooks (package `hooks`), nor the state file itself (package `internal/harness`).

## Diagram

```
  cmd/rb-compound ──library──→ internal/hook
                                   │
                  ┌────────────────┼─────────────────┐
                  ↓                ↓                 ↓
          SessionStart       ATW and report        internal/cli
          (hook.go,          guards (atw.go,       (Stdio)
           license.go)       status.go, report.go)
               │                   │
               ↓                   ↓
   skills/compound-routine   internal/harness
         /SKILL.md           (StateStore via Deps.Open,
                              ReportStore via Deps.Reports)
```

## Boundaries

### library API of package `internal/hook`

Client code: `cmd/rb-compound`.

```go
type Env func(key string) (value string, ok bool)
type Draw func() float64
type Deps struct { Env Env; Executable func() (string, error); Draw Draw; Open func(dir string) (harness.StateStore, error); Reports func(dir string) (harness.ReportStore, error); Now func() time.Time }
Run(stdio cli.Stdio, deps Deps) int
```

- Stdin is the hook event; any other `hook_event_name`, a missing field or a stdin that is not JSON runs `SessionStart`.
- `SessionStart`: exit 0 with one JSON line `{systemMessage?, hookSpecificOutput}`, or exit 1 with one stderr line.
- `Stop`, `SubagentStop`: exit 0, stdout empty to let through, `{decision: "block", reason}` to send back.
- `SubagentStart`: exit 0, stdout empty, or `hookSpecificOutput` with `additionalContext` (`Verdict.Context`): the path of the report the sub-agent writes and its fields. Only a Compound sub-agent, Boss excepted, in an enforced run, with `Deps.Reports` set.
- `PreToolUse`: exit 0, stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse.
- A guard that cannot read the state lets through, exit 0, one stderr line.
- A verdict is a `Block` with its `Reason`, or a `Context`; the first guard returning either wins.
- `runReportStart` calls `ReportStore.Begin`. `runReportEnd` runs at the hand-back (`PreToolUse` on `SubagentHandback`) and at the final `SubagentStop`: a valid report gets its measured part (`Complete`); a missing or invalid one is refused with a `Block` while the `hookRelaunches` budget lasts, then replaced by the stub (`Missing`).

Internal guards, registered per event, the first block wins:

- `Stop`: `atwTurnEnd`
- `SubagentStop`: `atwTurnEnd`, `atwStatus`, `runReportEnd`
- `SubagentStart`: `runReportStart`
- `PreToolUse`: `atwQuestion`, `atwStatus`, `atwTurnEnd`, `runReportEnd`

## Dependencies

- Depends on: package `internal/cli` (`Stdio`); package `internal/harness` (`StateStore`, `State.Enforced`, `Stop`, `Bump`, `IsValid`, `ReportStore`, `FieldError`, `ErrNoReport`, `ErrBudgetExhausted`); `skills/compound-routine/SKILL.md`; `skills/boss-method/references/stop-list.md` and `atw.md`, named in the reasons it writes.
- Used by: `cmd/rb-compound`, which passes `harness.Open` as `Deps.Open`.
