# Architecture: hooks

**Last updated:** 2026-11-28
**Kind:** package

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The registration of the plugin's `SessionStart` hook, in `hooks/hooks.json`. It holds no code: the hook runs the subcommand `hook` of the executable of module `go`, which injects the body of `compound-routine` into the session context and draws the free-version reminder. It is not the hook logic.

## Diagram

```
  Claude Code ──SessionStart──→ hooks/hooks.json
                                      │
                                      │ exec, args ["hook"]
                                      ↓
                          go/bin/rb-compound hook
                          (module `go`, internal/hook)
                                      │
                                      ↓
                    skills/compound-routine/SKILL.md
```

## Boundaries

### CLI API of package `hooks`

Client code: Claude Code.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook
```

- One handler, exec form: no `node`, no shell.
- Stdout, exit codes and the reminder belong to the subcommand `hook` of module `go`, see the design `frontmatter-hook`.

## Dependencies

- Depends on: module `go`, executable `go/bin/rb-compound`, subcommand `hook`; Claude Code, which expands `${CLAUDE_PLUGIN_ROOT}`.
- Used by: Claude Code sessions that install `rb-compound@robusta-build`.
