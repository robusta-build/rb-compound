---
lastUpdate: '2026-11-28'
feature: harness-baseline
infix: BASELINE
status: IMPLEMENTED
statusDate: '2026-11-28'
sources: '[story](./harness-baseline.story.md), [brainstorm](./harness-baseline.brainstorm.md), [epic](../harness.epic.md), [decision log](../decisions-and-questions.md)'
---
# Design: baseline of the Boss's questions

Status note: validated by boss atw

## Goal

A throwaway Go script in the story folder extracts the questions that reached Nicolas during the Boss runs of the action-audit journal, retains one replayable epic, and counts what the agent classified. Two runs: `extract` snapshots the transcripts into a JSON file, `report` reads that snapshot and the agent's judgement file and writes the report. Why: [story](./harness-baseline.story.md).

## Boundaries

No app, module or package of the plugin is touched: no API of `rb-compound` is created or modified, and nothing outside `features/harness/harness-baseline/` changes. The only contracts are local to the story folder, between the script, the agent that judges, and Nicolas who reads: the CLI of the script and its three files. No figure: one block.

Files of the story folder:

- `baseline.go`, `baseline_test.go`, `testdata/` — the script, its tests, one fixture per edge case.
- `harness-baseline.questions.json` — snapshot written by `extract`, never committed.
- `harness-baseline.judgement.json` — written by the agent, read by both commands.
- `harness-baseline.report.md` — written by `report`.
- `.gitignore` — one line, `harness-baseline.questions.json`.

### CLI API of the throwaway script `baseline.go` — new, outside every module

Client code: the agent running the measure, then Nicolas, from the story folder.

- `go run baseline.go extract [--claude-dir <dir>]` — reads `<dir>/action-audit/*.jsonl` and `<dir>/projects/`, `<dir>` defaulting to `$HOME/.claude`; reads git in the repository of each Boss run; reads the `attribution` of the judgement file when it exists. Writes `harness-baseline.questions.json`.
  - stdout: one line per candidate epic, `<epic> <count> <replayable|not replayable> [lower bound]`, then the unattributed runs and the number of unreadable transcript lines per file.
  - exit 0: snapshot written. Exit 1: journal unreadable, or no Boss run found. Exit 2: usage.
- `go run baseline.go report` — reads the snapshot and the judgement file only, never `~/.claude`. Writes `harness-baseline.report.md`.
  - exit 0: report written. Exit 1, nothing written, the reason on stderr: a question of the retained epic has no judgement or an invalid one (ids listed); the retained epic cannot be settled yet (names the candidate to judge next, R-BASELINE-22); no candidate is replayable. Exit 2: usage.

Types of the two JSON files:

```ts
type Channel = "end-of-turn" | "question-tool" | "file" | "relay"
type Mode = "atw" | "other"

type Question = {
  id: string;        // transcript record uuid, "#<n>" suffix for the n-th question of one tool call
  epic: string;
  channel: Channel;
  via: Channel;      // relay only: "question-tool" or "end-of-turn", the medium Nicolas saw
  mode: Mode;
  // … at, story, answered, wording (100 characters at most, never the answer), session
}

type Candidate = {
  epic: string;
  detected: number;
  replay: { repo: string; branch: string; commit: string } | null;  // null: not replayable
  purgedRuns: number;  // > 0: the count is a lower bound
  // … lastCall
}

type Snapshot = { candidates: Candidate[]; questions: Question[] /* … unattributed, unreadable */ }

type Cause = "rloq-in-atw" | "fixable-bug" | "brainstorm-reintegration" | "other"

type Judgement = {
  id: string;
  kept: boolean;       // false: a detected candidate that is not a question to Nicolas
  stop: number | null; // 1 to 7, the epic's stop reasons in order; null: decision to arbitrate
  reason: string;      // one sentence; names the second stop reason when two apply
  cause: Cause;
  // … story, filled when the snapshot leaves it empty
}

type JudgementFile = {
  attribution: { session: string; agentId: string; epic: string }[];  // wins over the journal target
  judgements: Judgement[];
  conclusion: string;  // AC-BASELINE-5, copied verbatim into the report
}
```

Rules on these files:

- `report` reads the stop reasons' labels from the epic's list (« Décisions structurantes », first entry), in that order; `stop-list` does not exist yet.
- The report is written in French, like the story; class and cause labels are those of AC-BASELINE-3. JSON values stay English.
- Report order: candidates (AC-BASELINE-1), retained epic with its replay anchor (AC-BASELINE-6), one bullet per question (AC-BASELINE-2, no table), totals (AC-BASELINE-4), lower-bound note, conclusion (AC-BASELINE-5).
- Privacy (decided 2026-11-28, boss atw): the report quotes wordings from Nicolas's other projects, cut at 100 characters, never an answer. The snapshot, which quotes every detected question, stays out of git. The story's commits stay local until Nicolas has reread the report, before any push.

## Technical Constraints

- Go 1.23, the toolchain of `go/go.mod`, standard library only: JSON, not YAML, for the two files, so the script needs no YAML dependency.
- No `go.mod` in the story folder: a build manifest would make the folder a module for `boss roadmap`. Run with `go run baseline.go`, test with `go test baseline.go baseline_test.go`; both work outside a module with the standard library only.
- The transcript format of Claude Code is undocumented. Records read: `type`, `uuid`, `timestamp`, `cwd`, `gitBranch`, `message.content` blocks (`text`, `tool_use`, `tool_result`). A line that fails to parse is counted and skipped, never fatal.
- Layout read: `projects/<project-slug>/<session>.jsonl` for the calling session, `projects/<project-slug>/<session>/subagents/agent-<agentId>.jsonl` for the Boss run and the sub-agents it launches. The journal covers 2026-11 only today; candidates are the epics it holds.
- git commands are read-only (`rev-parse`, `rev-list`, `cat-file`, `show-ref`), run with `-C <repo>`.

## Requirements

Extraction:

- R-BASELINE-01: `extract` reads every journal line `kind: call`, `agent: boss`, of every month file and every project, and pairs each Boss run (`session`, `agentId`) with its transcripts.
- R-BASELINE-02: The epic of a run is the `attribution` entry when one exists, else the journal `target` normalized: `epic/` prefix stripped, a `features/<folder>/…` path reduced to `<folder>`. A run with no epic is listed as unattributed with its detected count, outside every candidate.
- R-BASELINE-03: A question is counted only where Nicolas sees it: each question of an `AskUserQuestion` call; the last assistant text of a turn that ends with no `AskUserQuestion` call, when its last non-empty line holds a `?`; each OQ or Gap entry written with `Rloq: true` and an empty `Resolution:` by the Boss run or a sub-agent it launched. A Boss handback or a sub-agent's return text is never counted.
- R-BASELINE-04: The window of an epic in the calling session runs from the Boss call's `tool_use` to the next Boss call for another epic, or the end of the session. A Boss run as main agent is its own window.
- R-BASELINE-05: Channel: `question-tool`, `end-of-turn`, `file`, or `relay` when the Boss ran as a sub-agent and the calling session showed the question; `via` keeps the medium of a relay, so the conclusion can still say what a `Stop` hook sees.
- R-BASELINE-06: Deduplication: a file entry whose key appears in a later question of the same epic counts once, under that later channel; a question asked again after an answer counts again; each question of one `AskUserQuestion` call counts once, since Nicolas answers each.
- R-BASELINE-07: Mode is `atw` when the launch prompt of the Boss run holds `atw` or `pmf` as a word, PMF implying ATW (epic decision of 2026-11-28); `other` otherwise.
- R-BASELINE-08: A question is answered when a user message, or the tool result of its `AskUserQuestion` call, follows it in the same session; a file entry is answered when a later transcript of the epic writes its `Resolution:`. Otherwise it is marked unanswered and still counted.
- R-BASELINE-09: A journal Boss run whose transcript file is missing adds one to `purgedRuns` of its candidate; the report writes that candidate's counts as lower bounds.
- R-BASELINE-10: The story of a question is the target of the latest journal `call` of the same session naming a story folder before the question; empty otherwise, then filled by the agent in the judgement file.
- R-BASELINE-11: The wording is the question text, whitespace collapsed, cut at 100 characters. No answer and no other transcript content is copied.

Retention and replay:

- R-BASELINE-21: Replay anchor of a candidate: repo is the git top level of the `cwd` of its first Boss record, branch its `gitBranch`, commit the last commit of that branch at or before the first Boss call, read on the local branch, else on `origin/<branch>`. Neither exists: not replayable.
- R-BASELINE-22: The retained epic is the replayable candidate with the most questions, the most recent last Boss call breaking a tie. A fully judged candidate counts its kept questions, any other its detected ones, an upper bound. Retention is settled once the leader is fully judged and its count stays first; otherwise `report` names the next candidate to judge.
- R-BASELINE-23: The report names every other candidate with its count and why it was set aside: fewer questions, or not replayable.

Classification and report:

- R-BASELINE-41: Every kept question of the retained epic carries one judgement: `stop` 1 to 7 with a non-empty `reason`, or `null`, and one `cause`. `report` checks the ranges and the presence, never the judgement itself.
- R-BASELINE-42: The report lists each question of the retained epic by date then id: date, story, channel (with `via`), mode, answered, wording, class, cause, reason.
- R-BASELINE-43: Totals: per channel, per class, share of « décision à trancher » among kept questions, per cause; each given for all modes, ATW and other.
- R-BASELINE-44: Same inputs give byte-identical files, for `extract` and `report` alike: sorted output, no run timestamp, no map order.

Scope:

- R-BASELINE-61: The script reads `~/.claude` and git and writes only in the story folder; no network, no model call.
- R-BASELINE-62: No file outside `features/harness/harness-baseline/` changes.

## Acceptance Criteria

- AC-BASELINE-1 : Given les sessions du Boss sur les épiques récentes, When la mesure est lancée, Then le rapport donne pour chaque épique candidate le nombre de questions posées à Nicolas, et retient celle qui en compte le plus parmi celles dont le commit de départ existe encore dans git ; à égalité, la plus récente. Les épiques écartées sont nommées avec leur nombre.
- AC-BASELINE-2 : Given l'épique retenue, When Nicolas lit le rapport, Then chaque question est listée avec sa date, sa story, son canal et son libellé abrégé, et le total par canal est donné.
- AC-BASELINE-3 : Given une question, When elle est classée, Then elle porte soit le numéro d'un motif d'arrêt (1 à 7) avec une phrase de raison, soit « décision à trancher », et dans les deux cas une cause parmi RLOQ en ATW, bug corrigeable, réintégration d'un brainstorm, autre. Une question qui relève de deux motifs porte le plus petit numéro et nomme l'autre dans la phrase.
- AC-BASELINE-4 : Given le classement, When Nicolas lit les totaux, Then il voit le nombre de questions par classe, la part hors liste d'arrêts, et le nombre par cause, avec et sans les questions posées hors ATW : la mesure de départ des actions 1 à 6.
- AC-BASELINE-5 : Given les canaux relevés, When Nicolas lit la conclusion, Then elle dit comment le Boss pose ses questions (fin de tour, outil de question, fichier, relais par la session appelante) et lesquels un hook `Stop` ne voit pas.
- AC-BASELINE-6 : Given l'épique retenue, When le rapport est clos, Then il nomme un commit de départ et une branche qui existent dans git et permettent de la rejouer, pour goal-trial (B5) et harness-replay (B13).
- AC-BASELINE-7 : Given les cas limites, When ils sont rejoués, Then une question relayée par la session appelante est comptée une fois ; une même question reposée après réponse est comptée deux fois ; une session déjà purgée rend le total borné par le bas et le dit ; une question posée hors ATW est comptée et marquée, et les totaux de chaque mode sont donnés à part ; une question posée par un sous-agent et relayée à Nicolas est comptée une fois, sous le canal où il l'a vue ; une question restée sans réponse (session interrompue) est comptée et marquée sans réponse ; deux lancements du script donnent les mêmes totaux.

Edge cases to test, one fixture each under `testdata/`:

- A question the Boss hands back and the calling session asks: counted once, channel `relay`.
- The same question asked again after Nicolas answered: counted twice.
- A journal Boss run with no transcript: the candidate's count is a lower bound, and the report says so.
- A Boss run launched without `atw` or `pmf`: its questions are marked `other` and totalled apart.
- A storyman question relayed by the Boss, then by the calling session: counted once, under the channel Nicolas saw.
- A session interrupted after a question: counted, marked unanswered.
- An RLOQ entry written to a file, then asked with the question tool: counted once, channel `question-tool`.
- Two candidates with the same count: the one with the latest Boss call is retained, the other named with its count.
- The most-questioned candidate whose branch no longer exists: set aside as not replayable, the next one retained.
- Two runs of `extract` then `report` on the same inputs: byte-identical snapshot and report.

## Dependencies

See the [story](./harness-baseline.story.md#dependencies): nothing upstream; blocks stop-list (B2) and gives goal-trial (B5) its epic.
