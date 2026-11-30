---
lastUpdate: '2026-11-29'
feature: run-report
infix: RUNREPORT
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '5e75ce3'
sources: '[story](./run-report.story.md), [brainstorm](./run-report.brainstorm.md), [epic](../harness-mechanics.epic.md), [atw-stop-hook design](../atw-stop-hook/atw-stop-hook.design.md)'
---
# Design: the run report of a sub-agent, timed by the harness

Status note: validated by boss atw

## Goal

`rb-compound hook` gains a `SubagentStart` branch and one guard appended after the ATW guards of `SubagentStop` and `PreToolUse`. In an enforced ATW run, a Compound sub-agent (Boss excepted) gets the path of its report at start, is refused its hand-back while the report on disk is absent or malformed, and the harness writes the measured part (start, end, seconds) into the accepted report, or a "missing" stub once the refusal budget of the run is spent. `internal/harness` gains the report store. Why: [story](./run-report.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`, plus the plugin client.

  Claude Code, via hooks/hooks.json [modified]
      │ CLI (`rb-compound hook`, event JSON on stdin)
      ↓
  cmd/rb-compound [modified: hook.go]
      │ library
      ↓
  internal/hook [modified]
      │ library
      ↓
  internal/harness [modified: report store]
      │
      ├──→ .harness-reports/ (files, worktree root, git-excluded)
      └──→ git (process)

  Prose only, no arrow: skills/*-method/SKILL.md, boss-method excepted
```

The boundaries-gate and fixman-budgets designs change `internal/harness` in parallel. This design adds new files to it (report store, report types) and touches one existing function, `excludeFromGit`, which takes the line to add as a parameter. `StateStore`, `State` and the state file are unchanged.

### CLI API of `rb-compound hook` — modified

Client code: Claude Code, through `hooks/hooks.json`. Same executable, `args: ["hook"]`, exec form, `timeout: 10`.

`hooks/hooks.json` gains one entry: `SubagentStart`, no matcher. `SubagentStop` and `PreToolUse` (matcher `AskUserQuestion|SubagentHandback`) are unchanged.

```
rb-compound hook                              stdin: event JSON
  hook_event_name = SubagentStart
      exit 0, stdout empty                    nothing to say
      exit 0, { "hookSpecificOutput": { "hookEventName": "SubagentStart",
                "additionalContext": "<report path and format>" } }
  hook_event_name = SubagentStop              unchanged shape
      exit 0, stdout empty | { "decision": "block", "reason": "<text>" }
  hook_event_name = PreToolUse                unchanged shape
      exit 0, stdout empty | hookSpecificOutput, permissionDecision "deny"
  stderr: at most one line `rb-compound hook: <cause>` when the state or a
          report cannot be read or written; the exit code stays 0
```

Guarantees:

- Every branch of this story exits 0. `SubagentStart` never blocks.
- No state file, `cwd` outside a git repository, a state that `Enforced` says free, a caller that is not a Compound sub-agent: nothing on stdout or stderr, no file read beyond the state, no file written, no `.harness-reports/` created (AC-RUNREPORT-5).
- An `internal/harness` error other than `ErrNoReport`, `*FieldError` and `ErrBudgetExhausted` lets through with its stderr line: the guard fails open, like the ATW guards.

Who owes a report, read from the event by the existing `classify`: `CompoundAgent` only (`agent_type` starting with `rb-compound:`, not `rb-compound:boss`). The main session, the Boss, `Explore` and the internal agents of Claude Code (`agent_type` empty, or the session's agent: the Boss or none in ATW) fall in the other classes.

Reasons and context, in English, read by a model:

- Context at `SubagentStart`: the absolute path of the report, the rule "write it before handing back, rewrite it if refused", the fields and the four statuses, and "no time field: the harness measures start, end and duration".
- Refusal, same text at `PreToolUse` and `SubagentStop`: the absolute path, the fault (`<field>: <reason>`, or "no report"), the expected fields, the four statuses, the refusals left in this run.

### library API of package `internal/hook` — modified

Client code: `cmd/rb-compound/hook.go`.

Types:

```go
// Deps are the outside effects of Run; production values in cmd/rb-compound.
type Deps struct {
  Env        Env
  Executable func() (string, error)
  Draw       Draw
  Open       func(dir string) (harness.StateStore, error)  // harness.Open
  Reports    func(dir string) (harness.ReportStore, error) // new: harness.OpenReports
  Now        func() time.Time                              // new: time.Now
}

// Verdict is the decision of one guard; the zero value lets through.
type Verdict struct {
  Block   bool
  Reason  string
  Context string // new: additionalContext, SubagentStart only
}
```

Interfaces (internal, the dispatch point of R-ATWSTOPHOOK-83):

```go
// guards run in order; the first verdict with Block or Context wins.
var guards = map[string][]guard{
  "Stop":          {atwTurnEnd},
  "SubagentStart": {runReportStart},                                   // new
  "SubagentStop":  {atwTurnEnd, atwStatus, runReportEnd},              // appended
  "PreToolUse":    {atwQuestion, atwStatus, atwTurnEnd, runReportEnd}, // appended
}

type Scope struct {
  Store   harness.StateStore
  State   harness.State
  Caller  Caller
  Root    string
  Reports func() (harness.ReportStore, error) // new: opened on Event.Cwd on first use
  // … Now time.Time (new, read once from Deps.Now)
}
```

Dispatch contract:

- `Run` dispatches `SubagentStart` to `runGuards` because the key exists in `guards`; the SessionStart branch is unchanged.
- The dispatcher reads the state as today; `ErrNotRepository` and `ErrAbsent` let through before any guard.
- `runReportStart` and `runReportEnd` return the zero `Verdict` unless `State.Enforced()` and `Caller == CompoundAgent`. The report store is opened only past that test.
- A guard before `runReportEnd` that blocks (`atwStatus` on a missing status block) ends the dispatch: the report is not checked and no refusal is counted for it.
- `runReportEnd` acts at `PreToolUse` only for `tool_name = SubagentHandback`; it reads the report on disk, never `tool_input`, never `Status:` of the message.
- `runReportEnd` never reads `background_tasks`: the end of a run comes from the agent's own events only.

`runReportEnd`, per event, on the run of `agent_id`:

```
  run ended already                            → let through, nothing written
  PreToolUse SubagentHandback
      report valid                             → Complete, let through
      fault, Refuse ok                         → deny, refusal reason
      fault, Refuse ErrBudgetExhausted         → Missing, let through
  SubagentStop, the transcript holds a SubagentHandback call (final end)
      report valid                             → Complete, let through
      fault                                    → Missing, let through
  SubagentStop, no SubagentHandback call (agent without the tool)
      report valid                             → Complete, let through
      fault, Refuse ok                         → block, refusal reason
      fault, Refuse ErrBudgetExhausted         → Missing, let through
```

The budget passed to `Refuse` is `State.Budgets.HookRelaunches`. The transcript lookup is the existing `lastHandback` of `status.go`.

Client code, in `cmd/rb-compound/hook.go`:

```go
import (
  "time"
  "github.com/robusta-build/rb-compound/go/internal/harness"
  "github.com/robusta-build/rb-compound/go/internal/hook"
)

func (hookCommand) Run(_ []string, stdio cli.Stdio) int {
  return hook.Run(stdio, hook.Deps{Env: os.LookupEnv, Executable: os.Executable, Draw: rand.Float64,
    Open: harness.Open, Reports: harness.OpenReports, Now: time.Now})
}
```

### library API of package `internal/harness` — modified

Client code: package `internal/hook`.

Types:

```go
type Status string // "DONE", "DONE_WITH_CONCERNS", "NEEDS_CONTEXT", "BLOCKED"

type Measured struct {
  Start   string // RFC 3339 UTC; empty when the start was not seen
  End     string // RFC 3339 UTC
  Seconds *int   // nil when the start was not seen
}

type RunReport struct {
  Version  int
  Agent    string
  Status   Status
  Measured *Measured // written by the harness only
  Missing  bool      // harness stub, budget spent
  // … Story, Files, Commands, Tests {Passed, Failed}, Ruled []ReportRuling, Fault
}

type ReportRuling struct { Decided, Why string; CostIfWrong Cost; Origin string } // Cost: existing type
```

`Ruling` already names a register line in this package: the report's ruling is `ReportRuling`, same fields as the epic's `Ruling` contract.

Interfaces:

```go
// ReportStore reads and writes the run reports of one worktree, one current run per agent id.
type ReportStore interface {
  // Path is the absolute path of the current report; ErrInvalidAgentID for an unsafe id.
  Path(agentID string) (string, error)
  // Begin records the start of a run: kept for a run not ended, a new run after an ended one.
  Begin(agentID string, now time.Time) (path string, err error)
  // Check reads the current report: nil, ErrNoReport, a *FieldError naming the fault, or an I/O error.
  Check(agentID string) error
  // Refuse counts one refusal of the current run; ErrBudgetExhausted when budget is reached, count unchanged.
  Refuse(agentID string, budget int) (left int, err error)
  // Complete writes the measured part into the valid report and ends the run.
  Complete(agentID string, now time.Time) error
  // Missing replaces the report with the harness stub and ends the run.
  Missing(agentID, agentType string, now time.Time, fault string) error
  // Ended is true once Complete or Missing ended the current run.
  Ended(agentID string) (bool, error)
}

// OpenReports resolves the worktree root of dir with git; ErrNotRepository outside a repository.
func OpenReports(dir string) (ReportStore, error)

var ErrNoReport, ErrInvalidAgentID error // new; ErrBudgetExhausted, ErrNotRepository, *FieldError reused
```

Contracts:

- `Begin`: no record → start = `now`. A record of a run not ended → unchanged, its start kept (relaunch after refusal). A record of an ended run → the current report is renamed `<agent_id>.<n>.json`, `n` the smallest unused integer from 1, and a new record starts at `now`.
- `Begin` creates `.harness-reports/` when absent and adds `/.harness-reports/` once to `info/exclude` of the common git directory, by the same rule as the state file.
- `Check` faults, each a `*FieldError` with its JSON path: `json` (not JSON, data after the value), an unknown field, a required key absent (`version`, `agent`, `story`, `status`, `files`, `commands`, `tests`, `ruled`), `version` other than 1, `agent` or `story` blank, `status` outside the four, `ruled[i].decided` blank or `ruled[i].costIfWrong` outside the three `Cost` values. `measured` and `missing` given by the agent are accepted and replaced.
- `Refuse` with no record creates one without start.
- `Complete`: reads the report, sets `measured` from the record and `now` (`seconds` = whole seconds, never negative; start unseen → `start` and `seconds` absent), sets `missing` false, rewrites the file, marks the run ended.
- `Missing`: writes `{version: 1, agent: <agentType>, missing: true, fault: <last fault>, measured}`, replacing whatever the agent wrote, and marks the run ended.
- Every write is atomic (temporary file, `fsync`, rename, Windows retry), the rule of the state file. No lock: the events of one agent are sequential, two agents never share a file.
- The store never reads or writes `.harness-state.json`.

Client code, in package `internal/hook` (`runReportEnd`, hand-back branch):

```go
reports, err := scope.Reports()
if err != nil { return Verdict{}, err }
fault := reports.Check(ev.AgentID)
if fault == nil { return Verdict{}, reports.Complete(ev.AgentID, scope.Now) }
left, err := reports.Refuse(ev.AgentID, scope.State.Budgets.HookRelaunches)
if errors.Is(err, harness.ErrBudgetExhausted) {
  return Verdict{}, reports.Missing(ev.AgentID, ev.AgentType, scope.Now, fault.Error())
}
// … an I/O error from Check or Refuse fails open; else Verdict{Block: true, Reason: reportReason(path, fault, left)}
```

### Report file `.harness-reports/<agent_id>.json` — new

Read by merge-review (B9) and harness-replay: a report is a `*.json` file directly in `.harness-reports/`, current (`<agent_id>.json`) or archived (`<agent_id>.<n>.json`). Subfolders belong to the harness.

```json
{
  "version": 1,
  "agent": "rb-compound:tddman",
  "story": "run-report",
  "status": "DONE",
  "files": ["go/internal/hook/atw.go"],
  "commands": ["go test ./..."],
  "tests": { "passed": 42, "failed": 0 },
  "ruled": [{ "decided": "…", "why": "…", "costIfWrong": "reversible-in-story", "origin": "OQ-RUNREPORT-1" }],
  "measured": { "start": "2026-11-29T10:02:11Z", "end": "2026-11-29T10:19:40Z", "seconds": 1049 }
}
```

- Declared by the agent: `version` to `ruled`. `files`, `commands`, `ruled` may be empty arrays, never absent.
- `story`: the story slug; for an agent that works on no story (epicman, archiman), the epic slug, else the target named in its prompt. Required and non-blank for every agent.
- An unknown field is a fault: the refusal names it, the harness never drops it silently.
- Written by the harness only: `measured`, `missing` (absent or `false` on a complete report), `fault` (stub only).
- A stub carries `version`, `agent`, `missing: true`, `fault`, `measured`; the reader shows it as "report missing".
- `measured` without `start` and `seconds`: the reader shows "duration unknown".
- The start and the refusal count of a run live in `.harness-reports/.runs/<agent_id>.json`, written and read by the store only.

### Prose of `skills/*-method/SKILL.md` — modified

Every method except `boss-method` gains one end-of-mission paragraph, the same text: when the context names a run report path, write the report there before handing back (Write tool, the JSON of the format above, `status` equal to the `Status:` line of the final message, `story` per §Report file), rewrite it when the hand-back is refused, and never write a time. Without that context the method runs unchanged.

## Technical Constraints

- Go 1.23, standard library only, five platforms, exec form without a shell. `OpenReports` runs `git rev-parse --show-toplevel` like `Open`: one more `git` process, only for a Compound sub-agent in an enforced run; `Begin` runs `git rev-parse --git-path info/exclude` once more when it creates the folder.
- 10 s hook timeout: a guard reads the state, one record, one report, at most the transcript (already scanned by `atwStatus` at `SubagentStop`), and writes at most two small files.
- The `SubagentStart` and `SubagentStop` payloads carry no timestamp: `Deps.Now` is the only clock, formatted `time.RFC3339` in UTC, whole seconds.
- `agent_id` becomes a file name: an empty id, a leading `.`, a path separator or `..` is `ErrInvalidAgentID`, the hook lets through with its stderr line.
- The `Write` tool of Claude Code refuses to overwrite a file the agent has not read: `Begin` archives an ended run's report, so a resumed agent always writes a new file.
- `PreToolUse` output keeps `hookSpecificOutput.permissionDecision`; the platform re-asks a denied `SubagentHandback` up to three times, then the sub-agent ends and `SubagentStop` takes the final branch.
- Claude Code caps consecutive stop-hook continuations at 8; the default budget of 3 refusals per run stays under it.
- Unverified at writing, checked at the end-to-end replay (brainstorm, header): `SubagentStart` and `SubagentStop` of a background sub-agent fire at its real start and end; a resumed sub-agent keeps its `agent_id` and raises `SubagentStart` again; `cwd` of a sub-agent in `isolation: worktree` names that worktree; a `SubagentStop` block after a hand-back reaches nobody (D17), hence the final branch.
- The entry files of `internal/hook` and of the report store in `internal/harness` carry the `rb-compound:code-comments` header with this design and its requirements. `go run ./cmd/build check` fingerprints the sources: the five executables are rebuilt and committed with the change.

## Requirements

Dispatch and hook CLI:

- R-RUNREPORT-01: `hooks/hooks.json` declares `SubagentStart`, no matcher, with the command, args and timeout of the other entries.
- R-RUNREPORT-02: `guards` gains `SubagentStart: {runReportStart}`; `runReportEnd` is appended last to `SubagentStop` and `PreToolUse`; the ATW guards and their order are unchanged (R-ATWSTOPHOOK-83).
- R-RUNREPORT-03: `Verdict` gains `Context`; at `SubagentStart` a non-empty `Context` prints `hookSpecificOutput {hookEventName: "SubagentStart", additionalContext}`; the first verdict with `Block` or `Context` ends the dispatch.
- R-RUNREPORT-04: the run-report guards act only when `State.Enforced()` is true and the caller is `CompoundAgent`; otherwise they return the zero `Verdict` without opening the report store.
- R-RUNREPORT-05: `Deps` gains `Reports` and `Now`; `cmd/rb-compound/hook.go` passes `harness.OpenReports` and `time.Now`; a nil `Reports` lets through.
- R-RUNREPORT-06: `runReportEnd` acts at `PreToolUse` only on `SubagentHandback`; it reads the report on disk, never `tool_input`, `Status:` of the message, nor `background_tasks`.

Report and check:

- R-RUNREPORT-21: the report of the current run is `<worktree root>/.harness-reports/<agent_id>.json`; `Path` returns it absolute, `ErrInvalidAgentID` for an unsafe id.
- R-RUNREPORT-22: the report file follows §Report file: declared keys required, `files`, `commands`, `ruled` possibly empty, `version` 1, `story` non-blank for every agent (epic slug or prompt target when there is no story).
- R-RUNREPORT-23: `Check` returns `ErrNoReport` for an absent file and a `*FieldError` naming the JSON path for every other fault of §Contracts; a status among the four passes whatever its value.
- R-RUNREPORT-24: `measured` and `missing` written by the agent are replaced by the harness.

Measured part and run lifecycle:

- R-RUNREPORT-41: `runReportStart` calls `Begin` and returns the context of §Reasons with the returned path.
- R-RUNREPORT-42: `Begin` keeps the start of a run not ended, and after an ended run archives the report as `<agent_id>.<n>.json` and starts a new run.
- R-RUNREPORT-43: `Complete` writes `measured` from the recorded start and `now`; without a recorded start, only `end` is written.
- R-RUNREPORT-44: the end of a run is written once: at the accepted hand-back, or at `SubagentStop` when the run is not ended; an end event on an ended run writes nothing.
- R-RUNREPORT-45: times come from `Deps.Now` only, RFC 3339 UTC, whole seconds, `seconds` never negative.
- R-RUNREPORT-46: one record and one report per `agent_id`, atomic writes, no lock.

Refusal, budget and stub:

- R-RUNREPORT-61: a fault at `PreToolUse` on `SubagentHandback` calls `Refuse` with `State.Budgets.HookRelaunches`: a count left → deny with the refusal reason; `ErrBudgetExhausted` → `Missing`, let through.
- R-RUNREPORT-62: at `SubagentStop` on a run not ended, a transcript holding a `SubagentHandback` call is a final end: valid → `Complete`, fault → `Missing`, never a block. Without that call: valid → `Complete`; fault → `Refuse`, block while a count is left, `Missing` and let through once spent.
- R-RUNREPORT-63: the refusal reason is the same at both events and names the absolute path, the fault, the expected fields, the four statuses and the refusals left.
- R-RUNREPORT-64: the refusal count lives in the run's record; the run-report guards never write the state file and never touch `counters.hookRelaunches`.
- R-RUNREPORT-65: the stub carries `version`, `agent` (the event's `agent_type`), `missing: true`, `fault` and `measured`, and replaces the agent's file.

Git exclusion and prose:

- R-RUNREPORT-81: `Begin` creates `.harness-reports/` and adds `/.harness-reports/` once to `info/exclude`; `excludeFromGit` takes the line to add, the state file keeps its line.
- R-RUNREPORT-82: the record of a run lives in `.harness-reports/.runs/<agent_id>.json`, read and written by the store only.
- R-RUNREPORT-83: every `skills/*-method/SKILL.md` except `boss-method` carries the end-of-mission paragraph of §Prose.

## Acceptance Criteria

- AC-RUNREPORT-1 : Given une épique ATW en cours, When un sous-agent Compound (hors Boss) termine son travail, Then un rapport existe avec son agent, sa story, son statut parmi les quatre (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`), ses fichiers modifiés, ses commandes, ses tests et ses rulings.
- AC-RUNREPORT-2 : Given un sous-agent qui s'est lancé et terminé, When on lit son rapport, Then début, fin et durée y figurent, écrits par le harnais, et toute valeur de temps fournie par l'agent est écrasée. Si le harnais n'a pas vu le début, seule la fin figure : le relecteur lit « durée inconnue », aucune durée n'est inventée.
- AC-RUNREPORT-3 : Given un sous-agent qui veut rendre la main sans rapport, ou avec un rapport illisible, incomplet ou au statut hors des quatre, When il appelle `SubagentHandback` (ou, sans cet outil, quand `SubagentStop` s'exécute), Then l'appel ou la fin est refusé, avant que le Boss lise quoi que ce soit, et la raison redonne le chemin, les champs attendus et les quatre statuts.
- AC-RUNREPORT-4 : Given un refus répété, When le budget de refus de cette exécution est épuisé, Then le sous-agent est laissé finir, le harnais écrit dans le fichier de rapport de l'exécution une pièce marquée « rapport manquant » avec sa part mesurée, visible du relecteur ; le hook ne boucle pas, le fichier d'état n'est pas touché et le compteur du Boss n'est pas consommé.
- AC-RUNREPORT-5 : Given aucun fichier d'état, un état `finished`, un état qui ne lie pas le Boss, le Boss lui-même, un agent hors Compound ou un agent interne de Claude Code (suggestion de prompt, `/btw`), When un sous-agent démarre ou termine, Then les hooks ne font rien : ni rapport exigé, ni horodatage, ni refus.
- AC-RUNREPORT-6 : Given les cas limites, When ils sont rejoués, Then :
  - un sous-agent qui rend `BLOCKED` ou `NEEDS_CONTEXT` écrit quand même son rapport et termine sans refus : le statut n'est pas un échec du rapport ;
  - un sous-agent lancé en arrière-plan n'est pas jugé fini avant sa vraie fin ;
  - deux sous-agents en parallèle sur la même story ont chacun leur rapport ;
  - un sous-agent relancé après refus garde son début d'origine ;
  - un sous-agent terminé puis repris commence une nouvelle exécution : le rapport précédent reste lisible sous un nom numéroté par le harnais, le nouveau a un début neuf ;
  - un rapport qui dit `DONE` face à un message final `Status: BLOCKED` (ou l'inverse) n'est pas refusé ;
  - le rapport n'apparaît pas dans le diff du run et `boundaries-gate` ne le compte pas comme un module touché.

Edge cases to test:

- A report carrying an invented `measured` is accepted and its times replaced by the harness's.
- `SubagentStop` with no recorded start: `end` only, no `start`, no `seconds`.
- A second `SubagentStart` of a run not ended keeps the first start; one after an ended run archives `<agent_id>.1.json`, then `.2.json` on the next resume.
- Budget spent at the hand-back: the stub is written, the hand-back passes, the state file is byte-identical.
- An agent whose hand-backs were all denied, then `SubagentStop`: stub, no block.
- An agent without the hand-back tool: `SubagentStop` blocks up to the budget, then the stub.
- `SubagentStop` after an accepted hand-back: nothing changes in the report.
- A hand-back refused by `atwStatus` (no status block): no refusal counted for the report.
- Boss, `Explore`, `agent_type` empty, no state, `finished`, `stopRight: free`: no `.harness-reports/` created.
- `.harness-reports/` absent from `git status` after a run.

## Dependencies

- Depends on: atw-state-file (B6), the state file and `Enforced`; atw-stop-hook (B7), the dispatch point, `classify`, `lastHandback` and the guard order (R-ATWSTOPHOOK-83); atw-instructions (B3), the four statuses.
- Blocks: merge-review (B9), reader of the report file; fixman-budgets may read `measured` later.
