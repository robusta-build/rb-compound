# Architecture: cmd/rbc

**Last updated:** 2026-11-30
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The executable of the plugin, package `main` of module `go`. It registers the subcommands `version`, `frontmatter`, `hook`, `bulker` and `harness` on `internal/cli`. `version` and `harness` live here (`main.go`, `harness.go`, and `harness_replay.go` for `harness replay`); `hook.go` adapts package `internal/hook`, passing `harness.Open`, `harness.OpenReports`, `harness.OpenJournal`, `os.Executable`, `rand.Float64`, `os.LookupEnv` and `time.Now`. It is not a library: nothing imports it.

## Diagram

```
  cmd/rbc ──→ internal/cli
        ├──→ internal/frontmattercmd
        ├──→ internal/hook ──→ internal/harness
        ├──→ internal/bulker
        └──→ internal/harness ──→ internal/frontmatter
```

## Boundaries

### CLI API of package `cmd/rbc`

Client code: the skills and hooks of the plugin, through the entries of `go/bin`.

```
rbc version
rbc frontmatter migrate|check <target>
rbc hook
rbc bulker <target> [--yaml] [--markdown] [--if-exists]
rbc bulker resolve <target> [--if-exists]
rbc bulker convert <bulk file> --to yaml|md
rbc harness write [--reset] --preset atw|pmf --target <slug> [--deliver <branch>]
rbc harness stop [--story <slug>] --motive <1-7> --detail <text>
rbc harness finish|read|bump
rbc harness attempt --bug <key> --model <id> [--changed <text>]
rbc harness check resolved <story path>
rbc harness check report [--epic <path>]
rbc harness check verdict
rbc harness check clean [--target <path>[,<path>…]] [--classify]
rbc harness check tree --before <commit> --after <commit>
rbc harness check permissions
rbc harness check gate [--epic <path>] [--wait <seconds>]
rbc harness check forge [github|gitlab]
rbc harness forge open-pr [--epic <path>]
rbc harness forge auto-merge [--cancel]
rbc harness verdict write   # two judgements on stdin
rbc harness tidy run|push
rbc harness replay run --epic <path> --ref <git ref> [--budget <usd>]
rbc harness replay report --dir <replay dir> [--transcript <file>]
rbc harness replay compare <before.json> <after.json>
```

- `harness check resolved` prints one line per failed fact, `<story path>: <reason> (brainstorm <brainstorm path>)`. Exit 0 pass, stdout empty; 1 a fact failed; 5 invalid use, one stderr line. `harness attempt` prints the rounds left for the bug (exit 0), or one stdout line on a refusal (`same-model-no-change`, `budget-exhausted <counter> <n>/<max>`; exit 1); missing `--bug` or `--model` is exit 1 on stderr. The other `harness` commands keep exits 0 to 4. `harness check report` prints one line per failed fact, or `empty review` on an empty net diff; exit 0 pass, 1 a fact failed, 5 invalid use. `harness check verdict` prints `missing`, `stale` or `fail` as its first line when the verdict is not a pass on the current HEAD; exit 0 only on pass, 1 otherwise, 5 invalid use. `harness check clean` prints one tracked path per line that differs from HEAD, staged or not, writes nothing, ignores untracked and ignored files; exit 0 clean, 1 paths listed, 5 invalid use (unknown argument, not a repository, a target that is no story, epic or epic folder). `--target` tolerates the Compound documents of its stories or epics, `<epic>.bulk.yaml` included; `--classify` prints `<class> <path>` lines, or only `unsafe <reason>` lines on a detached HEAD or an operation in progress (exit 1). `harness check tree` prints one path per line; exit 0 pass, 1 paths listed, 5 invalid use. `harness check permissions` reads the settings of the config dir and of the project against `hooks/permissions.template.json`, prints one line per missing rule or extra push allow, writes nothing; exit 0 pass, 1 lines printed, 5 invalid use (unknown argument, plugin folder or home not found). `harness check gate` evaluates ci, reviewer and registry against HEAD, prints one `<check>: <reason>[ <detail>]` line per failed condition, writes nothing; exit 0 pass with empty stdout, 1 a condition failed, 2 only the CI is pending, 5 invalid use (unknown flag, `--wait` not a non-negative integer); `--wait` evaluates again every 30 s while the CI is pending or has no run. `harness check forge` prints one `<setting>: <state>[ <detail>]` line per missing or unreadable setting of the forge, writes nothing; exit 0 pass with empty stdout, 1 lines printed, 5 invalid use. `harness forge open-pr` and `harness forge auto-merge` print one outcome line (`opened|reused #<n> <url>`, `requested|armed|cancelled|not armed #<n> <mergeable>`; exit 0) or one `refused: <reason>[ <value>]` line on stdout (exit 1); invalid use is exit 5. `harnessCommand` carries a `harness.CIReader` and a `harness.Forge`, nil meaning the reader and the adapter of the forge of origin. `harness tidy run` prints the sha before (exit 0); `harness tidy push` prints `pushed <remote> <branch> <head>`; on a failure both print the failure lines on stdout (exit 1), invalid use is exit 5. `harness write --deliver <branch>` sets `delivery.branch`; refused with `--preset pmf` (exit 1). `harness write --target <slug>` names a story or an epic of `features/`, an epic with `--preset pmf`; it names the rollback tag `pmf/<target>/avant`. `harness stop --story <slug>` records a story stop (motive 4 or 7); exit 1 when the story is not in the run. `harness write` prints a first line `fresh|resumed|reset <target>` or `replaced <old> by <target>`, then `preset: <old> -> <new>` on a switching resume, `rollback: git reset --hard <tag>` when the state ends in PMF, and `warning: uncommitted changes are outside the rollback` when the call set the tag on a dirty tree. A refused launch (invalid preset or target, an old argument, detached HEAD, no commit, existing tag) is exit 1 with one stderr line and writes nothing. `harness replay run` prepares a replay clone and prints `replay:`, `clone:`, `transcript:`, `command:`, `report:` and `remove:` lines (exit 0), launching nothing; a refusal is one line on stdout (exit 1); `--budget` must be a decimal greater than 0. `harness replay report` writes the report of the replay dir (default transcript `<dir>/transcript.jsonl`) and prints its path (exit 0). `harness replay compare` prints the `boss` line and one line per measure, then one `fail: <reason>` line per regression (`out-of-list rose`, `incomplete <path>`); exit 0 pass, 1 a fail line, and two reports of different epics are invalid use. Every other replay failure (unknown flag, missing argument, unreadable dir or report) is exit 5 on stderr. `harness verdict write` prints the head sha it stamped (exit 0); a malformed input or a missing repository is a failure on stderr (exit 1 to 4). Details in [go](../../go.archi.md).

## Dependencies

- Depends on: `internal/cli`, `internal/frontmattercmd`, `internal/hook`, `internal/bulker`, `internal/harness`.
- Used by: nothing in the code; the skill `frontmatter`, the agents `bulkman` and `boss` and package `hooks` run the executable.
