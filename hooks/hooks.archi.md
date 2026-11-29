# Architecture: hooks

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The registration of the plugin's hooks, in `hooks/hooks.json`: `SessionStart`, `Stop`, `SubagentStart`, `SubagentStop`, `PreToolUse` (two matchers) and `PermissionDenied`. It also ships `permissions.template.json`, the permission model Nicolas copies by hand into his settings, documented in `hooks/README.md`. It holds no code: the seven entries run the same subcommand `hook` of the executable of module `go`, which dispatches on the event. `SessionStart` injects the body of `compound-routine` into the session context and draws the free-version reminder; `Stop`, `SubagentStop` and `PreToolUse` run the ATW guards; `SubagentStart`, `SubagentStop` and `PreToolUse` run the run report guards; `PreToolUse` on `Bash` and `PowerShell` runs the push guard; `PermissionDenied` feeds the refusal journal. It is not the hook logic.

## Diagram

```
  Claude Code
      │
      ├─SessionStart───────┐
      ├─Stop───────────────┤
      ├─SubagentStart──────┤  hooks/hooks.json
      ├─SubagentStop───────┤  (7 entries, same handler)
      ├─PreToolUse (x2)────┤
      └─PermissionDenied───┘
                │
                │ exec, args ["hook"], event on stdin
                ↓
      go/bin/rb-compound hook
      (module `go`, internal/hook)
                │
       ┌────────┴─────────┐
       ↓                  ↓
  SessionStart       ATW, report and push guards,
       │             refusal journal
       ↓                  │
  skills/compound-        ↓
  routine/SKILL.md   state file, run reports,
                     journal (internal/harness)
```

## Boundaries

### Permission template of package `hooks`

Client code: Nicolas, who merges it by hand into `~/.claude/settings.json`.

```
permissions.template.json
  allow: read-only git commands, git add, git commit, for Bash and PowerShell
  deny:  git push to develop, main, master; --all; --mirror, for Bash and PowerShell
rb-compound harness check permissions   exit 0 conforming, exit 1 one line per gap
```

- No rule allows `git push`; a prefix rule does not stop `git -C <dir> push`, the push guard of the hook does.

### CLI API of package `hooks`

Client code: Claude Code.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
Stop, no matcher, timeout 10 s
SubagentStart, no matcher, timeout 10 s
SubagentStop, no matcher, timeout 10 s
PreToolUse, matcher AskUserQuestion|SubagentHandback, timeout 10 s
PreToolUse, matcher Bash|PowerShell, timeout 10 s
PermissionDenied, no matcher, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook
```

- Seven entries, one handler, exec form: no `node`, no shell.
- Output of the hook, by event:
  - `SessionStart`: one JSON line `{systemMessage?, hookSpecificOutput}` on stdout, or exit 1 with one stderr line.
  - `SubagentStart`: stdout empty, or `hookSpecificOutput` with `additionalContext`, the path and fields of the run report the sub-agent writes.
  - `Stop`, `SubagentStop`: stdout empty to let through, `{decision: "block", reason}` to send the agent back to work.
  - `PreToolUse`: stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse the tool. On `Bash` and `PowerShell`, the refusal is of a push to develop, main or master, or of a push whose target is not a literal branch name.
  - `PermissionDenied`: stdout empty; each refusal of the auto mode classifier is appended to `.harness-denied.jsonl`.
- The ATW guards and the run report guards let through when no harness state file is enforced; a state file that cannot be read applies the push guard.
- Stdout, exit codes and the reminder belong to the subcommand `hook` of module `go`, see the designs `frontmatter-hook`, `atw-stop-hook`, `run-report` and `permission-guard`.

## Dependencies

- Depends on: module `go`, executable `go/bin/rb-compound`, subcommands `hook` and `harness`; Claude Code, which expands `${CLAUDE_PLUGIN_ROOT}`.
- Used by: Claude Code sessions that install `rb-compound@robusta-build`, for the main session, the Boss and the Compound sub-agents.
