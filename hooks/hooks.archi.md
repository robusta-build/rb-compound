# Architecture: hooks

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The registration of the plugin's hooks, in `hooks/hooks.json`: `SessionStart`, `Stop`, `SubagentStart`, `SubagentStop` and `PreToolUse`. It holds no code: the five entries run the same subcommand `hook` of the executable of module `go`, which dispatches on the event. `SessionStart` injects the body of `compound-routine` into the session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards; `SubagentStart`, `SubagentStop` and `PreToolUse` run the run report guards. It is not the hook logic.

## Diagram

```
  Claude Code
      │
      ├─SessionStart───────┐
      ├─Stop───────────────┤
      ├─SubagentStart──────┤  hooks/hooks.json
      ├─SubagentStop───────┤  (5 entries, same handler)
      └─PreToolUse─────────┘
                │
                │ exec, args ["hook"], event on stdin
                ↓
      go/bin/rb-compound hook
      (module `go`, internal/hook)
                │
       ┌────────┴─────────┐
       ↓                  ↓
  SessionStart       ATW and report guards
       │                  │
       ↓                  ↓
  skills/compound-   state file, run reports
  routine/SKILL.md   (internal/harness)
```

## Boundaries

### CLI API of package `hooks`

Client code: Claude Code.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
Stop, no matcher, timeout 10 s
SubagentStart, no matcher, timeout 10 s
SubagentStop, no matcher, timeout 10 s
PreToolUse, matcher AskUserQuestion|SubagentHandback, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook
```

- Five entries, one handler, exec form: no `node`, no shell.
- Output of the hook, by event:
  - `SessionStart`: one JSON line `{systemMessage?, hookSpecificOutput}` on stdout, or exit 1 with one stderr line.
  - `SubagentStart`: stdout empty, or `hookSpecificOutput` with `additionalContext`, the path and fields of the run report the sub-agent writes.
  - `Stop`, `SubagentStop`: stdout empty to let through, `{decision: "block", reason}` to send the agent back to work.
  - `PreToolUse`: stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse the tool.
- The ATW guards and the run report guards let through when no harness state file is enforced.
- Stdout, exit codes and the reminder belong to the subcommand `hook` of module `go`, see the designs `frontmatter-hook`, `atw-stop-hook` and `run-report`.

## Dependencies

- Depends on: module `go`, executable `go/bin/rb-compound`, subcommand `hook`; Claude Code, which expands `${CLAUDE_PLUGIN_ROOT}`.
- Used by: Claude Code sessions that install `rb-compound@robusta-build`, for the main session, the Boss and the Compound sub-agents.
