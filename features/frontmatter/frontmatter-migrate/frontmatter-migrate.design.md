---
lastUpdate: '2026-11-28'
feature: frontmatter-migrate
infix: FRONTMIGRATE
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '27767bf'
sources: '[story](./frontmatter-migrate.story.md), [brainstorm](./frontmatter-migrate.brainstorm.md), [epic](../frontmatter.epic.md), [frontmatter-schema design](../frontmatter-schema/frontmatter-schema.design.md), [frontmatter-parser design](../frontmatter-parser/frontmatter-parser.design.md), [schema reference](../../../skills/compound-routine/references/frontmatter.md), [decisions log](../decisions-and-questions.md)'
---
# Design: migrating and checking a whole project to the frontmatter


## Goal

Package `internal/frontmatter` of module `go` learns the per-kind rules of the schema (`DocKind`, presence, value grammar), reads a bold marker line, migrates one document text and checks one document text, still without opening a file. A new package `internal/frontmattercmd` carries the subcommand `frontmatter`: it resolves the target inside the Claude project, walks it, pre-checks every document, writes atomically and reports. The skill `rb-compound:frontmatter` gives the launch line per OS. Why: [story](./frontmatter-migrate.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`; the skill as client code.

  skill `rb-compound:frontmatter` [new]
        │ CLI
        ↓
  cmd/rb-compound [modified] ─────library────→ internal/cli
        │ library                                    ↑
        ↓                                            │ library
  internal/frontmattercmd [new] ─────────────────────┘
        │ library
        ↓
  internal/frontmatter [modified] ──library──→ go.yaml.in/yaml/v3
```

- `internal/frontmatter` keeps its guarantee: it opens no file and imports no package of the module (frontmatter-parser design). Every file access, the walk, the writes and the report live in `internal/frontmattercmd` (D37 in the [decisions log](../decisions-and-questions.md)): bulker and the hook import `internal/frontmatter` and need no walk nor write.
- `internal/frontmattercmd` imports `internal/cli` for `Command` and `Stdio`, and `internal/frontmatter`. Nothing imports it but `cmd/rb-compound`.
- `internal/bulker` and `internal/hook` (sibling stories) import neither package of this story beyond `frontmatter.Parse` and `Meta.Get`, already delivered; this design imports neither of them.
- The story's sketch `func (s Schema) Presence(...)` becomes package functions, as `Codec` became `Parse` and `Stringify` in frontmatter-parser: one schema, no second implementation, and a function named `Presence` would collide with the type `Presence`.

### library API of package `internal/frontmatter` in module `go` — modified

Client code: `internal/frontmattercmd`. Unchanged: `Parse`, `Stringify`, `Keys`, `Document`, `Meta` and its methods, `Entry`, `Repair`, `RepairKind`, `LineError`.

Types:

```go
type DocKind string // "epic", "story", "design", "brainstorm", "fix"

type Presence string // "required", "optional", "unknown"

type Severity string // "error", "warning"

// Reason gains the finding reasons; its four parse reasons stay.
type Reason string // + "unknown-key", "status-out-of-set", "no-frontmatter", "missing-key",
                   //   "bad-value", "comma-in-link", "repaired-line", "bold-marker"

type Finding struct {
	File     string // as given to Check
	Line     int    // 1-based file line, BOM not counted
	Severity Severity
	Reason   Reason
	Key      string // "" when the finding names no key
}

type Conflict struct {
	Line        int // the marker's file line
	Key         string
	Frontmatter string // value in the block
	Marker      string // value the marker gives
}

type MarkerLine struct {
	Line int
	Key  string
}

// Migration is the outcome of one document text.
type Migration struct {
	Text      string       // the migrated text; the input itself when Changed is false
	Changed   bool         // false with conflicts, and when no marker migrated
	Conflicts []Conflict   // non-empty: nothing migrated in this text
	Repeated  []MarkerLine // later markers of a key already read, left in the body
	Repairs   []Repair     // repairs of the existing block, applied when Changed
}
```

Functions:

```go
// KindOf gives the kind of a file name by its suffix; false for .bulk.md, .prd.md and any other file.
func KindOf(name string) (DocKind, bool)

// KeyPresence reads frontmatter.md §Presence per kind; status "" when the document has none.
func KeyPresence(kind DocKind, key, status string) Presence

// Statuses gives the written words, then the legacy words; both empty for epic and brainstorm.
func Statuses(kind DocKind) (written, legacy []string)

// Validate is ok when value fits the key's grammar; otherwise the reason.
func Validate(kind DocKind, key, value string) (reason Reason, ok bool)

// Severity of a finding reason.
func (r Reason) Severity() Severity

// ReadMarker reads one header-zone line; false when the line stays body text.
func ReadMarker(kind DocKind, line string) (meta Meta, note string, ok bool)

// Migrate moves the header-zone markers of text into its frontmatter; err is a *LineError.
func Migrate(kind DocKind, text string) (Migration, error)

// Check returns the findings of one document text, in line order; it never fails.
func Check(kind DocKind, file, text string) []Finding
```

`ReadMarker` takes the kind: `**Date :**` gives `lastUpdate` in a brainstorm only, and the status-carried keys depend on the kind.

Schema rules (contract: [frontmatter.md](../../../skills/compound-routine/references/frontmatter.md), not restated):

- `KeyPresence` reads `LANDED` as `SUBMITTED` and `READY` as `ACTIVE`. A status-carried key with a status that does not carry it, a key outside the kind's row, and any key outside `Keys()` are `unknown`.
- `Validate`: `lastUpdate`, `statusDate` a calendar date `YYYY-MM-DD`; `commit` 7 to 40 lowercase hex; `status` a written or legacy word of the kind (`status-out-of-set`); `version`, `grain` their set; any other failure `bad-value`. `sources` holding a `,` inside the text or target of a markdown link gives `comma-in-link`. Other keys accept any one-line text.
- Severities: error for `status-out-of-set`, `structured-value`, `no-frontmatter`, `missing-key`, `bad-value`, `unclosed-block`, `not-key-value`, `unsupported-yaml`; warning for `unknown-key`, `comma-in-link`, `repaired-line`, `bold-marker`. An unreadable block keeps the parser's reason: one `Reason` type for parse errors and findings.

Marker rules:

- A marker of frontmatter.md §Markers to keys matches at the start of the line, French or English series, zero or one space (U+0020 or U+00A0) before the colon. The value is the rest of the line, trimmed; an empty value gives no key and the line still migrates.
- Status line: `**Status :** <WORD> [ "(" <date> <rest> ")" ]`, canonical rest `", commit " <sha> [ (" on " | " sur ") <branch> ]`. `status` takes the word verbatim, never normalised. `statusDate`, `commit`, `branch` are taken while the parenthesis follows the canonical grammar and the kind's status carries the key (`KeyPresence` not `unknown`).
- `note` is the text after the canonical part, leading `,`, `—`, `-` and spaces trimmed; the whole parenthesis when the status carries none of the keys found (a story reopened in `ACTIVE`); text after the `)` joins the note.

Migration rules:

- Header zone: the body lines before the first line starting with `## `; the whole body without such a line. Only markers there migrate; a later marker of a key already read stays in the body and is listed in `Repeated`.
- A migrated line is removed with its line ending. A status line with a note is replaced by `Status note: <note>` and the status line's own ending. No other body byte changes: blank lines around the removed markers stay.
- An existing block wins (OQ-FRONTMATTER-8, D34). A marker key absent from the block is added; a marker of the same value is removed; a different value is a `Conflict`, and the text comes back unchanged with every conflict of the file listed.
- No marker in the header zone: `Changed` false, the text is returned unchanged, whatever its block. An empty text is one such case.
- When `Changed`, the block is written by `Stringify`: canonical, existing repairs applied and listed in `Repairs`, BOM kept. An existing block keeps its ending; an added block takes the ending of the file's first line, LF when the file has none.
- A missing required key is not invented (D33); a legacy status is written as read.
- `err` is the `*LineError` of `Parse`: an unreadable block or a structured value migrates nothing.

Check rules:

- No block (line 1 is not `---`, empty text included): one `no-frontmatter` error, line 1, nothing else.
- A `*LineError` of `Parse`: one error finding with its reason and line, nothing else.
- Otherwise: a `repaired-line` warning per repair; per entry `unknown-key` from `KeyPresence`, then the reason of `Validate`; a `missing-key` error per absent required key, line 1, the opening `---`; a `bold-marker` warning per header-zone line that `ReadMarker` reads, keyed by its first key.
- A finding's line is the key's own block line; `Entry` gains no line field, `Check` locates the line in the block it parsed.

Guarantees: every new function is pure, opens no file, holds no state, and is safe for concurrent use. `Migrate` then `Migrate` again gives `Changed` false. `Check` on a `Migrate` output reports no `bold-marker` and no `repaired-line`.

Client code, in `internal/frontmattercmd`:

```go
import "github.com/robusta-build/rb-compound/go/internal/frontmatter"

kind, ok := frontmatter.KindOf(entry.Name())
m, err := frontmatter.Migrate(kind, text)
if err != nil {
	unreadable = append(unreadable, rel) // exit 3 before the first write
}
if m.Changed {
	plan = append(plan, write{path: abs, text: m.Text})
}
findings := frontmatter.Check(kind, rel, text)
```

### library API of package `internal/frontmattercmd` in module `go` — new

Client code: `cmd/rb-compound`.

```go
// Command is the subcommand `frontmatter`. Dir is where the project search starts; the working directory when "".
type Command struct {
	Dir string
}

func (Command) Name() string // "frontmatter"
func (c Command) Run(args []string, stdio cli.Stdio) int
```

Client code, in `cmd/rb-compound` (replaces `frontmatterCommand`):

```go
import "github.com/robusta-build/rb-compound/go/internal/frontmattercmd"

func commands() []cli.Command {
	return []cli.Command{versionCommand{}, frontmattercmd.Command{}}
}
```

### CLI API of executable `rb-compound`, subcommand `frontmatter` — modified

Client code: the skill `rb-compound:frontmatter`, Nicolas by hand.

```
rb-compound frontmatter migrate <target> [--dry-run] [--json]
rb-compound frontmatter check <target> [--json]
```

- Flags stand before or after the target. No command, an unknown command or flag, `--dry-run` on `check`, a missing or second target, a target that does not exist or is not a directory: usage on stderr, exit 1.
- Project root: the nearest ancestor of `Dir` holding `CLAUDE.md` or `.claude`, the rule of bulker (R-BULKER-03). None, or a target that resolves, symlinks evaluated, outside the root: message on stderr, exit 2, before reading any document. Paths compare case-insensitively on Windows.
- Walk: every file whose `KindOf` is true under the target, `__done/` and `__future/` included. Skipped: directories `_done`, `__chore`, `node_modules`, `dist`, every entry whose name starts with `.`, every symlink. Files in path order.
- Paths in reports: relative to the project root, `/` separators on every OS.

`migrate`:

1. Reads and migrates every document in memory. A file the OS cannot read or a `*LineError`: exit 3, nothing written, the report lists each one.
2. `--dry-run`: writes nothing, reports what the run would write, exit as the real run (3 with a conflict, 0 otherwise).
3. Writes each changed, conflict-free file: a temporary neighbour named `.<name>.*.tmp`, the original's permission bits, then a rename over the original. The first failure removes its temporary file, stops the run, exit 4; the report names the failed file and those already replaced. A second run finishes the job.
4. Exit 3 when at least one conflict, 0 otherwise. A run with nothing to write exits 0.

`check`: writes nothing. Exit 3 when at least one error finding or a file the OS cannot read (named on stderr), 0 otherwise, warnings included.

stdout, prose (not a machine contract):

```
written features/a/a.story.md                 # "would write" under --dry-run
conflict features/b/b.story.md:5: status: frontmatter SUBMITTED, marker DONE
repeated features/c/c.design.md:7: infix
repaired features/c/c.design.md:3: comment
unreadable features/d/d.story.md:4: structured-value
failed features/e/e.epic.md: <error>
3 written, 1 conflict, 40 unchanged
```

`check` prose: one line per finding, `<file>:<line>: <severity>: <reason> <key>`, the key and its space omitted when empty.

stdout, `--json`, one object:

- `check`: `{ "version": 1, "findings": Finding[] }`, fields `file`, `line`, `severity`, `reason`, `key` (absent when empty), as the frontmatter-schema design states.
- `migrate`: `{ "version": 1, "dryRun", "written": string[], "conflicts": [{file, line, key, frontmatter, marker}], "repeated": [{file, line, key}], "repaired": [{file, line, kind}], "unreadable": [{file, line, reason}], "failed": {file, error} | null }`. `written` holds the files a dry run would write.

Exit 1 and 2 print nothing on stdout, `--json` included. Exit 4 wins over 3.

### skill `rb-compound:frontmatter` — new

File `skills/frontmatter/SKILL.md`, written by the implementation (story §Livrables hors documentation). No agent: the session that loads it runs the command.

- Launch, entry file named directly, no script choosing the binary: macOS, Linux `"${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound" frontmatter …` with the Bash tool; Windows `& "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe" frontmatter …` with the PowerShell tool. `${CLAUDE_PLUGIN_ROOT}` unfilled: stop, naming the file not reached.
- Usage of `migrate` and `check`, their flags and exit codes.
- Order: `git status` clean first, then `check`, `migrate --dry-run`, `migrate`, `check`. The program never reads git.
- `allowed-tools` grants the two launch lines only.

## Technical Constraints

- Go 1.23 (`toolchain go1.23.2`), standard library only: `path/filepath.WalkDir`, `filepath.EvalSymlinks`, `os.CreateTemp`, `os.Rename`. `go.yaml.in/yaml/v3` stays imported by `internal/frontmatter` only. No `t.Chdir` (Go 1.24): tests set `Command.Dir`.
- Atomicity: the temporary file sits in the target's directory, same volume, so the rename is atomic. On Windows `os.Rename` replaces an existing file, but fails while another process holds it open without delete sharing (an IDE lock): that is exit 4.
- `filepath.WalkDir` does not follow a symlinked directory; a symlinked file is skipped, since a rename would replace the link by a plain file.
- Markers are matched on UTF-8 bytes: `Dernière` carries a two-byte `è`, the no-break space is `C2 A0`.
- `.gitattributes` sets `go/** text eol=lf`: CRLF, BOM and mixed-ending fixtures are Go string literals written into `t.TempDir()`, never files under `testdata/`.
- Exit 4 is tested on macOS by a directory without write permission; the Windows lock is not reproduced here, only macOS runs.
- The project-root rule duplicates the one `internal/bulker` ports from TypeScript in parallel; neither package imports the other.
- New sources change the fingerprint of `cmd/build`: `go/bin/` is rebuilt and committed, `go run ./cmd/build check` exits 0 at submit.

## Requirements

Schema and markers:

- R-FRONTMIGRATE-01: `KindOf` gives `epic`, `story`, `design`, `brainstorm`, `fix` for the five suffixes and nothing for `.bulk.md`, `.prd.md` or any other file.
- R-FRONTMIGRATE-02: `KeyPresence` returns the presence of frontmatter.md §Presence per kind, status-carried keys by the current status, `LANDED` read as `SUBMITTED` and `READY` as `ACTIVE`.
- R-FRONTMIGRATE-03: `Validate` accepts only the grammar of each key of frontmatter.md §Keys, legacy statuses included on a story, and flags a comma inside a link of `sources`.
- R-FRONTMIGRATE-04: `ReadMarker` gives the keys of frontmatter.md §Markers to keys for both series, with zero or one space before the colon, `**Date :**` in a brainstorm only, and false for any other line.
- R-FRONTMIGRATE-05: A status line gives the word as `status`, the canonical date, commit and branch its status carries, and the rest as a note; a status that carries none of them keeps the whole parenthesis as the note.

Migration of one text:

- R-FRONTMIGRATE-21: Only markers of the header zone migrate; a later marker of a key already read stays in the body and is reported.
- R-FRONTMIGRATE-22: Migrated lines are removed, a status line with a note becomes `Status note: <note>` in its place, and every other body byte is unchanged.
- R-FRONTMIGRATE-23: An existing block wins: a marker of the same value is removed, an absent key is added, a different value leaves the whole text unchanged and names each conflict.
- R-FRONTMIGRATE-24: A text with no marker in its header zone comes back unchanged and is not written, whatever its block.
- R-FRONTMIGRATE-25: The BOM and line endings are kept; an added block takes the ending of the file's first line, LF when it has none.
- R-FRONTMIGRATE-26: A missing required key is not invented and a legacy status is written as read.
- R-FRONTMIGRATE-27: An unreadable block or a structured value fails the migration of that text with the line of the parser.

Check of one text:

- R-FRONTMIGRATE-41: `Check` reports as errors a missing frontmatter, a missing key, a value out of grammar, a status out of set, a structured value and an unreadable block, and as warnings an unknown key, a comma in a link, a repaired line and a bold marker left beside a block.
- R-FRONTMIGRATE-42: Each finding names the file, the key's line (line 1 for a missing key or frontmatter), its severity, reason and key, in line order.

Subcommand:

- R-FRONTMIGRATE-61: A usage error exits 1 and a target outside the Claude project exits 2, both before reading any document.
- R-FRONTMIGRATE-62: The walk takes a directory, includes `__done/` and `__future/`, and skips `_done/`, `__chore/`, `node_modules/`, `dist/`, dot entries and symlinks.
- R-FRONTMIGRATE-63: `migrate` reads and migrates every document before its first write; an unreadable document exits 3 with nothing written.
- R-FRONTMIGRATE-64: `migrate` writes each changed, conflict-free file atomically; conflicting files stay intact, the others are written, and the run exits 3 naming every conflict.
- R-FRONTMIGRATE-65: A write failure stops the run with exit 4, naming the failed file and those already replaced; a second run finishes the job.
- R-FRONTMIGRATE-66: `--dry-run` writes nothing and reports and exits as the real run.
- R-FRONTMIGRATE-67: `check` writes nothing and exits 3 on at least one error finding or an unreadable file, 0 otherwise.
- R-FRONTMIGRATE-68: `--json` prints the report as one object on stdout; paths are relative to the project root with `/` separators.

Skill, README and build:

- R-FRONTMIGRATE-81: The skill `rb-compound:frontmatter` gives the launch line of each OS without shell, the usage of `migrate` and `check`, and the order clean tree, `check`, `migrate --dry-run`, `migrate`, `check`.
- R-FRONTMIGRATE-82: README §Skills lists the skill, README §Compatibility no longer says no skill calls the executable.
- R-FRONTMIGRATE-83: `go/bin/` is rebuilt with the new sources and `go run ./cmd/build check` exits 0.

## Acceptance Criteria

- AC-FRONTMIGRATE-1 : Given un projet dont les epics, stories, designs, brainstorms et fixes portent des marqueurs gras, séries française et anglaise mêlées, `__done/` et `__future/` compris, When `migrate` le traite, Then chaque document porte le frontmatter de son type avec ce qui existe (une clé requise absente n'est pas inventée), les lignes de marqueurs migrées ont quitté l'en-tête, le corps est inchangé, et le rapport liste chaque fichier écrit
- AC-FRONTMIGRATE-2 : Given un second `migrate` sur un projet déjà migré, ou des fichiers qui portent à la fois un frontmatter et des marqueurs gras, When `migrate` les traite, Then un projet déjà migré n'écrit aucun fichier et sort à 0 ; les lignes grasses de même valeur sont retirées ; un fichier à valeur différente reste intact, les autres sont migrés, le run sort à 3 et le rapport nomme chaque conflit
- AC-FRONTMIGRATE-3 : Given des fichiers CRLF, LF, avec ou sans BOM, ou aux fins de ligne mêlées, When `migrate` les écrit, Then chacun garde son BOM et ses fins de ligne, le frontmatter prend celle de la première ligne, et le diff git se limite à l'en-tête
- AC-FRONTMIGRATE-4 : Given `--dry-run` sur `migrate` et `--json` sur `migrate` comme sur `check`, When ils tournent, Then `--dry-run` n'écrit rien, liste les fichiers que le vrai run écrirait, archivés compris, et sort comme lui (3 sur un conflit) ; `--json` imprime le rapport en un seul objet sur stdout
- AC-FRONTMIGRATE-5 : Given un projet migré à moitié, When `check` le parcourt, Then il n'écrit rien, signale en erreur, avec fichier et ligne, chaque frontmatter absent, clé manquante, valeur hors grammaire, statut hors jeu et valeur structurée ; en avertissement une clé inconnue, une virgule dans un lien, une ligne réparée par la lecture tolérante et un marqueur gras resté à côté d'un frontmatter ; il sort à 3 s'il y a au moins une erreur, à 0 sinon, archives comprises
- AC-FRONTMIGRATE-6 : Given le skill `rb-compound:frontmatter`, When un utilisateur sous macOS, Linux ou Windows le charge, Then il y lit la commande de lancement de son OS, sans shell, l'usage de `migrate` et `check`, et la consigne de lancer `migrate` sur un arbre git propre
- AC-FRONTMIGRATE-7 : Given les cas limites métier, When ils sont rejoués, Then une cible hors du projet Claude sort à 2 avant toute lecture ; un usage invalide sort à 1 ; un document illisible ou à valeur structurée sort à 3 avant toute écriture ; un échec d'écriture (fichier verrouillé sous Windows) sort à 4 en nommant le fichier en échec et ceux déjà remplacés, et un second `migrate` finit le travail ; une story rouverte en `ACTIVE` perd `statusDate`, `commit` et `branch` et garde sa raison en `Status note:` ; un statut `DONE` au commit trop court garde `DONE` et le reste en `Status note:`, sans erreur au `check` ; un document sans date de statut reste valide ; une story `LANDED` ou `READY` reste valide, écrite telle quelle ; une ligne grasse après le premier `## ` reste dans le corps ; un fichier sous `node_modules/` n'est pas touché ; un fichier vide n'a pas d'en-tête à migrer et `check` le signale en erreur

AC-FRONTMIGRATE-1 to 3 and 5 are table-driven tests of `Migrate` and `Check` on strings, plus one tree test of the subcommand in `t.TempDir()`. AC-FRONTMIGRATE-4 and 7 are tests of `Command.Run` on trees. AC-FRONTMIGRATE-6 is a read of the skill; Windows is not run.

Edge cases to test:

- `**Status :** ACTIVE (reopened: scope changed)` in a story: `status: ACTIVE`, no `statusDate`, `commit`, `branch`, the line becomes `Status note: reopened: scope changed`.
- `**Status :** DONE (2026-11-20, commit abc on main)`: `status: DONE`, `statusDate`, no `commit`, `Status note: commit abc on main`; `check` reports no error.
- `**Status :** APPROVED (2026-08-08 — validated by the human, four arbitrations folded)` in a design: `statusDate`, and `Status note: validated by the human, four arbitrations folded`.
- `**Status :** IMPLEMENTED (2026-11-18, commit 4ba3c6a in rb-compound, commit d3c35da in <claude-config>)`: `commit: '4ba3c6a'`, the rest as the note.
- A CRLF title line followed by LF markers: the added block is CRLF, every body byte unchanged.
- A BOM file: BOM kept before the added block; no BOM: none added.
- `**Infix :**` twice in the header zone: the first value wins, the second line stays and is listed as repeated.
- `**Status :**` quoted after the first `## `: body text, left; `check` gives no `bold-marker` for it.
- A file with a block holding `status: SUBMITTED` and `**Status :** DONE (…)`: conflict, file byte-identical, others written, exit 3.
- A file with a block holding `infix: X` and `**Infix :** X`: the marker line removed, block unchanged otherwise.
- A block with a comment line and no marker: `migrate` leaves it; `check` reports a `repaired-line` warning.
- A story at `LANDED` with `**Status :** LANDED (2026-05-01, commit abc1234)`: written as `status: LANDED`, `statusDate`, `commit`; `check` clean.
- A legacy story with no `**Infix :**` and no `**Status :**`: migrated with what exists, exit 0; `check` gives two `missing-key` errors.
- A brainstorm's `**Date :**` gives `lastUpdate`; `**Date :**` in a story stays in the body.
- An empty `.story.md`: not written; `check` gives `no-frontmatter`.
- A `.story.md` under `node_modules/` and under `_done/`: not read; one under `__done/`: migrated and checked.
- A `.bulk.md` and a `.prd.md` carrying markers: untouched.
- A document with a structured value anywhere in the tree: exit 3, no file written, `--dry-run` included.
- A target outside the project, a target given as a relative path climbing out of the root: exit 2, no document read.

## Dependencies

- Depends on: `frontmatter-schema`, `frontmatter-go`, `frontmatter-parser` (delivered).
- Blocks: `frontmatter-agents` (B5), then `frontmatter-dogfood` (B6).
