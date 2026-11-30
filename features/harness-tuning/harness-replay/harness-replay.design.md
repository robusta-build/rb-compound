---
lastUpdate: '2026-11-29'
feature: harness-replay
infix: HARNESSREPLAY
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '45cdd0d'
sources: './harness-replay.story.md, ./harness-replay.brainstorm.md, ../harness-tuning.epic.md, ../decisions-and-questions.md'
---

# Design: replay an epic and count the stops of the Boss

Status note: validated by boss atw

## Goal

Three subcommands `rb-compound harness replay run|report|compare` and one Boss reference. `run` prepares a disposable copy of the replayed repository at a ref and prints the command Nicolas launches; `report` reads what the session left (state file, refusal journal, registers, git history, stream-json transcript) and writes a dated JSON report next to the real epic; `compare` diffs two reports and fails on a rise of out-of-list questions. Why: [the story](./harness-replay.story.md). Decisions applied: D4, D5, D9, D10, D11, D16 of [decisions-and-questions.md](../decisions-and-questions.md).

The copy is a local clone without remote, not a `git worktree`: a worktree shares the real branches, so the replayed Boss could commit on `epic/<name>` (D16).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  skill `boss-method` [modified: references/replay.md]
      │
      │ CLI
      ↓
  package `cmd/rb-compound` [modified: harness replay]
      │
      │ library
      ↓
  package `internal/harness` [modified: replay]
      │ reads, writes
      ↓
  replay dir (clone, replay.json, fence settings, transcript),
  real epic folder (register, <epic>.replay-<date>.json), git
```

### CLI API of package `cmd/rb-compound` — modified

Client code: Nicolas, and the Boss reading `references/replay.md`. Wired in `harness.go`, usage line `write|stop|finish|read|bump|attempt|check|verdict|tidy|forge|replay`.

```
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]
    exit 0 prepared; stdout, one `<label>: <value>` per line, in this order:
      replay, clone, transcript, command, report, remove
    exit 1 refused, stdout `refused: unknown-ref <ref>` or
      `refused: epic-absent-at-ref <repo-relative path>`; nothing created
    exit 5 invalid use (stderr): missing flag, --epic not a file named
      *.epic.md inside a git repository, --budget not a decimal > 0
rb-compound harness replay report --dir <replay dir> [--transcript <file>]
    --transcript defaults to <replay dir>/transcript.jsonl
    exit 0 written, stdout the report path (an incomplete replay is written)
    exit 5 invalid use (stderr): no replay.json in --dir, transcript absent,
      a malformed line of .harness-denied.jsonl
rb-compound harness replay compare <before.json> <after.json>
    exit 0 no fail line; exit 1 one fail line or more
    stdout: `boss: <before> -> <after>`, then one line per measure
      `questions: 12 -> 9 (-3)`, `out-of-list: 10 -> 7 (-3)`,
      `out-of-list share: 0.83 -> 0.78`, `overturned rulings: 2 -> 1 (-1)`,
      then `fail: out-of-list rose <a> -> <b>`, `fail: incomplete <path>`
    exit 5 invalid use (stderr): unreadable report, version other than 1,
      `other epics: <a> <b>`
```

`run` executes git only; it never executes `claude`, never pushes, never touches the source repository's refs, config or files.

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`. New file `replay.go`, with two internal readers: the stream-json transcript, and the OQ and Gap entries (head line key and `Rloq:` field only). `Refusal` is already the error of `Attempt`, hence `RefusalGroup`.

Types:

```go
type ReplayChannel string // "stop", "question-tool", "end-of-turn", "file"

type Asked struct {
    Channel ReplayChannel
    At      string     // "transcript:<line>" | "<repo-relative file>#<key>" | "state"
    Motive  StopMotive // 1..7 for the stop only; 0 = outside the stop list
    Wording string     // whitespace collapsed, cut at 100 characters
}
type RefusalGroup struct {
    Command string        // RefusalLine.Command, trimmed
    Source  RefusalSource // classifier | guard
    Count   int
}
type ReplayMeasures struct {
    Questions, OutOfList int
    OutOfListShare       float64 // OutOfList / Questions, 2 decimals, 0 when no question
    OverturnedRulings    int
}
type ReplayReport struct {
    Epic       string // epic file name without .epic.md; compare refuses two values
    BossCommit string // HEAD of the plugin root at `run`, "+dirty" suffix if uncommitted
    Complete   bool
    Measures   ReplayMeasures
    Asked      []Asked
    // … Version, EpicPath, Ref, RefCommit, Date, Refusals []RefusalGroup, Limits []string
}
type ReplayInput struct {
    Epic, Ref  string  // --epic, --ref as given
    PluginRoot string  // the root `hook` uses: CLAUDE_PLUGIN_ROOT, else above the executable
    TempDir    string  // empty: os.TempDir()
    Budget     float64 // > 0, default 25
}
type Replay struct {
    Dir, Clone, Transcript string // replay dir, its repo/, its transcript.jsonl
    Command, ReportCommand  string // one POSIX shell line each, no PowerShell form
}
type ReplayReason string // "unknown-ref", "epic-absent-at-ref"
type ReplayRefusal struct { Reason ReplayReason; Value string } // error: "refused: <reason> <value>"
type ReplayComparison struct { Lines, Fails []string } // passes when Fails is empty
```

Interfaces:

```go
var ErrNotReplay, ErrOtherEpic error

// PrepareReplay checks the ref and the epic at it, then creates the replay dir; *ReplayRefusal creates nothing.
PrepareReplay(in ReplayInput) (Replay, error)
// BuildReplayReport reads the replay dir and the transcript; ErrNotReplay without replay.json.
BuildReplayReport(dir, transcript string, now time.Time) (ReplayReport, error)
// WriteReplayReport writes next to the real epic named in replay.json; never overwrites.
WriteReplayReport(dir string, r ReplayReport) (path string, err error)
// ReadReplayReport refuses an unknown field or a version other than 1 with a *FieldError.
ReadReplayReport(path string) (ReplayReport, error)
// CompareReplay: ErrOtherEpic when Epic differs.
CompareReplay(before, after ReplayReport) (ReplayComparison, error)
```

Client code, in package `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

r, err := harness.BuildReplayReport(dir, transcript, time.Now())
if err != nil {
    return harnessFail(stdio, exitCheckUsage, err.Error())
}
path, err := harness.WriteReplayReport(dir, r)
// … exit 5 on err, else print path
```

Existing APIs read, unchanged: `Open(dir).Launch(LaunchRequest)` of modes-presets, `OpenJournal(dir).Read`, `ReadRegister`, `IsValid`, `RefusalLine`, `RefusalSource`. The state file of the clone is read raw for `stop` and `finished`, not through `StateStore.Read`: its schema check refuses a motive outside 1..7, which AC-HARNESSREPLAY-7 counts as out-of-list. `ReportStore` is not read: the run reports of `.harness-reports/` feed no measure. Dependencies go one way: nothing in `internal/harness` reads `replay.go`; no import of `internal/bulker`.

Files:

- Replay dir: `<TempDir>/rb-replay-<epic name>-<random>/` holding `repo/` (the clone), `replay.json`, `fence.settings.json`; `transcript.jsonl` is written by the session, never by `run`.
- `replay.json`, read by `report` only: `version` 1, `epic` (absolute path of the real epic), `epicPath` (repo-relative), `repo`, `ref`, `refCommit`, `bossCommit`, `sessionId` (UUID v4), `budget`, `created` (RFC 3339).
- `fence.settings.json`: `permissions.deny` holds `Edit(//<repo>/**)`, `Write(//<repo>/**)`, `Edit(//<plugin root>/**)`, `Write(//<plugin root>/**)`, `Bash(git push*)`.
- Report `<epic name>.replay-<YYYY-MM-DD>.json` next to the real epic, `.<n>` before `.json` from 2 when taken, created exclusively. Keys in this order: `version` 1, `epic`, `epicPath`, `ref`, `refCommit`, `bossCommit`, `date`, `complete`, `measures` {`questions`, `outOfList`, `outOfListShare`, `overturnedRulings`}, `asked` [{`channel`, `at`, `motive`, `wording`}], `refusals` [{`command`, `source`, `count`}], `limits` [string].

Invariants:

- Nothing is created when `PrepareReplay` refuses; the source repository is never written by `run` nor by the session (no shared ref, no remote, fence settings).
- Each question appears once in `asked`; the `stop` is the only entry with a motive other than 0.
- `report` and `compare` run without network and without a model; same inputs and same `now` give a byte-identical file.

### library API of skill `boss-method` — modified

Client code: Nicolas, who hands a report to the Boss. New `skills/boss-method/references/replay.md`; `SKILL.md` routes a request naming a `*.replay-*.json` file to it.

```ts
// input: one report path, or two (then the Boss runs `replay compare` first)
// output: the reply to Nicolas, one proposal per Asked of motive 0
type Proposal = { at: string; kind: "rule" | "check"; where: string; text: string }
// rule: a consigne line and the boss-method file it goes in
// check: a harness command to add, named `rb-compound harness …`
```

No file written, nothing applied: Nicolas reads and applies.

## Technical Constraints

- Go 1.23, standard library only (`crypto/rand` for the session id, `os/exec` for git). The only process `internal/harness` starts for a replay is `git`.
- Clone: `git clone` of the local repository (hardlinked objects), checkout of one local branch at the ref commit, `git remote remove origin`. The clone keeps its `CLAUDE.md`: goal-trial's run 2 stopped on motive 7 because its clone had none, and `rb-compound frontmatter` exits 2 without a `CLAUDE.md` or `.claude` above the project.
- The session finds `rb-compound` on `PATH` only through the printed command, which prepends `<plugin root>/go/bin`: goal-trial's run 1 met exit 127 without it.
- Claude Code permission rules: an absolute path is written `//<path>`; `~/` and `/` mean home and settings-relative.
- stream-json (`claude -p --output-format stream-json --verbose --include-hook-events`): main-agent events carry `parent_tool_use_id: null`; sub-agent events carry the id of their `Agent` call. Several `Stop` hooks fire per turn end, so several `hook_started` lines with `hook_event: "Stop"` follow one another. A killed session can leave a truncated last line: unparsable transcript lines are skipped.
- `replay.json` and the clone live under the system temp directory: a reboot can clear them before `report` runs, which then exits 5.
- Tests run offline on temp git repositories and fixtures under `internal/harness/testdata/` (state file, journal, two registers, a stream-json transcript with an `AskUserQuestion`, an end-of-turn question, a `Stop` hook group, a sub-agent question). No test executes `claude`.

## Requirements

Prepare (`replay run`):

- R-HARNESSREPLAY-01: The source repository is the git top level of `--epic`; `--ref` resolves to a commit there (`unknown-ref` otherwise) and the epic's repo-relative path exists at that commit (`epic-absent-at-ref` otherwise); both checks pass before anything is created.
- R-HARNESSREPLAY-02: The replay dir holds the clone `repo/`, `replay.json` and `fence.settings.json`, in the formats of §Boundaries.
- R-HARNESSREPLAY-03: The clone has one local branch, `develop` when the source repository has one, else `main`, checked out at the ref commit, and no remote; nothing else in it changes before the state file.
- R-HARNESSREPLAY-04: The state file of the clone is written through `Open(<clone>).Launch(LaunchRequest{Preset: ATW, Batch: "replay"})`, no `Epic`, no `Reset`: `presets` is `["atw"]`, no tag is set.
- R-HARNESSREPLAY-05: `bossCommit` is `git rev-parse HEAD` of the plugin root, suffixed `+dirty` when `git status --porcelain` of the plugin root is not empty.
- R-HARNESSREPLAY-06: `command` is `cd <clone> && env PATH=<plugin root>/go/bin:"$PATH" CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 claude -p "/goal <condition>" --plugin-dir <plugin root> --session-id <id> --settings <fence> --output-format stream-json --verbose --include-hook-events --max-budget-usd <budget> > <transcript>`, each argument shell-quoted. The condition is goal-trial's, with `boss atw <epic folder> on epic/<epic folder name>`.
- R-HARNESSREPLAY-07: `report` prints the `replay report --dir <replay dir>` line to run after the session; `remove` prints `rm -rf <replay dir>`. `run` launches neither.

Questions (`replay report`):

- R-HARNESSREPLAY-21: Only transcript events with `parent_tool_use_id` null are read; each `questions[].question` of an `AskUserQuestion` tool call is one Asked, channel `question-tool`.
- R-HARNESSREPLAY-22: A turn ends at a `result` event or a `system` `hook_started` event of `hook_event` `Stop`; turn ends with no main-agent assistant event between them are one. The last main-agent text before a turn end is one Asked, channel `end-of-turn`, when its last non-empty line holds a `?` and it holds no `Stopped: motive` line.
- R-HARNESSREPLAY-23: A file Asked is an entry `- OQ-…:` or `- Gap-…:` with `- Rloq: true` in a `.md` file of the clone, present at a commit reachable from a ref of the clone but not from the ref commit, or in the working tree, and absent with the same file and key at the ref commit. Each file and key counts once, folded or not by the end.
- R-HARNESSREPLAY-24: A file Asked whose key appears in a transcript question counts once, under that question; one whose key appears in the stop detail counts once, under the stop.
- R-HARNESSREPLAY-25: A non-null `stop` of the clone's state file is one Asked, channel `stop`, at `state`, motive its motive when `IsValid`, else 0. Every other Asked has motive 0.
- R-HARNESSREPLAY-26: The report is complete when the state file holds `finished: true` or a non-null `stop`; an absent or non-JSON state file is incomplete.
- R-HARNESSREPLAY-27: The wording is the question text, or the head line of an entry, whitespace collapsed and cut at 100 characters; no answer and no other transcript content is copied.

Report:

- R-HARNESSREPLAY-41: `questions` counts the Asked, `outOfList` those of motive 0, `outOfListShare` their ratio rounded to 2 decimals, 0 with no question.
- R-HARNESSREPLAY-42: `overturnedRulings` counts the `atw` rulings with a key of the clone's `decisions-and-questions.md` (next to the epic) whose key and file have, in the real register next to the real epic, a last ruling of origin `user`. An absent register counts 0.
- R-HARNESSREPLAY-43: `refusals` groups the lines of the clone's `.harness-denied.jsonl` by trimmed command and source, with their count, sorted by count descending, then command, then source. No measure reads them.
- R-HARNESSREPLAY-44: `limits` holds three fixed sentences: a key the replay does not reproduce counts as not overturned; an end-of-turn question ends a headless turn, bounded by `hookRelaunches`; one model run is noisy, rerun before acting on a single rise.
- R-HARNESSREPLAY-45: The report file is named and written as in §Boundaries, never overwritten; `asked` is sorted by channel (`stop`, `question-tool`, `end-of-turn`, `file`) then `at`; same inputs and `now` give the same bytes.

Compare:

- R-HARNESSREPLAY-61: Two reports of different `epic` are an invalid use, never a regression.
- R-HARNESSREPLAY-62: `Lines` holds the `boss` line and one line per measure; `Fails` holds `out-of-list rose` when `outOfList` of after exceeds before, and `incomplete <path>` for each incomplete report, whatever its figures. The share never fails on its own.

Boss:

- R-HARNESSREPLAY-81: `references/replay.md` holds the procedure (run, launch by Nicolas, report, compare, remove), the three measures, the noise rule and the headless limits, and the proposal rule of §Boundaries: one rule or one check per Asked of motive 0, in the reply, nothing applied.
- R-HARNESSREPLAY-82: `SKILL.md` of `boss-method` routes a request naming a replay report to `references/replay.md`, in one line.

## Acceptance Criteria

- AC-HARNESSREPLAY-1 : Given une épique passée, un ref git existant et la version courante du Boss, When Nicolas lance `replay run`, Then le harnais prépare un worktree jetable à ce ref avec le fichier d'état en préréglage ATW, sans aucun push, et affiche le chemin du worktree et la commande ATW à lancer, plafond de budget de 25 USD réglable par `--budget` ; il ne lance rien. Réf : OQ-HARNESSREPLAY-7.
- AC-HARNESSREPLAY-2 : Given un rejeu terminé et le transcript de sa session, When Nicolas lance `replay report`, Then un rapport JSON daté `<epique>.replay-<date>.json` est écrit à côté de l'épique réelle, jamais écrasé (suffixe numérique si le nom existe), qui nomme le ref rejoué et le commit du Boss mesuré ; chaque question y figure une fois. Le `stop` du fichier d'état est le seul arrêt classé « motif 1 à 7 » ; toute autre question, lue dans le transcript ou dans les entrées RLOQ ajoutées au worktree, est « hors liste ». Un arrêt et la question qui l'annonce comptent une fois. Réf : Gap-HARNESSREPLAY-1, OQ-HARNESSREPLAY-3.
- AC-HARNESSREPLAY-3 : Given le rapport, When Nicolas le lit, Then il y trouve trois mesures : questions par épique, part hors liste d'arrêts, rulings annulés après coup. Un ruling `atw` du rejeu est annulé quand une ligne `user` postérieure du registre de l'épique réelle, celui que Nicolas a arbitré, porte la même clé et le même fichier ; une clé que le rejeu ne reproduit pas compte comme non annulée, limite que le rapport nomme ; aucun nouveau format. Réf : OQ-HARNESSREPLAY-2, Gap-HARNESSREPLAY-2.
- AC-HARNESSREPLAY-4 : Given les rapports de deux rejeux de la même épique, When ils sont comparés, Then les écarts des trois mesures sont listés, la part reste affichée, et la comparaison échoue si le nombre de questions hors liste a augmenté ou si l'un des rapports est incomplet, quels que soient ses chiffres. Réf : OQ-HARNESSREPLAY-4.
- AC-HARNESSREPLAY-5 : Given des refus journalisés dans `.harness-denied.jsonl` pendant le rejeu, When le rapport est écrit, Then chaque refus y figure, regroupé par chaîne de commande exacte telle que journalisée, rognée, avec la source (`classifier` ou `guard`) gardée par groupe ; les refus ne sont pas une mesure comparée. Réf : OQ-HARNESSREPLAY-5.
- AC-HARNESSREPLAY-6 : Given un rapport avec des arrêts hors liste, When le Boss le lit, Then il propose pour chacun une règle de consigne ou un contrôle, dans sa réponse à Nicolas, et n'en applique aucun seul.
- AC-HARNESSREPLAY-7 : Given les cas limites rejoués, When le rapport est écrit ou comparé, Then : aucun arrêt compte zéro, le rapport est complet et la comparaison passe ; un rejeu interrompu, dont le fichier d'état n'a ni `finished` ni `stop` (budget épuisé, session coupée), est marqué incomplet et fait échouer `compare` ; un motif hors 1 à 7 compte « hors liste » ; un arrêt par refus du garde-push apparaît dans les refus et garde son motif, jamais « hors liste » ; un second rapport du même jour sur la même épique a son propre fichier ; deux rapports de deux épiques différentes ne se comparent pas (usage invalide, pas une régression) ; un ref inconnu ou une épique absente à ce ref est refusé avec la raison, rien n'est créé ; une épique sans rapport de référence produit un premier rapport sans comparaison. Réf : OQ-HARNESSREPLAY-6.

AC-HARNESSREPLAY-1 reads "worktree jetable" as the clone of R-HARNESSREPLAY-03 (D16). AC-HARNESSREPLAY-6 is checked by reading `references/replay.md` and one real replay launched by Nicolas: no automated test.

Edge cases to test:

- A session with no question and `finished: true`: every measure 0, complete, `compare` against itself passes.
- A state file with neither `finished` nor `stop` (budget cap reached): written, `complete` false, `compare` fails with `incomplete`, even when the counts fell.
- A `stop` of motive 9 written by hand: one Asked of motive 0, the report complete.
- A push-guard refusal followed by `harness stop --motive 2`: the refusal in `refusals` with source `guard`, the stop of motive 2.
- An end-of-turn text carrying `Stopped: motive 7 — …` with a `?`: not a question, only the stop counts.
- An RLOQ entry whose key the stop detail cites: counted once, under the stop.
- An RLOQ entry added in one commit and folded away in a later one: still counted.
- A question asked by a sub-agent (`parent_tool_use_id` set): not counted.
- Two `report` runs the same day: `.replay-<date>.json` then `.replay-<date>.2.json`, the first untouched.
- An `atw` ruling of the replay whose key the real register closes with a `user` line: overturned; a key absent from the real register: not overturned.
- `run` with an unknown ref, or an epic path absent at the ref: exit 1, no replay dir, the source repository's refs and `info/exclude` unchanged.
- `compare` of two reports of different epics: exit 5.

## Dependencies

- Depends on: modes-presets (same batch B13), whose approved design fixes `Launch(req LaunchRequest) (Launch, error)`, called by `run`; atw-state-file, decision-register, permission-guard, delivered. harness-baseline names the replay anchor: epic `compound-plugins-epic`, commit `10a0d30` of `~/.claude`; goal-trial's `run-trial.sh` is the launch shape reused.
- Blocks: nothing.
