---
lastUpdate: '2026-11-29'
feature: merge-gate
infix: MERGEGATE
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '44528b4'
sources: '[story](./merge-gate.story.md), [brainstorm](./merge-gate.brainstorm.md), [epic](../harness-delivery.epic.md), [decisions](../decisions-and-questions.md), [merge-review design](../merge-review/merge-review.design.md), [branch-tidy design](../branch-tidy/branch-tidy.design.md)'
---
# Design: merge gate before the auto-merge request

Status note: validated by boss atw

## Goal

`internal/harness` gains `CheckGate`, which evaluates four conditions on the current HEAD (CI, reviewer, boundaries, registry) and answers pass, fail or pending, plus a `CIReader` port with its GitHub adapter over `gh`. `rb-compound harness check gate` exposes it. `boss-method` runs the gate at the end of its delivery and maps each failed line to a fix loop, a relaunch or a stop. Why: [story](./merge-gate.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  skill `boss-method` [modified: §Delivery]   skill reference `stop-list.md` [modified]
      │ CLI
      ↓
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: new gate.go, new ci.go]
      │
      ├──→ CheckVerdict, CheckBoundaries, ReadEpicBoundaries, ReadRegister (same package, unchanged)
      ├──→ .harness-verdict.json, epic file, decisions-and-questions.md (read)
      ├──→ git (process: read only)
      └──→ gh (process: `gh pr view`, read only, through CIReader)
```

`CheckVerdict`, `CheckBoundaries`, `ReadEpicBoundaries`, `ReadRegister`, `resolveEpic`, `mergeBase` and the existing commands are unchanged. The gate calls them; it never copies their rules.

### CLI API of package `cmd/rb-compound` (`rb-compound harness`) — modified

Client code: skill `boss-method` (§Delivery), Nicolas by hand. Same `allowed-tools` pattern `harness *`.

```
rb-compound harness check gate [--epic <path>] [--wait <seconds>]
    exit 0  pass, stdout empty
    exit 1  fail, one stdout line per failed condition
    exit 2  pending: the only line is `ci: pending`
    exit 5  invalid use, one stderr line: an argument, not a repository,
            no commit on HEAD, no epic or several epics for the branch,
            --epic not an epic, no base, an epic or register file that cannot be read
```

- `--epic`: as `check boundaries`; empty, the epic of the branch `epic/<name>`.
- `--wait`: a non-negative integer, default 0. While the lines are only `ci: pending` or only `ci: no run for <sha>`, the gate evaluates again every 30 seconds, up to `<seconds>`, then prints the last evaluation (D32).

Line grammar, `<check>: <reason>[ <detail>]`, checks in this order, items of a detail joined by `; `:

```
ci: failed <job>[; <job>…]                 job: `<workflow> / <name>`, or `<name>`; sorted
ci: pending
ci: no run for <head sha>
ci: stale ran on <sha>, head <head sha>
ci: unreadable <detail>                    gh not found | detached HEAD | no open pull request
                                           | gh's last stderr line | unexpected gh output
reviewer: missing[ invalid: <field error>]
reviewer: stale reviewed <sha>, head <head sha>
reviewer: fail <gap line>[; <gap line>…]   gap line as `check verdict`
boundaries: failed <line>[; <line>…]       line as `check boundaries`
registry: <item>[; <item>…]                item: touches-outside D<n> line <l>
                                           | malformed line <l>
                                           | duplicate-number line <l>, first line <o>
                                           | duplicate-key line <l>, first line <o>
```

The Boss keys on the line prefix up to the reason word; the detail is for the stop's detail and for Fixman. Shas are full.

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`.

Types:

```go
type GateCheck string  // GateCI "ci", GateReviewer "reviewer", GateBoundaries "boundaries", GateRegistry "registry"
type GateResult string // GatePass "pass", GateFail "fail", GatePending "pending"
type GateLine struct {
    Check  GateCheck
    Reason string // failed, pending, no run for, stale, unreadable, missing, fail, touches-outside…
    Detail string
}
type Gate struct {
    Result GateResult
    Lines  []GateLine // in check order; empty for GatePass
}
type GateInput struct {
    Dir  string        // any directory of the worktree
    Epic string        // epic file path; empty: the epic of the branch
    CI   CIReader      // nil: GitHubCI{}
    Wait time.Duration // 0: one evaluation
}

type CIState string // CIPass "pass", CIFail "fail", CIPending "pending"
type CIJob struct {
    Name  string
    State CIState
}
type CIReading struct {
    Head string  // the commit the forge ran the CI on
    Jobs []CIJob // empty: no run registered on Head
}
type GitHubCI struct {
    Gh  string   // executable; empty: `gh` from PATH
    Env []string // extra entries appended to the inherited environment; the tests set the helper process
}
```

Interfaces:

```go
// CIReader reads the CI of the open pull request of branch; any error is an unreadable forge. Never writes.
type CIReader interface {
    Read(dir, branch string) (CIReading, error)
}

// CheckGate evaluates ci, reviewer, boundaries and registry on HEAD; writes nothing, keeps nothing.
CheckGate(in GateInput) (Gate, error)
(GateLine) String() string // `<check>: <reason>[ <detail>]`, one line
(GitHubCI) Read(dir, branch string) (CIReading, error)
```

Errors: `ErrNotRepository` (outside a repository, no commit on HEAD), `ErrNoEpic`, `ErrSeveralEpics`, `ErrNotEpic`, `ErrNoBase` (only when the boundaries condition runs), an I/O error on the epic or the register other than absent: all exit 5. A failed condition is never an error.

Invariants:

- Every call evaluates the four conditions, never stopping at the first failure, against HEAD read at the start of that evaluation. Nothing is cached in memory or on disk between two calls.
- ci: the branch is `git symbolic-ref --short -q HEAD`; detached is `unreadable detached HEAD`, without calling the reader. Then, first match wins: the reader's error is `unreadable <error>`; `Reading.Head` differs from HEAD is `stale`; no job is `no run for <HEAD>`; one job `fail` or more is `failed` naming every failed job; one job `pending` or more is `pending`; else the condition passes.
- reviewer: `CheckVerdict(Dir)`; passes only on `VerdictPassed`. The reason is `VerdictCheck.Lines()[0]`, the detail its other lines joined by `; `.
- boundaries: evaluated only when a block of `ReadEpicBoundaries` of the epic carries a `Mode` line, the predicate of `CheckReport`, shared, never copied. Then `CheckBoundaries{Dir, Epic, Base: ""}`; any failure fails it with `failed`. Without a `Mode` line, no `boundaries:` line and no effect on the result.
- registry: the file `decisions-and-questions.md` next to the epic file, read with `ReadRegister`. Absent: passes. It fails on every `Problem` (a line the register's rules refuse: unknown cost, malformed, duplicate) and on every `Ruling` with `Cost == TouchesOutside` and `Origin == "atw"` not overridden. A later ruling (`Line` greater) with `Origin == "user"`, the same `Key` and the same `File` overrides it, whatever its `Cost`; an empty `Key` matches only an empty `Key` (D30). A `user` ruling `touches-outside` never fails it (D27).
- Result: `GatePass` with no line; `GatePending` when the only line is `ci: pending`; `GateFail` otherwise. A fail beats a pending CI: exit 1 with the `ci: pending` line among the others (D26).
- `Wait`: while the result is `GatePending`, or the only line is `ci: no run for`, and less than `Wait` has elapsed, sleep 30 s and evaluate again, fully. The sleep is an internal variable the tests replace; the number of evaluations is `1 + Wait / 30s`.
- A `String()` never holds a newline: a newline inside a detail item (gap, gh stderr) becomes a space.
- The gate writes nothing: no file, no ref, no index, no `info/exclude`, no push, no forge call other than `gh pr view`.
- `GitHubCI.Read` runs `gh pr view <branch> --json number,state,headRefOid,statusCheckRollup` with `exec.Command`, no shell, working directory `dir`, `GH_PROMPT_DISABLED=1` added. It handles no token: `gh`'s own login is used, never read nor printed. Errors: `gh` not found is `gh not found`; a non-zero exit is gh's last non-empty stderr line (`no pull requests found for branch …`, an auth failure); `state` other than `OPEN` is `no open pull request (<state> #<number>)`; undecodable JSON is `unexpected gh output`. The JSON is decoded leniently: gh adds fields.
- `GitHubCI` mapping, `Head = headRefOid`, one `CIJob` per `statusCheckRollup` item:
  - `CheckRun`: name `<workflowName> / <name>`, or `<name>` when `workflowName` is empty. `status` other than `COMPLETED` is `pending`; `conclusion` `SUCCESS`, `SKIPPED` or `NEUTRAL` is `pass`; any other conclusion (`FAILURE`, `CANCELLED`, `TIMED_OUT`, `ACTION_REQUIRED`, `STARTUP_FAILURE`, `STALE`) is `fail`.
  - `StatusContext`: name `context`. `SUCCESS` is `pass`; `PENDING`, `EXPECTED` are `pending`; `FAILURE`, `ERROR` are `fail`.
  - An unknown `__typename`, `status` or `conclusion` is `fail`: an unknown never passes.

Client code, in package `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

gate, err := harness.CheckGate(harness.GateInput{Dir: c.dir(), Epic: f["--epic"], CI: c.CI, Wait: wait})
if err != nil { return harnessFail(stdio, exitCheckUsage, err.Error()) }
for _, line := range gate.Lines { fmt.Fprintln(stdio.Out, line.String()) }
switch gate.Result {
case harness.GateFail: return exitCheckFailed
case harness.GatePending: return exitGatePending // 2
}
return 0
```

`harnessCommand` gains a field `CI harness.CIReader`, nil in `main.go` (the gate then uses `GitHubCI{}`); the CLI tests set a fake.

### skill `boss-method` — modified

Client code: agent `rb-compound:boss`. Decisions D8, D10, D25 to D34 of [decisions](../decisions-and-questions.md).

- §Delivery, order once every story is SUBMITTED and committed: `tidy run`, `tidy push`, Phase 7 bis, then `harness check gate --epic <epic path> --wait 540`, Bash timeout 600000 ms. The gate runs only when the state carries `delivery.branch` (request word `deliver`; the atw preset carries `settings.pullRequest: true`). Without it, no gate: Phase 8.
- Exit 0: the delivery goes on to the auto-merge request (forge-auto-merge, B12); until B12, Phase 8.
- Exit 2: relaunch the gate, at most 3 relaunches, then `harness stop --motive 7 --detail "ci: pending"` (D33). Never Fixman.
- Exit 1, read the lines in this order, first rule that applies:
  1. A stop line stops the run, all lines in the detail, the smallest motive when several apply: `registry: touches-outside …` motive 3 (D25); `boundaries:` motive 5 (D10); `registry:` malformed or duplicate (D34), `ci: unreadable`, `ci: no run for` motive 7. A `ci: no run for` line comes out of a call that already waited, so it is never relaunched (D33). Until forge-auto-merge (B12) opens the pull request, the first delivery stops here on `ci: unreadable`, and Nicolas opens the pull request by hand (D31).
  2. `ci: failed` or `reviewer: fail`: with a `Mode :` line in the epic, the fix loop of `fixman-method` `references/fix-loop.md`, one fix entry per job or gap; each correction is a fixup, then back to `tidy run`, `tidy push`, a full Phase 7 bis and the gate on the new head; the budget exhausted is motive 7. Without a `Mode :` line: motive 7 with the lines (D8).
  3. `reviewer: missing` or `reviewer: stale`: back to Phase 7 bis step 1.
  4. `ci: stale` alone: `tidy push`, then relaunch the gate.
- Boss never edits `decisions-and-questions.md` to pass the gate: a written line is never edited (`references/decision-register.md`, D34).

### skill reference `stop-list.md` of `boss-method` — modified

- Motive 3 names the gate's `registry: touches-outside` line, the line named in the stop's detail; a later `user` line with the same key and file arbitrates it, whatever its cost (D30).
- The motive 7 coverage line adds: a gate exit 1 on `ci: unreadable`, `ci: no run for`, a malformed register line, a pending CI after the relaunches, and, in an epic without a `Mode :` line, `ci: failed` and `reviewer: fail`.
- The motive 5 coverage names the gate's `boundaries:` line.

## Technical Constraints

- Go 1.23, standard library, `git` and `gh` executables only. `os/exec` without shell; `exec.LookPath` resolves `gh.exe` on Windows.
- Tests never reach the network. `CheckGate` is tested with a fake `CIReader` on throwaway repositories, as `check verdict` and `check boundaries` are. `GitHubCI` is tested with the helper-process pattern: `Gh` is the test binary (`os.Args[0]`), `Env` carries `GO_WANT_HELPER_PROCESS=1` and the canned case; `TestHelperProcess` prints a JSON of `testdata/gh/` or a stderr line and exits with the case's code. No shell script on PATH: it would not run on Windows.
- The real `gh pr view` output is checked by hand on the first delivery against a GitHub pull request; the fixtures copy that shape.
- Claude Code refuses a long foreground `sleep` in a session, and the Boss has no other wait tool: the wait lives in the gate (`--wait`), bounded by the Bash timeout of 600000 ms, hence 540 s at most per call (D32, D33).
- Any change under `go/` ships with `go/bin` rebuilt and `fingerprint.txt` rewritten by `go run ./cmd/build build`, same commit; `go run ./cmd/build check` exits 0.

## Requirements

Gate:

- R-MERGEGATE-01: `CheckGate` evaluates ci, reviewer, boundaries and registry against the current HEAD on every call, all four, in that order, and keeps nothing between calls.
- R-MERGEGATE-02: The result is pass with no line, pending when the only line is `ci: pending`, fail otherwise; a failed condition beats a pending CI.
- R-MERGEGATE-03: The reviewer condition is `CheckVerdict`; it passes only on `VerdictPassed`; missing, stale and fail each fail it.
- R-MERGEGATE-04: The boundaries condition runs `CheckBoundaries` only when the epic carries a `Mode` line, the predicate shared with `CheckReport`; otherwise it prints nothing and does not count.
- R-MERGEGATE-05: The registry condition reads `decisions-and-questions.md` next to the epic; absent, it passes; it fails on every `Problem` and on every `atw` `touches-outside` ruling no later `user` ruling of the same key and file overrides, whatever its cost, naming each line.
- R-MERGEGATE-06: The gate writes nothing, pushes nothing, merges nothing: files, refs, index and the forge are unchanged after a call.
- R-MERGEGATE-07: With `Wait`, the gate evaluates again every 30 s while its lines are only `ci: pending` or only `ci: no run for`, up to `Wait`, and returns the last evaluation.

CI:

- R-MERGEGATE-21: `CIReader.Read(dir, branch)` returns the sha the forge ran the CI on and one job per check with its state pass, fail or pending; any error is an unreadable forge.
- R-MERGEGATE-22: The ci condition answers, first match: `unreadable` (detached HEAD, reader error), `stale` (CI head differs from HEAD), `no run for <sha>` (no job), `failed <job>[; …]`, `pending`, else pass.
- R-MERGEGATE-23: `GitHubCI` runs `gh pr view <branch> --json number,state,headRefOid,statusCheckRollup` without shell and without handling a token; a missing `gh`, a failing `gh`, a pull request not open and an undecodable output are errors.
- R-MERGEGATE-24: `GitHubCI` maps a check run or a status context to pass, fail or pending as the invariants say; an unknown value is fail.

CLI:

- R-MERGEGATE-41: `check gate [--epic <path>] [--wait <seconds>]` exits 0 with an empty stdout, 1 or 2 with one `<check>: <reason>[ <detail>]` line per failed condition, 5 on invalid use with one stderr line.
- R-MERGEGATE-42: `harnessCommand` carries a `CIReader`; nil uses `GitHubCI{}`.

Skills:

- R-MERGEGATE-81: In atw with `delivery.branch`, `boss-method` §Delivery runs `check gate --epic <epic> --wait 540` after Phase 7 bis, and maps exit 0, exit 2 and each exit 1 line as the skill block says.
- R-MERGEGATE-82: `stop-list.md` names the gate's lines under motives 3, 5 and 7.

## Acceptance Criteria

- AC-MERGEGATE-1 : Given la CI verte, un verdict `.harness-verdict.json` positif sur la tête, un contrôle des boundaries passé ou non lancé, et aucun ruling `touches-outside` d'origine `atw` au registre, When le Boss lance la porte, Then elle sort en succès et le Boss peut passer à la demande d'auto-merge
- AC-MERGEGATE-2 : Given une ou plusieurs conditions en échec, When la porte tourne, Then elle sort en échec avec une ligne par condition (CI, relecteur, boundaries, registre), toutes évaluées sans s'arrêter à la première, rien n'étant gardé d'une exécution à l'autre ; un échec l'emporte sur une CI en cours (code 1, avec la ligne `ci: pending`) ; la condition boundaries n'est évaluée que si l'épique porte une ligne `Mode :`, sinon elle est absente et ne bloque pas
- AC-MERGEGATE-3 : Given une CI verte ou un verdict obtenus sur un commit autre que la tête actuelle (correction ou rangement depuis, story rouverte après un verdict), When la porte tourne, Then la condition échoue (`ci: stale`, `reviewer: stale`) : une preuve périmée ne compte pas ; une tête poussée dont la CI n'est pas encore enregistrée échoue en `ci: no run for <sha>`
- AC-MERGEGATE-4 : Given un échec de CI ou de relecteur, When le Boss lit la ligne, Then seuls `ci: failed <job>` et `reviewer` ouvrent la boucle Fixman, avec une ligne `Mode :` à l'épique, dans le budget de fixman-budgets, puis il relance la porte sur la nouvelle tête après correction, rangement et push, et s'arrête sur le motif 7 budget épuisé ; `ci: stale` mène à `tidy push` puis à une relance ; la pause sur `ci: no run for` (et `ci: pending`) se fait dans un seul appel de la porte (`check gate --wait <secondes>`, relecture toutes les 30 s) ; un `ci: no run for` encore présent après un appel attendu s'arrête sur le motif 7 sans relance ; la sortie 2 est relancée au plus 3 fois, puis motif 7 ; `ci: unreadable` (forge illisible, pas de `gh`, pas de pull request) s'arrête sur le motif 7 sans Fixman ; sans ligne `Mode :`, il n'y a pas de boucle et il s'arrête sur le motif 7 avec les lignes d'échec. Réf : D8, D32, D33
- AC-MERGEGATE-5 : Given une épique portant une ligne `Mode :` et un échec du contrôle des boundaries, When le Boss lit la ligne, Then il s'arrête sur le motif 5 sans passer par Fixman ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas. Réf : D10
- AC-MERGEGATE-6 : Given un ruling `touches-outside` d'origine `atw` au registre, When la porte tourne, Then elle échoue en nommant la ligne, et le Boss s'arrête sur le motif 3, la ligne nommée dans le détail de l'arrêt : ce n'est pas une décision mais un arrêt ; un ruling de même coût d'origine `user` est l'arbitrage de cet arrêt et passe. Réf : D25, D27
- AC-MERGEGATE-7 : Given les cas limites, When ils sont rejoués, Then une CI encore en cours, tout le reste passant, sort en code 2 « en attente », distinct du code 1, le Boss attend et relance la porte sans ouvrir Fixman (Réf : D26) ; une ligne du registre au coût inconnu ou illisible fait échouer la porte, un registre absent la laisse passer ; un verdict ou une CI absents échouent, ils ne passent jamais par défaut ; la porte n'écrit rien, ne pousse rien et ne fusionne rien ; la porte n'est pas appelée sans livraison explicite (`deliver`) ; sous livraison sans pull request elle est appelée et s'arrête sur `ci: unreadable` (motif 7) jusqu'à ce que forge-auto-merge ouvre la pull request. Réf : D31

Edge cases to test:

- A running CI next to a failed reviewer verdict: exit 1, both lines.
- A head moved locally after the push (fixup, tidy): `ci: stale`; a head pushed with no run registered yet: `ci: no run for <sha>`.
- A red job and a running job on the same head: `ci: failed <job>`, exit 1.
- A cancelled or timed-out run: `failed`; a skipped or neutral one: pass.
- No `gh`, no pull request for the branch, a merged pull request: `ci: unreadable`, exit 1, never a pass.
- A story reopened after a verdict: `reviewer: stale`.
- An epic without a `Mode` line and a diff outside every boundary: no `boundaries:` line, exit 0 when the rest passes.
- No `decisions-and-questions.md`: registry passes; a line with an unknown cost: `registry: malformed line <l>`.
- An `atw` `touches-outside` line followed by a `user` line of the same key and file, whatever its cost: registry passes; a `user` line of another key or file, or no `user` line: `registry: touches-outside D<n> line <l>`.
- `--wait` with a CI turning green at the second evaluation: exit 0 after one sleep; with a CI still running: exit 2 after `1 + wait/30` evaluations; with a red reviewer: exit 1 at once, no sleep.
- Files, refs, index and `info/exclude` unchanged after a gate run.

## Dependencies

- Depends on: merge-review (`CheckVerdict`, `.harness-verdict.json`, Phase 7 bis), branch-tidy (`tidy run|push`, `delivery.branch`, fixup corrections), boundaries-gate and fixman-budgets of harness-mechanics (`CheckBoundaries`, the `Mode` rule, the fix loop), decision-register (`ReadRegister`, `references/decision-register.md`).
- Code waits for the lock held by permission-guard (D24): both change `go/cmd/rb-compound/harness.go` and package `internal/harness`.
- Blocks: forge-auto-merge (B12), which opens the pull request with `gh pr create` right after `tidy push` and before the gate (D31), requests the auto-merge after exit 0, and brings the GitLab `CIReader` (D29).
