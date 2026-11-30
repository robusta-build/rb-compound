---
lastUpdate: '2026-11-29'
feature: fixman-budgets
infix: FIXMANBUDGETS
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '103ee84'
sources: '[story](./fixman-budgets.story.md), [brainstorm](./fixman-budgets.brainstorm.md), [epic](../harness-mechanics.epic.md), [atw-state-file design](../atw-state-file/atw-state-file.design.md), [boundaries-gate story](../boundaries-gate/boundaries-gate.story.md), [decision log](../decisions-and-questions.md)'
---
# Design: the ATW fix loop and its budgets

Status note: validated by boss atw

## Goal

In ATW, a bug inside the epic's declared scope is captured by Fixman in the epic's fix document, then corrected in a loop the Boss drives and the harness counts. `rb-compound harness attempt` records each correction round per bug, refuses a round on the same model with no declared change, and refuses any round once the bug's rounds, the hook relaunches or the minutes without progress are spent; the Boss then stops on motive 7. An epic declares its scope with at least one `Mode :` line, the opt-in of the boundaries gate (D38); without one, the loop is off and the stop list holds as it stands (D40). The state file moves to `version: 2`. Why: [story](./fixman-budgets.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin; go/internal/harness through its command.

  agent boss [modified] ──agent──→ agent fixman
      │ loads                         │ loads
      ↓                               ↓
  skill boss-method [modified] ──reads──→ skill fixman-method [modified]
      │ CLI                              references/fix-loop.md [new]
      ↓
  cmd/rb-compound, harness.go [modified]
      │ library
      ↓
  internal/harness [modified] ──→ .harness-state.json (version 2)
                              └──→ git (date of HEAD)

  Used, owned by boundaries-gate: `Mode :` lines of the epic (prose),
  `harness check boundaries` (CLI).
```

Dependencies go one way. `internal/hook` is unchanged: it reads `Counters.HookRelaunches` and calls `Bump(HookRelaunches)`, both kept.

### CLI API of command `harness` — modified

Client code: skill `boss-method`, ATW path, through its existing `allowed-tools: … rb-compound harness *`.

```
rb-compound harness attempt --bug <key> --model <id> [--changed "<what differs>"]
    exit 0  counted; stdout: the rounds left for the bug, one integer
    exit 1  refused, nothing written; stdout, one line:
              same-model-no-change
              budget-exhausted <counter> <n>/<max>[, <counter> <n>/<max>]…
    exit 1  invalid use (missing or blank --bug or --model, unknown argument),
            or a field refused; stderr, one line, stdout empty
    exit 2  not in a git repository
    exit 3  no state file; nothing counted, stderr as for the other subcommands
    exit 4  write failure, or the file locked by another writer
```

- `<counter>` is `fixRounds`, `hookRelaunches` or `minutes`, listed in that order, every spent one: `budget-exhausted fixRounds 5/5, minutes 17/15`. `fixRounds` is the count of the `--bug` key; `minutes` shows whole minutes without progress, floored.
- A refusal and an invalid use share exit 1; the stream tells them apart (stdout for a refusal, stderr for a misuse), as `check` already does for its failures.
- `--changed` absent reads as empty. Values of `--bug`, `--model` and `--changed` are trimmed.
- `bump` still accepts `hookRelaunches` only. The usage line of `harness` lists `attempt`.

Client code, the Boss:

```
rb-compound harness attempt --bug FIX-HARNESSMECH-1 --model sonnet --changed ""
# exit 0, stdout: 4
rb-compound harness attempt --bug FIX-HARNESSMECH-1 --model sonnet --changed ""
# exit 1, stdout: same-model-no-change
rb-compound harness stop --motive 7 --detail "FIX-HARNESSMECH-1: budget-exhausted fixRounds 5/5"
```

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound` (`harness.go`).

Types:

```go
const schemaVersion = 2
const Minutes Counter = "minutes" // names the time budget in a refusal; Bump refuses it

type Counters struct {
    FixRounds      map[string]int // rounds per bug key; written by Attempt only
    HookRelaunches int
}

type Attempt struct {
    Bug     string // the fix entry key, FIX-<INFIX>-n
    Round   int    // the bug's count after this attempt, from 1
    Model   string
    Changed string // declared, compared, never verified
    At      string // RFC 3339, UTC, seconds
}

type State struct // gains Attempts []Attempt, after Counters

type SpentCounter struct { Counter Counter; Count int; Budget int }

type RefusalReason string // SameModelNoChange "same-model-no-change", BudgetExhausted "budget-exhausted"

type Refusal struct {
    Reason RefusalReason
    Spent  []SpentCounter // BudgetExhausted only: fixRounds, hookRelaunches, minutes
}
```

Interfaces:

```go
interface StateStore {
    // Read, Launch, Stop, Finish, Bump, Update: unchanged signatures.

    // Attempt counts one correction round of bug and returns the rounds left for it;
    // a *Refusal, a *FieldError or ErrAbsent leaves the file unchanged.
    Attempt(bug, model, changed string) (remaining int, err error)
}

(*Refusal) Error() string // the stdout line: "same-model-no-change" | "budget-exhausted fixRounds 5/5, minutes 17/15"
(*Refusal) Unwrap() error // ErrBudgetExhausted for BudgetExhausted, nil otherwise
(State) Spent() []Counter // now hookRelaunches only
```

Client code, `cmd/rb-compound`:

```go
remaining, err := store.Attempt(f["--bug"], f["--model"], f["--changed"])
var refusal *harness.Refusal
if errors.As(err, &refusal) {
    fmt.Fprintln(stdio.Out, refusal.Error())
    return exitUsage
}
if err != nil {
    return harnessFailure(stdio, err, exitNotRepository)
}
fmt.Fprintln(stdio.Out, remaining)
```

File, version 2 (excerpt):

```json
"counters": { "fixRounds": { "FIX-HARNESSMECH-1": 2 }, "hookRelaunches": 0 },
"attempts": [
  { "bug": "FIX-HARNESSMECH-1", "round": 1, "model": "sonnet", "changed": "", "at": "2026-11-29T10:02:11Z" },
  { "bug": "FIX-HARNESSMECH-1", "round": 2, "model": "sonnet", "changed": "split the parser test", "at": "2026-11-29T10:09:40Z" }
],
```

Contract of `Attempt`, in order, under the lock of `Update`:

1. Blank `bug` or `model`: `*FieldError` naming `bug` or `model`.
2. Budgets: rounds of `bug` ≥ `budgets.fixRounds`, `hookRelaunches` ≥ its budget, minutes without progress ≥ `budgets.minutes`. Any spent: `*Refusal{BudgetExhausted}` listing every spent counter. A budget wins over a missing change.
3. No change: the bug has a previous attempt, its `model` equals `model`, and `changed` is empty or equal to the previous `changed`: `*Refusal{SameModelNoChange}`. The first attempt of a bug always passes; another model passes with an empty `changed`.
4. Accepted: `counters.fixRounds[bug]` + 1, one `Attempt` appended with `Round` the new count and `At` now; returns `budgets.fixRounds − Round`.

Minutes without progress: now minus the `at` of the earliest recorded attempt, any bug, not older than the committer date of HEAD (`git log -1 --format=%cI`). No such attempt: this call opens the loop, 0 minutes. No commit on HEAD: the earliest attempt of the file. A commit is the only progress; the date of HEAD and the first attempt after it are both read at each call, nothing is stored for them. The story's `LastProgressAt` sketch is replaced by `Attempt.At`, from which the start of the loop is derived.

Version 2 reading and other changes:

- A version 1 file is read with `counters.fixRounds` dropped, whatever its value, an empty map in its place, and `Version` set to 2 in memory. Nothing is rewritten by `Read`; the next write stores version 2. A version above 2 is refused, naming `version`.
- A version 2 file whose `counters.fixRounds` is not an object, a negative round count, an attempt with a blank `bug` or `model`, a `round` below 1 or an `at` that is not RFC 3339: `*FieldError` named by path, `counters.fixRounds`, `counters.fixRounds.<key>`, `attempts[<i>].<field>`.
- `Spent()` and the resume check of `Launch` read `hookRelaunches` only: a spent bug refuses its next attempt, it never stops a relaunch (D32 of the [decision log](../decisions-and-questions.md)).
- `Bump(FixRounds)` and `Bump(Minutes)` return a `*FieldError` naming `counter`.
- `Launch` on the same batch keeps `counters.fixRounds` and `attempts`; `--reset` and another batch start them empty. A bug reopened by `fixman reopen` keeps its key, so its rounds stay counted.

### library API of skill `fixman-method` — modified

Client code: skill `boss-method`, which reads `references/fix-loop.md` with Read in ATW; agent `fixman`, launched by the Boss.

New file `skills/fixman-method/references/fix-loop.md`, the ladder and the loop contract. `SKILL.md` gains `## ATW mode` and keeps its two modes, its one-file rule and its append-only enrichment.

```ts
type Rung = "retry-with-change" | "fixman" | "stronger-model" | "nicolas"
type Tier = string // a `model:` value of agents/*.md, ordered by its paired `effort:`, low < medium < high
type LoopAttempt = { bug: string; rung: Rung; model: Tier; changed: string } // one `harness attempt` call
```

Rules of `fix-loop.md`:

- On: the loop runs only when the epic's `## Boundaries` section carries at least one `Mode :` line, read as the gate reads it (R-BOUNDARIESGATE-81). Off: no fix entry, no attempt, no gate call from the loop; red tests after the two relaunches of Phase 6 stay motive 7, and every other bug follows the stop list as it stands (D40).
- Entry, loop on: the Boss judges a bug in scope when its correction touches only the boundaries the epic declares `Mode : modifiable-by-this-epic` (boundaries-gate). Tests still red after the two relaunches of Phase 6 are a bug in scope. In scope, the Boss launches Fixman to capture it in the epic's fix document (`<epic stem>.fix.md`, `fixman-method` §Resolve the owner); the key of its report is the `--bug` of every attempt.
- Attempt 1: tddman on the fix entry, its frontmatter model, `--changed ""`.
- Each failed attempt climbs one rung, never back, never skipped by choice: retry-with-change (same model, a new context, split or plan, said in `--changed`); fixman (Fixman enriches the entry with the failed attempts' material, `--changed` names the enrichment); stronger-model (the next tier above the previous attempt's model, passed as the Agent tool's `model`; `--changed` may be empty). Later failures stay on stronger-model, each with a new `--changed`, while `attempt` accepts.
- nicolas: reached when `attempt` refuses `budget-exhausted`, or when no tier sits above the previous model. The Boss writes `harness stop --motive 7 --detail "<bug key>: <refusal line>"`, or `"<bug key>: no stronger model than <model>, fixRounds <n>/<max>"`. It is the only question to Nicolas about that bug.
- `same-model-no-change`: the Boss changes the context, the split, the plan or the model, then asks again; it never launches a refused attempt.
- After each attempt, red or green, the Boss runs `harness check boundaries` before the next attempt or the commit; exit 1 is motive 5 with the gate's lines, never one more attempt. A repository without `roadmap.yaml` fails the gate there too (D28).
- Green: tddman stamps `- Fixed:` on the entry; the fix document goes into the Phase 6 commit of the story.
- No reproduction: captured, no attempt; the run goes on.
- Out of scope: OQ-HARNESS-7 of the root epic, a Fixman ticket, no attempt, the independent stories go on, motive 5 when the rest depends on the fix.
- Exit 3 (no state file): the attempt runs uncounted, each rung once, stronger-model not repeated.
- The Boss never edits `.harness-state.json` and never states a counter; only Nicolas raises a budget there.

`## ATW mode` of `SKILL.md`, applied when line 1 of the prompt is `Mode: atw`: the final message starts with the `Status:` line of the sub-agent contract (`boss-method` `references/atw.md`); a capture or an enrichment written is DONE; a stop for an unresolved owner or a missing infix is BLOCKED, naming the repair; no question. Without it, the `SubagentStop` and `PreToolUse` hooks refuse the report of `rb-compound:fixman` in ATW, as they do for every `rb-compound:*` agent.

### library API of skill `boss-method` and agent `boss` — modified

Client code: the Boss itself, in an ATW run.

- `agents/boss.md`: `rb-compound:fixman` joins the `Agent(...)` list of `tools` (D20).
- `SKILL.md`: the agents the Boss launches are nine; `rb-compound:fixman` only in an ATW run, rloq and pmf keep naming the user's command. The ATW bullets of `harness` add `attempt`. Phase 6 step 4, atw branch: when the epic carries a `Mode :` line, tests red after the two relaunches enter the fix loop of `fixman-method` `references/fix-loop.md` instead of motive 7; without one, motive 7 as today.
- `references/atw.md` §Launching a sub-agent: `Mode: atw` on line 1 for fixman too.
- `references/stop-list.md`: the "Until fixman-budgets delivers the Fixman loop" rule becomes: motive 7 covers the nicolas rung of the fix loop, an agent BLOCKED, the design check still failing after its update, a submit that stops, and, in an epic without a `Mode :` line, red tests after the two retries of Phase 6. "A bug inside the epic's scope: fix it in the run" points to the fix loop.

Client code, the Boss in ATW:

```
Agent rb-compound:fixman  "Mode: atw\nrb-compound:fixman features/harness-mechanics : <bug, failing test>"   → FIX-HARNESSMECH-1
rb-compound harness attempt --bug FIX-HARNESSMECH-1 --model sonnet --changed ""                            → 4
Agent rb-compound:tddman  "Mode: atw\nrb-compound:tddman features/harness-mechanics/harness-mechanics.fix.md FIX-HARNESSMECH-1 LFG fast"
rb-compound harness check boundaries                                                                       → 0
rb-compound harness attempt --bug FIX-HARNESSMECH-1 --model sonnet --changed "test split per parser branch" → 3
```

## Technical Constraints

- Go encodes a nil map and a nil slice as `null`: `defaults()` and the decoder leave `fixRounds` an empty map and `attempts` an empty slice, so the file always carries `{}` and `[]`.
- `decodeState` uses `DisallowUnknownFields` on a typed struct: a version 1 integer `counters.fixRounds` fails the map type. The value is removed from the raw JSON before the typed decode, for version 1 only.
- The clock is injected in `store` (a `now func() time.Time` field, as `lockWait` is) so the time budget is tested without sleeping.
- The committer date of HEAD comes from `runGit` in the worktree root; an unborn HEAD is no error.
- `go/bin/` binaries and `fingerprint.txt` are rebuilt and committed with the code (`go run ./cmd/build`, then `check`): the Boss calls `go/bin/rb-compound`, never the sources.

## Requirements

CLI:

- R-FIXMANBUDGETS-01: `harness attempt --bug <key> --model <id> [--changed <text>]` calls `StateStore.Attempt` and, counted, exits 0 with the rounds left for the bug on stdout.
- R-FIXMANBUDGETS-02: A refusal exits 1 with one stdout line, `same-model-no-change` or `budget-exhausted` followed by every spent counter as `<counter> <n>/<max>`, comma-separated, order fixRounds, hookRelaunches, minutes; stderr empty.
- R-FIXMANBUDGETS-03: A missing or blank `--bug` or `--model`, or an unknown argument, exits 1 with one stderr line and counts nothing; `--changed` absent reads as empty.
- R-FIXMANBUDGETS-04: No state file exits 3, outside a repository 2, a write failure or a held lock 4; nothing is counted.
- R-FIXMANBUDGETS-05: `bump` keeps refusing every counter but `hookRelaunches`; the `harness` usage line lists `attempt`.

State file and library:

- R-FIXMANBUDGETS-21: The schema is version 2: `counters.fixRounds` is an object of round counts keyed by bug, and `attempts`, a list of `{bug, round, model, changed, at}`, follows `counters`.
- R-FIXMANBUDGETS-22: A version 1 file is read with `counters.fixRounds` dropped and version 2 in memory, rewritten as version 2 at the next write only; a version above 2 is refused.
- R-FIXMANBUDGETS-23: The file always writes `fixRounds` as an object and `attempts` as a list, never `null`.
- R-FIXMANBUDGETS-24: A non-object `counters.fixRounds`, a negative round count, an attempt with a blank `bug` or `model`, a `round` below 1 or an `at` outside RFC 3339 is refused with a `FieldError` named by its path.
- R-FIXMANBUDGETS-25: `Attempt` runs its read, checks and write under the lock of `Update`; a refusal or an error leaves the file unchanged.
- R-FIXMANBUDGETS-26: `Attempt` refuses with `BudgetExhausted` when the bug's rounds, `hookRelaunches` or the minutes without progress reach their budget, listing every spent counter; this check comes before the change check.
- R-FIXMANBUDGETS-27: Minutes without progress run from the earliest attempt not older than the committer date of HEAD; with none, the call opens the loop at 0 minutes.
- R-FIXMANBUDGETS-28: `Attempt` refuses with `SameModelNoChange` when the bug's previous attempt used the same model and the trimmed `changed` is empty or equal to the previous one; the first attempt of a bug and an attempt on another model pass.
- R-FIXMANBUDGETS-29: An accepted attempt adds one to the bug's round count, appends an `Attempt` stamped with its round and the current UTC time, and returns the bug's budget minus its round.
- R-FIXMANBUDGETS-30: `Spent()` and the resume check of `Launch` read `hookRelaunches` only; `Bump` refuses `fixRounds` and `minutes` with a `FieldError` on `counter`.
- R-FIXMANBUDGETS-31: `Launch` on the same batch keeps the round counts and the attempts; `--reset` and another batch start them empty.

Prompt (skills and agents):

- R-FIXMANBUDGETS-41: `agents/boss.md` lists `rb-compound:fixman` among its agents, and `boss-method` launches it in an ATW run only.
- R-FIXMANBUDGETS-42: `fixman-method` gains `references/fix-loop.md`, the ladder `retry-with-change`, `fixman`, `stronger-model`, `nicolas` and the loop contract, read by the Boss with Read in ATW.
- R-FIXMANBUDGETS-43: In ATW, in an epic carrying at least one `Mode :` line, a bug whose correction touches only boundaries the epic declares `Mode : modifiable-by-this-epic`, and tests still red after the two relaunches of Phase 6, are captured by Fixman in the epic's fix document before any attempt; the entry key is the `--bug`.
- R-FIXMANBUDGETS-44: The Boss runs `harness attempt` before each correction and launches tddman on the fix entry only on exit 0, with the attempt's model.
- R-FIXMANBUDGETS-45: Each failed attempt climbs one rung, never back and never skipped by choice; the stronger-model rung repeats with a new declared change while `attempt` accepts.
- R-FIXMANBUDGETS-46: A `budget-exhausted` refusal, or no tier above the previous model, ends the loop on motive 7 with a detail naming the bug key and its counters; no other question about that bug reaches Nicolas.
- R-FIXMANBUDGETS-47: After each attempt the Boss runs `harness check boundaries`; exit 1 stops the run on motive 5 with the gate's lines, without a further attempt.
- R-FIXMANBUDGETS-48: A bug outside the declared scope becomes a Fixman ticket with no attempt; the independent stories go on, motive 5 when the rest depends on it (OQ-HARNESS-7).
- R-FIXMANBUDGETS-49: A bug without reproduction is captured and gets no attempt.
- R-FIXMANBUDGETS-50: `fixman-method` gains an ATW mode ending its report with the `Status:` line, and `references/atw.md` puts `Mode: atw` on line 1 of each fixman launch.
- R-FIXMANBUDGETS-51: `stop-list.md` hands red tests after the Phase 6 relaunches to the fix loop when the epic carries a `Mode :` line; motive 7 keeps the nicolas rung, an agent BLOCKED, the failing design check, a stopped submit, and red tests in an epic without a `Mode :` line.
- R-FIXMANBUDGETS-52: The Boss never edits `.harness-state.json` nor states a counter; on exit 3 it runs each rung once, uncounted.
- R-FIXMANBUDGETS-53: In an epic without a `Mode :` line the loop is off: no fix entry, no `harness attempt`, no gate call from the loop; red tests after the two relaunches of Phase 6 stop on motive 7.

## Acceptance Criteria

- AC-FIXMANBUDGETS-1 : Given un bug dans le périmètre déclaré de l'épique, When le Boss le rencontre en ATW, Then il est répertorié dans le document fix de l'épique et corrigé en boucle, sans question à Nicolas.
- AC-FIXMANBUDGETS-2 : Given une tentative de correction, When le Boss la lance, Then le harnais l'enregistre avec son modèle et le changement déclaré depuis la précédente, et le compteur de tours du bug monte sans que l'agent le déclare ; les compteurs de deux bugs restent séparés.
- AC-FIXMANBUDGETS-3 : Given une tentative sur le même modèle que la précédente avec un changement vide ou identique à celui de la précédente, When le Boss la demande, Then le harnais la refuse et le Boss doit changer le contexte, le découpage, le plan ou le modèle.
- AC-FIXMANBUDGETS-4 : Given les tentatives échouées, When le Boss monte l'échelle, Then l'ordre est réessayer avec un changement, Fixman, modèle plus capable, puis Nicolas, sans échelon sauté ni répété à l'identique (vérifié par un essai : worktree jetable, test en échec posé, budget abaissé à 2, la course finit en motif 7 nommant le bug).
- AC-FIXMANBUDGETS-5 : Given un budget épuisé (tours, relances ou temps sans avancée), When le Boss veut tenter encore, Then le harnais refuse, le refus nomme le compteur épuisé, le Boss s'arrête avec le motif 7 et un détail nommant le bug et les compteurs, et c'est la seule question posée à Nicolas pour ce bug.
- AC-FIXMANBUDGETS-6 : Given un bug dont la correction sort du périmètre, When le Boss le rencontre, Then il suit la proposition de OQ-HARNESS-7 de l'épique (ticket Fixman, poursuite des stories indépendantes, arrêt motif 5 si la suite en dépend), réf : OQ-HARNESS-7.
- AC-FIXMANBUDGETS-7 : Given les cas limites, When ils sont rejoués, Then un bug corrigé qui en fait apparaître un autre ouvre une nouvelle entrée avec son propre budget de tours ; un bug rouvert par `fixman reopen` garde ses tours déjà comptés ; un fichier d'état absent ne compte rien et ne bloque rien (sortie 3) ; une correction qui touche un module en lecture seule est un arrêt motif 5 de la porte, jamais une tentative de plus ; un bug sans reproduction reste répertorié sans tentative comptée.

AC-FIXMANBUDGETS-1, -4 and -6 and the prompt parts of -5 and -7 are checked by the trial of AC-FIXMANBUDGETS-4, not by unit tests: a throwaway worktree with a `roadmap.yaml` declaring the touched module, an epic whose boundary carries `Mode : modifiable-by-this-epic`, a seeded failing test, `budgets.fixRounds` set to 2 by hand; the run ends on motive 7 naming the bug.

The "périmètre" of AC-FIXMANBUDGETS-1, -6 and -7 is the scope the epic declares with its `Mode :` lines; an epic without one has none, and these criteria do not apply to it (D40).

Edge cases to test:

- Two bugs attempted in turn: each count reads its own rounds only.
- First attempt of a bug with an empty `--changed`: accepted.
- Same model, `--changed` equal to the previous one after trimming spaces: refused, nothing written.
- Another model with an empty `--changed`: accepted.
- Rounds spent and no change at once: the refusal is `budget-exhausted`.
- Rounds and minutes spent at once: one line naming both, rounds first.
- A commit after the third attempt: the minutes restart from the next attempt.
- No commit on HEAD: the minutes run from the earliest attempt of the file.
- A version 1 file with `counters.fixRounds: 3`: read with an empty map, written as version 2 by the next `attempt`, `hookRelaunches` kept.
- A version 2 file with `counters.fixRounds: 3`: refused, naming `counters.fixRounds`.
- `write` on the same batch after a spent bug: resumed, no motive 7, the bug still refused.
- A bug fixed whose fix reveals another: a new key, its first attempt at round 1.
- No state file: `attempt` exits 3 and creates nothing.
- Red tests after the two relaunches in an epic without a `Mode :` line: motive 7, no fix entry, no attempt.

## Dependencies

- Depends on: atw-state-file (B6, the schema and `StateStore`), atw-stop-hook (B7, motive 7 let through, `Status:` checked on `rb-compound:*` agents), boundaries-gate (B8, coded first: the `Mode :` lines and `harness check boundaries`).
- Blocks: none.
