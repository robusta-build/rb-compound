# Architecture: cmd/rb-compound

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The executable of the plugin, package `main` of module `go`. It registers the subcommands `version`, `frontmatter`, `hook`, `bulker` and `harness` on `internal/cli`. `version` and `harness` live here (`main.go`, `harness.go`, and `harness_replay.go` for `harness replay`); `hook.go` adapts package `internal/hook`, passing `harness.Open`, `harness.OpenReports`, `harness.OpenJournal`, `os.Executable`, `rand.Float64`, `os.LookupEnv` and `time.Now`. It is not a library: nothing imports it.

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
rb-compound harness write [--reset] --preset atw|pmf --batch <batch> [--epic <epic>] [--deliver <branch>]
rb-compound harness stop|finish|read|bump
rb-compound harness attempt --bug <key> --model <id> [--changed <text>]
rb-compound harness check reintegration <story path>
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
rb-compound harness check report [--epic <path>]
rb-compound harness check verdict
rb-compound harness check clean
rb-compound harness check tree --before <commit> --after <commit>
rb-compound harness check permissions
rb-compound harness check gate [--epic <path>] [--wait <seconds>]
rb-compound harness check forge [github|gitlab]
rb-compound harness forge open-pr [--epic <path>]
rb-compound harness forge auto-merge [--cancel]
rb-compound harness verdict write   # two judgements on stdin
rb-compound harness tidy run|push
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]
rb-compound harness replay report --dir <replay dir> [--transcript <file>]
rb-compound harness replay compare <before.json> <after.json>
```

- `harness check reintegration` prints one line per failed fact, `<story path>: <reason> (brainstorm <brainstorm path>)`. Exit 0 pass, stdout empty; 1 a fact failed; 5 invalid use, one stderr line. `harness attempt` prints the rounds left for the bug (exit 0), or one stdout line on a refusal (`same-model-no-change`, `budget-exhausted <counter> <n>/<max>`; exit 1); missing `--bug` or `--model` is exit 1 on stderr. The other `harness` commands keep exits 0 to 4. `harness check boundaries` reads the `Mode` and `Path` lines only, the longest `Path` containing a touched file deciding its block, and prints one line per failed fact, sorted, `<subject> <reason>[: <files or value>]`. Exit 0 pass, stdout empty; 1 a fact failed; 5 invalid use, one stderr line (unknown flag, epic of the branch absent or ambiguous, not an epic, no base, not a repository). `harness check report` prints one line per failed fact, or `empty review` on an empty net diff; exit 0 pass, 1 a fact failed, 5 invalid use. `harness check verdict` prints `missing`, `stale` or `fail` as its first line when the verdict is not a pass on the current HEAD; exit 0 only on pass, 1 otherwise, 5 invalid use. `harness check clean` prints one tracked path per line that differs from HEAD, staged or not, writes nothing, ignores untracked and ignored files; exit 0 clean, 1 paths listed, 5 invalid use (unknown argument, not a repository). `harness check tree` prints one path per line; exit 0 pass, 1 paths listed, 5 invalid use. `harness check permissions` reads the settings of the config dir and of the project against `hooks/permissions.template.json`, prints one line per missing rule or extra push allow, writes nothing; exit 0 pass, 1 lines printed, 5 invalid use (unknown argument, plugin folder or home not found). `harness check gate` evaluates ci, reviewer, boundaries and registry against HEAD, prints one `<check>: <reason>[ <detail>]` line per failed condition, writes nothing; exit 0 pass with empty stdout, 1 a condition failed, 2 only the CI is pending, 5 invalid use (unknown flag, `--wait` not a non-negative integer); `--wait` evaluates again every 30 s while the CI is pending or has no run. `harness check forge` prints one `<setting>: <state>[ <detail>]` line per missing or unreadable setting of the forge, writes nothing; exit 0 pass with empty stdout, 1 lines printed, 5 invalid use. `harness forge open-pr` and `harness forge auto-merge` print one outcome line (`opened|reused #<n> <url>`, `requested|armed|cancelled|not armed #<n> <mergeable>`; exit 0) or one `refused: <reason>[ <value>]` line on stdout (exit 1); invalid use is exit 5. `harnessCommand` carries a `harness.CIReader` and a `harness.Forge`, nil meaning the reader and the adapter of the forge of origin. `harness tidy run` prints the sha before (exit 0); `harness tidy push` prints `pushed <remote> <branch> <head>`; on a failure both print the failure lines on stdout (exit 1), invalid use is exit 5. `harness write --deliver <branch>` sets `delivery.branch`; refused with `--preset pmf` (exit 1). `harness write --epic <epic>` is required with `--preset pmf` and refused with `--preset atw`; it names the rollback tag `pmf/<epic>/avant`. `harness write` prints a first line `fresh|resumed|reset <batch>` or `replaced <old> by <batch>`, then `preset: <old> -> <new>` on a switching resume, `rollback: git reset --hard <tag>` when the state ends in PMF, and `warning: uncommitted changes are outside the rollback` when the call set the tag on a dirty tree. A refused launch (invalid preset or epic, detached HEAD, no commit, existing tag) is exit 1 with one stderr line and writes nothing. `harness replay run` prepares a replay clone and prints `replay:`, `clone:`, `transcript:`, `command:`, `report:` and `remove:` lines (exit 0), launching nothing; a refusal is one line on stdout (exit 1); `--budget` must be a decimal greater than 0. `harness replay report` writes the report of the replay dir (default transcript `<dir>/transcript.jsonl`) and prints its path (exit 0). `harness replay compare` prints the `boss` line and one line per measure, then one `fail: <reason>` line per regression (`out-of-list rose`, `incomplete <path>`); exit 0 pass, 1 a fail line, and two reports of different epics are invalid use. Every other replay failure (unknown flag, missing argument, unreadable dir or report) is exit 5 on stderr. `harness verdict write` prints the head sha it stamped (exit 0); a malformed input or a missing repository is a failure on stderr (exit 1 to 4). Details in [go](../../go.archi.md).

## Dependencies

- Depends on: `internal/cli`, `internal/frontmattercmd`, `internal/hook`, `internal/bulker`, `internal/harness`.
- Used by: nothing in the code; the skills `frontmatter`, `bulkman-method`, `boss-method` and package `hooks` run the executable.
