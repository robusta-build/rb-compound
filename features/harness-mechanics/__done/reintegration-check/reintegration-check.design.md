---
feature: reintegration-check
infix: REINTCHECK
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: '081c43a'
sources: '[story](./reintegration-check.story.md), [brainstorm](./reintegration-check.brainstorm.md), [epic](../../harness-mechanics.epic.md), [reintegration-steps design](../../../harness/__done/reintegration-steps/reintegration-steps.design.md), [decision log](../../decisions-and-questions.md)'
---
# Design: the reintegration check

Status note: validated by boss atw

## Goal

`rb-compound harness check reintegration <story>` states two facts about one story: the `reintegration` key is present, readable and on or after the brainstorm's date (the gate R-REINTEGRATION-07 of [reintegration-steps](../../../harness/__done/reintegration-steps/reintegration-steps.design.md)), and git does not prove the story unchanged since the brainstorm last changed. The function lives in package `internal/harness`, reads the story, its brainstorm and git, and keeps nothing. Why: [story](./reintegration-check.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module go, plus the skill that calls the executable.

  skill boss-method
        │ CLI
        ↓
  cmd/rb-compound, harness.go [modified]
        │ library
        ↓
  internal/harness [modified] ──library──→ internal/frontmatter
        │
        └──→ git (process)
```

`internal/frontmatter` is unchanged: its API already knows the key `reintegration` (`Parse`, `Meta.Get`, `ReadMarker`, `Validate`). `internal/harness` gains this dependency; `frontmatter` never imports `harness`. The state file, `StateStore` and `Open` are not touched.

### CLI API of command `harness` — modified

Client code: `boss-method`, before every designman call (Phase 5 gate), through its existing `allowed-tools: … rb-compound harness *`.

```
rb-compound harness check reintegration <story path>
    exit 0  no fact failed (brainstorm absent included); stdout empty
    exit 1  at least one fact failed
    exit 5  invalid use: no check name, unknown check name, no story path,
            extra argument, story path not an existing *.story.md file,
            story or brainstorm unreadable
    stdout  one line per failed fact, key fact first, then git fact:
            <story path>: <reason> (brainstorm <brainstorm path>)
    stderr  on exit 5 only, one line: rb-compound harness: <reason>
```

Reasons, fixed strings:

- `no reintegration key`
- `unreadable reintegration key`, distinct from the absent key, also for a story frontmatter block that cannot be parsed
- `reintegration older than brainstorm`
- `story unchanged since brainstorm`

Rules:

- `<story path>` is printed as given; `<brainstorm path>` is the same directory joined with `<name>.brainstorm.md`, `<name>` being the story's file name without `.story.md`.
- Codes 1 and 5 hold for `check` only (D11 of the [decision log](../../decisions-and-questions.md)). `harness` with no subcommand or an unknown one stays exit 1; `write`, `stop`, `finish`, `read`, `bump` keep their codes. The top-level usage line lists `check`.
- A relative story path resolves against `harnessCommand.Cwd`, the working directory when empty.

Client code, the Boss:

```
rb-compound harness check reintegration features/harness-mechanics/__done/reintegration-check/reintegration-check.story.md
# exit 1, stdout:
# features/…/reintegration-check.story.md: no reintegration key (brainstorm features/…/reintegration-check.brainstorm.md)
```

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`, `harness.go`.

Types:

```go
type ReintegrationReason string // the four reason strings above

const (
	NoReintegrationKey         ReintegrationReason = "no reintegration key"
	UnreadableReintegrationKey ReintegrationReason = "unreadable reintegration key"
	ReintegrationOlder         ReintegrationReason = "reintegration older than brainstorm"
	StoryUnchanged             ReintegrationReason = "story unchanged since brainstorm"
)

type ReintegrationFailure struct {
	Story      string // the story path as given
	Brainstorm string // the brainstorm path, derived from Story
	Reason     ReintegrationReason
}

var ErrNotStory = errors.New("not a story") // path missing, a directory, or not *.story.md
```

Interfaces:

```go
// CheckReintegration returns the failed facts of one story, key fact first; empty means pass.
// err is ErrNotStory (wrapped with the path) or a read error of the story or the brainstorm.
func CheckReintegration(storyPath string) ([]ReintegrationFailure, error)
```

Contract of the key fact:

- Brainstorm absent: no fact applies, empty result.
- The key is read from the story's frontmatter block only, no bold marker maps to it. Absent → `NoReintegrationKey`. Present and refused by `frontmatter.Validate("story", "reintegration", v)`, or the block refused by `frontmatter.Parse` → `UnreadableReintegrationKey`.
- The brainstorm date: its frontmatter `lastUpdate` when `Validate` accepts it; else the first `lastUpdate` that `frontmatter.ReadMarker("brainstorm", line)` reads in the header zone (body lines before the first `## ` line: `**Date :**`, `**Last update:**`), when `Validate` accepts it; else no readable date.
- Readable date and key < date, compared as text → `ReintegrationOlder`. Equal passes. No readable date: presence of a valid key is enough.

Contract of the git fact:

- It fails only on proof. No repository, no `git` binary, any git error: it abstains, no line.
- The brainstorm's last change: the working tree when `git status --porcelain -- <brainstorm>` prints a line (modified, staged or untracked); else its last commit `B`, `git log -1 --format=%H -- <brainstorm>`; neither (ignored, never committed) → abstain.
- The story's reference text: `HEAD:<story>` when the change is in the working tree; `B:<story>` when it is commit `B`. Abstain when `B` also touched the story (same commit), or when the story does not exist in that revision (story born after).
- Fail with `StoryUnchanged` when the story's working-tree text equals its reference text once the `reintegration` entry is removed from both frontmatter blocks, line ends read as LF. Writing the key alone is not movement, so a bare key fails. Any other difference, `lastUpdate` alone included, is movement.
- A brainstorm changed in the working tree after a clean story fails the fact: git proves the committed story predates it.

Client code, in `cmd/rb-compound/harness.go`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

failures, err := harness.CheckReintegration(path)
if err != nil {
	return harnessFail(stdio, exitCheckUsage, err.Error())
}
for _, f := range failures {
	fmt.Fprintf(stdio.Out, "%s: %s (brainstorm %s)\n", f.Story, f.Reason, f.Brainstorm)
}
```

Invariants:

- Reads the story, the brainstorm and git; never `.harness-state.json`, never `Open`, no lock, no write. Two calls on the same files return the same result.
- No other `check` name exists; the word is reserved for boundaries-gate.

## Technical Constraints

- Go 1.23, standard library and the existing `go.yaml.in/yaml/v3`; no new dependency.
- `git` runs as a process, as `runGit` in `store.go` does, with `cmd.Dir` set to the story's directory. Revision paths are written `<rev>:./<file name>`: no toplevel arithmetic, the same on Windows and in a linked worktree.
- `runGit` trims trailing line ends. The reference text and the working-tree text go through the same reading before comparison, or the comparison uses an untrimmed variant; a trailing newline never decides the fact.
- `core.autocrlf` can make the working tree differ from the blob by line ends only: both texts are read with CRLF as LF, so the conversion never counts as movement.
- Names: package `harness` already exports `Reason` (register) and `frontmatter` exports `Finding`; the new names carry `Reintegration`.
- Exit code constants in `harness.go`: `exitUsage` (1) stays for the other subcommands; `check` adds its own constants for 1 and 5.

## Requirements

CLI:

- R-REINTCHECK-01: `rb-compound harness check reintegration <story path>` exits 0 when no fact fails, 1 when at least one fails.
- R-REINTCHECK-02: exit 5 with one stderr line and an empty stdout for: no check name, unknown check name, no story path, an extra argument, a path that is not an existing `*.story.md` file, a story or brainstorm that cannot be read.
- R-REINTCHECK-03: stdout carries one line per failed fact, `<story path>: <reason> (brainstorm <brainstorm path>)`, key fact before git fact.
- R-REINTCHECK-04: the other subcommands and their exit codes are unchanged; the top-level usage line lists `check`.

Key fact:

- R-REINTCHECK-21: the brainstorm is `<name>.brainstorm.md` in the story's directory; absent, the check passes with no requirement.
- R-REINTCHECK-22: the key is read from the story's frontmatter only; absent → `no reintegration key`; not a valid date, or an unparsable block → `unreadable reintegration key`.
- R-REINTCHECK-23: the brainstorm date is its valid `lastUpdate` key, else its valid header-zone date marker read by `frontmatter.ReadMarker`; neither, the key's presence is enough.
- R-REINTCHECK-24: a key earlier than the brainstorm date, compared as text, fails with `reintegration older than brainstorm`; the same day passes.

Git fact:

- R-REINTCHECK-41: the git fact abstains, never fails, without a repository, without `git`, on any git error, or when the brainstorm has neither a working-tree change nor a commit.
- R-REINTCHECK-42: the brainstorm's last change is the working tree when git status lists it, else its last commit.
- R-REINTCHECK-43: the story's reference text is its `HEAD` version for a working-tree change, its version in the brainstorm's last commit otherwise; the fact abstains when that commit also touched the story or when the story is absent from the revision.
- R-REINTCHECK-44: the fact fails with `story unchanged since brainstorm` when the working-tree story equals its reference text with the `reintegration` entry removed from both, line ends read as LF.

Scope:

- R-REINTCHECK-61: the check reads the story, the brainstorm and git only; no state file, no write, nothing kept between calls.
- R-REINTCHECK-62: `internal/harness` depends on `internal/frontmatter`, whose API is unchanged; the reverse import never exists.

## Acceptance Criteria

- AC-REINTCHECK-1 : Given un brainstorm écrit pour une story qui n'a pas bougé depuis (git la montre commitée avant le brainstorm et propre), When le Boss lance le contrôle avant le design file, Then il échoue et une ligne nomme la story et le brainstorm.
- AC-REINTCHECK-2 : Given une story modifiée après son brainstorm et portant la clé `reintegration` à jour, When le contrôle est lancé, Then il réussit ; une clé datée du même jour que le brainstorm est à jour.
- AC-REINTCHECK-3 : Given une story sans clé `reintegration`, ou à clé illisible ou plus ancienne que le brainstorm, ou portant une clé à jour mais restée identique depuis le brainstorm (clé nue posée le jour du brainstorm, clé d'un brainstorm antérieur du même jour, story rouverte après SUBMITTED avec un nouveau brainstorm), When le contrôle est lancé, Then il échoue : les deux faits sont exigés.
- AC-REINTCHECK-4 : Given une story sans brainstorm, When le contrôle est lancé, Then il réussit sans rien exiger ; Given un brainstorm sans date lisible, Then la présence de la clé suffit.
- AC-REINTCHECK-5 : Given une story réécrite en recopiant le brainstorm, ou touchée seulement par un changement de `lastUpdate` avec une clé à jour, When le contrôle est lancé, Then il réussit : la qualité de la réintégration reste jugée par les agents et le relecteur, jamais par le contrôle.
- AC-REINTCHECK-6 : Given le contrôle lancé hors ATW, sans fichier d'état, ou sans dépôt git, ou avec story et brainstorm commités ensemble ou non commités, When il s'exécute, Then il lit la story, son brainstorm et git, jamais le fichier d'état, et le fait git s'abstient quand il ne peut pas prouver : la clé et sa date décident seules.
- AC-REINTCHECK-7 : Given les cas limites, When ils sont rejoués, Then story introuvable : usage invalide, exit 5, chemin sur stderr, pas un échec de réintégration ; brainstorm sans réponse remplie : même exigence de réintégration ; story modifiée avant la dernière version du brainstorm : échec ; Boss qui relance le contrôle après correction : résultat recalculé, pas mémorisé.

Edge cases to test:

- Bare key committed after the brainstorm commit, nothing else changed in the story: fails, `story unchanged since brainstorm`.
- Key from an earlier brainstorm of the same day, the brainstorm committed again, story untouched: fails on the git fact only.
- Story reopened after SUBMITTED, new brainstorm, old key, story untouched: two lines, key fact then git fact.
- Brainstorm changed in the working tree after the story's last commit (an answer copied in), story clean: fails on the git fact.
- Story and brainstorm in one commit, valid current key: passes, the git fact abstains.
- Story and brainstorm both untracked, valid current key: passes.
- Outside a git repository, valid current key: passes; no key: fails on the key fact only.
- Story touched only by `lastUpdate` after the brainstorm, valid current key: passes.
- Brainstorm dated only by its `**Date :**` marker: that date is the one compared.
- Brainstorm with no readable date and a valid key: passes on presence.
- Key `reintegration: 'tomorrow'`: fails, `unreadable reintegration key`.
- Story path that does not exist: exit 5, path on stderr, stdout empty.

## Dependencies

- Depends on: reintegration-steps (key `reintegration`, gate R-REINTEGRATION-07), atw-state-file (command `harness`, commit 3d2483d).
- Blocks: the Phase 5 call of `skills/boss-method/SKILL.md` (Documentation updates of the story); boundaries-gate reuses the `check` word and its codes 1 and 5.
