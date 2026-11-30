---
lastUpdate: '2026-11-29'
feature: atw-stop-hook
infix: ATWSTOPHOOK
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '6f6c07f'
sources: '[story](./atw-stop-hook.story.md), [brainstorm](./atw-stop-hook.brainstorm.md), [epic](../harness-mechanics.epic.md), [root epic](../../harness/harness.epic.md)'
---
# Design: the ATW stop hook

Status note: validated by boss atw

## Goal

`rb-compound hook` reads the event once and dispatches on `hook_event_name`. `SessionStart` keeps its branch unchanged; `Stop`, `SubagentStop` and `PreToolUse` get guards that read `.harness-state.json` through `internal/harness` and send the Boss back to work until a stop of the closed list is written, refuse the question tool, and refuse a sub-agent report without a status. Why: [story](./atw-stop-hook.story.md).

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
      │ library              │ library
      ↓                      ↓
  internal/harness       internal/cli
  [unchanged]            [unchanged]
```

`internal/harness` is consumed as shipped by atw-state-file: no new export, no new command. The reintegration-check design works on the same package in parallel; this design reads nothing it adds.

### CLI API of package `internal/hook` — modified

Client code: Claude Code, through `hooks/hooks.json`. Same executable, same `args: ["hook"]`, exec form, no shell, `timeout: 10` on every entry.

`hooks/hooks.json` gains three entries next to `SessionStart`:

- `Stop`: no matcher.
- `SubagentStop`: no matcher (every agent type; the hook classifies).
- `PreToolUse`: matcher `AskUserQuestion|SubagentHandback`.

```
rb-compound hook                              stdin: event JSON
  hook_event_name = Stop | SubagentStop
      exit 0, stdout empty                    let through
      exit 0, { "decision": "block", "reason": "<text>" }
  hook_event_name = PreToolUse
      exit 0, stdout empty                    let through
      exit 0, { "hookSpecificOutput": { "hookEventName": "PreToolUse",
                "permissionDecision": "deny",
                "permissionDecisionReason": "<text>" } }
  any other value, missing field, stdin not JSON
      SessionStart branch, unchanged (exit 0 with context, or exit 1)
  stderr: at most one line `rb-compound hook: <cause>`, only when the state
          cannot be read or written; the exit code stays 0
```

Guarantees:

- Stop, SubagentStop and PreToolUse always exit 0. Stdout carries one JSON object only on a block or a deny, nothing else.
- No state file, `cwd` outside a git repository, or a state that `Enforced` says free: nothing on stdout or stderr, no file written, no lock taken.
- The hook writes the state only through `StateStore`: `Update` for the reset, `Bump`, `Stop`. It never reads `Presets`.
- Any `internal/harness` error other than `ErrAbsent`, `ErrNotRepository` and `ErrBudgetExhausted` (an invalid file, `ErrLocked`, a write failure) lets through with its stderr line: the hook fails open.

Who is bound, read from the event:

```
  no agent_id                                  → main session: Boss rule
  agent_type = "rb-compound:boss"              → Boss: Boss rule
  agent_type starts with "rb-compound:"        → Compound sub-agent: status rule
  anything else                                → other: let through
```

Boss rule, at `Stop` (main session) and `SubagentStop` (Boss), in this order:

1. `stop_hook_active` false and `counters.hookRelaunches` above 0 → reset it to 0 by `StateStore.Update`.
2. `background_tasks` not empty → let through, nothing counted.
3. A valid stop (motive 1 to 7, non-blank detail) → let through.
4. `Bump(HookRelaunches)`: success → block with the turn-end reason; `ErrBudgetExhausted` → `Stop{Motive: 7, Detail: "budget de relances épuisé"}`, then let through.

Boss rule, at `PreToolUse` on `SubagentHandback` from the Boss: steps 2 to 4 above, no reset (the event has no `stop_hook_active`); a block becomes a deny. A block at `SubagentStop` is not known to revive a sub-agent that already handed back: holding the handback keeps a Boss run in background from ending without a stop, within the same budget. The `SubagentStop` branch of the Boss stays as is.

Boss rule, at `PreToolUse` on `AskUserQuestion` (main session and Boss): deny with the question reason unless a valid stop exists. Nothing counted.

Status rule, Compound sub-agent:

- `PreToolUse` on `SubagentHandback`: the status block of `tool_input.message` is valid → let through; otherwise deny with the status reason. No bound, nothing counted.
- `SubagentStop`: `stop_hook_active` true → let through. Otherwise the report is the `message` of the last `SubagentHandback` call found in `agent_transcript_path`, else `last_assistant_message`; a valid status block → let through, otherwise block once with the status reason. Nothing counted.
- `AskUserQuestion` from a Compound sub-agent or another agent: let through.

Status block, the reading of `skills/boss-method/references/atw.md` §Sub-agent contract: CR removed, trailing blank lines dropped, trailing spaces of each line ignored. The last line is `Status: <S>`, or the last line starts with `Concerns: ` and the line just above is `Status: DONE_WITH_CONCERNS`. `<S>` is exactly one of `DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`, `Status:` at column 0. A report that ends on a question has no status block on its last line: it is refused like a missing status. The hook judges this structure, never the content: a question quoted inside a report that ends with a valid status passes.

Reasons, in English, read by a model:

- Turn end: the list is closed, seven motives, numbered 1 to 7 in `skills/boss-method/references/stop-list.md`; no motive applies → decide, log, go on; one applies → run `<root>/go/bin/rb-compound harness stop --motive <n> --detail "<text>"`, then end the turn; relaunches left: `<remaining>`. `<root>` is the plugin root resolved as the SessionStart branch does (`CLAUDE_PLUGIN_ROOT`, else the executable); on Windows the command is `& <root>/go/bin/rb-compound.exe harness stop …`, the form of the Boss's `allowed-tools`.
- Question tool: in ATW the Boss decides and logs the decision in the register (`references/atw.md` §Decision protocol, `references/decision-register.md`); the tool opens only after a valid stop is written, with the same command.
- Status: the report must end with the status block, the four values, the optional `Concerns:` line, and no question left to the reader.

### library API of package `internal/hook` — modified

Client code: `cmd/rb-compound/hook.go`. `Run` keeps its role of single entry point; its outside effects move into one struct so the new branches get the state opener.

Types:

```go
type Env func(key string) (value string, ok bool) // unchanged
type Draw func() float64                           // unchanged

// Deps are the outside effects of Run; production values in cmd/rb-compound.
type Deps struct {
  Env        Env
  Executable func() (string, error)
  Draw       Draw
  Open       func(dir string) (harness.StateStore, error) // harness.Open
}

// Event is the hook input, read once from stdin.
type Event struct {
  HookEventName  string // "hook_event_name"
  Cwd            string
  AgentID        string // empty in the main session
  AgentType      string
  StopHookActive bool
  // … Source (SessionStart), LastAssistantMessage, BackgroundTasks,
  //   AgentTranscriptPath, ToolName, ToolInput (json.RawMessage)
}

// Verdict is the decision of one guard; the zero value lets through.
type Verdict struct {
  Block  bool
  Reason string
}
```

Interfaces:

```go
// Run reads stdin once and dispatches on hook_event_name; see the CLI API for codes and outputs.
func Run(stdio cli.Stdio, deps Deps) int

// guard decides one event for one state; an error lets through with one stderr line.
type guard func(ev Event, scope Scope) (Verdict, error)

// Scope is what a guard sees: the store, the state read, the caller class, the plugin root.
type Scope struct {
  Store  harness.StateStore
  State  harness.State
  Caller Caller // MainSession, Boss, CompoundAgent, Other
  Root   string
  // …
}

// guards is the dispatch point: guards run in order, the first Block wins and
// the rest are skipped. run-report appends its SubagentStop guard after atwTurnEnd.
var guards = map[string][]guard{
  "Stop":         {atwTurnEnd},
  "SubagentStop": {atwTurnEnd, atwStatus},
  "PreToolUse":   {atwQuestion, atwStatus, atwTurnEnd},
}
```

Dispatch contract:

- The dispatcher opens the store on `Event.Cwd` (the process directory when empty) and reads the state; `ErrNotRepository` and `ErrAbsent` let through before any guard runs. It does not test `Enforced`: each ATW guard does, so a guard of run-report can act on a state that is not enforced.
- The output shape depends on the event, not on the guard: a Block becomes `decision: block` for `Stop` and `SubagentStop`, `permissionDecision: deny` for `PreToolUse`.
- A guard that has nothing to say for its caller class or tool returns the zero `Verdict`.

Client code, in `cmd/rb-compound/hook.go`:

```go
import (
  "github.com/robusta-build/rb-compound/go/internal/harness"
  "github.com/robusta-build/rb-compound/go/internal/hook"
)

func (hookCommand) Run(_ []string, stdio cli.Stdio) int {
  return hook.Run(stdio, hook.Deps{Env: os.LookupEnv, Executable: os.Executable, Draw: rand.Float64, Open: harness.Open})
}
```

### library API of package `internal/harness` — used, unchanged

Consumed as documented in [atw-state-file.design.md](../atw-state-file/atw-state-file.design.md): `Open`, `StateStore.Read`, `Update`, `Bump`, `Stop`, `State.Enforced`, `HookRelaunches`, `EscalationBudgetExhausted`, `IsValid`, `ErrAbsent`, `ErrNotRepository`, `ErrBudgetExhausted`.

`Read` already refuses a stop whose motive is outside 1 to 7 or whose detail is blank (`*FieldError` on `stop.motive`, `stop.detail`): such a file, which only a hand edit can produce since `harness stop` refuses it, is an unreadable state for the hook: let through, one stderr line (AC-ATWSTOPHOOK-3). `internal/harness` stays closed. The hook still checks `IsValid` and the detail on the state it reads, so the rule holds even if `Read` loosens.

## Technical Constraints

- Go 1.23, standard library only, five platforms, exec form without a shell. `harness.Open` runs `git` through `os/exec`; `git` missing or a `cwd` outside a repository both read as `ErrNotRepository`: silent.
- Claude Code 2.1.271 or later hands a sub-agent report through `SubagentHandback`; earlier, `last_assistant_message` carries it. The event carries no flag for the report tool; the transcript lookup covers both without a version test. The transcript is JSONL; the lookup scans for the last tool use named `SubagentHandback` and reads its `input.message`; an unreadable transcript falls back to `last_assistant_message`.
- Claude Code caps consecutive stop-hook continuations at 8, reset on each tool call; the default budget of 3 stays under it.
- `PreToolUse` output uses `hookSpecificOutput.permissionDecision`; the deprecated top-level `decision`/`reason` of that event are never written.
- The lock wait of `internal/harness` (2 s) stays under the 10 s timeout. Two simultaneous turn ends serialize on the lock: no increment is lost; a lock still held after 2 s fails open.
- The reset and the `Bump` are two locked operations, by the story's contract (`Update`, then `Bump`); a reset by another session between them only lowers the count.
- Stdin: the existing terminal check of `readStdin` stays; the SessionStart branch receives the parsed `source` instead of reading stdin itself. The parity goldens of `testdata/` stay byte-identical.
- Unverified at writing, checked at the replay: the exact `agent_type` of the Boss at `SubagentStop` (`rb-compound:boss` assumed, from the documented prefix form); whether `stop_hook_active` stays true after tool calls between two relaunches.
- `go run ./cmd/build check` fingerprints the sources: the five executables are rebuilt and committed with the change. The entry file of `internal/hook` keeps its `rb-compound:code-comments` header and adds this design and its requirements.

## Requirements

Dispatch and inert cases:

- R-ATWSTOPHOOK-01: `Run` reads stdin once and dispatches on `hook_event_name`; `Stop`, `SubagentStop` and `PreToolUse` go to their guards, any other value, a missing field or a non-JSON stdin to the SessionStart branch, whose outputs and exit codes are unchanged.
- R-ATWSTOPHOOK-02: no state file or a `cwd` outside a git repository lets through, exit 0, nothing on stdout or stderr, no file and no lock written.
- R-ATWSTOPHOOK-03: an unreadable state, a stop with a motive outside 1 to 7 included, or any write error of `internal/harness` lets through, exit 0, one line on stderr.
- R-ATWSTOPHOOK-04: every ATW guard lets through when `State.Enforced()` is false; no guard reads `Presets`.
- R-ATWSTOPHOOK-05: the caller is classified from `agent_id` and `agent_type`: main session, Boss, Compound sub-agent, other; other always passes.
- R-ATWSTOPHOOK-06: the hook writes the state only through `StateStore.Update`, `Bump` and `Stop`.

Turn end, Boss rule:

- R-ATWSTOPHOOK-21: at a turn end of the main session or the Boss with `stop_hook_active` false, a non-zero `counters.hookRelaunches` is reset to 0 by `StateStore.Update` before the decision.
- R-ATWSTOPHOOK-22: a non-empty `background_tasks` lets through without counting.
- R-ATWSTOPHOOK-23: a stop with motive 1 to 7 and a non-blank detail lets through.
- R-ATWSTOPHOOK-24: otherwise `Bump(HookRelaunches)` counts one relaunch and the hook blocks with the turn-end reason, which names the closed list, the full command path and the relaunches left.
- R-ATWSTOPHOOK-25: `ErrBudgetExhausted` from `Bump` writes the stop motive 7 with the detail `budget de relances épuisé`, then lets through.
- R-ATWSTOPHOOK-26: `PreToolUse` on `SubagentHandback` from the Boss applies R-ATWSTOPHOOK-22 to -25 without the reset, a block written as a deny.

Question tool:

- R-ATWSTOPHOOK-41: `PreToolUse` on `AskUserQuestion` from the main session or the Boss is denied with the question reason while no valid stop exists, and allowed once one exists; nothing is counted.
- R-ATWSTOPHOOK-42: a deny uses `hookSpecificOutput` with `permissionDecision: "deny"` and `permissionDecisionReason`.

Status of Compound sub-agents:

- R-ATWSTOPHOOK-61: `PreToolUse` on `SubagentHandback` from a Compound sub-agent is denied with the status reason when `tool_input.message` has no valid status block; nothing is counted.
- R-ATWSTOPHOOK-62: `SubagentStop` of a Compound sub-agent reads the report from the last `SubagentHandback` of its transcript, else `last_assistant_message`, blocks once without a valid status block, and lets through when `stop_hook_active` is true; nothing is counted.
- R-ATWSTOPHOOK-63: the status block grammar is the one of §Boundaries, aligned on `atw.md` §Sub-agent contract.

Wiring:

- R-ATWSTOPHOOK-81: `hooks/hooks.json` declares `Stop`, `SubagentStop` and `PreToolUse` (matcher `AskUserQuestion|SubagentHandback`) with the command, args and timeout of `SessionStart`.
- R-ATWSTOPHOOK-82: `Run` takes `Deps`; `cmd/rb-compound/hook.go` passes `harness.Open`.
- R-ATWSTOPHOOK-83: guards are registered per event in order, the first block wins; run-report adds its `SubagentStop` guard without touching the ATW guards.

## Acceptance Criteria

- AC-ATWSTOPHOOK-1 : Given aucun fichier d'état dans le worktree de la session, When `Stop`, `SubagentStop` ou `PreToolUse` se déclenche, Then le hook ne dit rien, sort avec le code 0 et n'écrit aucun fichier ; un état illisible ne bloque rien et écrit une ligne sur stderr (exit 0) ; le hook tourne sans shell sur Windows, macOS et Linux.
- AC-ATWSTOPHOOK-2 : Given un état ATW qui lie le Boss (`Enforced`) sans arrêt écrit, When le Boss ou la session principale tente de finir son tour, Then le hook le renvoie au travail avec une raison qui rappelle la liste fermée et la commande, chemin complet, pour écrire un motif, et compte une relance par `Bump`.
- AC-ATWSTOPHOOK-3 : Given un état ATW portant un arrêt, When le Boss (`SubagentStop`) ou la session principale (`Stop`) finit son tour, Then il passe si le numéro est un entier de 1 à 7 avec un détail non vide, et il est renvoyé au travail sinon, comme sans arrêt. Ce « sinon » couvre les arrêts que le fichier d'état peut contenir (un arrêt sans motif valide écrit, ou aucun arrêt) ; un numéro hors de 1 à 7 ne peut venir que d'une édition à la main, rend l'état illisible et suit AC-ATWSTOPHOOK-1 (le hook passe, une ligne sur stderr).
- AC-ATWSTOPHOOK-4 : Given le Boss ou la session principale déjà relancé par le hook, When il tente encore de s'arrêter, Then le hook lit `stop_hook_active` et le budget `hookRelaunches` ; la relance qui épuise le budget (`Bump` sort en `ErrBudgetExhausted`) écrit l'arrêt motif 7 avec le détail « budget de relances épuisé » et laisse passer ; un tour qui attend un sous-agent en arrière-plan (`background_tasks` non vide) passe sans compter. Seules les fins de tour du Boss et de la session principale comptent. Le décompte compte les relances consécutives : le hook le remet à zéro par `StateStore.Update` quand le tour s'ouvre sans `stop_hook_active`.
- AC-ATWSTOPHOOK-5 : Given un état ATW, When le Boss appelle l'outil de question (`AskUserQuestion`), Then l'appel est refusé avec une raison qui renvoie à la décision et au registre, sauf si un arrêt valide est déjà écrit : l'outil reste refusé tant qu'aucun arrêt valide n'existe (aussi après un `reset` ou un `write` qui efface l'arrêt), puis autorisé, la question étant alors la forme de l'arrêt.
- AC-ATWSTOPHOOK-6 : Given un état ATW, When un sous-agent `rb-compound:*` rend son rapport par `SubagentHandback` sans l'un des quatre statuts (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`) ou en laissant une question en attente, Then `PreToolUse` sur `SubagentHandback` refuse le rapport avec la raison et le sous-agent le refait ; avec un statut, il passe. `SubagentStop` ne lit `last_assistant_message` que pour un sous-agent sans outil de rapport, et ne le bloque qu'une fois (il passe quand `stop_hook_active` est `true`), sans compter dans le budget.
- AC-ATWSTOPHOOK-7 : Given les cas limites, When ils sont rejoués, Then : un état que `Enforced` dit libre (droit de s'arrêter libre, run terminé par `finished`) n'active aucun refus, quelle que soit l'étiquette de préréglage ; un sous-agent hors Compound (Explore, agent de l'utilisateur) passe sans `Status:` ; un état `Enforced` resté d'un run interrompu renvoie une session ordinaire au travail au plus 3 fois, écrit l'arrêt motif 7 puis la libère, sans règle d'âge ; le Boss en arrière-plan ne bloque pas le tour de la session principale ; deux fins de tour simultanées ne perdent aucune relance ; une épique rejouée de bout en bout ne produit aucun arrêt hors liste et aucune boucle de relance.

Edge cases to test:

- A state with `stopRight: free`, or `finished: true`, under the `pmf` label: no block, no deny, no write.
- An Explore or user agent ending without `Status:` during an enforced run: passes, no write.
- A stale enforced state in an ordinary session: three blocks, then the stop motive 7 is written and every later turn end and `AskUserQuestion` passes.
- The Boss in `background_tasks` when the main session ends its turn: passes, counter unchanged.
- Two turn ends racing on the same worktree: the counter equals the number of successful `Bump` calls.
- `AskUserQuestion` allowed after a valid stop, refused again after `harness write` clears it.
- A Compound sub-agent hands back a report whose last line is a question, or `Status: done`: denied; the same report with `Status: DONE` as last line passes.
- A Compound sub-agent whose `SubagentHandback` was denied, then ends without handing back again: `SubagentStop` blocks once.
- A stop hand-edited to motive 9: unreadable state, the turn end passes with one stderr line, nothing counted.
- A report quoting a question in its body and ending with `Status: DONE`: passes.

## Dependencies

- Depends on: atw-state-file (B6, IMPLEMENTED, `internal/harness`); stop-list (B2, motives and `IsValid`); atw-instructions (B3, the status contract of `atw.md` and the stop command named to the Boss); goal-trial (B5, `command` hook chosen).
- Blocks: run-report (B8), which adds its `SubagentStart` branch and its `SubagentStop` guard on the dispatch point of R-ATWSTOPHOOK-83.
