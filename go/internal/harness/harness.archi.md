# Architecture: internal/harness

**Last updated:** 2026-11-30
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

The mechanics of the ATW harness for module `go`: the closed list of stop motives, the decision register reader, the state file `.harness-state.json` of a worktree with its fix attempts, the resolved check of a story, the run reports of the sub-agents in the folder `.harness-reports/`, the report check of the independent review of an epic, the verdict file `.harness-verdict.json`, and the tidy of the feature branch (tree comparison, clean-tree check, absorption of the `fixup!` commits, force-push of the delivery branch), the refusal journal `.harness-denied.jsonl` the check of the permission rules against the plugin template, the merge gate: one evaluation of the CI, the reviewer verdict and the decision register on HEAD, and the forge: the check of the settings of `develop`, the opening of the pull request and the arming of its auto-merge, on GitHub through `gh` and on GitLab through `glab`, and the replay of an epic: a disposable clone at a git ref, the replay report `<epic>.replay-<date>.json` and the comparison of two reports. It reads text, the state file, stories, brainstorms, epics, run reports, decision registers, git and the CI of the pull request through `gh` or `glab`, rewrites and pushes the branch through git, opens a pull request or arms its auto-merge through the forge CLI, and clones the repository with git and prepares the `claude` command of a replay without running it; it never merges and never pushes through the forge; it parses no command line (package `cmd/rbc` does) and registers no hook (package `internal/hook` does).

## Diagram

```
  cmd/rbc ──library──→ internal/harness ──library──→ internal/frontmatter
  internal/hook   ──library──→       │
                                     ├──→ .harness-state.json (file, lock)
                                     ├──→ .harness-reports/ (files)
                                     ├──→ .harness-verdict.json (file)
                                     ├──→ .harness-denied.jsonl (file, append)
                                     ├──→ replay dir (files), <epic>.replay-<date>.json (file)
                                     ├──→ settings files, permissions template
                                     ├──→ epic files (read)
                                     ├──→ decisions-and-questions.md (read)
                                     ├──→ gh, glab (process: CI, pull request, auto-merge, settings)
                                     └──→ git (process: read, rebase, push, clone)
```

## Boundaries

### library API of package `internal/harness`

Client code: `cmd/rbc`, `internal/hook`.

```go
type StopMotive int // 1..7
var ErrInvalidMotive error
IsValid(motive StopMotive) bool
Parse(text string) (StopMotive, error)

type Register struct { Rulings []Ruling; Problems []Problem }
ReadRegister(text string) Register // reads text, never a file

type StoryRun struct { Story string; DependsOn []string; Status StoryStatus; Stop *Stop; Cause string } // Status: running, submitted, stopped, skipped
type State struct { Version int; Presets []string; Target string; Stories []StoryRun; Settings Settings; Delivery Delivery; Budgets Budgets; Counters Counters; Attempts []Attempt; Stop *Stop; Finished bool } // Version 3
RunOver(s State) bool // finished, a valid run stop, or at least one story and none running
type Counters struct { FixRounds map[string]int; HookRelaunches int } // FixRounds: rounds spent per bug key
type Attempt struct { Bug string; Round int; Model, Changed, At string } // At: RFC 3339
(State) Enforced() bool
(State) Spent() []Counter // hookRelaunches only
type LaunchRequest struct { Preset Preset; Target string; Reset bool } // Target: a story or an epic of features/, an epic with PMF
type Launch struct { Outcome LaunchOutcome; OldTarget string; Switched Preset; Rollback string; Dirty bool }
type LaunchRefusalReason string // DetachedHead, NoCommit, TagExists
type LaunchRefusal struct { Reason LaunchRefusalReason; Tag string } // error of Launch
RollbackTag(epic string) string // "pmf/<epic>/avant"
type StateStore interface {
    Read() (State, error)
    Launch(req LaunchRequest) (Launch, error) // a *FieldError or *LaunchRefusal leaves file, tags and exclude unchanged
    Deliver(branch string) error // sets Delivery.Branch; *FieldError for an empty name, develop or main
    Stop(stop Stop) error
    StopStory(story string, stop Stop) error // motive 4 or 7; *FieldError stop.story, stop.motive, stop.detail
    Sync() (State, error) // re-reads the stories of the target under the lock, writes and returns the state; ErrAbsent without a file
    Finish() error
    Bump(counter Counter) (remaining int, err error) // refuses FixRounds and Minutes
    Attempt(bug, model, changed string) (remaining int, err error) // rounds left for bug
    Update(change func(*State) error) error
}
Open(dir string) (StateStore, error) // resolves the worktree root with git

type RefusalReason string // SameModelNoChange, BudgetExhausted
type SpentCounter struct { Counter Counter; Count, Budget int }
type Refusal struct { Reason RefusalReason; Spent []SpentCounter } // error of Attempt; Unwrap is ErrBudgetExhausted for BudgetExhausted

type ResolvedReason string // NoResolvedKey, UnreadableResolvedKey, ResolvedOlder, NoGitHistory, StoryUnchanged
type ResolvedFailure struct { Story, Brainstorm string; Reason ResolvedReason }
var ErrNotStory error
BrainstormPath(storyPath string) string
CheckResolved(storyPath string) ([]ResolvedFailure, error) // empty: pass

var ErrNoEpic, ErrSeveralEpics, ErrNotEpic, ErrNoBase error // epic of the branch absent or ambiguous, not an epic, no base

type Status string // DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED
type ReportRuling struct { Decided, Why string; CostIfWrong Cost; Origin string }
type ReportTests struct { Passed, Failed int }
type Measured struct { Start, End string; Seconds *int } // RFC 3339, written by the harness
type RunReport struct { Version int; Agent, Story string; Status Status; Files, Commands []string; Tests ReportTests; Ruled []ReportRuling; Measured *Measured; Missing bool; Fault string }
const ReportsDir string // ".harness-reports"
var ErrNoReport, ErrInvalidAgentID error
type ReportStore interface {
    Path(agentID string) (string, error) // ErrInvalidAgentID for an unsafe id
    Begin(agentID string, now time.Time) (path string, err error) // start of a run
    Check(agentID string) error // nil, ErrNoReport, a *FieldError, or an I/O error
    Refuse(agentID string, budget int) (left int, err error) // ErrBudgetExhausted at budget
    Complete(agentID string, now time.Time) error // writes Measured into the valid report, ends the run
    Missing(agentID, agentType string, now time.Time, fault string) error // writes the stub, ends the run
    Ended(agentID string) (bool, error)
}
OpenReports(dir string) (ReportStore, error) // resolves the worktree root with git

type ReviewReason string // EmptyReview, ReportMissing, ReportInvalid, ReportedUnchanged, Unreported, StoryNoInfix, StoryNoAC, ACNotCited
type ReviewFailure struct { Subject string; Reason ReviewReason; Value string }
type ReviewInput struct { Dir, Epic string }
(ReviewFailure) Line() string // stdout line of `check report`
CheckReport(in ReviewInput) ([]ReviewFailure, error) // empty: pass

const VerdictFile string // ".harness-verdict.json"
type VerdictResult string // VerdictPass, VerdictFail
type VerdictGap struct { What, Evidence, Story, AC string }
type Judgement struct { Result VerdictResult; Gaps []VerdictGap }
type Verdict struct { Version int; Head, Written string; Conformity, Quality Judgement }
type VerdictState string // VerdictMissing, VerdictStale, VerdictFailed, VerdictPassed
type VerdictCheck struct { State VerdictState; Verdict *Verdict; Head, Invalid string }
(VerdictCheck) Lines() []string // stdout of `check verdict`, empty when passed
WriteVerdict(dir string, input io.Reader, now time.Time) (Verdict, error) // stamps HEAD and now
CheckVerdict(dir string) (VerdictCheck, error) // writes nothing

type TidyReason string // TidyOff, NoDelivery, ProtectedBranch, NotDeliveryBranch, DirtyWorktree, NotFixup, Conflict, TreeDiffers, FixupLeft, NoRemote, PushRejected
type TidyFailure struct { Reason TidyReason; RolledBack bool; Value string; Detail []string } // error of TidyRun and TidyPush
type Tidy struct { Before, After string }
type Pushed struct { Remote, Branch, Head string }
type DirtyPath struct { Class, Path string } // Class: "target", "epic:<slug>", "story:<slug>" or "other"
type CleanState struct { Unsafe []string; Paths []DirtyPath } // outcome of ClassifyClean
var ErrUnknownCommit error
(TidyFailure) Lines() []string // stdout of `tidy run` and `tidy push` on failure
CheckDeliveryBranch(branch string) error // *FieldError for an empty name, develop or main
CheckTree(dir, before, after string) ([]string, error) // differing paths, empty: same tree; writes nothing
CheckClean(dir string, targets ...string) ([]string, error) // tracked paths that differ from HEAD, staged or not, unmerged included, minus the Compound documents of the targets; untracked and ignored never count; writes nothing
ClassifyClean(dir string, targets ...string) (CleanState, error) // the unsafe git states, or each dirty path with its owner; writes nothing
TidyRun(dir string) (Tidy, error) // absorbs the fixups of base..HEAD
TidyPush(dir string) (Pushed, error) // force-pushes the delivery branch with lease

type GateCheck string // GateCI, GateReviewer, GateRegistry, GateFix
type GateResult string // GatePass, GateFail, GatePending
type GateLine struct { Check GateCheck; Reason, Detail string }
type Gate struct { Result GateResult; Lines []GateLine } // Lines in check order, empty for GatePass
type GateInput struct { Dir, Epic string; CI CIReader; Wait time.Duration } // CI nil: the reader of DetectForge(Dir); Wait 0: one evaluation
(GateLine) String() string // stdout line `<check>: <reason>[ <detail>]`
CheckGate(in GateInput) (Gate, error) // writes nothing, keeps nothing
type FixEntry struct { Key string; Open bool; Line int }
type SubmittedWithFix struct { Story, Key string; NoEntry bool }
ReadFixDocument(text string) []FixEntry // open when `- Fixed:` is empty after trim
CheckFixes(path string) ([]SubmittedWithFix, error) // recomputed at each call, ErrInvalidFixPath on invalid use

type CIState string // CIPass, CIFail, CIPending
type CIJob struct { Name string; State CIState }
type CIReading struct { Head string; Jobs []CIJob } // Head: the commit the CI ran on; no job: no run on Head
type CIReader interface {
    Read(dir, branch string) (CIReading, error) // any error is an unreadable forge; never writes
}
type GitHubCI struct { Gh string; Env []string } // Read runs `gh pr view <branch>`; Gh empty: `gh` from PATH
type GitLabCI struct { Glab string; Env []string } // Read maps the jobs of the head pipeline of the merge request of the branch; Glab empty: `glab` from PATH

type ForgeKind string // ForgeGitHub, ForgeGitLab
type ForgeSetting struct { Name, State, Detail string } // State: missing | unreadable
type PullRequest struct { Number int; Base, Head, Mergeable string; AutoMerge bool; URL string } // GitLab: the merge request, Number its iid
type ForgeOutcome string // Opened, Reused, Requested, Armed, Cancelled, NotArmed
type ForgeResult struct { Outcome ForgeOutcome; PR PullRequest }
type ForgeReason string // ForgeNoDelivery, ForgeProtectedBranch, ForgeNotDeliveryBranch, ForgeOtherBase, ForgeNoOpenPullRequest, ForgeHeadDiffers, ForgeMergeableNow, ForgeError
type ForgeFailure struct { Reason ForgeReason; Value string } // error of OpenPullRequest, RequestAutoMerge, CancelAutoMerge
type ForgeInput struct { Dir string; Kind ForgeKind; Epic string; Forge Forge } // Kind empty: DetectForge(Dir); Forge nil: the adapter of Kind
var ErrNoOrigin, ErrUnknownForge error
type Forge interface {
    Settings(dir string) []ForgeSetting // never writes, never fails
    OpenPullRequests(dir, branch string) ([]PullRequest, error) // head is branch, any base
    CreatePullRequest(dir, branch, title, body string) (PullRequest, error)
    EnableAutoMerge(dir string, number int, head string) error // accepted only while the forge head is head
    DisableAutoMerge(dir string, number int) error
}
type GitHubForge struct { Gh string; Env []string } // Gh empty: `gh` from PATH
type GitLabForge struct { Glab string; Env []string } // Glab empty: `glab` from PATH; GitLab 17.7 or later
(ForgeSetting) Line() string // stdout line of `check forge`
(ForgeResult) Line() string // stdout line of `forge open-pr` and `forge auto-merge`
(*ForgeFailure) Error() string // `refused: <reason>[ <value>]`
DetectForge(dir string) (ForgeKind, error) // host of the remote origin: github.com, or a host containing gitlab
CheckForge(in ForgeInput) ([]ForgeSetting, error) // empty: pass; writes nothing
OpenPullRequest(in ForgeInput) (ForgeResult, error) // Reused or Opened, to develop, titled with the epic
RequestAutoMerge(in ForgeInput) (ForgeResult, error) // Armed or Requested for HEAD; never merges
CancelAutoMerge(in ForgeInput) (ForgeResult, error) // Cancelled or NotArmed, whatever the head

type ReplayChannel string // ChannelStop, ChannelQuestionTool, ChannelEndOfTurn, ChannelFile
type Asked struct { Channel ReplayChannel; At string; Motive StopMotive; Wording string } // Motive: 1..7 for the stop, 0 outside the stop list
type RefusalGroup struct { Command string; Source RefusalSource; Count int }
type ReplayMeasures struct { Questions, OutOfList int; OutOfListShare float64; OverturnedRulings int }
type ReplayReport struct { Version int; Epic, EpicPath, Ref, RefCommit, BossCommit, Date string; Complete bool; Measures ReplayMeasures; Asked []Asked; Refusals []RefusalGroup; Limits []string; Path string } // Path: set by ReadReplayReport only
type ReplayInput struct { Epic, Ref, PluginRoot, TempDir string; Budget float64 } // Budget 0: 25
type Replay struct { Dir, Clone, Transcript, Command, ReportCommand string }
type ReplayReason string // UnknownRef, EpicAbsentAtRef
type ReplayRefusal struct { Reason ReplayReason; Value string } // error of PrepareReplay; nothing created
type ReplayComparison struct { Lines, Fails []string } // passes when Fails is empty
var ErrNotReplay, ErrOtherEpic error
PrepareReplay(in ReplayInput) (Replay, error) // clone at Ref, replay.json, fence settings; runs nothing
BuildReplayReport(dir, transcript string, now time.Time) (ReplayReport, error) // ErrNotReplay without replay.json
WriteReplayReport(dir string, r ReplayReport) (string, error) // next to the real epic, never overwrites
ReadReplayReport(path string) (ReplayReport, error) // *FieldError for an unknown field or a version other than 1
CompareReplay(before, after ReplayReport) (ReplayComparison, error) // ErrOtherEpic when Epic differs

const DeniedFile string // ".harness-denied.jsonl"
type RefusalSource string // SourceClassifier, SourceGuard
type RefusalLine struct { Date string; Source RefusalSource; Tool, Command, Reason string } // Date: RFC 3339
type RefusalJournal interface {
    Append(line RefusalLine) error // nothing written, nil, without a state file at the root
    Read() ([]RefusalLine, error) // file order; a malformed line: *FieldError
}
OpenJournal(dir string) (RefusalJournal, error) // resolves the worktree root with git

type PermissionReason string // MissingAllow, MissingDeny, ExtraPushAllow
type PermissionFailure struct { Reason PermissionReason; Rule, Source string } // Source: ExtraPushAllow only
type PermissionsInput struct { Template, ConfigDir, Project string }
(PermissionFailure) Line() string // stdout line of `check permissions`
CheckPermissions(in PermissionsInput) ([]PermissionFailure, error) // empty: pass
```

- `Attempt` counts one correction round of a bug in `Counters.FixRounds[bug]` and appends an `Attempt`. It refuses with a `*Refusal`: `BudgetExhausted` when `fixRounds` of the bug, `hookRelaunches` or the minutes without progress reached their budget (every spent counter listed), `SameModelNoChange` when the model repeats the previous round of the bug with an empty or identical `changed`. Minutes without progress run from the earliest attempt not older than the committer date of HEAD. A version 1 file is read with its integer `counters.fixRounds` dropped.
- `CheckResolved` reads the story, its brainstorm in the same directory (`<name>.brainstorm.md`) and git; never the state file. No brainstorm: pass. The key `resolved` (legacy name `reintegration`) is read from the story frontmatter; the brainstorm date is git's: today when `git status` lists the file, else the date of its last commit (`git log -1 --format=%cs`), else today. Without a working git the fact `no git history` replaces the date comparison and `StoryUnchanged`. "Older" is strict. `StoryUnchanged` is reported on git proof only, every other git doubt abstains.
- `Launch` resolves the target: `features/**/<slug>/<slug>.story.md` is a story, `features/**/<slug>/` holding an `*.epic.md` is an epic, `__done/`, `__cancelled/`, `__future/` and `__chore/` excluded. A story target is the only story of the run; an epic target lists every ACTIVE or READY story under it, and `Sync` adds the stories written during the run, reads `submitted` from SUBMITTED, LANDED, DONE or `__done/`, stops on an unknown dependency or a cycle (motive 4) and recomputes `skipped`. `RunOver` is true on `finished`, a valid run stop, or at least one story and none running.
- The epic lookup (`resolveEpic`, `epicsNamed`, `relativeTo`, in `epic.go`) takes `Epic`, else the one of the branch `epic/<name>` under `features/`, `__done` excluded; a missing or ambiguous epic, an unknown base or a non-repository is an error.
- `ReportStore` keeps one current run per agent id. `Begin` stores the start time in `.harness-reports/.runs/<agentID>.json`: a run not ended is kept, a run ended is archived as `<agentID>.<n>.json` and a new one starts. The report of the sub-agent is `.harness-reports/<agentID>.json`. `Check` validates the file the sub-agent wrote; `Complete` adds `Measured` (start, end, seconds); `Missing` replaces the file with a stub `{version, agent, missing, fault, measured}`. `Refuse` counts the refusals of the run against the `hookRelaunches` budget. An agent id that is empty, starts with a dot or holds `/`, `\` or `..` is refused.
- `CheckReport` compares the net diff of HEAD against the merge-base (`develop`, else `main`) with the current run reports (the run records, archived reports ignored) and the `AC-<infix>-<n>` of the stories of the epic. The epic is the one of `Epic`, else of the branch (see the epic lookup). It reports a missing or invalid report, a reported file changed by no commit of the branch, a file of the diff in no report (the harness files and `go/bin/` exempt), a story without infix or AC, an AC cited by no test of the diff and no report. An empty net diff is the single failure `EmptyReview`. The failures are sorted by reason; it writes nothing.
- `WriteVerdict` reads the two judgements `conformity` and `quality` as JSON, refuses an unknown field, a missing judgement, a result other than `pass` or `fail`, a `fail` without gap, a `pass` with a gap and a blank `what` or `evidence`. It stamps `Head` and `Written`, writes `.harness-verdict.json` atomically at the worktree root and excludes it from git. `CheckVerdict` reads it: `VerdictMissing` (absent, or out of shape with `Invalid` set), `VerdictStale` (`Head` is not the current HEAD), `VerdictFailed`, else `VerdictPassed`.
- `Launch` resumes a state with `Delivery.Branch` emptied: a delivery is given per invocation, then set by `Deliver`. A resume under another preset applies it (`Presets`, `Settings`, `Delivery.Tidy`) and reports the old one in `Launch.Switched`.
- `Launch` of a PMF state sets the lightweight local tag `pmf/<epic>/avant` on HEAD and reports it in `Launch.Rollback`, with `Dirty` when tracked changes are uncommitted. An existing tag is kept on a resume or when the file already held PMF, else `TagExists`. A tag set by a call whose write fails is deleted. `LaunchRefusal` (`DetachedHead`, `NoCommit`, `TagExists`) and a `*FieldError` on `preset` or `epic` (unknown preset, epic missing with PMF or given with ATW, epic that makes no tag name) are raised before any write.
- `CheckTree` compares the trees of two commits and writes nothing. `CheckClean` runs `git status --porcelain` without untracked files at the worktree root and returns the sorted tracked paths that differ from HEAD, staged or not; untracked and ignored files never count. A target tolerates its Compound documents: story, brainstorm, design and fix of a story, plus the epic and the bulk of an epic; an unmerged path is never tolerated. `ClassifyClean` returns `Unsafe` (detached HEAD, merge, rebase, cherry-pick or revert in progress) and no path, or each dirty path with its class. Both write nothing and read no state file; a non-repository is an error. `TidyRun` reads `State.Delivery.Tidy`, refuses a protected or dirty branch and any `squash!` or `amend!` commit, runs one non-interactive autosquash rebase of `base..HEAD` onto the base (`develop`, else `main`), and rolls HEAD back to `Tidy.Before` on a conflict, a tree that differs or a fixup left. `TidyPush` runs only when `Delivery.Tidy` is true, `Delivery.Branch` names the current branch and no fixup remains; it pushes with `--force-with-lease` to the upstream remote or `origin`. Both return a `*TidyFailure` when they stop.
- `RefusalJournal` appends one JSON line per refusal to `.harness-denied.jsonl` at the worktree root and reads them back. `SourceClassifier` is a refusal of the auto mode classifier, `SourceGuard` a push refused by the push guard. Without `.harness-state.json` at the root, `Append` writes nothing.
- `PrepareReplay` refuses with a `*ReplayRefusal` (`UnknownRef`, `EpicAbsentAtRef`) before creating anything. It clones the repository at `Ref` into `rb-replay-<epic>-*` of `TempDir` (else the OS temp dir), writes `replay.json` and `fence.settings.json`, and returns the headless `claude` command and the report command for Nicolas to run; it launches nothing. `BuildReplayReport` reads the transcript and the files left in the clone: `Asked` through the four channels, `RefusalGroup` from `.harness-denied.jsonl`, the three measures. `WriteReplayReport` names the file `<epic>.replay-<date>.json`, suffixed `.<n>` from 2 on a same-day report. `CompareReplay` reports `out-of-list rose` and `incomplete <path>` as `Fails`.
- `CheckPermissions` compares the union of the allow and deny rules of the settings files (`ConfigDir`, `Project`) with the template. It reports a template rule missing (`MissingAllow`, `MissingDeny`) and an allow rule of the settings that opens `git push` (`ExtraPushAllow`). It writes nothing.
- `CheckGate` evaluates `ci`, `reviewer` and `registry` on HEAD in this order and never stops at the first failure. `ci` reads the open pull request of the current branch through the `CIReader`, `GitHubCI` or `GitLabCI` after `DetectForge` when `GateInput.CI` is nil: `failed`, `pending`, `no run for`, `stale` (the CI ran on another commit than HEAD), `unreadable`; a failure beats a pending CI. `reviewer` is `CheckVerdict`. `registry` reads `decisions-and-questions.md` next to the epic with `ReadRegister`: an `atw` ruling of cost `TouchesOutside` without a later `user` ruling of the same key and file, and every problem of the register. `fix` reads `<epic stem>.fix.md` next to the epic: one line `fix: open <keys>` for the entries whose `- Fixed:` is empty, evaluated last. A `fix` line makes the result `GateFail`; `Wait` ignores `fix` lines. `CheckFixes` lists the open keys of the `submitted with fix` Decisions lines of the SUBMITTED and LANDED stories of an epic or of one story; a key without entry reads open. The result is `GatePass` without line, `GatePending` when the only line is `ci: pending`, else `GateFail`. With `Wait`, it evaluates again every 30 seconds while the only line is `ci: pending` or `ci: no run for`, up to `Wait`. The epic resolves as in `CheckReport` (see the epic lookup).
- `CheckForge` lists each missing or unreadable setting of `develop` for `ForgeInput.Kind`, else the detected forge: auto-merge, protected branch, required checks and admins on GitHub (the rulesets are never read), version, pipelines must succeed, protected branch and admins on GitLab. No forge call writes.
- `OpenPullRequest`, `RequestAutoMerge` and `CancelAutoMerge` refuse with a `*ForgeFailure` before any forge call unless `Delivery.Branch` is explicit, HEAD is on it and it is not protected. `OpenPullRequest` reuses the open pull request of the branch to `develop`, else opens one titled with the epic, whose body carries the epic path and HEAD; an open pull request to another base is `ForgeOtherBase`. `RequestAutoMerge` arms a merge commit only while the forge head is HEAD (`ForgeHeadDiffers`), refuses a pull request mergeable now (`ForgeMergeableNow`) and re-reads it. `CancelAutoMerge` disarms whatever the head. A process or decode error of the CLI is `ForgeError`, never a pass. No method pushes or merges.
- The first write creates `.harness-reports/` and adds `/.harness-reports/` to `info/exclude` of the git directory, as `Launch` does for the state file.
- The remaining types and constants (`Cost`, `Confidence`, `Reason`, `Ruling`, `Problem`, `Preset`, `Counter`, `Minutes`, `Stop`, `Settings`, `Delivery`, `Budgets`, `LaunchOutcome`, `FieldError`, the errors of the state file) are listed in [go](../../go.archi.md).

## Dependencies

- Depends on: package `internal/frontmatter` (`Parse`, `Meta.Lookup`, `ReadMarker`, `Validate`), used by the resolved check and the epic lookup; the Go standard library; the `git` executable, also to clone the replay; the `gh` executable, through `GitHubCI` and `GitHubForge`; the `glab` executable, through `GitLabCI` and `GitLabForge`; `hooks/permissions.template.json`, passed by the caller; the Stop list and Decision register sections of `agents/boss.md`, read by its tests.
- Used by: `cmd/rbc` (subcommand `harness`, `hook` passing `Open`, `OpenReports` and `OpenJournal`), `internal/hook` (`StateStore`, `State.Enforced`, `Stop`, `IsValid`, `ReportStore`, `RefusalJournal`, `RefusalLine`, `RunReport` fields through `FieldError`).
