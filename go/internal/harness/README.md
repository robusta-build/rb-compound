# harness

**Last updated:** 2026-11-29

`harness` holds the state of an ATW run in `.harness-state.json`, at the root of the worktree. The Boss reads and writes it through the subcommand `harness`. The package `internal/harness` also holds the stop motives, the decision register reader and the run reports of the sub-agents, see Run reports.

## In rb-compound

`harness` is the subcommand `harness` of the executable `go/bin/rb-compound`. Below, `harness` stands for that command. The skill `boss-method` runs it through the entry of the platform, with the `allowed-tools` of its frontmatter.

## Commands

- `harness write --preset atw|pmf --batch <batch> [--reset]` starts a run or resumes one. It prints `fresh`, `resumed`, `reset` or `replaced <old batch> by <new batch>`.
- `harness stop --motive 1..7 --detail "<text>"` records the stop of the run. It replaces any previous stop.
- `harness finish` sets the end marker of a run that delivered its batch.
- `harness read` prints the state as JSON.
- `harness bump hookRelaunches` counts one relaunch and prints the relaunches left.
- `harness attempt --bug <key> --model <id> [--changed "<what differs>"]` counts one correction round of a bug and prints the rounds left for it. It refuses a round on the same model with no declared change, and any round once a budget is spent.
- `harness check reintegration <story path>` checks that the story has reintegrated its brainstorm. It prints one line per failed fact: `<story path>: <reason> (brainstorm <brainstorm path>)`. It reads the story, its brainstorm and git, never the state file.
- `harness check boundaries [--epic <path>] [--base <ref>]` checks the diff of the branch against the `## Boundaries` of the epic. It prints one line per failed fact, sorted by module then file. It reads the epic, `roadmap.yaml` and git, never the state file.

`write` on a file of the same batch resumes it: the counters are kept, the stop and the end marker are cleared. If a budget is spent, the stop becomes motive 7 with a detail naming `--reset`, and `write` exits 1. `--reset` writes a fresh state. A different batch writes a fresh state and names the replaced batch.

## Exit codes

- 0: done.
- 1: invalid use, or a field refused (named on stderr), or a budget spent by `bump`.
- 2: not in a git repository, for `write`, `stop`, `finish` and `bump`.
- 3: no state file, for `read`.
- 4: write failure, or the file is locked by another writer.

`check reintegration` has its own codes:

- 0: pass, stdout empty.
- 1: a fact failed, one line per fact on stdout.
- 5: invalid use, one line on stderr: no path, unknown check, story not found.

`attempt` has its own codes:

- 0: counted, stdout the rounds left.
- 1: refused, stdout one line, `same-model-no-change` or `budget-exhausted <counter> <n>/<max>` listing every spent counter; or invalid use, stderr one line.
- 2: not in a git repository.
- 3: no state file, nothing counted.
- 4: write failure, or the file is locked.

`check boundaries` uses the same codes. Code 5 covers a call that cannot run: not in a git repository, no epic or several epics for the branch, `--epic` not an epic, no base ref. Every fact of the diff, including a missing `roadmap.yaml`, is code 1.

## State file

- `version`: 2. A newer version is refused; a missing field takes its default. A version 1 file is read with `counters.fixRounds` dropped, and rewritten as version 2 at the next write.
- `presets`: `["atw"]` or `["atw", "pmf"]`. Labels only, no hook reads them.
- `batch`: the batch name, non-empty.
- `settings`: `rloqAnswer`, `stopRight`, `workBranch`, `pullRequest`, `review`.
- `delivery`: `branch`, `merge`, `tidy`.
- `budgets`: `fixRounds` (5, per bug), `hookRelaunches` (3), `minutes` (15, without progress). Non-negative integers, set by hand in the file.
- `counters`: `fixRounds`, a map of bug key to rounds spent; `hookRelaunches`, the spent relaunches. Non-negative integers.
- `attempts`: one `{bug, round, model, changed, at}` per accepted `attempt`, `at` in RFC 3339.
- `stop`: `null` or `{ "motive": 1..7, "detail": "<text>" }`.
- `finished`: end marker.

The presets `atw` and `pmf` write the same fields with different values.

## Run reports

- One file per sub-agent run: `.harness-reports/<agent_id>.json`, at the root of the worktree.
- An ended run followed by a new run of the same agent keeps its file as `<agent_id>.<n>.json`.
- `version`: 1. Fields: `agent`, `story`, `status` (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT` or `BLOCKED`), `files`, `commands`, `tests`, `ruled`.
- Harness part: `measured` `{start, end, seconds}`, written by the harness only; `seconds` is absent when the start was not seen. `missing` and `fault` mark a stub written when the refusal budget is spent.
- The folder is excluded from git: the line `/.harness-reports/` is added once to `info/exclude` of the common git directory.
- `ReportStore`, from `OpenReports(dir)`, is the only API on these files.

## Rules

- Writes are atomic: a temporary file, `fsync`, then rename. An interrupted write leaves the previous file.
- Each read-modify-write holds `.harness-state.json.lock`, created exclusively. A lock older than 10 seconds is stale and removed; a lock still held after 2 seconds is an error.
- `write` adds `/.harness-state.json*` once to `info/exclude` of the common git directory. `.gitignore` and the history are untouched.
- The state file is per worktree. Its name is ignored in every worktree of the repository.
- `detail` is stored as written: no secret in it.
- A missing file is `ErrAbsent`, never a silent default; an unreadable or out-of-schema file is an error naming the field.
- Minutes without progress run from the earliest attempt not older than the committer date of HEAD; with no such attempt, they start at 0. Without a commit on HEAD, from the earliest attempt of the file.
- `attempt` refuses a round on the same model when its `changed` is empty or equal, after trim, to the previous round's; the first round of a bug and a round on another model pass.
- `bump` refuses `fixRounds` and `minutes`: only `attempt` counts rounds.

## Library

`internal/harness` exports `StopMotive`, `Parse`, `IsValid`, the register reader `ReadRegister`, `CheckReintegration` and `CheckBoundaries`. The store is `harness.Open(dir)`, which returns a `StateStore` with `Launch`, `Read`, `Stop`, `Finish`, `Bump` and `Attempt`. The report store is `OpenReports(dir)`, which returns a `ReportStore` with `Path`, `Begin`, `Check`, `Refuse`, `Complete`, `Missing` and `Ended`.
