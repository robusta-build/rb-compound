# bulker

**Last updated:** 2026-12-12

`bulker` runs the Compound bulk round trip: it gathers the `## Open Questions & Gaps` entries of an epic's documents into a single `<epic>.bulk.md`, and copies the Answers a human filled there back into the documents they came from.

## In rb-compound

`bulker` is the subcommand `bulker` of the executable `go/bin/rbc`. The agent `rbc:bulkman` runs it from the plugin root, through the entry of the platform. Below, `bulker` stands for that command.

## Commands

- `bulker <target> [--json] [--dry-run]` gathers the entries into `<epic>.bulk.md`. It reads every document of the epic and writes exactly one file, the bulk.
- `bulker resolve <target> [--json] [--dry-run] [--if-exists]` copies each filled Answer of the bulk into the empty `Answer:` line of its source entry, then rebuilds the bulk from the sources.
- `bulker --help` and `bulker --version` print and exit 0.

The round trip is `bulker <target>`, then arbitration by hand in the bulk, then `bulker resolve <target>`.

With no bulk on disk, `resolve` copies nothing and gathers the bulk from the sources, saying so. With `--if-exists`, it exits 0 and writes nothing.

Gathering and `resolve` share one removal rule: an entry leaves the bulk when its question is gone from its source, or when its source entry carries an Answer. A bulk left with no entry is deleted.

`resolve` computes the copy and the rebuild before writing anything, then writes the sources, then the bulk.

### The target

`<target>` is required. It accepts an epic folder, an `<epic>.epic.md` or an `<epic>.bulk.md`, relative or absolute, with either path separator.

The folder is scanned recursively for `*.epic.md`, `*.story.md`, `*.brainstorm.md`, `*.design.md` and legacy `*.prd.md`. `__done/`, `__cancelled/`, `_done/`, `__future/`, `__chore/`, `node_modules/`, `dist/` and dotted entries are skipped at any depth. A folder with no `.epic.md` is a feature standing alone, and its folder name names its bulk.

The project boundary is the nearest ancestor of the working directory carrying a `CLAUDE.md` or a `.claude/` directory. A target resolving outside it, symlinks followed, is refused before any file is read.

### Infix

The infix of a document is read from its frontmatter key `infix`, when the frontmatter parses and the value follows the rule of package `internal/infix` (ubiquitous-language.md §Identifiers). A value outside the rule is one warning and does not stop the run; a frontmatter that does not parse is reported the same way. Otherwise the infix comes from the bold marker `**Infix :**`, then from the keys of its entries; a key whose infix is outside the rule is no key (`OQ-ABCD-1` stays an ordinary line). `<slug>.bulk.md` is found from the epic infix, by the slug derivation (`SKYSCRAPER_WATCH` gives `skyscraper-watch`).

### Entries

An entry is a head line followed by field lines, `- <label>: <text>`, continuation lines included.

- Head: a key, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, or a legacy `Gap n` or `Open Question n`.
- Fields: `Proposition`, `Rationale`, `Rloq`, `Route`, `Answer`, and a legacy `Note`, read as an empty Answer and never rendered.

Any other `- <Word>:` line inside an entry makes its document unparsable, an old-format answer line included: it is renamed by hand. The bulk renders the fields in the order Proposition, Rationale, Rloq, Route, Answer.

A document whose doubts sit under a legacy heading, `## Open Questions` or `## Gaps / Open Questions`, yields no entry and is reported as a warning.

### Flags

- `--json` prints the report as one JSON object, `version: 2`. Script against this form; the prose form is for humans.
- `--dry-run` computes the whole run and writes nothing. The report is the one the real run would have produced.
- `--if-exists` (`resolve` only) returns at once when no bulk is on disk.

## Exit codes

- 0: success, a no-op run included.
- 1: usage error: unknown command or option, missing or double target, a target that does not exist or is not an epic folder, an `.epic.md` or a `.bulk.md`. Also a gathering that refuses to rebuild over a bulk it cannot parse.
- 2: safety refusal: the target resolves outside the Claude project.
- 3: preflight failure, `resolve` only. Nothing was written, the bulk included.
- 4: I/O failure during the write phase. The report names the file that failed and lists the files already replaced.

`resolve` aborts the whole run, exit 3, when a document of the epic fails to parse, or when an entry to apply has no key (`no-key`) or asks a question that differs from its source (`drift`). The fix is by hand. Gathering is more forgiving: an unparsable document is skipped and reported, and the run ends at 0.

## Guarantees

The source documents are the truth and the bulk is disposable.

- Gathering is idempotent: on unchanged sources, the second run writes nothing, and the bulk keeps its `Last update` stamp.
- Gathering writes exactly one file, the bulk, deletion included. It never opens a source for writing.
- `resolve` runs a read-only preflight over everything it would touch. A failing preflight aborts with exit 3 and zero writes.
- Each file is written to a temporary sibling and renamed over its target.
- `resolve` makes one edit per applied entry: the empty `Answer:` line receives the bulk Answer verbatim. An entry with no `Answer:` line receives one as its last field line. Everything else in the file stays untouched bytes.
- A source Answer already filled is never overwritten.
- Line endings are kept per file, CRLF included, and a BOM survives.
- The output is deterministic: sorted scans, no locale, no wall clock. The CLI passes the date in.
- A keyless entry is gathered on its legacy identity, source path plus question text, and named once in the report. `resolve` refuses it. `bulker` never writes a key into a source.
- A key met in two documents of the epic is kept once, in the bulk, from the document that owns it: the epic, then the story, the design, the brainstorm, by path within a kind. Each other occurrence is dropped and named as a warning in the report.

## Development

From `go/`:

```
go test ./internal/bulker/...
```

The golden files under `testdata/` replay the round trip on a corpus of real Compound documents and on synthetic ones.
