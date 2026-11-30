---
lastUpdate: '2026-11-28'
feature: frontmatter-bulker
infix: FRONTBULKER
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '2dcec6d'
sources: '[story](./frontmatter-bulker.story.md), [brainstorm](./frontmatter-bulker.brainstorm.md), [epic](../frontmatter.epic.md), [frontmatter-parser design](../frontmatter-parser/frontmatter-parser.design.md), [frontmatter-go design](../frontmatter-go/frontmatter-go.design.md)'
---
# Design: bulker rewritten in Go, reading the frontmatter


## Goal

Package `internal/bulker` of module `go` ports the TypeScript `bulker` (sources `bulker/src/` at commit 73d7c0e, the reference of every "as today" below) and registers it as the subcommand `bulker` of the executable `rb-compound`. Commands, reports, exit codes and guarantees stay identical; the only read change is the infix of a document, taken from the frontmatter key `infix` first. The skill `bulkman-method` launches the Go entry, then `bulker/`, its build output and `@masala/parser` are deleted. Why: [story](./frontmatter-bulker.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  skill bulkman-method [modified]
        │ CLI (Bash or PowerShell tool, platform entry)
        ↓
  cmd/rb-compound [modified] ──library──→ internal/cli
        │ library                              ↑
        ↓                                      │ library
  internal/bulker [new] ───────────────────────┘
        │ library                  │ library
        ↓                          ↓
  internal/frontmatter      golang.org/x/text/collate
                            [new dependency]
```

Deleted: module `bulker` (`bulker/`, TypeScript) and `skills/bulkman-method/scripts/` (`bulker.mjs`, `masala-parser/`).

Package rules:

- `internal/bulker` imports `internal/cli` (`Stdio`, `Command`), `internal/frontmatter` (`Parse`, `Meta.Get`) and `golang.org/x/text/collate`, nothing else of the module. It never imports `internal/hook` (frontmatter-hook) nor `frontmatter.Schema` or `DocKind` (frontmatter-migrate): its document kinds stay its own, read from the file suffix.
- `internal/cli` is unchanged: `Dispatch` already routes `bulker`, `--help` and `--version` are arguments of the subcommand.
- `internal/frontmatter` is used unchanged, read only: `bulker` never calls `Stringify` and never writes a frontmatter.

### CLI API of subcommand `bulker` of executable `rb-compound` — new

Client code: skill `bulkman-method` (agent `rb-compound:bulkman`), Nicolas by hand.

```
go/bin/rb-compound bulker <target> [--json] [--dry-run]           macOS, Linux
go/bin/rb-compound bulker resolve <target> [--json] [--dry-run]
go/bin/rb-compound bulker --help | -h | --version | -V
go/bin/rb-compound.exe bulker …                                   Windows
```

- Argument grammar, `USAGE` text, prose report, JSON report (`version: 2`), stderr lines and exit codes 0 to 4: those of `bulker/src/cli.ts`, `report.ts` and `refusal.ts`, byte for byte. `refresh` stays a hidden alias of the gathering; JSON `phase` stays `"refresh"` for a gathering.
- `--version` prints `0.6.0`, the version of `bulker`, not that of `rb-compound version`.
- Every stdout write ends with one `\n`. On a non-zero exit without `--json`, the warnings go to stderr, one per line.

### library API of package `internal/bulker` in module `go` — new

Client code: `cmd/rb-compound`; the Go tests of the package.

Types:

```go
// Options of one run. Cwd anchors the project boundary; Today is the bulk's Last update.
type Options struct {
	Cwd    string
	Today  string // YYYY-MM-DD
	DryRun bool
}

// Report is the JSON report, version 2: field order and json names of bulker/src/types.ts.
type Report struct {
	Version  int    `json:"version"`  // always 2
	Phase    Phase  `json:"phase"`    // "refresh" | "resolve"
	Target   string `json:"target"`
	ExitCode int    `json:"exitCode"` // 0 to 4
	Bulk     BulkOutcome `json:"bulk"`
	// … Applied, Pending, Skipped, Refused, Unparsable, Warnings, FollowUps
}

type EntryRef struct {
	Key    *string `json:"key"` // null for a keyless entry
	Head   string  `json:"head"`
	Source string  `json:"source"`
}

// Command is the subcommand `bulker`; its zero value is the production command.
type Command struct {
	Cwd   string // "" reads the working directory
	Today string // "" takes the current UTC date
}
```

Functions:

```go
// Gather rebuilds <epic>.bulk.md from the sources; it never opens a source for writing.
func Gather(target string, opts Options) Report

// Resolve copies the filled Resolutions of the bulk into their sources, then rebuilds the bulk.
func Resolve(target string, opts Options) Report

// Name returns "bulker". Run parses args, runs Gather or Resolve, prints the report,
// returns its exit code; it never calls os.Exit.
func (Command) Name() string
func (c Command) Run(args []string, stdio cli.Stdio) int
```

Client code, in `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/bulker"

func commands() []cli.Command {
	return []cli.Command{versionCommand{}, frontmatterCommand{}, bulker.Command{}}
}
```

Errors: none returned. Every outcome is a `Report` and its `ExitCode`, as `runRefresh` and `runResolve` return today: 1 usage or unreadable bulk on a gathering, 2 outside the project, 3 preflight failure, 4 write failure naming the failed file and the files already replaced.

Guarantees: those of `bulker/README.md` §What you can rely on and §Exit codes, unchanged: sources are the truth, gathering writes only the bulk, `resolve` computes everything before the first write then writes sources before the bulk, temp-sibling write then rename, one edit per applied entry, line endings and BOM kept per file, deterministic output, keyless entries carried on their legacy identity and refused by `resolve`.

Infix of a document, first match wins:

1. `frontmatter.Parse(text)` succeeds and `Meta.Get("infix")` is 5 to 15 uppercase ASCII letters (UL §Infix).
2. The bold marker, the pattern of `parse-document.ts`: `^\*\*Infix\s*:\*\*\s*([A-Z]{5,15})\s*$`, per line.
3. The infix of the first keyed entry of the section.
4. None.

- `Parse` is called on the whole text for the metadata only. Sections, entries, spans and splices are computed on the whole text, frontmatter block included, never on `Document.Body`.
- `Parse` fails: one warning `<path>: frontmatter unreadable, line <n>: <reason> — infix read from the body`, then rules 2 to 4. The document is read and edited as usual; exit code unchanged.
- An `infix` value outside the infix grammar: one warning `<path>: frontmatter infix "<value>" is not 5 to 15 uppercase letters — infix read from the body`, then rules 2 to 4.
- Repairs returned by `Parse` are ignored: reporting them is the job of `frontmatter check`.
- `<path>` is written as the legacy-heading warning writes it. The re-parse after the copy in `resolve` adds no warning, as today.

### Skill `bulkman-method` — modified

Client code: agent `rb-compound:bulkman`. Written by docman from the story's documentation plan.

- Launch, entry file named directly, no script choosing the binary:
  - macOS, Linux, Bash tool: `"${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound" bulker [resolve] <target> [--json] [--dry-run]`
  - Windows, PowerShell tool: `& "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe" bulker [resolve] <target> [--json] [--dry-run]`
- `allowed-tools` lists these two launches and nothing with `node`. The `node --version` check is removed.
- An entry exiting 126 or 127 (no executable for the platform, no execute permission, frontmatter-go design) stops the run: the agent names the code and runs nothing else.

## Technical Constraints

- Go 1.23, no cgo, single goroutine. Files are read with `os.ReadFile` and kept as bytes in Go strings, never decoded: an invalid UTF-8 byte survives where Node replaced it with U+FFFD, the only accepted divergence.
- Offsets are byte offsets, line numbers count lines; a lone `\r` is a line ending, as in `text.ts`.
- JavaScript `\s` and `trim()` cover the Unicode spaces and U+FEFF; RE2 `\s` is ASCII and `strings.TrimSpace` skips U+FEFF. The package defines the JavaScript space set once and uses it in every pattern and trim ported from the TypeScript.
- Ordering: `localeCompare(…, 'en')` in `scan.ts` and `plan-refresh.ts` is ICU collation, not byte order (case folded first, `_` before `-`, accents next to their letter). It is reproduced with `golang.org/x/text/collate` and `language.English`, the second dependency of module `go`: a hand-written case fold still differs on `_`, `-` and accents, which the corpus would not catch. The `.sort()` of epic file names in `resolve-target.ts` is code-point order, byte order in Go.
- JSON: an `Encoder` with `SetIndent("", "  ")` and `SetEscapeHTML(false)` reproduces `JSON.stringify(report, null, 2)` plus the trailing `\n`. Empty lists are initialised to give `[]`, never `null`. Go escapes U+2028 and U+2029 where JavaScript does not: equal once parsed.
- `Today`: `time.Now().UTC()`, as `toISOString().slice(0, 10)`.
- Paths: `path/filepath` for the OS operations, `filepath.EvalSymlinks` for `realpath`. The comparison rules of `resolve-target.ts` (`\\?\` prefix stripped, case-insensitive on Windows and macOS, `\` read as a separator on macOS and Linux when the path does not exist) are pure functions taking a separator and a case rule, unit-tested on macOS for both flavours. Go has no equivalent of the injected `path.win32`; only macOS runs here (epic).
- Write: temp sibling `.<basename>.bulker-<pid>-<index>.tmp`, then `os.Rename`, which replaces the target on APFS and NTFS (`MoveFileEx` with replace on Windows, like Node's `rename`).
- `.gitattributes` sets `go/** text eol=lf`: the corpus copied to `testdata/` is LF without BOM, as it is today. CRLF and BOM cases are built by the tests from the corpus or from Go literals.
- New dependency and new sources change the fingerprint of `cmd/build`: `go/bin/` is rebuilt and committed, `go run ./cmd/build check` exits 0 at submit.

## Requirements

Command line and launch:

- R-FRONTBULKER-01: `cmd/rb-compound` registers `bulker.Command{}` after `frontmatter`; `rb-compound bulker` runs the package, nothing else changes in `cmd/rb-compound` or `internal/cli`.
- R-FRONTBULKER-02: `Command.Run` parses its arguments as `parseArgv` does (flags anywhere, `-h`, `-V`, hidden `refresh`, exactly one target) and prints `USAGE` and `0.6.0` byte for byte; a usage error prints `<error>\n\n<USAGE>` on stderr and returns 1.
- R-FRONTBULKER-03: The prose report is the one of `renderReport`, the JSON report the one of `JSON.stringify(report, null, 2)`, both followed by `\n`; on a non-zero exit without `--json`, the warnings go to stderr.
- R-FRONTBULKER-04: A zero `Command` reads the working directory and today's UTC date; set fields replace them.
- R-FRONTBULKER-05: The skill `bulkman-method` launches the platform entry as written in §Boundaries, without Node, and stops on an entry exit 126 or 127.

Target and files:

- R-FRONTBULKER-21: The target is resolved as `resolveTarget` does: project boundary from `Cwd`, symlinks followed, refusal with exit 2 before any file content is read, an epic folder, an `.epic.md` or a `.bulk.md`, either separator.
- R-FRONTBULKER-22: The scan keeps the suffixes and skipped folders of `scan.ts` and `doc-kind.ts` (`.prd.md` read as a design, `.fix.md` not scanned).
- R-FRONTBULKER-23: Scan order and source order use the English collation of §Technical Constraints, the epic first.
- R-FRONTBULKER-24: Every write goes through a temp sibling then a rename; a failure returns exit 4 with the failed path and the files already replaced; `--dry-run` writes nothing and returns the real report.

Gathering and resolve:

- R-FRONTBULKER-41: `Gather` reproduces `runRefresh`: the bulk rendered from the sources byte for byte, the same removal rule, `unchanged` with its stamp and mtime on an identical rerun, deletion of an empty bulk, refusal with exit 1 over an unreadable bulk.
- R-FRONTBULKER-42: `Resolve` reproduces `runResolve`: preflight over the bulk and the sources (`no-key`, `drift`, unparsable document) returning 3 with nothing written, copy into the empty `Resolution:` line, re-parse of the copied sources, rebuild, sources written before the bulk, the same follow-up lines.
- R-FRONTBULKER-43: A bulk written by the TypeScript version is read by `Resolve` as its own: the bulk format does not change.
- R-FRONTBULKER-44: Outside the copied `Resolution` lines, a source keeps every byte, its line endings and its BOM, frontmatter included.

Infix:

- R-FRONTBULKER-61: The infix of a document follows the four rules of §Boundaries, frontmatter first; the bulk headings `# Epic <INFIX>` and `## Story <INFIX>` use it, the entry keys stay as written.
- R-FRONTBULKER-62: A frontmatter `Parse` refuses, or an `infix` value outside the infix grammar, adds one warning naming the document and falls back to the body; the document is neither skipped nor unparsable, the exit code does not change.
- R-FRONTBULKER-63: `bulker` ignores the repairs of `Parse` and never writes a frontmatter.

Parity proof and removal:

- R-FRONTBULKER-81: Before any deletion, the TypeScript version, run once with the date `2026-08-08`, produces for each of the five corpus folders the bulk and the JSON report of a gathering, and for `design-pipeline-epic` keyed as the TypeScript suite keys it, one `resolve` round: bulk with filled Resolutions in, sources, bulk and JSON report out. The project root in the reports is replaced by a placeholder. Corpus and outputs are frozen in `go/internal/bulker/testdata/`; the generator lives in `bulker/test/` and is deleted with it.
- R-FRONTBULKER-82: The Go tests replay the frozen outputs byte for byte, then the same corpus with a frontmatter `infix` added, with the bold markers removed and the frontmatter kept, and with a frontmatter `infix` differing from the bold marker and the keys. Variants are built by the test with `frontmatter.Stringify`, not stored.
- R-FRONTBULKER-83: The guarantees of `bulker/README.md` §What you can rely on and the exit codes 0 to 4 are replayed as Go tests; the `@masala` grammar tests are not ported.
- R-FRONTBULKER-84: `bulker/`, `skills/bulkman-method/scripts/` and every `@masala` reference outside `features/` are deleted; no `node` launch of `bulker` remains.
- R-FRONTBULKER-85: `go.mod` and `go.sum` gain `golang.org/x/text`, imported by `internal/bulker` only; `go/bin/` is rebuilt, at the submit of the second delivered of this story and `frontmatter-hook` (story Dep 2).

## Acceptance Criteria

- AC-FRONTBULKER-1 : Given les documents du corpus, avec leurs marqueurs gras seuls puis avec un frontmatter `infix` (et un epic entièrement migré), When `bulker <target>` rassemble les entrées à date égale, Then le bulk est le même, octet pour octet, que celui de la version TypeScript, ou que celui d'avant la migration.
- AC-FRONTBULKER-2 : Given un epic aux marqueurs gras seuls, ou un mélange de documents migrés et non migrés, When `bulker` tourne, Then chaque document est lu comme avant ; si un document porte les deux, ou si l'infix du frontmatter diffère de celui des clés des entrées, le frontmatter l'emporte et le bulk montre les entrées sous cet infix, sans échec.
- AC-FRONTBULKER-3 : Given un bulk aux Resolutions remplies, y compris écrit par la version TypeScript, When `bulker resolve <target>` tourne, Then les Resolutions sont copiées dans leurs sources comme avant, le bulk est reconstruit, le rapport et les suivis (`storyman update …`) sont ceux d'aujourd'hui, un second `resolve` n'écrit rien, et un préflight en échec sur une source n'écrit ni source ni bulk (code 3).
- AC-FRONTBULKER-4 : Given les options et les codes de sortie, When `--json`, `--dry-run`, `--help` et `--version` sont passés, Then ils se comportent comme avant, `--version` affiche `0.6.0`, et les codes 0 à 4 gardent leur sens (usage, hors projet, préflight sans écriture, échec d'écriture).
- AC-FRONTBULKER-5 : Given le skill `bulkman-method`, When l'agent `rb-compound:bulkman` lance un tour, Then il appelle `go/bin/rb-compound bulker` par l'entrée de la plateforme, sans Node ni script `.mjs`, et le dépôt ne contient plus de TypeScript de `bulker`.
- AC-FRONTBULKER-6 : Given les cas limites, When ils sont rejoués, Then un frontmatter que `Parse` refuse ne fait pas échouer le document, l'infix passe au marqueur gras, le rapport porte un avertissement qui nomme le document et le code reste 0 ; un fichier CRLF ou avec BOM garde ses octets hors de la ligne `Resolution` copiée ; une cible hors du projet, y compris par lien symbolique, est refusée avant toute lecture (code 2), et une cible aux antislashs sous Windows est résolue comme avant ; un document sans section reste ignoré.

Edge cases to test:

- An epic whose documents carry a frontmatter `infix` and no bold marker any more: the bulk equals the one built before the migration.
- A story whose frontmatter `infix` differs from its bold marker and from its entry keys: `## Story` shows the frontmatter infix, the keys stay as written.
- A frontmatter refused by `Parse` (unclosed block, structured value) in a source that `resolve` edits: warning, copy done, frontmatter bytes untouched, exit 0.
- A frontmatter `infix` in lowercase: warning, infix from the bold marker.
- A CRLF source with a BOM and a frontmatter: after `resolve`, only the `Resolution` line differs.
- A bulk written by the TypeScript version, Resolutions filled: `resolve` gives the frozen sources, bulk and report; a second `resolve` writes nothing.
- A target reaching outside the project through a symlink: exit 2, no file read.
- Two sources whose paths differ by case or by `_` against `-`: bulk order equal to the TypeScript order.

## Dependencies

- Depends on: `frontmatter-go` and `frontmatter-parser` (package), landed.
- Shares files with `frontmatter-hook`: `cmd/rb-compound/main.go` (one line each in `commands()`), `go.mod` and `go.sum`, `go/bin/`, `go/README.md`, `go/go.archi.md`, README §Compatibility. Merge concern only; no package depends on the other.
- Independent of `frontmatter-migrate`: no import of its `Schema` or `DocKind`.
- Blocks: `frontmatter-agents` (the skills).
