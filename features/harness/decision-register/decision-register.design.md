---
lastUpdate: '2026-11-28'
feature: decision-register
infix: DECISIONREG
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: 'd1b41c8'
sources: '[story](./decision-register.story.md), [brainstorm](./decision-register.brainstorm.md), [epic](../harness.epic.md), [decision log](../decisions-and-questions.md)'
---
# Design: three-field decision register with an imposed cost

Status note: validated by boss atw

## Goal

The Boss writes one `D<n>` line per decision it takes in atw, in the existing `decisions-and-questions.md` of the epic, with what is decided, why, a cost among three closed levels and its confidence. A `touches-outside` decision is never written: the Boss stops on a motive of the stop list. A Go function of package `harness` reads a register with one regex, returns the rulings and reports the malformed and duplicated lines, for `merge-gate` (B11) and the reviewer. Why: [story](./decision-register.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched. No loop: boss-method never calls harness.

  package `harness` in module `go`
  [new or modified: register.go]
      │                 │
      │ file format     │ file format (its test reads
      │ (reads)         │ references/decision-register.md)
      │                 ↓
      │          skill `boss-method`
      │          [modified: §Sorting Open Questions,
      │           references/decision-register.md]
      │                 │
      │                 │ file format (the Boss writes)
      ↓                 ↓
  `decisions-and-questions.md` of the epic
```

The package is `go/internal/harness`, inside module `go` (`go/go.mod`), as stop-list fixes it: a package apart from `hooks/`, the intent of OQ-HARNESS-13, inside the only Go module of the plugin. The first of stop-list and decision-register to land creates it; the other adds its file. Nothing imports it in this story: no CLI subcommand, `merge-gate` is its first client code.

### file format API of skill `boss-method` — modified

Client code: the Boss (writes); `merge-gate`, the reviewer, Nicolas before a merge (read).

One line per decision, labels and levels in English, em dash U+2014 between the head fields:

```
- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.
```

- `<origin>`: `atw <key>` for an entry decided in atw, `atw` alone for a decision no entry asks (a branch choice); `user <key>` or `user` for a user's decision that overrides a Boss line, same fields, cost and confidence required, written by whoever records the user's answer: the user, or the Boss in a later run. `<key>` is `Gap-<INFIX>-<n>` or `OQ-<INFIX>-<n>`.
- `<file>`: base name of the document holding the entry, no whitespace. A keyless decision names the document it concerns most, the epic file for a run decision.
- `decided`: what is retained, one sentence or more, never the text `. Why: `.
- `Why`: the motive, the options set aside inside it. Any text, labels and em dashes included.
- `<cost>`: `reversible-in-story` | `reversible-in-epic` | `touches-outside`. The level is what must be redone to undo the decision: the files of the story only; other stories or shared files of the epic; anything beyond the epic or the worktree.
- `<confidence>`: `high` | `medium` | `low`, the Boss's doubt; the cost is the stake.

Errors and guarantees:

- A line holding `decided:` or `Cost-if-wrong:` is of the new format and must match whole; any other line is legacy and is never reported as invalid. The register's header lines and the outcome lines of Golden Rule 3 never carry these two labels.
- `decided` and `Why` hold at least one non-space character.
- Field reading: `decided` stops at the first `. Why: `; `Why` runs to the last `. Cost-if-wrong: ` followed by a closed cost, `. Confidence: `, a closed confidence and the final `.`. The tail anchors the line, no escaping.
- `D<n>` numbers are unique in the file, legacy lines included; a gap in the numbering is allowed.
- A written line is never edited nor deleted. A user override is a new line.

The Boss's side, in `skills/boss-method/SKILL.md` §Sorting Open Questions, which replaces the `retained / Set aside` template and cites the reference file:

- The line is written before the entry's `Resolution:` line. On resume, a line `atw <key> — <file>` already present means decided: no second line, the Boss fills an empty Resolution from it.
- `<n>` is the highest `D` number of the file plus one.
- A cost hesitating between two levels takes the higher one.
- A decision that would cost `touches-outside`: no line, the Resolution stays empty, the Boss stops on a motive of `skills/boss-method/references/stop-list.md`, its report carries the motive number and the detail. No motive applies: the cost was over-rated, the Boss re-rates it and writes the line.

`skills/boss-method/references/decision-register.md` (new) holds the template line, the three levels as a list (`` - `<level>` — <what must be redone> ``), the confidence values, the rules above and a fenced block of example lines (one keyed, one keyless). `SKILL.md` carries the same template line and none of the level definitions.

### library API of package `harness` in module `go` — new file `register.go`

Client code: `merge-gate` (B11), later; the package test now.

Types:

```go
type Cost string        // ReversibleInStory, ReversibleInEpic, TouchesOutside
type Confidence string  // High, Medium, Low
type Reason string      // Malformed, DuplicateNumber, DuplicateKey

type Ruling struct {
  Line       int    // 1-based line of the file
  Number     int    // the n of D<n>
  Key        string // "" for a keyless decision
  Cost       Cost
  Confidence Confidence
  // … Origin ("atw" | "user"), File, Decided, Why
}

type Problem struct {
  Line   int
  Reason Reason
  Other  int // the earlier line of a duplicate, 0 for Malformed
}

type Register struct {
  Rulings  []Ruling  // new-format lines, file order
  Problems []Problem // file order
}
```

Functions:

```go
// ReadRegister reads the text of a register, never a file.
func ReadRegister(text string) Register
```

Errors and guarantees:

- `Malformed`: a new-format line that does not match whole, or with an empty `decided` or `Why`. It yields no Ruling.
- `DuplicateNumber`: a `- D<n> — ` line whose number an earlier one already holds, when at least one of the two is new-format; two legacy lines are never compared. `Other` is the earlier line.
- `DuplicateKey`: a second `atw` line with the same key and file. Keyless and `user` lines never duplicate.
- A `touches-outside` line reads as a Ruling with no Problem: refusing it is `merge-gate`'s job.
- Legacy lines yield nothing. A text with no D-line yields an empty Register.

Client code, in the future `merge-gate`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

text, err := os.ReadFile(registerPath)
reg := harness.ReadRegister(string(text))
refused := len(reg.Problems) > 0
for _, r := range reg.Rulings {
  refused = refused || r.Cost == harness.TouchesOutside
}
```

## Technical Constraints

- Go 1.23, standard library only: `regexp` is RE2, no lookaround; the lazy `decided` and the anchored tail fit it. One regex reads the fields of a new-format line; the new-format test is `strings.Contains` on the two labels.
- Lines split on `\n`, a trailing `\r` and trailing spaces stripped before matching; the em dash is matched as UTF-8 U+2014.
- The tests run from `go/internal/harness`: they read `../../../skills/boss-method/references/decision-register.md` and `../../../skills/boss-method/SKILL.md`. Fixtures are `.md` files under `testdata/`.
- `go run ./cmd/build check` fingerprints every non-test, non-`.md` file under `go/`: `register.go` changes the fingerprint, so `bin/` is rebuilt (`go run ./cmd/build build`) and committed with it, even though no executable imports the package.
- The package entry file carries the header of `rb-compound:code-comments`, naming both designs (stop-list, decision-register); the second story to land adds its own.
- stop-list edits the ATW path of `SKILL.md` (§Pipeline Overview); this story edits §Sorting Open Questions only, and does not touch §References.

## Requirements

Format:

- R-DECISIONREG-01: A decision line follows `- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.` on a single line.
- R-DECISIONREG-02: The origin is `atw` or `user`, followed by an entry key or nothing.
- R-DECISIONREG-03: The cost is one of `reversible-in-story`, `reversible-in-epic`, `touches-outside`, defined by what must be redone to undo the decision; the confidence is one of `high`, `medium`, `low`.
- R-DECISIONREG-04: `decided` and `Why` are non-empty; `decided` ends at the first `. Why: `, `Why` at the anchored tail.
- R-DECISIONREG-05: A line holding `decided:` or `Cost-if-wrong:` is new-format and must match whole; every other line is legacy.

Boss (prompt):

- R-DECISIONREG-21: Each RLOQ decided in atw gets exactly one line; a Boss decision no entry asks gets a keyless `atw` line.
- R-DECISIONREG-22: `<n>` is the highest D number of the file plus one, legacy lines included; a number is never reused.
- R-DECISIONREG-23: The line is written before the Resolution; on resume, an existing line for the key and file means no second line.
- R-DECISIONREG-24: Between two cost levels, the Boss takes the higher one.
- R-DECISIONREG-25: A `touches-outside` decision writes no line and no Resolution; the Boss stops on a motive of `stop-list.md` with its number and the detail, or re-rates the cost when no motive applies.
- R-DECISIONREG-26: Outcome lines and the register header never carry `decided:` nor `Cost-if-wrong:`.
- R-DECISIONREG-27: A written line is never edited nor deleted; a user override is a new `user` line.

Reader (code):

- R-DECISIONREG-41: `harness.ReadRegister(text)` returns the rulings of the new-format lines in file order and the problems with 1-based line numbers, from the text only.
- R-DECISIONREG-42: A malformed new-format line is a `Malformed` problem and yields no Ruling.
- R-DECISIONREG-43: Two D-lines with the same number, one of them at least new-format, are a `DuplicateNumber` problem carrying both lines; a gap is not a problem.
- R-DECISIONREG-44: Two `atw` lines with the same key and file are a `DuplicateKey` problem carrying both lines.
- R-DECISIONREG-45: A `touches-outside` line is a Ruling with no problem.
- R-DECISIONREG-46: The reader uses the standard library only and exposes no CLI subcommand.

Documentation and its test:

- R-DECISIONREG-61: `skills/boss-method/references/decision-register.md` holds the template line, the three levels as a list, the confidence values, the writing rules and a block of example lines.
- R-DECISIONREG-62: `SKILL.md` §Sorting Open Questions carries the new template line and cites the reference file, with no level definition.
- R-DECISIONREG-63: A test fails when an example line of the reference does not read as a Ruling without problem, when its level list differs from the `Cost` constants, or when the template line of `SKILL.md` differs from the reference's.

## Acceptance Criteria

- AC-DECISIONREG-1 : Given une RLOQ décidée en ATW, When le Boss la consigne, Then une seule ligne `D<n>` de `decisions-and-questions.md` porte l'origine (`atw` suivi de la clé de l'entrée ; sans clé pour une décision qui ne répond à aucune question, comme un choix de branche), le fichier, ce qui est décidé, pourquoi (options écartées comprises), le coût si faux et la confiance.
- AC-DECISIONREG-2 : Given le champ coût d'une ligne, When il est écrit, Then sa valeur est l'une de `reversible-in-story`, `reversible-in-epic`, `touches-outside` ; toute autre valeur ou un champ libre rend la ligne invalide. Les niveaux se distinguent par ce qu'il faut refaire pour défaire la décision : les seuls fichiers de la story, d'autres stories ou fichiers partagés de l'épique, ou tout ce qui dépasse l'épique ou le worktree. La confiance manquante ou inconnue rend aussi la ligne invalide.
- AC-DECISIONREG-3 : Given une décision dont le coût serait `touches-outside`, When le Boss veut la consigner, Then aucune ligne de décision n'est écrite : le Boss s'arrête sur un motif de la liste d'arrêts, avec son numéro et le détail. Si aucun motif de la liste ne s'applique, le coût était surévalué : le Boss le réévalue, il ne s'arrête pas sur un huitième motif.
- AC-DECISIONREG-4 : Given le fichier d'une épique, When un script le lit avec une seule regex, Then chaque ligne au nouveau format rend ses champs, et une ligne mal formée est signalée avec son numéro de ligne. Une ligne qui porte `decided:` ou `Cost-if-wrong:` est du nouveau format et doit correspondre en entier ; toute autre ligne est de l'ancien format.
- AC-DECISIONREG-5 : Given un fichier qui contient des lignes `D<n>` de l'ancien format, When le script le lit, Then ces lignes restent intactes et ne sont pas signalées comme invalides.
- AC-DECISIONREG-6 : Given les cas limites, When ils sont rejoués, Then un « pourquoi » vide rend la ligne invalide ; un texte qui contient le séparateur de champs se lit sans glissement ; un numéro `D<n>` n'est jamais réutilisé ; une ligne `touches-outside` écrite à la main est lisible par le script, pour que la porte de merge la refuse ; un Boss repris après interruption n'écrit pas de seconde ligne pour une clé qui en a déjà une ; deux lignes de même numéro (deux worktrees fusionnés) sont signalées avec leurs deux numéros de ligne, un trou dans la numérotation n'est pas une erreur ; une décision de l'utilisateur qui contredit celle du Boss s'écrit en nouvelle ligne avec son numéro, la ligne d'origine reste telle quelle.

Edge cases to test:

- A `Why` holding ` — `, `. Cost-if-wrong: reversible-in-story` or `Confidence:` reads with its fields unshifted.
- A `decided` holding ` — ` and periods reads unshifted.
- A missing or unknown confidence, and a free-text cost, are `Malformed`.
- A hand-written `touches-outside` line is a Ruling without problem.
- The legacy registers of `harness` and `frontmatter`, with their prose `Cost if wrong:`, yield no Ruling and no problem.
- A new-format line reusing the number of a legacy line is a `DuplicateNumber`; two legacy lines of the same number are not reported.
- A `user` line with the key and file of an `atw` line is no `DuplicateKey`.
- D1, D2, D4: the gap is not a problem.

## Dependencies

- Depends on: stop-list (B2) for `skills/boss-method/references/stop-list.md` and the package `go/internal/harness`; the prompt part of R-DECISIONREG-25 waits for it, the reader does not.
- Depends on: harness-baseline (B1), delivered, whose measure may adjust the examples, never the format.
- Blocks: merge-gate (B11), which reads `harness.ReadRegister`.
