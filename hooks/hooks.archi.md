# Architecture: hooks

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The registration of the plugin's hooks, in `hooks/hooks.json`: `SessionStart`, `Stop`, `SubagentStop` and `PreToolUse`. It holds no code: the four entries run the same subcommand `hook` of the executable of module `go`, which dispatches on the event. `SessionStart` injects the body of `compound-routine` into the session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards. It is not the hook logic.

## Diagram

```
  Claude Code
      │
      ├─SessionStart───────┐
      ├─Stop───────────────┤
      ├─SubagentStop───────┤  hooks/hooks.json
      └─PreToolUse─────────┘  (4 entries, same handler)
                │
                │ exec, args ["hook"], event on stdin
                ↓
      go/bin/rb-compound hook
      (module `go`, internal/hook)
                │
       ┌────────┴─────────┐
       ↓                  ↓
  SessionStart       ATW guards
       │                  │
       ↓                  ↓
  skills/compound-   state file
  routine/SKILL.md   (internal/harness)
```

## Boundaries

### CLI API of package `hooks`

Client code: Claude Code.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
Stop, no matcher, timeout 10 s
SubagentStop, no matcher, timeout 10 s
PreToolUse, matcher AskUserQuestion|SubagentHandback, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook
```

- Four entries, one handler, exec form: no `node`, no shell.
- Output of the hook, by event:
  - `SessionStart`: one JSON line `{systemMessage?, hookSpecificOutput}` on stdout, or exit 1 with one stderr line.
  - `Stop`, `SubagentStop`: stdout empty to let through, `{decision: "block", reason}` to send the agent back to work.
  - `PreToolUse`: stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse the tool.
- The ATW guards let through when no harness state file is enforced.
- Stdout, exit codes and the reminder belong to the subcommand `hook` of module `go`, see the designs `frontmatter-hook` and `atw-stop-hook`.

## Dependencies

- Depends on: module `go`, executable `go/bin/rb-compound`, subcommand `hook`; Claude Code, which expands `${CLAUDE_PLUGIN_ROOT}`.
- Used by: Claude Code sessions that install `rb-compound@robusta-build`, for the main session, the Boss and the Compound sub-agents.
