# Architecture: internal/hook

**Last updated:** 2026-11-30
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The logic of the subcommand `hook` of module `go`. It reads the hook event once from stdin and dispatches on `hook_event_name`: `SessionStart` injects the body of `compound-routine` as session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards, which read the state file through package `internal/harness`; `SubagentStart`, `SubagentStop` and `PreToolUse` run the run report guards, which time each sub-agent run and require its report through the `ReportStore` of package `internal/harness`; `PreToolUse` on `Bash` and `PowerShell` runs the push guard, which refuses a push to a protected branch while an ATW run binds the worktree; `PermissionDenied` appends the refusal of the auto mode classifier to the refusal journal. It is not the registration of the hooks (package `hooks`), nor the state file itself (package `internal/harness`).

## Diagram

```
  cmd/rbc ──library──→ internal/hook
                                   │
                  ┌────────────────┼─────────────────┐
                  ↓                ↓                 ↓
          SessionStart       ATW, report and       internal/cli
          (hook.go,          push guards (atw.go,  (Stdio)
           license.go)       status.go, report.go,
               │             push.go, shell.go)
               ↓                   │
   skills/compound-routine         ↓
         /SKILL.md           internal/harness
                             (StateStore via Deps.Open,
                              ReportStore via Deps.Reports,
                              RefusalJournal via Deps.Journal)
```

## Boundaries

### library API of package `internal/hook`

Client code: `cmd/rbc`.

```go
type Env func(key string) (value string, ok bool)
type Draw func() float64
type Deps struct { Env Env; Executable func() (string, error); Draw Draw; Open func(dir string) (harness.StateStore, error); Reports func(dir string) (harness.ReportStore, error); Journal func(dir string) (harness.RefusalJournal, error); Now func() time.Time }
Run(stdio cli.Stdio, deps Deps) int
```

- Stdin is the hook event; any other `hook_event_name`, a missing field or a stdin that is not JSON runs `SessionStart`.
- `SessionStart`: exit 0 with one JSON line `{systemMessage?, hookSpecificOutput}`, or exit 1 with one stderr line.
- `Stop`, `SubagentStop`: exit 0, stdout empty to let through, `{decision: "block", reason}` to send back.
- `SubagentStart`: exit 0, stdout empty, or `hookSpecificOutput` with `additionalContext` (`Verdict.Context`): the path of the report the sub-agent writes and its fields. Only a Compound sub-agent, Boss excepted, in an enforced run, with `Deps.Reports` set.
- `PreToolUse`: exit 0, stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse.
- `PreToolUse` with `tool_name` `Bash` or `PowerShell`: handled by `runPushGuard` alone, before the guards of the event. Exit 0, stdout empty to let through, `permissionDecision: "deny"` for a push of a protected branch. The guard binds only when the state file of the worktree of `cwd` exists, is not finished and does not carry the preset `pmf`; the command is read by the shell reader (`shell.go`), never run. Each refusal is appended to the journal (`SourceGuard`).
- ATW guards bind the session that owns the run: `claimRun` gives an ownerless enforced state to the `session_id` of the first guarded event, `isBound` then lets through the main session of any other `session_id`. An event without `session_id` binds as an ownerless run.
- `PermissionDenied`: `runPermissionDenied` appends the refusal of the classifier (`SourceClassifier`, `tool_input.command` or `tool_input`, `reason`) and never changes the decision. Exit 0, stdout empty. Nothing is written when `Deps.Journal` is nil.
- `Event` carries `ToolName`, `ToolInput` and `Reason` for these two events.
- A guard that cannot read the state lets through, exit 0, one stderr line.
- A verdict is a `Block` with its `Reason`, or a `Context`; the first guard returning either wins.
- `runReportStart` calls `ReportStore.Begin`. `runReportEnd` runs at the hand-back (`PreToolUse` on `SubagentHandback`) and at the final `SubagentStop`: a valid report gets its measured part (`Complete`); a missing or invalid one is refused with a `Block` while the `hookRelaunches` budget lasts, then replaced by the stub (`Missing`).

Internal guards, registered per event, the first block wins:

- `Stop`: `atwTurnEnd`, which syncs the stories and lets the turn end on `RunOver`; `atwQuestion` does the same for the question tool. No other event syncs.
- `SubagentStop`: `atwTurnEnd`, `atwStatus`, `runReportEnd`
- `SubagentStart`: `runReportStart`
- `PreToolUse` (other tools): `atwQuestion`, `atwStatus`, `atwTurnEnd`, `runReportEnd`

## Dependencies

- Depends on: package `internal/cli` (`Stdio`); package `internal/harness` (`StateStore`, `State.Enforced`, `Stop`, `Bump`, `IsValid`, `ReportStore`, `FieldError`, `ErrNoReport`, `ErrBudgetExhausted`, `RefusalJournal`, `RefusalLine`, `RefusalSource`, `ErrNotRepository`, `ErrAbsent`, `PMF`); `git` (`symbolic-ref`, to read the current branch); `skills/compound-routine/SKILL.md`; `agents/boss.md`, whose Stop list section is named in the reasons it writes.
- Used by: `cmd/rbc`, which passes `harness.Open` as `Deps.Open` and `harness.OpenJournal` as `Deps.Journal`.
