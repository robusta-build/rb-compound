# harness

**Last updated:** 2026-11-29

`harness` holds the state of an ATW run in `.harness-state.json`, at the root of the worktree. The Boss reads and writes it through the subcommand `harness`. The package `internal/harness` also holds the stop motives, the decision register reader, the run reports of the sub-agents, see Run reports, the refusal journal, see Refusal journal, the review of an epic, see Review, and the replay of an epic, see Replay.

## In rb-compound

`harness` is the subcommand `harness` of the executable `go/bin/rb-compound`. Below, `harness` stands for that command. The skill `boss-method` runs it through the entry of the platform, with the `allowed-tools` of its frontmatter.

## Commands

- `harness write --preset atw|pmf --batch <batch> [--epic <epic>] [--reset] [--deliver <branch>]` starts a run or resumes one. It prints `fresh`, `resumed`, `reset` or `replaced <old batch> by <new batch>`, then, when they apply:
  - `preset: <old> -> <new>` on a resume that switches the preset;
  - `rollback: git reset --hard pmf/<epic>/avant`;
  - `warning: uncommitted changes are outside the rollback`, when tracked files are modified.
- `--epic` is required with `--preset pmf` and refused with `atw`. Its rollback tag is `pmf/<epic>/avant`, a local lightweight tag never pushed.
- A PMF launch sets the tag on HEAD before the first commit, in the same locked write as the state file. An existing tag is kept on a resume, or when the file already held pmf; otherwise the launch is refused and nothing is written. No tag is set while a budget is spent.
- Refused with exit 1, nothing written: a detached HEAD, no commit on HEAD, an unknown preset, an epic that makes no valid tag name, `--deliver` with `pmf`, an empty name, `develop` or `main`.
- `--deliver` sets `delivery.branch`. Every `write` empties `delivery.branch` first: a delivery is given per invocation.
- `harness stop --motive 1..7 --detail "<text>"` records the stop of the run. It replaces any previous stop.
- `harness finish` sets the end marker of a run that delivered its batch.
- `harness read` prints the state as JSON.
- `harness bump hookRelaunches` counts one relaunch and prints the relaunches left.
- `harness attempt --bug <key> --model <id> [--changed "<what differs>"]` counts one correction round of a bug and prints the rounds left for it. It refuses a round on the same model with no declared change, and any round once a budget is spent.
- `harness check reintegration <story path>` checks that the story has reintegrated its brainstorm. It prints one line per failed fact: `<story path>: <reason> (brainstorm <brainstorm path>)`. It reads the story, its brainstorm and git, never the state file.
- `harness check boundaries [--epic <path>] [--base <ref>]` checks the diff of the branch against the `## Boundaries` of the epic. It prints one line per failed fact, sorted by path then file. Every block needs a `Path :` line; a touched file belongs to the block with the longest path containing it, under no path it is ignored. It reads the epic and git, never the state file.
- `harness check clean` lists the tracked files that differ from HEAD, one path per line (exit 1), nothing when the tree is clean (exit 0). Untracked and ignored files never count. It reads git only.
- `harness check report [--epic <path>]` runs the mechanical stage of the review, see Review. It prints one line per failed fact. It reads the epic, its stories, `.harness-reports/`, git, never the state file.
- `harness check verdict` reads `.harness-verdict.json` and compares its head with HEAD. It never writes.
- `harness verdict write` reads the two judgements as JSON on stdin, stamps the HEAD sha and the time, writes `.harness-verdict.json`, and prints the head sha.
- `harness check tree --before <commit> --after <commit>` compares the trees of two commits and prints the differing paths, sorted. It writes nothing.
- `harness check permissions` compares the allow and deny rules of `~/.claude/settings.json` (or `$CLAUDE_CONFIG_DIR`), `.claude/settings.json` and `.claude/settings.local.json` with `hooks/permissions.template.json`. It prints one line per missing rule or extra allow on `git push`, exit 1 when there is one, and writes nothing.
- `harness check gate [--epic <path>] [--wait <seconds>]` evaluates the merge gate on HEAD, see Merge gate. It writes nothing.
- `harness tidy run` absorbs the `fixup!` commits of `base..HEAD` into their targets, with one non-interactive `git rebase -i --autosquash` onto the base (develop, else main). It prints the head sha before. A refusal or a rollback prints its reason and the detail lines, and leaves HEAD at its previous sha.
- `harness tidy push` force-pushes HEAD to the delivery branch with `--force-with-lease`, to its upstream remote or `origin`. It runs only when `delivery.tidy` is true, `delivery.branch` names the current branch, and no fixup remains.
- `harness check forge [github|gitlab]` reads the settings of develop on the forge, see Forge. It prints one line per missing or unreadable setting, `<setting>: missing[ <detail>]` or `<setting>: unreadable <detail>`. It writes nothing. The argument wins over the host of `origin`.
- `harness forge open-pr --epic <path>` opens the pull request of `delivery.branch` to develop, or reuses the open one. It prints `opened #<n> <url>` or `reused #<n> <url>`.
- `harness forge auto-merge [--cancel]` requests the auto-merge of the open pull request for HEAD, or cancels it. It never merges. It prints `requested #<n> <mergeable state>`, `armed #<n> <mergeable state>`, `merged #<n> …` when the forge merged at once, `cancelled #<n> …` or `not armed #<n> …`.

Every `forge` command runs only with `delivery.branch` set, on that branch, never on develop, main, master or a detached HEAD.

`write` on a file of the same batch resumes it: the counters are kept, the stop and the end marker are cleared. If a budget is spent, the stop becomes motive 7 with a detail naming `--reset`, and `write` exits 1. `--reset` writes a fresh state. A different batch writes a fresh state and names the replaced batch.

- `harness replay run --epic <path> --ref <git ref> [--budget <usd>]` prepares a disposable clone at the ref, with the ATW preset in `fence.settings.json`, and prints `replay`, `clone`, `transcript`, `command`, `report` and `remove` lines. It launches nothing and never pushes. The budget defaults to 25 USD.
- `harness replay report --dir <replay dir> [--transcript <file>]` writes the report next to the real epic and prints its path. An incomplete replay is written too.
- `harness replay compare <before.json> <after.json>` prints one line per measure, then `fail: <reason>` lines. Two reports of two epics are invalid use.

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

`check boundaries` uses the same codes. Code 5 covers a call that cannot run: not in a git repository, no epic or several epics for the branch, `--epic` not an epic, no base ref. Every fact of the diff is code 1.

`check report` exits 0 on pass, 1 with one line per failed fact, 5 on invalid use.

`check verdict` exits 0 when both judgements pass on the current head, 1 otherwise with `missing`, `stale` or `fail` on its first stdout line, 5 on invalid use.

`check tree` exits 0 when the trees are equal, 1 with one differing path per line, 5 on invalid use or an unknown commit.

`tidy run` and `tidy push` exit 0 on success, 1 on a refusal or a rollback (line 1 of stdout: `refused: <reason>` or `rolled back: <reason>`, then the detail lines), 5 on invalid use, including a missing state file.

`verdict write` exits 0 on write, 1 on an invalid shape or use (stderr: `verdict.<judgement>.<field>: <rule>`), 2 outside a repository or with no commit on HEAD, 4 on a write failure.

`check forge` exits 0 when every setting is in place, 1 with one line per missing or unreadable setting, 5 on invalid use, an unknown forge host or a call that cannot run.

`replay run` exits 0 prepared, 1 refused, 5 invalid use. `replay report` exits 0 written, 5 invalid use. `replay compare` exits 0 when no measure rose and the reports are complete, 1 otherwise, 5 invalid use.

`forge open-pr` and `forge auto-merge` exit 0 with the result line, 1 with `refused: <reason>[ <value>]` on stdout (`mergeable now`, `other-base`, `head-differs`…), 5 on invalid use or a forge error (`gh not found`, `glab not found`, the last stderr line).

## State file

- `version`: 2. A newer version is refused; a missing field takes its default. A version 1 file is read with `counters.fixRounds` dropped, and rewritten as version 2 at the next write.
- `presets`: `["atw"]` or `["atw", "pmf"]`. The push guard of the hook turns off when `pmf` is in the list.
- `delivery.tidy`: true with atw, false with pmf.
- `batch`: the batch name, non-empty.
- `settings`: `rloqAnswer`, `stopRight`, `workBranch`, `pullRequest`, `review`.
- `delivery`: `branch`, `merge`, `tidy`.
- `budgets`: `fixRounds` (5, per bug), `hookRelaunches` (3), `minutes` (15, without progress). Non-negative integers, set by hand in the file.
- `counters`: `fixRounds`, a map of bug key to rounds spent; `hookRelaunches`, the spent relaunches. Non-negative integers.
- `attempts`: one `{bug, round, model, changed, at}` per accepted `attempt`, `at` in RFC 3339.
- `stop`: `null` or `{ "motive": 1..7, "detail": "<text>" }`.
- `finished`: end marker. The push guard turns off on it.

Values written by each preset:

- atw: `presets` `["atw"]`, `settings` `rloqAnswer` boss, `stopRight` stop-list, `workBranch` feature, `pullRequest` true, `review` full; `delivery.tidy` true.
- pmf: `presets` `["atw", "pmf"]`, `workBranch` current, `pullRequest` false, `review` light; `delivery.tidy` false. The other `settings` keep the atw values.

A resume with another preset rewrites `presets`, `settings` and `delivery.tidy` only. Counters, attempts, budgets, `delivery.merge` and the rollback tag are kept. A resume with the same preset rewrites none of them.

## Run reports

- One file per sub-agent run: `.harness-reports/<agent_id>.json`, at the root of the worktree.
- An ended run followed by a new run of the same agent keeps its file as `<agent_id>.<n>.json`.
- `version`: 1. Fields: `agent`, `story`, `status` (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT` or `BLOCKED`), `files`, `commands`, `tests`, `ruled`.
- Harness part: `measured` `{start, end, seconds}`, written by the harness only; `seconds` is absent when the start was not seen. `missing` and `fault` mark a stub written when the refusal budget is spent.
- The folder is excluded from git: the line `/.harness-reports/` is added once to `info/exclude` of the common git directory.
- `ReportStore`, from `OpenReports(dir)`, is the only API on these files.

## Refusal journal

`.harness-denied.jsonl` at the root of the worktree holds one JSON object per line: `{date, source, tool, command, reason}`. `source` is `classifier` (a refusal of the auto mode classifier, through the `PermissionDenied` event) or `guard` (a push refused by the push guard). The file is git-excluded. Nothing is written without a state file at the root.

## Review

- `check report` prints these lines, sorted inside each group: `empty review: no committed change since <base>`; `report <id>: missing`; `report <id>: invalid <field>: <rule>`; `report <id>: <file> changed by no commit of the branch`; `diff: <file> in no report`; `story <path>: no infix`; `story <path>: no AC`; `AC <id> (<story>): cited by no test and no report`; `boundaries: <line of check boundaries>`.
- The base is the merge-base of HEAD with `develop`, else `main`. The net diff holds committed changes only.
- Exempt from the reports: `go/bin/`, the harness's own files, the epic's `decisions-and-questions.md`.
- An AC is cited by a test file of the net diff, or by a current report.
- `.harness-verdict.json`, at the root of the worktree, git-excluded: `{version: 1, head, written, conformity, quality}`, each judgement `{result: pass | fail, gaps: [{what, evidence, story?, ac?}]}`.
- Input with an unknown field, `head`, `written` or `version` included, is refused.
- `check verdict` precedence: `missing` (absent or out of shape), then `stale` (head differs from HEAD, even on the same tree), then `fail`.

## Merge gate

`harness check gate` evaluates four conditions on HEAD in a single call, never stopping at the first failure: `ci`, `reviewer`, `boundaries`, `registry`. It prints one line per failed condition, `<check>: <reason>[ <detail>]`, in that order. It writes nothing and keeps nothing between two calls.

- `--epic`: the epic file; empty, the epic of the branch `epic/<name>`.
- `--wait`: while the only lines are `ci: pending` or `ci: no run for <sha>`, the gate evaluates again every 30 seconds, up to the given seconds, then prints the last result. Default 0.
- Exit 0: pass, stdout empty. Exit 1: fail, one line per failed condition. Exit 2: pending, the only line is `ci: pending`. Exit 5: invalid use, one line on stderr (no repository, no commit on HEAD, no epic or several epics, `--epic` not an epic, no base, an unreadable epic or register).
- `ci`: the CI of the open pull request of the branch, on the commit HEAD. Reasons: `failed <job>`, `pending`, `no run for <sha>`, `stale`, `unreadable <detail>`. A failure beats a pending CI. The reader follows the forge of `origin`: `gh pr view` on GitHub, the jobs of the head pipeline of the merge request on GitLab.
- `reviewer`: `check verdict`. Reasons: `missing`, `stale`, `fail <gap>`.
- `boundaries`: `check boundaries`, run only when the epic carries a `Mode :` line; without it, no line. Reason: `failed`.
- `registry`: `decisions-and-questions.md` next to the epic, read by `ReadRegister`; absent passes. Reasons: `touches-outside` (an `atw` ruling, unless a later `user` ruling has the same key and file), `malformed`, `duplicate-number`, `duplicate-key`.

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

## Forge

The forge is the host of `origin`: `github.com` is GitHub (`gh`), a host containing `gitlab` is GitLab (`glab`), any other host is an invalid use. No token is read: the CLI's own login is used.

- GitHub settings on develop: `auto-merge` (the repository), `protected-branch` (a pull request required), `required-checks` (a non-empty list), `admins` (`enforce_admins`). Only the classic branch protection is read: a develop protected by rulesets alone reads as missing on all three branch lines. The README at the root of the plugin lists what to set by hand.
- GitLab settings: `version` (17.7 or later), `protected-branch`, `pipelines-must-succeed`, `admins` (push access `No one`).
- A read error is `unreadable <detail>` on its setting, never a pass.
- `forge open-pr` opens the pull request with the title of the epic's `# ` line and the body `Epic: <path>` and `Head: <sha>`. A closed or merged pull request is never reused.
- `forge auto-merge` on GitHub is refused as `mergeable now` when the pull request is already mergeable, with no merge call. On GitLab the forge merges at once when every check already passes, and no such refusal exists.
- The request is bound to HEAD: `--match-head-commit` on GitHub, `sha` on GitLab.

## Replay

- Replay dir: `rb-replay-<epic>-*` in the OS temp dir, holding `repo/` (the clone), `transcript.jsonl`, `replay.json` and `fence.settings.json`.
- `replay.json`: `{version, epic, epicPath, repo, ref, refCommit, bossCommit, sessionId, budget, created}`. Its absence makes `report` refuse.
- Report: `<epic>.replay-<date>.json` next to the real epic, `<date>` the day of the report; a same-day report gets `.<n>` from 2. Never overwritten.
- Report fields: `version`, `epic`, `epicPath`, `ref`, `refCommit`, `bossCommit`, `date`, `complete`, `measures` `{questions, outOfList, outOfListShare, overturnedRulings}`, `asked` `[{at, motive}]` (motive 0 is outside the list), `refusals` `[{command, source, count}]`, `limits`.
- `refusals` are grouped by command and read from `.harness-denied.jsonl` of the replay dir.
- `overturnedRulings` counts `atw` rulings of the replay that a later `user` line of the real epic register, same key and file, overturns.

## Library

`internal/harness` exports `StopMotive`, `Parse`, `IsValid`, the register reader `ReadRegister`, `CheckReintegration`, `CheckBoundaries`, `CheckReport`, `WriteVerdict`, `CheckVerdict`, `CheckTree`, `TidyRun`, `TidyPush`, `OpenJournal`, `CheckPermissions`, `CheckGate`, `CheckForge`, `DetectForge`, `OpenPullRequest`, `RequestAutoMerge`, `CancelAutoMerge`, `GitHubCI`, `GitLabCI`, `PrepareReplay`, `BuildReplayReport`, `WriteReplayReport`, `ReadReplayReport` and `CompareReplay`. A refused tidy returns a `*TidyFailure`, whose `Lines()` are the stdout lines. The store is `harness.Open(dir)`, which returns a `StateStore` with `Launch(LaunchRequest)`, `Read`, `Stop`, `Finish`, `Bump`, `Attempt` and `Deliver`. The report store is `OpenReports(dir)`, which returns a `ReportStore` with `Path`, `Begin`, `Check`, `Refuse`, `Complete`, `Missing` and `Ended`.
