---
lastUpdate: '2026-11-28'
feature: stop-list
infix: STOPLIST
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: 'efed34e'
sources: '[story](./stop-list.story.md), [brainstorm](./stop-list.brainstorm.md), [epic](../harness.epic.md), [decision log](../decisions-and-questions.md)'
---

# Design: the closed list of seven stop motives

Status note: validated by boss atw

## Goal

A new reference of `boss-method`, `references/stop-list.md`, holds the seven stop motives of an ATW run, numbered 1 to 7, with what is not a stop. `SKILL.md` cites it from its ATW path and copies none of its labels. The new Go package `internal/harness` of module `go` holds the numbers as constants, `IsValid` and `Parse`, and its test fails when the file and the constants drift. Why: [story](./stop-list.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched by this story. No loop.

  package `internal/harness` in module `go`
  [new: stopmotive.go, stopmotive_test.go]
      │
      │ library (the test reads stop-list.md and SKILL.md)
      ↓
  skill `boss-method`
  [modified: references/stop-list.md (new), SKILL.md ATW path]
```

Nothing in `boss-method` points to `internal/harness`: the Boss reads a file and runs no command. No package of module `go` imports `internal/harness` in this story; the stop hook (atw-stop-hook, B7) and the state file (atw-state-file, B6) will.

### library API of skill `boss-method` — modified

Client code: the Boss in ATW; the test of `internal/harness`.

`references/stop-list.md`, new, English like the rest of the plugin. Its skeleton:

```
# Stop list
<scope: governs ATW only; rloq keeps the stops of SKILL.md §Pipeline Overview;
 pmf keeps its own flow, §pmf>

## Motives
1. Irreversible or destructive operation — deleting data, a migration with no way back
2. Security-sensitive action — a secret, a permission, authentication
3. Side effect outside the worktree, not delegated — publishing a package or a release
4. Plan so broken that any next step is a guess — a story that contradicts its epic
5. Unplanned epic boundary that breaks — a fix that requires changing another epic's code
6. Unmet dependency on another epic — the expected epic is not delivered yet
7. Escalation budget exhausted — the retries are used up and the story is still red

## Rules
- one number per stop ... the report line ...

## Not a stop
- ...

## Ends of run, not motives
- ...
```

The labels above are the contract the test reads; harness-baseline may still adjust a label or an example, never the count.

Rules of the file:

- One numbered list only, the motives: one line per motive, `<n>. <label> — <example>`, the separator an em dash between two spaces, `n` from 1 to 7 in order, no gap. Every other list of the file is a `- ` bullet list, so a line starting with a number and a dot is always a motive.
- `## Rules` holds: a situation that fits two motives carries one number, the smallest; a motive that touches one story stops the whole run; the stop is reported on the line below; the list is closed, an eighth number does not exist.
- `## Not a stop` holds, each with what the Boss does instead (decide, then log it as `SKILL.md` §Sorting Open Questions says): an RLOQ; a bug inside the epic's scope; « should I continue? » and a progress summary; red tests, an agent BLOCKED, a failing design check or a submit that stops while retries remain; the merge of the epic into develop, delegated; the release to main, which the Boss never starts; a bug outside the epic's scope when no remaining story depends on it, which becomes a Fixman ticket while the other stories go on (motive 5 when the rest depends on it).
- `## Ends of run, not motives` holds `until <step>` reached and the lock between batches: they end the run and carry no number.
- Until fixman-budgets (B8) delivers the Fixman loop, the escalation budget of motive 7 is the retries already in `SKILL.md`; fixman-budgets then replaces those retries with its budget, the motive stays.

Report line of a stop, first line after the header of the Phase 8 report, in ATW only:

```
Stopped: motive <n> — <story> — <what happened, one line>
```

`SKILL.md`, modified, ATW path only:

- §Pipeline Overview: the « Stops, a closed list, in both modes » paragraph becomes the rloq list; in ATW, the stops are the motives of `references/stop-list.md`, and `<stop>` and the lock are ends of run.
- The `atw` bullet of « two modes, rloq by default » cites `references/stop-list.md`.
- Phase 5 step 3, Phase 6 step 4, Phase 7: the story-level stop (« in both modes », « the batch moves on », « the batch goes on ») stays for rloq; in ATW it is motive 7 and stops the run.
- Phase 8: in ATW, the `Stopped:` line above.
- §References: `references/stop-list.md`, read with Read in an ATW run, before the first stop decision.
- Unchanged: §Sorting Open Questions (decision-register's), §pmf, the rloq stops. `SKILL.md` carries none of the seven labels.

### library API of package `internal/harness` in module `go` — new

Client code: `stopmotive_test.go` in this story; later the stop hook (B7) and the state file (B6), both in module `go`.

Types:

```go
type StopMotive int // 1..7, the numbers of references/stop-list.md

const (
	IrreversibleOperation     StopMotive = 1
	SecuritySensitiveAction   StopMotive = 2
	UndelegatedOutsideEffect  StopMotive = 3
	BrokenPlan                StopMotive = 4
	BrokenEpicBoundary        StopMotive = 5
	UnmetEpicDependency       StopMotive = 6
	EscalationBudgetExhausted StopMotive = 7
)

var ErrInvalidMotive error // errors.Is target of every Parse refusal
```

Functions:

```go
// IsValid is true for 1..7 only: false for 0, 8 and every other number.
func IsValid(motive StopMotive) bool

// Parse accepts exactly one ASCII digit from 1 to 7, nothing around it.
// Refuses empty, non-numeric, signed, padded or out-of-range text with an error
// wrapping ErrInvalidMotive and quoting the text.
func Parse(text string) (StopMotive, error)
```

Client code, the future stop hook of module `go`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

motive, err := harness.Parse(state.Stop.Motive)
if err != nil {
	return block("no valid stop motive: " + err.Error())
}
```

Invariants:

- The set `{n : IsValid(n)}` is exactly the set of numbers of the `## Motives` list of `stop-list.md`. The test is its only guard.
- `Parse(text)` returns `IsValid` motives only; a nil error implies `IsValid(motive)`.
- Standard library only; no file is read outside the tests.

## Technical Constraints

- Go 1.23, toolchain of `go/go.mod`.
- The test runs in `go/internal/harness`; the plugin root is `../../..`, as in `internal/hook`'s tests. It reads `skills/boss-method/references/stop-list.md` and `skills/boss-method/SKILL.md`, UTF-8, the separator `—` being U+2014.
- A new non-test `.go` file changes the sources fingerprint of `cmd/build`, even with no importer: `cd go && go run ./cmd/build build` refreshes `go/bin/` and `fingerprint.txt` in the same commit, otherwise `check` exits 3.

## Requirements

The list file:

- R-STOPLIST-01: `skills/boss-method/references/stop-list.md` exists, in English, with the skeleton and the seven lines of §Boundaries; one numbered list only, every other list a `- ` bullet list.
- R-STOPLIST-02: The file opens on its scope: ATW only; rloq keeps the stops of `SKILL.md` §Pipeline Overview; pmf keeps §pmf.
- R-STOPLIST-03: `## Rules` states one number per stop, the smallest when two apply; a motive on one story stops the whole run; the `Stopped:` report line; no eighth number.
- R-STOPLIST-04: `## Not a stop` names each case of §Boundaries with what the Boss does instead: decide and log, per `SKILL.md` §Sorting Open Questions.
- R-STOPLIST-05: `## Ends of run, not motives` names `until <step>` and the lock between batches.
- R-STOPLIST-06: Until fixman-budgets, motive 7 covers, in ATW: red tests after the two retries of Phase 6, an agent BLOCKED, the design check still failing after its one update, a submit that stops; each of them stops the run.

`SKILL.md`:

- R-STOPLIST-21: §Pipeline Overview keeps today's stops for rloq and, for ATW, cites `references/stop-list.md` and names `<stop>` and the lock as ends of run.
- R-STOPLIST-22: The `atw` bullet of the two modes cites `references/stop-list.md`.
- R-STOPLIST-23: Phases 5, 6 and 7 keep the story-level stop for rloq; in ATW the same events are motive 7 and stop the run.
- R-STOPLIST-24: Phase 8 adds, in ATW, the `Stopped: motive <n> — <story> — <detail>` line right after the header.
- R-STOPLIST-25: §References names `references/stop-list.md`, read in ATW before the first stop decision.
- R-STOPLIST-26: `SKILL.md` carries none of the seven labels; §Sorting Open Questions and §pmf are not edited.

Package `internal/harness`:

- R-STOPLIST-41: `go/internal/harness/stopmotive.go` declares `StopMotive`, the seven constants, `ErrInvalidMotive`, `IsValid` and `Parse` of §Boundaries; standard library only.
- R-STOPLIST-42: `IsValid` is true for 1 to 7 only.
- R-STOPLIST-43: `Parse` accepts exactly one ASCII digit from 1 to 7; any other text, the empty one included, is refused with an error wrapping `ErrInvalidMotive` that quotes the text.
- R-STOPLIST-44: `go/bin/` and `fingerprint.txt` are rebuilt in the commit that adds the package.

The test, `go/internal/harness/stopmotive_test.go`, a UT, no network:

- R-STOPLIST-61: It extracts the motives of `stop-list.md` with `(?m)^(\d+)\. (.+?) — (.+)$`; a line starting with digits and a dot that does not match fails, naming the line.
- R-STOPLIST-62: It compares the numbers of the file with `{n in -1..100 : IsValid(n)}`; each difference fails naming the number and the side that holds it; a number twice in the file fails naming it.
- R-STOPLIST-63: It checks that `SKILL.md` contains `references/stop-list.md` and none of the labels read from the file, case-insensitive; a label found fails naming it.
- R-STOPLIST-64: The comparison of R-STOPLIST-62 runs also on inline texts, so that an added, removed or renumbered motive is shown to fail without touching the real file.

## Acceptance Criteria

- AC-STOPLIST-1 : Étant donné le Boss en ATW qui envisage de s'arrêter, quand il cherche les motifs permis, alors il trouve les sept motifs, numérotés de 1 à 7, dans un seul fichier, chacun avec son libellé et un exemple ; le fichier dit que les sept motifs gouvernent le mode ATW seul, le mode rloq garde sa liste.
- AC-STOPLIST-2 : Étant donné le chemin ATW de `skills/boss-method/SKILL.md`, quand on le lit, alors il cite `stop-list.md` et ne porte aucun des sept libellés : la liste n'existe qu'à un endroit.
- AC-STOPLIST-3 : Étant donné le fichier de la liste et le jeu de constantes, quand le test s'exécute, alors il passe si les deux portent les mêmes numéros ; il échoue en nommant le numéro si un motif est ajouté, retiré ou renuméroté d'un seul côté.
- AC-STOPLIST-4 : Étant donné le jeu de constantes, quand on lui présente un numéro hors de 1 à 7 (0, 8) ou un texte (non numérique, vide), alors il le refuse.
- AC-STOPLIST-5 : Étant donné un doute qui n'est dans aucun des sept motifs (une RLOQ, un bug dans le périmètre, « est-ce que je continue ? »), quand le Boss relit la liste, alors elle lui dit que ce n'est pas un arrêt : il tranche et consigne.
- AC-STOPLIST-6 : Étant donné les cas limites, quand ils sont relus contre la liste, alors : la fusion de l'épique dans develop n'est pas un arrêt du motif 3 ; la release vers main n'est pas lancée par le Boss, donc pas un arrêt (OQ-HARNESS-6) ; un bug hors périmètre n'arrête que si la suite en dépend, motif 5 (OQ-HARNESS-7) ; un budget d'escalade épuisé est le motif 7, et tests rouges ou agent BLOCKED avec tentatives Fixman restantes ne sont pas un arrêt ; une situation qui tient dans deux motifs porte un seul numéro, le plus petit ; un motif qui touche une story arrête tout le run, rapport avec le numéro et la story ; la fin de la demande (`until`) et le verrou entre batches sont des fins de course, pas des motifs ; un huitième numéro n'existe pas.

AC-STOPLIST-1, 5 and 6 are checked by reading `stop-list.md`; AC-STOPLIST-2, 3 and 4 by the Go test.

Edge cases to test:

- The file numbered 1, 2, 4 to 8: fails naming 3 (accepted by `IsValid`, absent from the file) and 8 (in the file, refused by `IsValid`).
- `IsValid` widened to 8 while the file keeps seven lines: fails naming 8.
- The same number on two lines of the file: fails naming it.
- A numbered line with no ` — <example>`: fails naming the line.
- `SKILL.md` carrying one label, in another case: fails naming the label.

## Dependencies

- Depends on: harness-baseline (B1), which may adjust a label or an example, never the count.
- Blocks: atw-instructions (B3), whose `atw.md` cites `references/stop-list.md`; atw-state-file (B6), which adopts package `internal/harness`; atw-stop-hook (B7), which validates a motive with `Parse`; fixman-budgets (B8), which replaces the interim budget of R-STOPLIST-06.
