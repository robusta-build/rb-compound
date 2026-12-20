# Architecture: go

**Last updated:** 2026-11-30
**Kind:** module

## Parent

- [rb-compound](../rb-compound.archi.md)

## Children

- [cmd/rbc](cmd/rbc/rbc.archi.md)
- [internal/hook](internal/hook/hook.archi.md)
- [internal/harness](internal/harness/harness.archi.md)
- [internal/frontmatter](internal/frontmatter/frontmatter.archi.md)

## Overview

The Go sources of the plugin executable `rbc` (module `github.com/robusta-build/rb-compound/go`, Go 1.23, no cgo), its build tooling and its committed binaries for five platforms. It registers the subcommands `version`, `frontmatter` (`migrate`, `check`), `hook`, `bulker` and `harness`. The skill `frontmatter` calls `frontmatter`; the registrations of package `hooks` (`SessionStart`, `Stop`, `SubagentStart`, `SubagentStop`, `PreToolUse`) call `hook`; the agents `bulkman` and `boss` call `bulker`; the agent `boss` calls `harness`. It is not a library: nothing imports it.

## Apps, modules, packages

- package `cmd/rbc` — the executable; registers `version`, which prints `rbc <os>/<arch> <sources prefix>`, `frontmatter`, run by package `internal/frontmattercmd`, `hook`, run by package `internal/hook`, `bulker`, run by package `internal/bulker`, and `harness`, run by `harness.go` over package `internal/harness`
- package `cmd/launch` — the Windows entry `rbc.exe`; starts the executable of the declared architecture next to itself
- package `cmd/build` — maintainer tooling, `build` and `check`; nothing calls it at run time
- package `internal/cli` — subcommand dispatch
- package `internal/hook` — the hook command, dispatched on `hook_event_name`: on `SessionStart`, the body of `compound-routine` as session context and the free-version reminder, one JSON line on stdout; on `Stop`, `SubagentStop` and `PreToolUse`, the ATW guards, which read the state file through package `internal/harness`; on `SubagentStart`, `SubagentStop` and `PreToolUse`, the run report guards, which time each sub-agent run and require its report through the `ReportStore` of package `internal/harness`
- package `internal/bulker` — the subcommand `bulker`: gathers the `## Open Questions & Gaps` entries of an epic into the YAML form `<epic>.bulk.yaml` or the Markdown form `<epic>.bulk.md`, converts one form into the other and copies the filled Answers back to their sources; reads the infix of a document from its frontmatter
- package `internal/frontmatter` — reads and writes the YAML frontmatter of a text, never a file; the schema of the five document kinds, the migration of the bold markers and the check of a text
- package `internal/frontmattercmd` — the subcommand `frontmatter`: finds the Claude project, walks the documents under a target, runs `migrate` and `check`, writes the files
- package `internal/harness` — the vocabulary of the ATW harness: `StopMotive`, the seven stop motives numbered 1 to 7, `IsValid` and `Parse`; its test reads the Stop list section of `agents/boss.md` and compares its numbers with the constants; the decision register reader, `ReadRegister`, which turns the text of a register into rulings (number, origin, key, file, decided, why, cost, confidence) and problems (malformed line, duplicate number, duplicate key), the state file `.harness-state.json` of a worktree: `State`, `StateStore`, `Open`, the fix attempts counted per bug by `Attempt`, the resolved check of a story, `CheckResolved`, which reads the story frontmatter through package `internal/frontmatter`, the brainstorm and git, the run reports of the sub-agents, `ReportStore` over the folder `.harness-reports/`, the report check, the verdict file, the clean-tree check `CheckClean`, the tidy of the delivery branch, the refusal journal, the check of the permissions, the merge gate `CheckGate` with the CI readers `GitHubCI` and `GitLabCI`, and the forge: `DetectForge`, `CheckForge`, `OpenPullRequest`, `RequestAutoMerge`, `CancelAutoMerge` over `GitHubForge` (`gh`) and `GitLabForge` (`glab`); the whole API is in [internal/harness](internal/harness/harness.archi.md)
- package `internal/platform` — the five platforms and the choice of one from a declared OS and architecture
- `cmd/launch/rbc.sh` — the macOS and Linux entry, a `/bin/sh` script, copied to `bin/rbc`
- `bin/` — the five executables, the two entries and `fingerprint.txt`, committed

## Diagram

```
  cmd/build ───────────→ internal/platform ←──────────── cmd/launch
  (writes bin/)                 ↑
                                │
  cmd/rbc ──→ internal/cli
        │
        ├──→ internal/hook ──→ internal/cli
        │         └──→ internal/harness
        │
        ├──→ internal/bulker ──→ internal/cli
        │          │
        │          ├──→ internal/frontmatter
        │          └──→ golang.org/x/text
        │
        ├──→ internal/frontmattercmd ──→ internal/cli
        │             │
        │             └──→ internal/frontmatter ──→ go.yaml.in/yaml/v3
        │
        └──→ internal/harness ──→ internal/frontmatter
                  ├──→ go.yaml.in/yaml/v3
                  ├──→ gh, glab (process: CI, pull request, auto-merge)
                  └──→ git (process)
```

## Boundaries

### CLI API of module `go`

Client code: a Claude Code user, the skill `frontmatter`.

```
go/bin/rbc <subcommand>         macOS, Linux
go/bin/rbc.exe <subcommand>     Windows
rbc version
rbc frontmatter migrate <target> [--dry-run] [--json]
rbc frontmatter check <target> [--json]
rbc hook
rbc bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--json] [--dry-run]
rbc bulker --help | --version
rbc harness write --preset atw|pmf --target <slug> [--reset]
rbc harness stop [--story <slug>] --motive <1-7> --detail <text>
rbc harness finish
rbc harness read
rbc harness check resolved <story path>
rbc harness bump hookRelaunches
rbc harness attempt --bug <key> --model <id> [--changed <text>]
rbc harness check report [--epic <path>]
rbc harness check verdict
rbc harness check clean [--target <path>[,<path>…]] [--classify]
rbc harness check tree --before <commit> --after <commit>
rbc harness check permissions
rbc harness check gate [--epic <path>] [--wait <seconds>]
rbc harness check forge [github|gitlab]
rbc harness forge open-pr [--epic <path>]
rbc harness forge auto-merge [--cancel]
rbc harness verdict write
rbc harness tidy run|push
cd go && go run ./cmd/build build | check
```

- `version` prints one line and exits 0. `frontmatter` exits 0 done (for `check`, no error finding); 1 usage error; 2 no Claude project (nearest ancestor holding `CLAUDE.md` or `.claude`) or target outside it; 3 `migrate` conflict or unreadable document (nothing written), `check` error finding; 4 write failure. `migrate` moves the bold markers of the header zone into the frontmatter and writes; `--dry-run` writes nothing; `--json` prints one object on stdout. A missing or unknown subcommand prints the usage on stderr, exit 1.
- An entry exits 127 when no executable exists for the platform, 126 when the target lacks the execute permission; it never exits 2.
- `hook` is the hook of `hooks/hooks.json`: stdin is the hook event, dispatched on `hook_event_name`; any other value, a missing field or a stdin that is not JSON runs `SessionStart`. `SessionStart`: exit 0 with one JSON line `{systemMessage?, hookSpecificOutput}` on stdout, exit 1 with one line `rbc hook: <reason>` on stderr and nothing on stdout; the context is the body of `skills/compound-routine/SKILL.md`, capped at 10000 runes; `systemMessage` carries the free-version reminder, drawn at startup of an interactive session without a valid `license_number`. `Stop`, `SubagentStop`: exit 0, stdout empty to let through, `{decision: "block", reason}` to send back. `SubagentStart`: exit 0, stdout empty, or `hookSpecificOutput` with `additionalContext`, the path and fields of the run report. `PreToolUse`: exit 0, stdout empty to let through, `hookSpecificOutput` with `permissionDecision: "deny"` to refuse. A guard that cannot read the state lets through, exit 0, one stderr line.
- `bulker` gathers the entries into the forms it names, `--yaml` (`<epic>.bulk.yaml`), `--markdown` (`<epic>.bulk.md`) or both, and rewrites every form on disk; `--if-exists` alone names none and rewrites only the forms on disk. `bulker convert` writes the other form of a bulk file. `bulker resolve` copies each filled Answer of the forms on disk into its source entry, then rebuilds or deletes each form on disk. Every run reads the Answers of each form on disk before writing. `<target>` is an epic folder, an `<epic>.epic.md`, an `<epic>.bulk.md` or an `<epic>.bulk.yaml`. `--dry-run` writes nothing; `--json` prints one object, `version: 2`; `--if-exists` (a gathering or `resolve`) exits 0 and writes nothing when no form is on disk. Exit 0 done; 1 usage error, or a gathering or a conversion refused, nothing written; 2 target outside the Claude project; 3 `resolve` preflight failure, nothing written; 4 write failure.
- `harness` keeps `.harness-state.json` at the root of the worktree; the run reports of the sub-agents live in `.harness-reports/`, written by `hook`, excluded from git, never read by `harness`. `write` prints `fresh|resumed|reset <target>` or `replaced <old> by <new>`; `read` prints the state as JSON; `bump` prints the remaining count; `attempt` counts one correction round of a bug and prints the rounds left for it, and refuses (exit 1, one stdout line `same-model-no-change` or `budget-exhausted <counter> <n>/<max>, ...`) a round on the same model with no declared change or any round once a budget is spent. Exit 0 done; 1 usage error (for `read`, an invalid file); 2 not a git repository; 3 no state file (for `read`, also not a repository); 4 write failure or locked file. Each error is one stderr line `rbc harness: <reason>`. `check resolved` prints one line per failed fact on stdout, `<story path>: <reason> (brainstorm <brainstorm path>)`, and never reads the state file: exit 0 pass, 1 a fact failed, 5 invalid use (no path, unknown check, story not found).
- `harness check clean` prints one path per line for each tracked file that differs from HEAD, staged or not, and writes nothing; untracked and ignored files never count: exit 0 clean, 1 paths listed, 5 invalid use (unknown argument, not a repository, a target that is no story, epic or epic folder). `--target` tolerates the Compound documents of the given stories or epics: story, brainstorm, design and fix of a story, plus the epic and the bulk of an epic, `<epic>.bulk.md` and `<epic>.bulk.yaml`; an unmerged path is never tolerated. `--classify` prints `<class> <path>` lines, class `target`, `epic:<slug>`, `story:<slug>` or `other`; a detached HEAD or a merge, rebase, cherry-pick or revert in progress prints only `unsafe <reason>` lines, exit 1.
- `harness check gate` evaluates `ci`, `reviewer` and `registry` on HEAD and prints one `<check>: <reason>[ <detail>]` line per failed condition: exit 0 pass, 1 a condition failed, 2 only the CI is pending, 5 invalid use; `--wait` evaluates again every 30 s while the CI is pending or has no run. `harness check forge` prints one `<setting>: <state>[ <detail>]` line per missing or unreadable setting of `develop` on the forge of origin (GitHub through `gh`, GitLab through `glab`) or of the given kind, and writes nothing: exit 0 pass, 1 lines printed, 5 invalid use. `harness forge open-pr` reuses or opens the pull request of the delivery branch to `develop`; `harness forge auto-merge` arms the auto-merge of the pull request for HEAD, `--cancel` disarms it. Both print one outcome line (`opened|reused #<n> <url>`, `requested|armed|cancelled|not armed #<n> <mergeable>`; exit 0) or `refused: <reason>[ <value>]` (exit 1), 5 invalid use; they refuse unless the delivery branch is explicit, HEAD is on it and it is not protected, and never push or merge. The other `harness` commands are described in [cmd/rbc](cmd/rbc/rbc.archi.md).
- `build` compiles the five executables, then writes `bin/fingerprint.txt` last. `check` compares the sources fingerprint of the working tree with the one at HEAD, exit 0 when equal, 3 with the differences listed otherwise.

### library API of package `internal/cli`

Client code: `cmd/rbc`.

```go
type Stdio struct { In io.Reader; Out, Err io.Writer }
type Command interface { Name() string; Run(args []string, stdio Stdio) int }
Dispatch(commands []Command, args []string, stdio Stdio) int
```

### library API of package `internal/platform`

Client code: `cmd/launch`, `cmd/build`.

```go
type Platform struct { OS, Arch string }
Targets() []Platform
Select(os, arch string) (Platform, error)
(Platform) FileName() string
```

### library API of package `internal/hook`

Client code: `cmd/rbc`.

```go
type Env func(key string) (value string, ok bool)
type Draw func() float64
type Deps struct { Env Env; Executable func() (string, error); Draw Draw; Open func(dir string) (harness.StateStore, error); Reports func(dir string) (harness.ReportStore, error); Now func() time.Time }
Run(stdio cli.Stdio, deps Deps) int
```

### library API of package `internal/harness`

Client code: `cmd/rbc`, `internal/hook`. The state, verdict, tidy, gate, forge, journal and permissions APIs are in [internal/harness](internal/harness/harness.archi.md).

```go
type StopMotive int // 1..7
const IrreversibleOperation, SecuritySensitiveAction, UndelegatedOutsideEffect, BrokenPlan, BrokenEpicBoundary, UnmetEpicDependency, EscalationBudgetExhausted StopMotive // 1..7
var ErrInvalidMotive error
IsValid(motive StopMotive) bool
Parse(text string) (StopMotive, error)

type Cost string // ReversibleInStory, ReversibleInEpic, TouchesOutside
type Confidence string // High, Medium, Low
type Reason string // Malformed, DuplicateNumber, DuplicateKey
type Ruling struct { Line, Number int; Origin, Key, File, Decided, Why string; Cost Cost; Confidence Confidence }
type Problem struct { Line int; Reason Reason; Other int }
type Register struct { Rulings []Ruling; Problems []Problem }
ReadRegister(text string) Register // reads text, never a file

const StateFile string // ".harness-state.json"
type Preset string // ATW, PMF
type Counter string // FixRounds, HookRelaunches
const Minutes Counter // names the time budget in a refusal; Bump refuses it
type Stop struct { Motive StopMotive; Detail string }
type Settings struct { RloqAnswer, StopRight, WorkBranch string; PullRequest bool; Review string }
type Delivery struct { Branch, Merge string; Tidy bool }
type Budgets struct { FixRounds, HookRelaunches, Minutes int }
type Counters struct { FixRounds map[string]int; HookRelaunches int } // FixRounds: rounds spent per bug key
type Attempt struct { Bug string; Round int; Model, Changed, At string }
type StoryRun struct { Story string; DependsOn []string; Status StoryStatus; Stop *Stop; Cause string } // Status: running, submitted, stopped, skipped
type State struct { Version int; Presets []string; Target string; Owner string; Stories []StoryRun; Settings Settings; Delivery Delivery; Budgets Budgets; Counters Counters; Attempts []Attempt; Stop *Stop; Finished bool } // Version 4
RunOver(s State) bool // finished, a valid run stop, or at least one story and none running
type FieldError struct { Field, Reason string }
var ErrAbsent, ErrNotRepository, ErrBudgetExhausted, ErrLocked error
(State) Enforced() bool
(State) Spent() []Counter // hookRelaunches only
type LaunchOutcome string // Fresh, Resumed, Reset, Replaced
type Launch struct { Outcome LaunchOutcome; OldTarget string }
type StateStore interface {
    Read() (State, error)
    Launch(req LaunchRequest) (Launch, error) // the target is a story or an epic of features/
    Sync() (State, error) // re-reads the stories of the target from features/ under the lock
    StopStory(story string, stop Stop) error // motive 4 or 7; the transitive dependants become skipped
    Deliver(branch string) error // sets Delivery.Branch; *FieldError for an empty name, develop or main
    Stop(stop Stop) error
    Finish() error
    Bump(counter Counter) (remaining int, err error) // refuses FixRounds and Minutes
    Attempt(bug, model, changed string) (remaining int, err error) // rounds left for bug
    Update(change func(*State) error) error
}
Open(dir string) (StateStore, error) // resolves the worktree root with git
type RefusalReason string // SameModelNoChange, BudgetExhausted
type SpentCounter struct { Counter Counter; Count, Budget int }
type Refusal struct { Reason RefusalReason; Spent []SpentCounter } // error of Attempt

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
```

### library API of package `internal/frontmattercmd`

Client code: `cmd/rbc`.

```go
type Command struct { Dir string }
(Command) Name() string
(Command) Run(args []string, stdio cli.Stdio) int
```

### library API of package `internal/bulker`

Client code: `cmd/rbc`.

```go
type Command struct { Cwd, Today, Version string }
(Command) Name() string
(Command) Run(args []string, stdio cli.Stdio) int
type Form string // FormYAML, FormMarkdown
type Options struct { Cwd, Today, Version string; DryRun, IfExists bool }
type Report struct { ... }
Gather(target string, forms []Form, opts Options) Report
Resolve(target string, opts Options) Report
Convert(bulkFile string, to Form, opts Options) Report
```

### library API of package `internal/frontmatter`

Client code: `internal/frontmattercmd`, `internal/bulker`.

```go
type Entry struct { Key, Value, Raw string }
type Meta []Entry
type Document struct { Meta Meta; Body string }
type Repair struct { Line int; Text string; Kind RepairKind }
type LineError struct { Line int; Text string; Reason Reason }
Parse(text string) (Document, []Repair, error)
Stringify(doc Document) (string, error)
Keys() []string
(Meta) Get(key string) (string, bool)
(Meta) Set(key, value string) Meta
(Meta) Delete(drop ...string) Meta
type DocKind string
type Finding struct { File string; Line int; Severity Severity; Reason Reason; Key string }
type Conflict struct { Line int; Key, Frontmatter, Marker string }
type Migration struct { Text string; Changed bool; Conflicts []Conflict; Repeated []MarkerLine; Repairs []Repair }
KindOf(name string) (DocKind, bool)
ReadMarker(kind DocKind, line string) (Meta, string, bool)
Migrate(kind DocKind, text string) (Migration, error)
Check(kind DocKind, file, text string) []Finding
Validate(kind DocKind, key, value string) (Reason, bool)
KeyPresence(kind DocKind, key, status string) Presence
Statuses(kind DocKind) (written, legacy []string)
```

## Dependencies

- Depends on: the executables `git`, `gh` and `glab`, called as processes by `internal/harness`; the Go standard library and `go.yaml.in/yaml/v3` v3.0.6, imported by `internal/frontmatter`, `internal/harness` and `internal/bulker`, and `golang.org/x/text` v0.21.0, imported by `internal/bulker` only; Go 1.23.2 toolchain to build.
- Used by: the skill `frontmatter` of app `rbc`; package `hooks`, which runs `rbc hook` at `SessionStart`, `Stop`, `SubagentStart`, `SubagentStop` and `PreToolUse`; the agents `bulkman` and `boss`, which run `rbc bulker`; the agent `boss`, which runs `rbc harness`, `check gate`, `check forge`, `forge open-pr` and `forge auto-merge` included.
