# bulker

**Last updated:** 2026-12-21

`bulker` runs the Compound bulk round trip: it gathers the `## Open Questions & Gaps` entries of an epic's documents into the epic's bulk, and copies the Answers filled there back into the documents they came from. The bulk has two forms, in the epic folder: the YAML form `<epic>.bulk.yaml`, described in [BULK-FORMAT.md](BULK-FORMAT.md), and the Markdown form `<epic>.bulk.md`.

## In rb-compound

`bulker` is the subcommand `bulker` of the executable `go/bin/rbc`. The agents `rbc:bulkman` and `rbc:boss` run it from the plugin root, through the entry of the platform: `rbc:bulkman <epic>` gathers with `--markdown`, `rbc:bulkman <epic> yaml` with `--yaml`, boss resyncs with `--if-exists`. The external client reads the YAML bulk with `rbc bulker show <target>` ([Output of `show`](#output-of-show)), or gets it as a file by `rbc:bulkman <epic> yaml` or `rbc bulker <target> --yaml`. Below, `bulker` stands for that command.

## Commands

- `bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]` gathers the entries into the forms named: `--yaml` the YAML form, `--markdown` the Markdown form, both flags both; `--if-exists` alone names none and rewrites the forms on disk only, creating none.
- `bulker show <target>` prints the YAML bulk of the epic on stdout, then the JSON report on stderr, and writes no file. It reads the sources only, never a form on disk: stdout holds the bytes `--yaml` writes when no form is on disk. It takes no option.
- `bulker resolve <target> [--json] [--dry-run] [--if-exists]` copies each filled Answer of the bulk into the empty `Answer:` line of its source entry, then rebuilds each form on disk from the sources.
- `bulker convert <bulk file> --to yaml|md [--json] [--dry-run]` writes the other form of `<bulk file>`, an `<epic>.bulk.md` or an `<epic>.bulk.yaml` on disk, from the forms on disk and the epic. It reads no source.
- `bulker --help` and `bulker --version` print and exit 0, except with `show`, which refuses them.

The round trip is `bulker <target> --markdown`, then arbitration by hand in the bulk, then `bulker resolve <target>`.

Every run but `show` reads the Answers of each form on disk before writing anything, then writes the forms asked and rewrites each form on disk. Two different filled Answers for one entry across the forms refuse the run (`conflict`).

With no form on disk, `resolve` copies nothing and gathers the Markdown form from the sources, saying so; it never creates the YAML form.

Gathering and `resolve` share one removal rule: an entry leaves the bulk when its question is gone from its source, or when its source entry carries an Answer. A form left with no entry is deleted; `show` prints `questions: []`.

`resolve` computes the copy and the rebuild before writing anything, then writes the sources, then the forms.

### Output of `show`

For the external client:

- Run it from the root of the project to read.
- Read stdout and stderr at the same time, or redirect each to a file outside the project. Reading one to its end before the other can leave `rbc` blocked on a full pipe.
- Read `unparsable` before trusting an empty bulk. Exit 0 covers a document that does not open or parse and a folder of the epic that does not open (`line` 1); their questions are missing from the bulk. A gathering and `resolve` do not report such a folder.
- `pending` can count more questions than the bulk: a question without a key (`key: null`) or whose text is not UTF-8 is in `pending` and named in `warnings`, never in the bulk.
- `path` in `unparsable` is absolute; `source`, in `pending` and in the bulk, is relative to the epic folder.
- `bulk` and `bulkYaml` are both present, with `action: "none"`, whether their files exist or not.
- An answer goes to the `Answer:` line of the entry in its source document.

### The target

`<target>` is required. It accepts an epic folder, an `<epic>.epic.md`, an `<epic>.bulk.md` or an `<epic>.bulk.yaml`, relative or absolute, with either path separator. A folder named like a subcommand is written with its path: `bulker ./show --yaml`.

The folder is scanned recursively for `*.epic.md`, `*.story.md`, `*.brainstorm.md`, `*.design.md` and legacy `*.prd.md`. `__done/`, `__cancelled/`, `_done/`, `__future/`, `__chore/`, `node_modules/`, `dist/` and dotted entries are skipped at any depth. The slug of the `.epic.md` names the bulk; a folder with none is a feature standing alone, and its folder name names its bulk.

The project boundary is the nearest ancestor of the working directory carrying a `CLAUDE.md` or a `.claude/` directory. A target resolving outside it, symlinks followed, is refused before any file is read.

### Infix

The infix of a document is read from its frontmatter key `infix`, when the frontmatter parses and the value follows the rule of package `internal/infix` (ubiquitous-language.md §Identifiers). A value outside the rule is one warning and does not stop the run; a frontmatter that does not parse is reported the same way. Otherwise the infix comes from the bold marker `**Infix :**`, then from the keys of its entries; a key whose infix is outside the rule is no key (`OQ-ABCD-1` stays an ordinary line).

### Entries

An entry is a head line followed by field lines, `- <label>: <text>`, continuation lines included.

- Head: a key, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, or a legacy `Gap n` or `Open Question n`.
- Fields: `Proposition`, `Rationale`, `Rloq`, `Route`, `Answer`, and a legacy `Note`, read as an empty Answer and never rendered.

Any other `- <Word>:` line inside an entry makes its document unparsable, an old-format answer line included: it is renamed by hand. The Markdown form renders the fields in the order Proposition, Rationale, Rloq, Route, Answer.

A document whose doubts sit under a legacy heading, `## Open Questions` or `## Gaps / Open Questions`, yields no entry and is reported as a warning.

### Markdown form

The Markdown form carries the keys of the YAML form that bulker does not rebuild from the epic, each line written only when it holds a key, its value one YAML flow mapping on one line:

- `**Yaml:**`, after `**Epic:**`: `project`, `module`, then the unknown keys of the bulk.
- `- Yaml:`, before `- Answer:`: the entry's `rbc`, then its unknown keys.

A source document refuses a `- Yaml:` line like any unknown field line.

### Flags

- `--json` prints the report as one JSON object, `version: 2`. `bulk` is the Markdown form; `bulkYaml`, same shape, is the YAML form, present when the run asks for it or finds it on disk. Script against this form; the prose form is for humans.
- `--dry-run` computes the whole run and writes nothing. The report is the one the real run would have produced.
- `--if-exists` (gathering and `resolve`) returns at once when no form is on disk: exit 0, no source read, nothing written.

## Exit codes

- 0: success, a no-op run included.
- 1: usage error: unknown command or option, missing or double target, a gathering with no form and no `--if-exists`, a flag given to a command it does not apply to, any option given to `show`, a target that does not exist or is not an epic folder, an `.epic.md`, a `.bulk.md` or a `.bulk.yaml`. Also a gathering or a conversion refused: a form on disk it cannot read, a `conflict`, or an `unrepresentable` text ([BULK-FORMAT.md](BULK-FORMAT.md) §Representability). Nothing was written.
- 2: safety refusal: the target resolves outside the Claude project, or the working directory is in none.
- 3: preflight failure, `resolve` only. Nothing was written, neither a source nor a form.
- 4: I/O failure during the write phase. The report names the file that failed and lists the files already replaced. For `show`, stdout failed: stderr gives the cause in place of the report, and stdout may hold a truncated bulk.

`show` leaves stdout empty on 1 and 2, the cause on stderr.

`resolve` aborts the whole run, exit 3, when a document of the epic fails to parse, a form on disk cannot be read, the forms carry a `conflict`, or an entry to apply has no key (`no-key`), asks a question that differs from its source (`drift`) or holds an `unrepresentable` text. The fix is by hand. Gathering and `show` skip an unparsable document, report it and end at 0.

## Guarantees

The source documents are the truth and the bulk is disposable.

- Gathering is idempotent: on unchanged sources, the second run writes nothing, whatever the version of `bulker`. The Markdown form keeps its `Last update` stamp, the YAML form its `rbc`.
- `show` creates, changes and deletes no file, whatever its exit code.
- Gathering and `convert` write the forms only, deletion included. They never open a source for writing.
- Each file is written to a temporary sibling and renamed over its target.
- `resolve` makes one edit per applied entry: the empty `Answer:` line receives the bulk Answer verbatim, a multi-line YAML Answer as continuation lines. An entry with no `Answer:` line receives one as its last field line. Everything else in the file stays untouched bytes.
- A source Answer already filled is never overwritten.
- Line endings are kept per source file, CRLF included, and a BOM survives.
- The output is deterministic: sorted scans, no locale, no wall clock. The CLI passes the date in.
- A keyless entry is gathered into the Markdown form on its legacy identity, source path plus question text, never into the YAML form, and named once in the report. `resolve` refuses it. `bulker` never writes a key into a source.
- A key met in two documents of the epic is kept once, in the bulk, from the document that owns it: the epic, then the story, the design, the brainstorm, by path within a kind. Each other occurrence is dropped and named as a warning in the report.

## Development

From `go/`:

```
go test ./internal/bulker/...
```

The golden files under `testdata/` replay the round trip on a corpus of real Compound documents and on synthetic ones.
