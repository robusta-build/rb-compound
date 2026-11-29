# Architecture: cmd/rb-compound

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The executable of the plugin, package `main` of module `go`. It registers the subcommands `version`, `frontmatter`, `hook`, `bulker` and `harness` on `internal/cli`. `version` and `harness` live here (`main.go`, `harness.go`); `hook.go` adapts package `internal/hook`, passing `harness.Open`, `harness.OpenReports` and `time.Now`. It is not a library: nothing imports it.

## Diagram

```
  cmd/rb-compound ──→ internal/cli
        ├──→ internal/frontmattercmd
        ├──→ internal/hook ──→ internal/harness
        ├──→ internal/bulker
        └──→ internal/harness ──→ internal/frontmatter
```

## Boundaries

### CLI API of package `cmd/rb-compound`

Client code: the skills and hooks of the plugin, through the entries of `go/bin`.

```
rb-compound version
rb-compound frontmatter migrate|check <target>
rb-compound hook
rb-compound bulker [resolve] <target>
rb-compound harness write|stop|finish|read|bump
rb-compound harness attempt --bug <key> --model <id> [--changed <text>]
rb-compound harness check reintegration <story path>
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
```

- `harness check reintegration` prints one line per failed fact, `<story path>: <reason> (brainstorm <brainstorm path>)`. Exit 0 pass, stdout empty; 1 a fact failed; 5 invalid use, one stderr line. `harness attempt` prints the rounds left for the bug (exit 0), or one stdout line on a refusal (`same-model-no-change`, `budget-exhausted <counter> <n>/<max>`; exit 1); missing `--bug` or `--model` is exit 1 on stderr. The other `harness` commands keep exits 0 to 4. `harness check boundaries` prints one line per failed fact, sorted, `<subject> <reason>[: <files or value>]`. Exit 0 pass, stdout empty; 1 a fact failed; 5 invalid use, one stderr line (unknown flag, epic of the branch absent or ambiguous, not an epic, no base, not a repository). Details in [go](../../go.archi.md).

## Dependencies

- Depends on: `internal/cli`, `internal/frontmattercmd`, `internal/hook`, `internal/bulker`, `internal/harness`.
- Used by: nothing in the code; the skills `frontmatter`, `bulkman-method`, `boss-method` and package `hooks` run the executable.
