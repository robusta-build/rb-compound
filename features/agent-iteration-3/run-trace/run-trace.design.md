---
feature: run-trace
infix: RUNTRACE
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '44e6987'
sources: '[story](run-trace.story.md), [brainstorm](run-trace.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---
# Design: the trace of a `boss` run in the audit journal

Status note: validated by boss atw

## Goal

`rbc hook` appends five new kinds of lines to the audit journal of [audit-journal](../audit-journal/audit-journal.design.md): agent start and end, hook decisions, running sub-agents, shell calls and test runs. A new package `internal/trace` builds them from the hook events and keeps a per-session live file to link a sub-agent to its launcher and a shell call to its duration. `rbc run start` gives every `boss` run, rloq included, an id kept in the run key of `.harness-state.json`; journal lines and run reports carry it. Why: [story](run-trace.story.md).

## Boundaries

Zoom: the packages of module `go`.

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  boss = external 'rbc:boss'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  hook = package 'internal/hook' {
    #modified
  }
  trace = package 'internal/trace' {
    #new
  }
  audit = package 'internal/audit' {
    #modified
  }
  harness = package 'internal/harness' {
    #modified
  }
  claudeCode -> cmdRbc 'CLI'
  boss -> cmdRbc 'CLI'
  cmdRbc -> hook 'library'
  cmdRbc -> harness 'library'
  cmdRbc -> trace 'library'
  cmdRbc -> audit 'library'
  hook -> trace 'library'
  hook -> harness 'library'
  trace -> audit 'library'
  trace -> harness 'library'
}
```

Package `internal/audit`, `Journal`, `open(dataDir, version)`, the `rbc.yaml` key `audit` and `rbc hook --audit` are those of the [audit-journal design](../audit-journal/audit-journal.design.md); this design only extends them.

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, which calls `rbc hook` and `rbc hook --audit`; `rbc:boss`, which calls `rbc run start` and `rbc harness finish`.

```
rbc run start <target> [--reset]
  stdout   created <run id> | resumed <run id>
  exit     0 done; 1 usage error; 2 not a git repository; 4 write failure or locked file;
           5 refused: the run of another target is open in this worktree, nothing written
  stderr   one line `rbc run: <reason>` when exit is not 0; on 5 `rbc run: run <id> of <target> is open in this worktree`
  run id   <UTC yyyymmddThhmmssZ>-<4 hex>, e.g. 20261212T101500Z-3f9a; opaque to readers

rbc harness finish   existing; also removes the run key, and deletes a file that holds only the run key

rbc hook         new events: PreToolUse on Agent|SendMessage (sync, trace only, no guard, stdout empty)
                 Stop, SubagentStart, SubagentStop, PreToolUse: trace after the verdict
rbc hook --audit new event:  PostToolUseFailure on Bash|PowerShell (async, trace only)
                 PostToolUse on Bash|PowerShell (matcher of audit-journal): trace besides the `git` and `bulker` lines
                 exit code and stdout of every event unchanged by the trace
```

Journal lines, appended to `${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl` when the audit is on. The twelve fields of audit-journal (`v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId`) come first, in that order, an absent value written `null`, elided as `…` below; `agent` is the agent type, `run` the run id. The fields of this design follow, omitted when absent. Every line of the five kinds carries `load` (1-minute load average, two decimals), absent on Windows and when unreadable.

```jsonc
{…,"kind":"agent","verb":"start","parent":"","origin":"Agent","toolUseId":"toolu_01","load":2.41}
{…,"kind":"agent","verb":"end","status":"DONE","seconds":312}
{…,"kind":"decision","event":"SubagentStop","guard":"run-report","reason":"report-late","blocked":true}
{…,"kind":"running","event":"Stop","active":[{"agentId":"a1","agent":"rbc:tddman"}],"tasks":[{"id":"t1","type":"local_agent","status":"running","agentType":"rbc:checkbot"}]}
{…,"kind":"shell","verb":"done","category":"git","sha256":"9f2c…","seconds":3,"exit":0,"toolUseId":"toolu_07"}
{…,"kind":"shell","verb":"background","category":"build","sha256":"…","seconds":180,"taskId":"b7"}
{…,"kind":"shell","verb":"left","category":"build","sha256":"…","taskId":"b7"}
{…,"kind":"test","verb":"done","category":"tests","sha256":"…","seconds":95,"exit":143,"active":4}
```

- `launcher` (field of audit-journal): on an `agent` start line, the type of the launcher, `main agent` for the main session; on the other lines, the rule of audit-journal.
- `run`: the id of the run key, on every line `rbc hook` and `rbc hook --audit` append, audit-journal kinds included (R-RUNTRACE-63).
- `parent`: `agentId` of the launcher, `""` for the main session, absent when no launch matched.
- `origin`: `Agent` (launch) or `SendMessage` (resume); absent with `parent`.
- `status`: one of the four `Status:` tokens read on the last line of the agent's last message, absent otherwise; the message itself is never kept.
- `seconds`: agent, since its last start; shell and test, since the `PreToolUse` of the same `toolUseId`; absent when the start is unknown.
- `exit`: 0 on `PostToolUse`, the code read in the failure on `PostToolUseFailure`, absent when unreadable.
- `guard`: `atw-turn-end`, `atw-question`, `atw-status`, `run-report`, `push`.
- `reason`: `turn-end`, `budget-exhausted`, `question`, `status`, `report-refused` (refused at the hand-back), `report-late` (refused at `SubagentStop`), `report-missing` (stub written), `push`. `blocked` is false for `budget-exhausted` and `report-missing`, true otherwise.
- `tasks`: the four kept fields of each entry of `background_tasks`, `[]` without it; unknown fields dropped.
- `category`: `tests`, `build`, `git`, `other`; a call in `tests` writes `test`, any other a `shell` line.

Files, keys added:

```
.harness-state.json            "run": {"id": "<run id>", "target": "<target>"}   absent outside a run; alone in a file `rbc run start` creates
.harness-reports/<id>.json     "measured": {…, "run": "<run id>" | ""}           written by the harness at Complete and Missing
```

- library API of package `internal/trace` in module `go` — new

Client code, package `internal/hook`.

Types:

```ts
type Journal;   // from internal/audit
type Event = {
  name: string;       // hook_event_name
  agentId: string;    // "" in the main session
  project: string;    // set by internal/hook
  launcher: string;   // set by internal/hook
  category: string;   // set by internal/hook for Bash and PowerShell: tests, build, git or other
  // … session, cwd, agentType, toolName, toolUseId, toolInput, toolResponse, error, backgroundTasks, lastMessage
};
enum Guard { AtwTurnEnd = "atw-turn-end", AtwQuestion = "atw-question", AtwStatus = "atw-status", RunReport = "run-report", Push = "push" }
enum Reason { TurnEnd = "turn-end", BudgetExhausted = "budget-exhausted", Question = "question", Status = "status",
              ReportRefused = "report-refused", ReportLate = "report-late", ReportMissing = "report-missing", PushRefused = "push" }
type Decision = { guard: Guard; reason: Reason; blocked: boolean };
type Deps = {
  dataDir: string;                                   // CLAUDE_PLUGIN_DATA, home of the live files
  journal: (cwd: string) => [Journal, boolean];      // false: audit off, rbc.yaml invalid or no data folder
  run: (cwd: string) => string | null;               // Go *string: StateStore.run of the worktree of cwd
  load: () => number | null;                         // Go *float64: null on Windows or unreadable
  now: () => Date;
};
```

Interfaces:

```ts
interface Tracer {
  /** appends the lines of one hook event; never fails, never panics, returns nothing */
  record(ev: Event, decision: Decision | null): void;
}
function New(deps: Deps): Tracer;
/** 1-minute load average of the machine; null on Windows and when unreadable */
function SystemLoad(): number | null;
```

- `project`, `launcher` and `category` are computed by `internal/hook` (its project root, launcher rule and shell reader): `internal/hook` imports `internal/trace`, so the reverse import is a cycle.
- Audit off: returns before any file, state or load read.
- Live file `rbc-audit/live/<session>.json`: pending launches, agents started and ended, shell starts, background shells and their owner. No prompt, description, command text, tool input or response. Read and written under an exclusive lock; a lock not obtained within 1 s writes the line without its live-derived fields (`parent`, `origin`, `seconds`, `active`). A live file untouched for 30 days is deleted when another is created.
- Launcher match: `PreToolUse` on `Agent` records a pending launch (launcher `agentId`, `toolUseId`, `subagent_type`); `SendMessage` a pending resume of its target. `SubagentStart` takes the pending resume of its `agentId`, else the oldest pending launch of its type in the session. Pending entries older than 10 min are dropped.
- Left shell: at `Stop` or `SubagentStop`, a shell task listed running in `background_tasks` whose owner agent already has an end writes one `left` line, once per task.
- `active`: agents of the live file started without a later end; a session never reads another session's live file.

Client code, in `internal/hook`:

```ts
import { New, SystemLoad, Decision } from 'internal/trace';

const tracer = New({ dataDir, journal: cwd => auditJournal(deps, cwd), run: cwd => runOf(deps, cwd), load: SystemLoad, now });
// sync events: stdout first, the trace cannot change it
const decision: Decision | null = pushGuard(stdio, deps, ev);
deps.trace?.record(traceEvent(ev), decision);
// RunAudit: PostToolUse and PostToolUseFailure on Bash|PowerShell
deps.trace?.record(traceEvent(ev), null);
```

- library API of package `internal/hook` — modified

```ts
type Deps = { /* … audit-journal's */ trace: Tracer | null };  // null: nothing traced
/** the tracer of the deps; null without env, audit or auditConfig */
function NewTracer(deps: Deps): Tracer | null;
```

Client code, in `cmd/rbc` (`rbc hook`, both paths):

```ts
import { NewTracer } from 'internal/hook';

const deps = { env, now, open: harness.Open, audit: audit.Open, auditConfig: config.Load, version /* , … */ };
deps.trace = NewTracer(deps);
```

- `Event` gains `toolUseId` and `error`. Each guard that blocks, denies, writes the stub or stops on the budget hands its `Decision` with the verdict; the push guard hands `{ guard: Push, reason: PushRefused, blocked: true }`.
- `PreToolUse` on `Agent` or `SendMessage` runs no guard, so no `claimRun`. `RunAudit` accepts `PostToolUseFailure`, which writes no audit-journal line.
- The `--audit` path passes `open`: `RunAudit` writes the run id of the worktree as `run` on its audit-journal lines (R-RUNTRACE-63).

- library API of package `internal/harness` — modified

Types:

```ts
type RunKey = { id: string; target: string };
type State = { version: number; target: string; run?: RunKey; /* … */ };
type Measured = { start: string; end: string; seconds?: number; run: string };   // run: "" without run key
type RunStart = { id: string; resumed: boolean };
type RunOpenError = { id: string; target: string };   // the key of another target; errors.Is(err, ErrRunOpen)
```

Interfaces:

```ts
interface StateStore {
  /** run key of the same target: resumed; none: a new key, a run-only file when no state file exists;
      another target's key: a RunOpenError and nothing written, unless reset. Adds the git exclusion of the state file. Errors: RunOpenError, ErrLocked */
  StartRun(target: string, now: Date, reset: boolean): RunStart;
  /** id of the run key, null without it or when the file is unreadable; never fails */
  Run(): string | null;
  /** existing; a run-only file reads ErrAbsent */
  Read(): State;
  /** existing; keeps the run key as found in every outcome, a run-only file read as no state */
  Launch(req: LaunchRequest): Launch;
  /** existing, error return kept; also removes the run key, and deletes a run-only file */
  Finish(): void;
  // … unchanged
}
interface ReportStore {
  /** existing, run added: recorded with the start of the report run, written as measured.run by complete and missing */
  Begin(agentId: string, now: Date, run: string): string;
  // … unchanged
}
```

A run-only file is a `.harness-state.json` whose only key is `run`.

Client code, in `cmd/rbc` (`rbc run start`):

```ts
import { Open, RunOpenError } from 'internal/harness';

const store = Open(cwd);                                  // error: exit 2
try {
  const { id, resumed } = store.StartRun(args.target, new Date(), args.reset);
  stdout.write(`${resumed ? 'resumed' : 'created'} ${id}\n`);
} catch (e) { return e instanceof RunOpenError ? 5 : 4; } // stderr `rbc run: <reason>`
```

- library API of package `internal/audit` — modified

```ts
type Kind = /* the nine of audit-journal */ | 'agent' | 'decision' | 'running' | 'shell' | 'test';
type Line = { kind: Kind; run: string | null; agentId: string | null; /* … audit-journal fields, the run-trace fields above */ };
```

`parent` is written `""` and absent as two distinct values; the other run-trace fields are omitted when absent.

Prose client code: `agents/boss.md` runs `rbc run start <target>` once per run, every mode, after the branch and before `harness write`; `--reset` when the user wrote it. Exit 5 stops the run, its stderr line in the report; another non-zero exit is one report line and the run goes on. In rloq, `harness finish` ends every run, before the report. `boss resolve` and `boss prepare` run neither.

## Technical Constraints

- Go 1.23, no cgo, five platforms. Load average: Linux reads `/proc/loadavg`; macOS reads the raw bytes of `SysctlRaw("vm.loadavg")` from `golang.org/x/sys/unix`, a new dependency of `go.mod`, no process per event: three little-endian `uint32` averages, then the little-endian `int64` fixed-point scale at offset 16; Windows and the other platforms write none.
- `Stop`, `SubagentStart`, `SubagentStop` and `PreToolUse` are synchronous hooks with a 10 s timeout: the trace runs after stdout is written and with the audit off costs only the `rbc.yaml` read of audit-journal.
- `PostToolUse` and `PostToolUseFailure` are async: several hook processes write the live file at once, hence the lock.
- Payload fields are all optional; a field missing or of another type reads as its zero value (rule of `parseEvent`).
- Probe first: no real payload of `SubagentStart`, `SubagentStop` or `PostToolUseFailure` is recorded, and no agent of a run can record one. The payload keys read by `taskIDOf` (background task id), `tasksOf` (entries of `background_tasks`) and `exitOf` (exit code in `error`) are guessed and stay behind their TODO until a probe run in a live session (main → A → B, one backgrounded shell, one timeout at 143) records the key names and the kept fields only, never a value of R-RUNTRACE-81; its payloads then become the test fixtures. A wrong key drops its field and never fails a hook. A launcher link found in the `SubagentStart` payload replaces the pending-launch match.
- SHA-256 over the exact bytes of `tool_input.command`, lowercase hex, no normalization.
- The 4096-byte line limit of audit-journal applies: a `running` line whose lists exceed it is not written.
- `.harness-state.json` and the reports are decoded with unknown fields refused: `run` is optional, and needs no schema version bump since the binary ships with the plugin. A run-only file is told apart before the required keys `version`, `presets`, `target` are checked, so the guards, `harness read` and `harness write` see no state in rloq.

## Requirements

Agents:

- R-RUNTRACE-01: With the audit on, each `SubagentStart` appends one `agent` line, verb `start`, with agent type, `agentId`, `parent`, `origin`, `toolUseId` and `launcher`, the type of the launcher; a resumed agent adds one more start line with the same `agentId`.
- R-RUNTRACE-02: `parent` is the launcher's `agentId` recorded at its `PreToolUse` on `Agent`, `""` for the main session, absent when no pending launch matches.
- R-RUNTRACE-03: Each `SubagentStop` that no guard blocks appends one `agent` line, verb `end`, with `status` and `seconds`; a blocked one appends its `decision` line only.
- R-RUNTRACE-04: No line states that an agent is running; a start without a later end is read as unknown end, and only the session's own live file feeds `active`.

Decisions and running agents:

- R-RUNTRACE-21: Each verdict that blocks or denies, each stub written for a missing report and each run stop on the relaunch budget appends one `decision` line with `event`, `guard`, `reason`, `blocked`, `agentId` and agent type.
- R-RUNTRACE-22: A report refused at the hand-back has reason `report-refused`, one refused at `SubagentStop` has `report-late`, and both carry the `agentId` of the reporting agent, even after its end.
- R-RUNTRACE-23: `Stop`, `SubagentStop` and `PreToolUse` on `SubagentHandback` each append one `running` line with `active` from the live file and `tasks` from `background_tasks`: `id`, `type`, `status`, `agentType`, nothing else; `[]` when the payload has none.

Shell and tests:

- R-RUNTRACE-41: `PreToolUse` on `Bash` or `PowerShell` records the start of the call by `toolUseId`, no line; `PostToolUse` and `PostToolUseFailure` append one line, verb `done` or `background`, with `category`, `sha256`, `seconds`, `exit` and, for a background call, `taskId`.
- R-RUNTRACE-42: The category comes from a fixed table over the simple commands of the shell reader of `internal/hook`: `tests` if one is a test command (`go test`, `npm test`, `npx vitest|jest`, `pytest`, `mvn test|verify`, `gradle test`, `cargo test`), else `build`, else `git` (`git`, `gh`, `glab`), else `other`.
- R-RUNTRACE-43: A background shell still listed running in `background_tasks` after its owner's end appends one `shell` line, verb `left`, once per task; without `background_tasks` nothing is inferred.
- R-RUNTRACE-44: A call of category `tests` writes kind `test` instead of `shell`, with `active`, the count of active agents of the session.
- R-RUNTRACE-45: Every line of the five kinds carries `load`, absent on Windows or when the read fails; the line is written either way.

Run id:

- R-RUNTRACE-61: `rbc run start <target>` prints `resumed <id>` when the run key of the worktree has the same target, writes a new key and prints `created <id>` when there is none, and exits 5 without writing when the key has another target, unless `--reset`, which writes a new key. Without a state file it writes a run-only file.
- R-RUNTRACE-62: `harness write` never writes the run key: it keeps it as found in every outcome. A run-only file reads as no state for `harness write`, `harness read` and the guards. `harness finish` removes the run key and deletes a run-only file.
- R-RUNTRACE-63: Every line `rbc hook` and `rbc hook --audit` append, audit-journal kinds included, carries `run`, the id of the run key of the worktree of `cwd`, else `null`; this replaces the `run` rule of R-AUDITJOURNAL-48, which set `run` to the `agent_id` of `rbc:boss`.
- R-RUNTRACE-64: `ReportStore.Begin` records the run with the start of a report run; `Complete` and `Missing` write it as `measured.run`, `""` without run key.
- R-RUNTRACE-65: `agents/boss.md` runs `rbc run start <target>` once per run in every mode, after the branch and before `harness write`, with `--reset` when the user wrote it; exit 5 stops the run, another failure is one report line and never stops it; in rloq, `harness finish` ends every run.

Robustness and privacy:

- R-RUNTRACE-81: No line and no live file holds a prompt, a commit message, a command text, a task description, a tool input or response, an error text or an agent message.
- R-RUNTRACE-82: A trace failure or panic changes neither the exit code nor the stdout of `rbc hook`, and writes nothing on stderr.
- R-RUNTRACE-83: With the audit off, no line, no live file, no load read and no state read beyond the guards'.
- R-RUNTRACE-84: `hooks/hooks.json` adds `Agent|SendMessage` to the synchronous `PreToolUse` matcher of `rbc hook`, and registers `rbc hook --audit` async, timeout 10, on `PostToolUseFailure` with matcher `Bash|PowerShell`; the `PostToolUse` entry of audit-journal already covers `Bash|PowerShell`.

## Acceptance Criteria

- AC-RUNTRACE-1 : Given l'audit activé et un run de sous-agents, When un sous-agent démarre puis se termine, Then le journal porte pour lui un début et une fin avec statut, durée, `agentId`, agent parent et appel d'origine.
- AC-RUNTRACE-2 : Given l'audit activé, When un hook bloque ou refuse (fin de tour, rapport, statut), Then une ligne donne l'événement, le nom du garde, la raison et l'`agentId` concerné, et un rapport refusé ou tardif s'y distingue par son code de raison.
- AC-RUNTRACE-3 : Given l'audit activé, When un rapport est exigé ou qu'un tour se termine, Then la ligne liste les sous-agents encore en cours, avec id, type et statut, et pour les tâches de fond leur type d'agent, sans commande ni description.
- AC-RUNTRACE-4 : Given l'audit activé, When une commande shell expire (143), passe en arrière-plan ou laisse un processus après la fin de son agent, Then une ligne le note (un processus laissé est un shell d'arrière-plan non terminé à la fin de son agent), avec sa catégorie, le SHA-256 de la commande, sa durée et son code de sortie, sans jamais le texte de la commande.
- AC-RUNTRACE-5 : Given l'audit activé, When une suite de tests tourne, Then le journal donne sa catégorie `tests`, sa durée, le nombre d'agents actifs et, sur Mac et Linux, la charge machine; sur Windows, la charge est absente.
- AC-RUNTRACE-6 : Given un run de `boss`, When le harness, dont `rbc run start` crée l'identifiant de run au démarrage de `boss`, écrit `.harness-state.json`, les rapports de ses agents et le journal, Then tous portent le même identifiant de run, et une ligne du journal se rapproche de son rapport par cet identifiant et l'`agentId`.
- AC-RUNTRACE-7 : Given les cas limites, When ils sont rejoués, Then audit inactif: aucune ligne ni fichier de plus ; agent repris: une ligne de début par reprise, même `agentId`; agent sans parent (lancé par la session principale): parent vide; charge de hook sans `background_tasks`: liste vide, aucun échec; échec d'écriture: la décision du hook et la session restent intactes; aucune ligne ne contient prompt, message de commit, texte de commande ni description de tâche; hors `boss`: identifiant de run vide ; session tuée: un début sans fin se lit "fin inconnue", jamais "en cours" ; deux `boss` simultanés dans un projet: chacun garde son identifiant, aucun n'écrase l'autre ; `boss` repris le lendemain: il garde l'identifiant du run repris, un nouveau `boss` en reçoit un nouveau ; sous-agent lancé par un sous-agent: son parent est le sous-agent lanceur ; rapport tardif refusé après la fin de son agent: la ligne porte l'`agentId` de cet agent ; test lancé par un agent repris: la durée couvre le test seul ; commande identique lancée deux fois: même SHA-256 ; charge illisible: champ absent, ligne écrite ; champ inconnu dans `background_tasks`: seuls les quatre champs gardés apparaissent.

Edge cases to test:

- A `boss` run finished, then a new `boss` on the same target: `rbc run start` prints `created` with a new id, `harness write` resumes the state.
- Two `boss` in one worktree on two targets: the second `rbc run start` exits 5, the first run's key is unchanged; on the same target, both print the same id.
- An rloq run: `rbc run start` writes a run-only file, the guards read no state, `harness finish` deletes the file.
- A run stopped by `harness stop`, resumed the next day on its target: `resumed` with the same id.
- Two launches of the same agent type by two launchers in one session: each start takes the oldest pending launch of its type.
- A `SubagentStop` blocked by a guard: a `decision` line, no `end` line.
- A secret-like string in the prompt, the command, the description and the last message of a payload appears in no line and not in the live file.

## Dependencies

- Depends on: [audit-journal](../audit-journal/audit-journal.design.md) — journal writer, `rbc hook --audit`, audit key, `PostToolUse` registration, privacy rule.
- Touches the guards of [run-report](../../harness-mechanics/__done/run-report/run-report.design.md) and the state store of `internal/harness`.
