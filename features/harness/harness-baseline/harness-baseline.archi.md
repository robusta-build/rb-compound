# Architecture: harness-baseline

**Last updated:** 2026-11-28
**Kind:** package

## Overview

A throwaway Go script in a story folder. It counts the questions the Boss asked Nicolas on the epics of the action-audit journal, retains the most-questioned epic whose start commit still exists in git, and writes a report. It is not an app, a module or a package of the plugin: the folder has no build manifest (a `go.mod` would make it a module for `boss roadmap`), nothing imports it and no file outside the story folder changes. The classification of each question is the agent's judgement, written to a file the script reads and only counts.

## Apps, modules, packages

- package `main` (`baseline.go`) — the whole script: `extract` snapshots the transcripts into JSON, `report` reads the snapshot and the judgement file and writes the report; standard library only
- `baseline_test.go`, `testdata/` — the tests, one fixture folder per edge case (`replay`, `relay`, `reasked`, `purged`, `mode`, `interrupted`, `filemain`, `unattributed`, `noboss`, `nothing`, `report-*`)
- `harness-baseline.questions.json` — snapshot written by `extract`, listed in `.gitignore`, never committed
- `harness-baseline.judgement.json` — written by the agent, read by `extract` (`attribution`) and by `report`
- `harness-baseline.report.md` — written by `report`, in French
- `.gitignore` — one line, the snapshot

## Diagram

```
  ~/.claude/action-audit/*.jsonl ─┐
  ~/.claude/projects/**/*.jsonl ──┼──→ extract ──→ questions.json
  git (read-only, -C <repo>) ─────┘        ↑            │
                                           │            ↓
  judgement.json (agent) ──────────────────┴──────→  report ──→ report.md
  ../harness.epic.md (stop reasons) ───────────────────↑
```

## Boundaries

### CLI API of the script `baseline.go`

Client code: the agent running the measure, then Nicolas, from the story folder.

```
go run baseline.go extract [--claude-dir <dir>]
go run baseline.go report
go test baseline.go baseline_test.go
```

- `extract` reads `<dir>/action-audit/*.jsonl` and `<dir>/projects/`, `<dir>` defaulting to `$HOME/.claude`, and writes `harness-baseline.questions.json`. stdout: one line `<epic> <count> <replayable|not replayable> [lower bound]` per candidate, then the unattributed runs and the unreadable lines per file. Exit 0 snapshot written; 1 journal unreadable or no Boss run found; 2 usage.
- `report` reads the snapshot, the judgement file and `../harness.epic.md`, never `~/.claude`, and writes `harness-baseline.report.md`. Exit 0 report written; 1 nothing written, the reason on stderr (questions without a valid judgement, retention not settled with the next candidate to judge, no replayable candidate); 2 usage.
- Same inputs give byte-identical files.

Files, in TypeScript notation:

```ts
type Channel = "end-of-turn" | "question-tool" | "file" | "relay"
type Mode = "atw" | "other"
type Cause = "rloq-in-atw" | "fixable-bug" | "brainstorm-reintegration" | "other"

type Snapshot = { candidates: Candidate[]; questions: Question[] /* … unattributed, unreadable */ }
type JudgementFile = { attribution: Attribution[]; judgements: Judgement[]; conclusion: string }
```

## Dependencies

- Depends on: the Go standard library, Go 1.23; `~/.claude` and git, read only; `../harness.epic.md` for the seven stop reasons
- Used by: nothing; its report feeds the stories `stop-list` and `goal-trial` of epic `harness`
