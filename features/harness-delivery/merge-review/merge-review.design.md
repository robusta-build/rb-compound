---
lastUpdate: '2026-11-29'
feature: merge-review
infix: MERGEREVIEW
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '4b775ae'
sources: '[story](./merge-review.story.md), [brainstorm](./merge-review.brainstorm.md), [epic](../harness-delivery.epic.md), [decisions](../decisions-and-questions.md), [run-report design](../../harness-mechanics/run-report/run-report.design.md), [boundaries-gate design](../../harness-mechanics/boundaries-gate/boundaries-gate.design.md)'
---
# Design: independent review of an epic before the merge gate

Status note: validated by boss atw

## Goal

`internal/harness` gains two checks and one writer: `CheckReport` (stage 1, no model: run reports against the committed diff, AC citations, boundaries when the epic carries a `Mode :` line), `WriteVerdict` and `CheckVerdict` (the verdict file `.harness-verdict.json`, stamped with the head sha). `rb-compound harness` exposes them as `check report`, `verdict write` and `check verdict`. A new thin agent `rb-compound:reviewman` runs stage 2 on the `high` tier and hands its two judgements to `verdict write`. `boss-method` gains the review step of the delivery, atw only. Why: [story](./merge-review.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  skill `boss-method` [modified]
      │                     │
      │ CLI                 │ Agent tool
      │                     ↓
      │               agent `reviewman` [new] ──→ skill `reviewman-method` [new]
      │                     │
      ↓                     ↓ CLI (`verdict write` only)
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: review.go, verdict.go]
      │
      ├──→ .harness-reports/ (read), .harness-verdict.json (file, git-excluded)
      ├──→ features/<epic>/**/*.story.md, the epic (read)
      └──→ git (process)
```

`CheckBoundaries`, `ReportStore`, `RunReport` and the state file are unchanged. `merge-gate` (B11) is the next client of `CheckVerdict`.

### CLI API of package `cmd/rb-compound` (`rb-compound harness`) — modified

Client code: skill `boss-method` (`check report`, `check verdict`), agent `reviewman` (`verdict write`). Same entries of `go/bin`, same `allowed-tools` pattern `harness *`.

```
rb-compound harness check report [--epic <path>]
    exit 0  pass, stdout empty
    exit 1  one line per failed fact (format below)
    exit 5  invalid use, one stderr line: unknown flag, not a repository,
            epic of the branch absent or ambiguous, not an epic, no base

rb-compound harness verdict write          stdin: the two judgements (JSON)
    exit 0  written; stdout: the head sha stamped
    exit 1  invalid shape or use; stderr one line `verdict.<field>: <rule>`
    exit 2  not in a git repository, or no commit on HEAD
    exit 4  write failure

rb-compound harness check verdict
    exit 0  both judgements pass on the current head, stdout empty
    exit 1  line 1: missing | stale | fail, then the detail lines
    exit 5  invalid use: an argument, not a repository
```

`--epic` defaults to the epic of the branch `epic/<name>`, as `check boundaries`; the Boss always passes it. The base is the merge-base of HEAD with `develop`, else `main`: no `--base` flag, the author never shrinks what is reviewed (D9). Files committed before run reports existed, or edited by hand on the branch, fail as `Unreported`: `epic/harness` fails stage 1 and is merged by the human. `verdict` and `check verdict` take no epic: the head sha identifies what was reviewed.

`check report` lines, in this order, sorted inside each group:

```
empty review: no committed change since <base short sha>     (alone: nothing else runs)
report <agent id>: missing
report <agent id>: invalid <field>: <rule>
report <agent id>: <file> changed by no commit of the branch
diff: <file> in no report
story <story path>: no infix
story <story path>: no AC
AC <AC id> (<story path>): cited by no test and no report
boundaries: <line of check boundaries, as printed>
```

`check verdict` detail lines:

```
missing                               (no file)
missing
invalid: <field>: <rule>              (unreadable or out of shape: same as no verdict)
stale
reviewed <sha>, head <sha>
fail
conformity: [<story path> ][<AC id>: ]<what> (<evidence>)
quality: [<story path> ][<AC id>: ]<what> (<evidence>)
```

Precedence: missing, then stale, then fail. A stale verdict that also fails reads `stale`: a new head needs a new review anyway.

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`; `CheckVerdict` also for `merge-gate` (B11).

Types:

```go
type ReviewReason string // EmptyReview, ReportMissing, ReportInvalid, ReportedUnchanged, Unreported, StoryNoInfix, StoryNoAC, ACNotCited, BoundariesFailed
type ReviewFailure struct {
    Subject string       // agent id, file, story path, AC id, or "" for EmptyReview
    Reason  ReviewReason
    Value   string       // file, field rule, story path or boundaries line, per reason
}
type ReviewInput struct { Dir, Epic string } // Epic empty: the epic of the branch

const VerdictFile = ".harness-verdict.json"
type VerdictResult string // VerdictPass "pass", VerdictFail "fail"
type VerdictGap struct { What, Evidence, Story, AC string } // Story and AC optional
type Judgement struct { Result VerdictResult; Gaps []VerdictGap }
type Verdict struct {
    Version    int    // 1
    Head       string // full sha of HEAD, stamped by WriteVerdict
    Written    string // RFC 3339, stamped by WriteVerdict
    Conformity Judgement
    Quality    Judgement
}
type VerdictState string // VerdictMissing "missing", VerdictStale "stale", VerdictFailed "fail", VerdictPassed "pass"
type VerdictCheck struct {
    State   VerdictState
    Verdict *Verdict // nil when missing
    Head    string   // current HEAD
    Invalid string   // the field error when the file is out of shape
}
```

Functions:

```go
// CheckReport runs stage 1; empty means pass. Errors: ErrNotRepository, ErrNoEpic, ErrSeveralEpics, ErrNotEpic, ErrNoBase.
CheckReport(in ReviewInput) ([]ReviewFailure, error)
(ReviewFailure) Line() string

// WriteVerdict validates the judgements read from input, stamps HEAD and now, writes the file atomically.
// Errors: *FieldError (shape), ErrNotRepository, an I/O error.
WriteVerdict(dir string, input io.Reader, now time.Time) (Verdict, error)

// CheckVerdict reads the file and compares its head with HEAD; it never writes.
CheckVerdict(dir string) (VerdictCheck, error)
(VerdictCheck) Lines() []string // empty for VerdictPassed
```

Client code, in `cmd/rb-compound/harness.go`:

```go
failures, err := harness.CheckReport(harness.ReviewInput{Dir: dir, Epic: f["--epic"]})
if err != nil {
    return harnessFail(stdio, exitCheckUsage, err.Error())
}
for _, failure := range failures {
    fmt.Fprintln(stdio.Out, failure.Line())
}
```

Rules of `CheckReport`:

- Base: `mergeBase(top, "")`. Net diff: `git diff --name-only --no-renames <base> HEAD`, committed changes only; untracked and staged files are not read. Empty net diff: `EmptyReview` alone.
- Current reports: `.harness-reports/<id>.json` for each run record `.harness-reports/.runs/<id>.json`. Archived `<id>.<n>.json` are never read. A record with no report file, or with the stub `missing`, is `ReportMissing`; a report `decodeReport` refuses is `ReportInvalid`.
- Paths of `files` are normalized: `\` to `/`, `./` dropped, an absolute path inside the worktree made relative. A path outside the worktree is `ReportedUnchanged`.
- `ReportedUnchanged`: a reported file touched by no commit of `<base>..HEAD` (`git log --name-only --no-renames`). A file changed then reverted inside the branch was touched: it passes.
- `Unreported`: a file of the net diff listed by no current report, outside the exemption list: `go/bin/`, `.harness-state.json*`, `.harness-reports/`, `.harness-verdict.json`, and `decisions-and-questions.md` in the epic's own folder (D6). The same file name in another epic's folder is not exempt.
- Stories: every `*.story.md` under the epic's folder, `__done` excluded. Infix from the `infix` key of the frontmatter, else `StoryNoInfix`. AC ids: the distinct matches of `AC-<infix>-<n>` in the story text; none is `StoryNoAC`, no AC is invented.
- Citation: `AC-<infix>-<n>` not followed by a digit, searched in the test files of the net diff read at HEAD (`git grep`), then in the raw text of the current reports. Test file: a path with a segment `test`, `tests`, `__tests__`, `spec` or `testdata`, or a base name matching `*_test.*`, `*.test.*`, `*.spec.*`, `test_*`, `*Test.*`, `*Tests.*`, `*IT.*`.
- Boundaries: run only when a block of `ReadEpicBoundaries` carries a `Mode` line. Then `CheckBoundaries(BoundariesInput{Dir, Epic, Base: ""})`; each failure becomes `BoundariesFailed` with `Value` its `Line()`; its error is returned as is. No `Mode` line: no call, no line.
- No model, no network, no write. Same worktree, same output.

Rules of the verdict:

- Input of `WriteVerdict`: `{"conformity": Judgement, "quality": Judgement}`, JSON keys `result`, `gaps`, `what`, `evidence`, `story`, `ac`. Unknown fields refused, `head`, `written` and `version` included: the reviewer cannot write a sha.
- Shape: both judgements present; `result` is `pass` or `fail`; `fail` has at least one gap, `pass` has none; each gap has a non-blank `what` and `evidence`. Any breach is a `*FieldError` naming `verdict.<judgement>.<field>`, nothing written.
- File: `{version, head, written, conformity, quality}`, written through `writeAtomic`; the first write adds `/.harness-verdict.json` to `info/exclude` of the common git directory (`excludeFromGit`). Never committed (D4).
- `CheckVerdict`: absent file is `VerdictMissing`; a file `WriteVerdict` would refuse is `VerdictMissing` with `Invalid` set; `Head` differs from `git rev-parse HEAD` is `VerdictStale`, even with an identical tree; a `fail` judgement is `VerdictFailed`; otherwise `VerdictPassed`.

### agent `rb-compound:reviewman` and skill `reviewman-method` — new

Client code: skill `boss-method`, Agent tool, `subagent_type: rb-compound:reviewman`. Thin agent, method in a skill, name per the agent convention (OQ-HARNESS-14).

`agents/reviewman.md` frontmatter: `skills: [rb-compound:reviewman-method]`, `model: opus`, `effort: high` (the `high` tier, read from the frontmatter until `compound.yaml` ships, D3), `tools: Read, Write, Glob, Grep, Bash, Skill`. `skills/reviewman-method/SKILL.md` names no model id; its `allowed-tools` holds the `harness verdict write` entry of `go/bin`.

```
prompt (from the Boss, nothing else):
  Mode: atw
  <epic path>

reads:      the stories of the epic and their AC;
            git diff <merge-base develop, else main>..HEAD, minus the epic's decisions-and-questions.md;
            the output of the test commands it runs itself, taken from the
              `commands` of the reports and the project's CLAUDE.md;
            the `files` and `commands` of the current run reports, as an index only
never reads: commit messages, decisions-and-questions.md, .harness-state.json,
            `status` and `ruled` of the reports, a previous verdict
writes:     the two judgements through `rb-compound harness verdict write` (stdin),
            its own run report (`files: []`); nothing in the repository
ends with:  the status block of every Compound sub-agent;
            DONE when `verdict write` exited 0, BLOCKED otherwise
```

A story that touches only documentation is reviewed like the others.

### library API of skill `boss-method` — modified

Client code: agent `rb-compound:boss`. New step of the delivery, atw only, once every story of the epic is SUBMITTED and committed, before Phase 8 and, from B11 on, before the merge gate.

1. `harness check report --epic <epic path>`. Exit 0: step 2. Exit 1: the `boundaries:` lines stop the run on motive 5, as Phase 6 step 4, `harness stop --motive 5 --detail "<the boundaries: lines>"`, and never enter the fix loop (D10); any other line is a review failure (below), one fix entry per line. Both kinds printed: motive 5, no fix entry. Exit 5: Boss's own call to fix.
2. Launch `rb-compound:reviewman` with the two-line prompt above. Its relaunches follow the bound of `references/atw.md`.
3. `harness check verdict`. Exit 0: the delivery goes on. `missing`: relaunch reviewman (step 2). `stale`: back to step 1. `fail`: a review failure, one fix entry per gap line.

A review failure follows the rule of red tests after the Phase 6 retries (D8, D40 of harness-mechanics):

- Epic carrying a `Mode :` line: the fix loop of `fixman-method` `references/fix-loop.md`; each correction makes a new head, so back to step 1, a full review. The budget exhausted is the loop's nicolas rung: motive 7, the only stop.
- Epic without one: the fix loop is off, the run stops on motive 7 with the failure lines.

`references/stop-list.md` gains the case in its motive 7 coverage line: in an epic without a `Mode :` line, a failed `check report` or a `fail` verdict; with one, the same failure once its fix budget is exhausted. `fixman-method` `references/fix-loop.md` gains the entry rule: a line of a failed `check report` other than `boundaries:`, and a gap line of a `fail` verdict, are bugs of the loop.

The Boss never runs `verdict write`, never edits or deletes `.harness-verdict.json`. `agents/boss.md` gains `rb-compound:reviewman` in its `Agent(...)` tools; the "nine agents" of `boss-method` become ten.

## Technical Constraints

- Go 1.23, standard library and the `git` executable only, as the rest of `internal/harness`. Paths compared with `/` on every platform.
- Any change under `go/` ships with `go/bin` rebuilt and `fingerprint.txt` rewritten by `go run ./cmd/build build`, in the same commit; `go run ./cmd/build check` must exit 0.
- `verdict write` reads the whole stdin before touching git; a reviewer writing through a Bash heredoc or PowerShell here-string is the expected caller.
- The reviewer's independence holds by its method and its prompt, not by a technical wall: it has `Read` and `Bash` on the worktree. The Boss could run `verdict write` itself; only its method forbids it.
- The hook of `run-report` covers reviewman with no change: it matches the `rb-compound:` prefix of the agent type.

## Requirements

Stage 1, `check report`:

- R-MERGEREVIEW-01: `CheckReport` compares the current run reports with the committed net diff of the merge-base with `develop`, else `main`, and prints one line per failed fact; no model call, no write.
- R-MERGEREVIEW-02: Current reports are those of the run records; archived reports are ignored; a run with no report or with a `missing` stub fails as `report <id>: missing`.
- R-MERGEREVIEW-03: A reported file touched by no commit of the branch fails; a file reported then reverted inside the branch passes.
- R-MERGEREVIEW-04: A file of the net diff listed by no current report fails, outside the exemption list: `go/bin/`, the harness's own files, the epic's `decisions-and-questions.md`.
- R-MERGEREVIEW-05: Each `AC-<infix>-<n>` of each story of the epic must appear in a test file of the net diff or in a current report; a story with no infix or no AC fails by name.
- R-MERGEREVIEW-06: When the epic carries a `Mode :` line, `CheckBoundaries` runs and each of its lines is printed after `boundaries: `; without one, it does not run.
- R-MERGEREVIEW-07: An empty net diff prints the single line `empty review` and exits 1.

Verdict:

- R-MERGEREVIEW-21: `verdict write` reads the two judgements on stdin, refuses an invalid shape or any extra field, stamps the HEAD sha and the time, and writes `.harness-verdict.json` atomically, git-excluded.
- R-MERGEREVIEW-22: `check verdict` exits 0 only when both judgements pass on the current HEAD; otherwise its first stdout line is `missing`, `stale` or `fail`, with that precedence, and an invalid file reads `missing`.
- R-MERGEREVIEW-23: `CheckVerdict` is a library function that writes nothing, for `check verdict` and the merge gate.

Reviewer:

- R-MERGEREVIEW-41: `agents/reviewman.md` is a thin agent bound to the `high` tier through its `model:` frontmatter, its method in `skills/reviewman-method`, with no model id in the method.
- R-MERGEREVIEW-42: The reviewer's prompt holds the mode line and the epic path only; its method lists the allowed inputs (stories, diff, tests it runs, reports as an index) and the forbidden ones (commit messages, the decisions log, the state file, rulings and statuses of the reports).
- R-MERGEREVIEW-43: The reviewer hands two judgements, conformity and quality, only through `verdict write`, and reviews a documentation-only story like any other.

Boss:

- R-MERGEREVIEW-61: In atw, once every story of the epic is SUBMITTED, the Boss runs `check report`, then reviewman, then `check verdict`, and routes each outcome as §library API of skill `boss-method` says.
- R-MERGEREVIEW-62: The Boss never writes, edits or deletes the verdict; every new head after a verdict restarts the sequence at `check report`.
- R-MERGEREVIEW-63: `agents/boss.md` and `boss-method` list `rb-compound:reviewman` among the agents the Boss launches.
- R-MERGEREVIEW-64: A failed `check report` (outside `boundaries:` lines) or a `fail` verdict enters the fix loop when the epic carries a `Mode :` line, and stops on motive 7 only once the fix budget is exhausted; without one, it stops the run on motive 7 with the failure lines; the stop list's motive 7 line names both cases, and `fix-loop.md` names them as bugs of the loop.
- R-MERGEREVIEW-65: The `boundaries:` lines of a failed `check report` never enter the fix loop: they stop the run on motive 5, as Phase 6 step 4, even when other lines are printed.

## Acceptance Criteria

- AC-MERGEREVIEW-1 : Given une épique dont le travail est terminé, When la revue se lance, Then le relecteur ne reçoit que les stories, le diff et les résultats de tests, et aucun récit de l'auteur ; le rapport factuel n'est donné que comme index.
- AC-MERGEREVIEW-2 : Given un rapport qui déclare un fichier modifié absent du diff, ou un fichier du diff absent des rapports hors liste de dispense, When l'étage mécanique tourne, Then il échoue et nomme chaque écart, sans appel à l'agent du palier `high`.
- AC-MERGEREVIEW-3 : Given une story dont un critère d'acceptance n'est cité dans aucun test ni aucun rapport, When l'étage mécanique tourne, Then il échoue en nommant le critère, sans appel de modèle.
- AC-MERGEREVIEW-4 : Given une épique portant une ligne `Mode :` et un diff qui touche un module non déclaré, When l'étage mécanique tourne, Then il échoue par `rb-compound harness check boundaries`, sans que le relecteur en juge, et l'échec se lit comme un échec de boundaries, y compris sans `roadmap.yaml` ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas.
- AC-MERGEREVIEW-5 : Given l'étage mécanique passé, When l'étage adversarial tourne, Then il lit toute la branche en contexte neuf, par un agent lié au palier `high` et sans modèle écrit en dur, et rend deux verdicts distincts, conformité et qualité.
- AC-MERGEREVIEW-6 : Given un verdict absent, périmé ou en échec, When le Boss lit `check verdict`, Then la première ligne dit lequel des trois ; absent ou périmé relance la revue, en échec (`check report` en échec, ou verdict `fail`) dépend de l'épique, hors lignes `boundaries:` : sans ligne `Mode :`, il n'y a pas de boucle de correctifs et le Boss s'arrête sur le motif 7 ; avec une ligne `Mode :`, les écarts entrent dans la boucle Fixman de `fixman-budgets`, et le Boss ne s'arrête sur le motif 7 que si le budget est épuisé ; les lignes `boundaries:` d'un `check report` en échec n'entrent jamais dans la boucle de correctifs et arrêtent le Boss sur le motif 5 (AC-MERGEREVIEW-4) ; dans tous les cas, le Boss ne contourne ni n'efface le verdict. Réf : D8, D10
- AC-MERGEREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un rapport absent échoue l'étage 1 ; une épique sans diff est refusée comme revue vide ; un fichier rapporté puis annulé par un correctif n'est pas un écart ; une story sans AC est nommée comme écart de l'étage 1, sans AC inventé ; un correctif ou un nouveau head après verdict impose une nouvelle revue complète ; un verdict `pass` sur une épique modifiée depuis est refusé comme périmé ; un verdict invalide vaut absence de verdict.

Edge cases to test:

- A file changed by one commit and reverted by a later one, still listed in a report: no line.
- A run record whose report is the `missing` stub: `report <id>: missing`.
- `AC-X-1` absent while `AC-X-10` is cited: `AC-X-1` is named.
- A story whose AC is cited only in a run report (documentation story): passes.
- `decisions-and-questions.md` of another epic's folder in the diff with no report: named.
- Epic with a `Mode :` line and no `roadmap.yaml`: `boundaries: roadmap.yaml missing`.
- Epic with no `Mode :` line, diff touching an undeclared module: no `boundaries:` line.
- A `pass` verdict, then a rebase giving a new head with the same tree: `stale`.
- A `fail` judgement with no gap, a `pass` with a gap, or one judgement only: refused by `verdict write`, read `missing` by `check verdict` when found on disk.
- Input carrying a `head` field: refused.
- Epic without a `Mode :` line and a `fail` verdict: the run stops on motive 7, no fix loop.
- Epic with a `Mode :` line and a `fail` verdict: a fix entry per gap, motive 7 only when `harness attempt` refuses `budget-exhausted`.
- Epic with a `Mode :` line, `check report` printing a `boundaries:` line and an `Unreported` line: motive 5, no fix entry.

## Dependencies

- Depends on: `run-report` (B8, report store and run records), `boundaries-gate` (B8, `CheckBoundaries`, `ReadEpicBoundaries`), `fixman-budgets` (fix loop), `atw-state-file` (`excludeFromGit`, `writeAtomic`).
- Blocks: `merge-gate` (B11), which reads `CheckVerdict`.

