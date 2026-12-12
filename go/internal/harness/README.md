# harness

**Last updated:** 2026-12-12

`harness` holds the state of an ATW run in `.harness-state.json`, at the root of the worktree. The Boss reads and writes it through the subcommand `harness`. The package `internal/harness` also holds the stop motives, the decision register reader, the run reports of the sub-agents, see Run reports, the refusal journal, see Refusal journal, and the replay of an epic, see Replay.

## In rb-compound

`harness` is the subcommand `harness` of the executable `go/bin/rbc`. Below, `harness` stands for that command. The agent `boss` runs it through the entry of the platform, with its Bash tool.

## Commands

- `harness write --preset atw|pmf --target <slug> [--reset]` starts a run or resumes one. It prints `fresh <target>`, `resumed <target>`, `reset <target>` or `replaced <old target> by <target>`, then, when they apply:
  - `preset: <old> -> <new>` on a resume that switches the preset;
  - `rollback: git reset --hard pmf/<target>/avant`;
  - `warning: uncommitted changes are outside the rollback`, when tracked files are modified.
- `--target` is the slug of a story (`features/**/<slug>/<slug>.story.md`) or of an epic (`features/**/<slug>/` holding an `*.epic.md`); `__done/`, `__cancelled/`, `__future/` and `__chore/` are excluded. `--preset pmf` takes an epic only; its rollback tag is `pmf/<target>/avant`, a local lightweight tag never pushed.
- A PMF launch sets the tag on HEAD before the first commit, in the same locked write as the state file. An existing tag is kept on a resume, or when the file already held pmf; otherwise the launch is refused and nothing is written. No tag is set while a budget is spent.
- Refused with exit 1, nothing written: a detached HEAD, no commit on HEAD, an unknown preset, a target that is no story, no epic or both, `pmf` on a story, a target that makes no valid tag name, an unknown argument, a state file of the previous schema without `--reset`, an empty name, `develop` or `main`.
- `harness stop --motive 1..7 --detail "<text>"` records the stop of the run. It replaces any previous stop.
- `harness stop --story <slug> --motive 4|7 --detail "<text>"` records the stop of one story of the run and skips the stories that depend on it, directly or not. Exit 1 when the story is not in the run or the motive is not 4 or 7.
- `harness finish` sets the end marker of a run that delivered its target, removes the run key and deletes a run-only file.
- `rbc run start <target> [--reset]` is a subcommand of `rbc`, not of `harness`. It writes the run key before `harness write` and prints `created <id>` or `resumed <id>`. Exit 5 when the worktree holds the run key of another target, nothing written, unless `--reset`. Without a state file it writes a run-only file.
- `harness read` prints the state as JSON.
- `harness bump hookRelaunches` counts one relaunch and prints the relaunches left.
- `harness attempt --bug <key> --model <id> [--changed "<what differs>"]` counts one correction round of a bug and prints the rounds left for it. It refuses a round on the same model with no declared change, and any round once a budget is spent.
- `harness check resolved <story path>` checks that the story has resolved its brainstorm. It prints one line per failed fact: `<story path>: <reason> (brainstorm <brainstorm path>)`. It reads the story, its brainstorm and git, never the state file.
- `harness check clean [--target <path>[,<path>…]] [--classify]` lists the tracked files that differ from HEAD, one path per line (exit 1), nothing when the tree is clean (exit 0). Untracked and ignored files never count. With `--target`, the Compound documents under the given paths are tolerated: a story target tolerates its story, brainstorm, design and fix documents; an epic target tolerates those of the epic, plus the epic and bulk documents. Any other dirty path is listed. With `--classify`, each line is `<class> <path>`, class `target`, `epic:<slug>`, `story:<slug>` or `other` (an unmerged path is `other`); a detached HEAD or a merge, rebase, cherry-pick or revert in progress prints only `unsafe <reason>` lines, exit 1. It reads git and the file system.
- `harness check tree --before <commit> --after <commit>` compares the trees of two commits and prints the differing paths, sorted. It writes nothing.
- `harness check permissions` compares the allow and deny rules of `~/.claude/settings.json` (or `$CLAUDE_CONFIG_DIR`), `.claude/settings.json` and `.claude/settings.local.json` with `hooks/permissions.template.json`. It prints one line per missing rule or extra allow on `git push`, exit 1 when there is one, and writes nothing.
- `harness check gate [--epic <path>] [--wait <seconds>]` evaluates the merge gate on HEAD, see Merge gate. It writes nothing.
- `harness check fixes <path>` (`<path>`: a `*.epic.md`, an epic directory or a `*.story.md`) prints `<story slug>: submitted with fix <key>[ (no entry)]` for every SUBMITTED or LANDED story, outside `__done/`, `__cancelled/`, `__future/` and `__chore/`, whose Decisions name a key still open in its owner's fix document. It writes nothing and reads no state file.
- `harness check doc <path> [--dropped <AC key>,<AC key>]` (`<path>`: a `*.story.md` or a `*.design.md`) prints one line per failed fact, `<path>: missing section <name>` or `<path>: lost <AC key>`, exit 1 when there is one, exit 5 on another path. A section counts as a title at line start, in French or English, outside fenced blocks; a title quoted in prose does not. A lost AC is a key of the file at HEAD absent from the working file and not listed in `--dropped`; a file absent from HEAD only gets the section check. It writes nothing.
- `harness tidy run` absorbs the `fixup!` commits of `base..HEAD` into their targets, with one non-interactive `git rebase -i --autosquash` onto the base (develop, else main). It prints the head sha before. A refusal or a rollback prints its reason and the detail lines, and leaves HEAD at its previous sha.
- `harness tidy push` force-pushes HEAD to the delivery branch with `--force-with-lease`, to its upstream remote or `origin`. It runs only when `delivery.tidy` is true, `delivery.branch` names the current branch, and no fixup remains.
- `harness check forge [github|gitlab]` reads the settings of develop on the forge, see Forge. It prints one line per missing or unreadable setting, `<setting>: missing[ <detail>]` or `<setting>: unreadable <detail>`. It writes nothing. The argument wins over the host of `origin`.
- `harness forge open-pr --epic <path>` opens the pull request of `delivery.branch` to develop, or reuses the open one. It prints `opened #<n> <url>` or `reused #<n> <url>`.
- `harness forge auto-merge [--cancel]` requests the auto-merge of the open pull request for HEAD, or cancels it. It never merges. It prints `requested #<n> <mergeable state>`, `armed #<n> <mergeable state>`, `merged #<n> …` when the forge merged at once, `cancelled #<n> …` or `not armed #<n> …`.

Every `forge` command runs only with `delivery.branch` set, on that branch, never on develop, main, master or a detached HEAD.

`write` on a file of the same target resumes it: the counters and the story statuses are kept, the run stop and the end marker are cleared; a stopped story stays stopped. If a budget is spent, the stop becomes motive 7 with a detail naming `--reset`, and `write` exits 1. `--reset` writes a fresh state. Another target writes a fresh state and names the replaced target. A file of the previous schema is refused until `--reset` rewrites it.

- `harness replay run --epic <path> --ref <git ref> [--budget <usd>]` prepares a disposable clone at the ref, with the ATW preset in `fence.settings.json`, and prints `replay`, `clone`, `transcript`, `command`, `report` and `remove` lines. It launches nothing and never pushes. The budget defaults to 25 USD.
- `harness replay report --dir <replay dir> [--transcript <file>]` writes the report next to the real epic and prints its path. An incomplete replay is written too.
- `harness replay compare <before.json> <after.json>` prints one line per measure, then `fail: <reason>` lines. Two reports of two epics are invalid use.

## Exit codes

- 0: done.
- 1: invalid use, or a field refused (named on stderr), or a budget spent by `bump`.
- 2: not in a git repository, for `write`, `stop`, `finish` and `bump`.
- 3: no state file, for `read`.
- 4: write failure, or the file is locked by another writer.

`check resolved` has its own codes:

- 0: pass, stdout empty.
- 1: a fact failed, one line per fact on stdout.
- 5: invalid use, one line on stderr: no path, unknown check, story not found.

`attempt` has its own codes:

- 0: counted, stdout the rounds left.
- 1: refused, stdout one line, `same-model-no-change` or `budget-exhausted <counter> <n>/<max>` listing every spent counter; or invalid use, stderr one line.
- 2: not in a git repository.
- 3: no state file, nothing counted.
- 4: write failure, or the file is locked.

`check tree` exits 0 when the trees are equal, 1 with one differing path per line, 5 on invalid use or an unknown commit.

`tidy run` and `tidy push` exit 0 on success, 1 on a refusal or a rollback (line 1 of stdout: `refused: <reason>` or `rolled back: <reason>`, then the detail lines), 5 on invalid use, including a missing state file.

`check fixes` exits 0 with an empty stdout, 1 with one line per open key (story, then key order), 5 on invalid use: no path, neither an epic nor a story, an unreadable document.

`check forge` exits 0 when every setting is in place, 1 with one line per missing or unreadable setting, 5 on invalid use, an unknown forge host or a call that cannot run.

`replay run` exits 0 prepared, 1 refused, 5 invalid use. `replay report` exits 0 written, 5 invalid use. `replay compare` exits 0 when no measure rose and the reports are complete, 1 otherwise, 5 invalid use.

`forge open-pr` and `forge auto-merge` exit 0 with the result line, 1 with `refused: <reason>[ <value>]` on stdout (`mergeable now`, `other-base`, `head-differs`…), 5 on invalid use or a forge error (`gh not found`, `glab not found`, the last stderr line).

## State file

- `version`: 4. A newer version is refused; a missing field takes its default. A file lacking `target`, or holding a key of the previous schema, is refused.
- `presets`: `["atw"]` or `["atw", "pmf"]`. The push guard of the hook turns off when `pmf` is in the list.
- `delivery.tidy`: true with atw, false with pmf.
- `target`: the slug of the story or epic the run works on, non-empty.
- `owner`: the `session_id` of the session that launched the run. Empty at each `write`; the first hook event with a `session_id` on an enforced run sets it. Only that session and its Boss are bound by the turn-end and question guards; any other session of the worktree passes and leaves the counter alone. A file without `owner` (version 3) is claimed the same way.
- `stories`: one `{story, dependsOn, status, stop?, cause?}` per story of the run, in order of discovery. `status` is `running`, `submitted`, `stopped` or `skipped`; `stop` is set when stopped, `cause` when skipped. `dependsOn` is re-read from the story file at each sync, which also adds the stories written during the run, reads `submitted` from the files, stops on an unknown dependency or a cycle (motive 4), and recomputes `skipped`.
- `settings`: `rloqAnswer`, `stopRight`, `pullRequest`. A `review` or `workBranch` key left by an older run is dropped on read.
- `delivery`: `branch`, `merge`, `tidy`.
- `budgets`: `fixRounds` (5, per bug), `hookRelaunches` (3), `minutes` (15, without progress). Non-negative integers, set by hand in the file.
- `counters`: `fixRounds`, a map of bug key to rounds spent; `hookRelaunches`, the spent relaunches. Non-negative integers.
- `attempts`: one `{bug, round, model, changed, at}` per accepted `attempt`, `at` in RFC 3339.
- `stop`: `null` or `{ "motive": 1..7, "detail": "<text>" }`.
- `finished`: end marker. The push guard turns off on it.
- `run`: `{ "id": "<run id>", "target": "<target>" }`, written by `rbc run start`, absent outside a run. A file holding only `run` is a run-only file: `write`, `read` and the guards read it as no state. `write` keeps the key in every outcome.

Values written by each preset:

- atw: `presets` `["atw"]`, `settings` `rloqAnswer` boss, `stopRight` stop-list, `pullRequest` true; `delivery.tidy` true.
- pmf: `presets` `["atw", "pmf"]`, `pullRequest` false; `delivery.tidy` false. The other `settings` keep the atw values.

A resume with another preset rewrites `presets`, `settings` and `delivery.tidy` only. Counters, attempts, budgets, `delivery.merge` and the rollback tag are kept. A resume with the same preset rewrites none of them.

## Run reports

- One file per sub-agent run: `.harness-reports/<agent_id>.json`, at the root of the worktree.
- An ended run followed by a new run of the same agent keeps its file as `<agent_id>.<n>.json`.
- `version`: 1. Fields: `agent`, `story`, `status` (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT` or `BLOCKED`), `files`, `commands`, `tests`, `ruled`.
- Harness part: `measured` `{start, end, seconds, run}`, written by the harness only; `seconds` is absent when the start was not seen, `run` is the run id, `""` without run key. `missing` and `fault` mark a stub written when the refusal budget is spent.
- The folder is excluded from git: the line `/.harness-reports/` is added once to `info/exclude` of the common git directory.
- `ReportStore`, from `OpenReports(dir)`, is the only API on these files.

## Refusal journal

`.harness-denied.jsonl` at the root of the worktree holds one JSON object per line: `{date, source, tool, command, reason}`. `source` is `classifier` (a refusal of the auto mode classifier, through the `PermissionDenied` event) or `guard` (a push refused by the push guard). The file is git-excluded. Nothing is written without a state file at the root.

## Merge gate

`harness check gate` evaluates three conditions on HEAD in a single call, never stopping at the first failure: `ci`, `registry`, `fix`. It prints one line per failed condition, `<check>: <reason>[ <detail>]`, in that order. It writes nothing and keeps nothing between two calls.

- `--epic`: the epic file; empty, the epic of the branch `epic/<name>`.
- `--wait`: while the lines other than `fix` are only `ci: pending` or `ci: no run for <sha>`, the gate evaluates again every 30 seconds, up to the given seconds, then prints the last result. Default 0.
- Exit 0: pass, stdout empty. Exit 1: fail, one line per failed condition. Exit 2: pending, the only line is `ci: pending`. Exit 5: invalid use, one line on stderr (no repository, no commit on HEAD, no epic or several epics, `--epic` not an epic, no base, an unreadable epic or register).
- `ci`: the CI of the open pull request of the branch, on the commit HEAD. Reasons: `failed <job>`, `pending`, `no run for <sha>`, `stale`, `unreadable <detail>`. A failure beats a pending CI. The reader follows the forge of `origin`: `gh pr view` on GitHub, the jobs of the head pipeline of the merge request on GitLab.
- `registry`: `decisions-and-questions.md` next to the epic, read by `ReadRegister`; absent passes. Reasons: `touches-outside` (an `atw` ruling, unless a later `user` ruling has the same key and file), `malformed`, `duplicate-number`, `duplicate-key`.
- `fix`: `<epic stem>.fix.md` next to the epic; absent passes. One line `fix: open <key>[; <key>…]` lists every entry whose `- Fixed:` is empty. A `fix` line makes the result fail, exit 1, never 0 or 2.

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

`internal/harness` exports `StopMotive`, `Parse`, `IsValid`, the register reader `ReadRegister`, `CheckResolved`, `CheckTree`, `TidyRun`, `TidyPush`, `OpenJournal`, `CheckPermissions`, `CheckGate`, `CheckForge`, `DetectForge`, `OpenPullRequest`, `RequestAutoMerge`, `CancelAutoMerge`, `GitHubCI`, `GitLabCI`, `PrepareReplay`, `BuildReplayReport`, `WriteReplayReport`, `ReadReplayReport` and `CompareReplay`. A refused tidy returns a `*TidyFailure`, whose `Lines()` are the stdout lines. The store is `harness.Open(dir)`, which returns a `StateStore` with `StartRun`, `Run`, `Launch(LaunchRequest)`, `Read`, `Stop`, `Finish`, `Bump`, `Attempt` and `Deliver`. The report store is `OpenReports(dir)`, which returns a `ReportStore` with `Path`, `Begin`, `Check`, `Refuse`, `Complete`, `Missing` and `Ended`.
