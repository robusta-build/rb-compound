---
feature: bulker-yaml
infix: BULKERYAML
status: IMPLEMENTED
statusDate: '2026-12-19'
commit: '8c684b0'
sources: '[story](./bulker-yaml.story.md), [brainstorm](./bulker-yaml.brainstorm.md), [epic](../../frontmatter.epic.md)'
---

# Design: bulker writes the bulk in YAML 0.2 or Markdown and converts both ways

Status note: validated by boss atw

## Goal

Package `internal/bulker` gets one bulk model with two adapters, YAML 0.2 (`<slug>.bulk.yaml`) and Markdown (`<slug>.bulk.md`, today's rendering). A gathering names its forms, or takes `--if-exists` to rebuild the forms on disk without creating one; `convert` turns one form into the other, and every write reads the Answers of each form on disk and rewrites each form on disk. The YAML header fields are rebuilt from the epic at each write. The YAML form serves external clients: in `agents/`, `skills/` and `references/` only `agents/bulkman.md` names it, boss resyncs and donebot deletes the bulk without naming a form, and `harness check clean` counts `<slug>.bulk.yaml` as the bulk of its epic. Why: [story](./bulker-yaml.story.md).

## Boundaries

Zoom: the packages of module `go`. The CLI API is the executable `rbc`: its subcommand `bulker`, implemented by `bulker.Command`, and its subcommand `harness check clean`, run by `cmd/rbc/harness.go` over package `internal/harness`. Read without change, no definition: `frontmatter.Parse` (a source's `infix` and `rbc`, the epic's `epic` and `infix`), `rbcversion.Key`, `rbcversion.Current`, `infix.Valid`. Package `internal/hook` is unchanged: its audit journal is out of scope (story, Decisions).

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  bulker = package 'internal/bulker' {
    #modified
  }
  harness = package 'internal/harness' {
    #modified
  }
  frontmatter = package 'internal/frontmatter'
  rbcversion = package 'internal/rbcversion'
  infix = package 'internal/infix'
  goyaml = external 'go.yaml.in/yaml/v3'
  bulkman = external 'agent rbc:bulkman'
  boss = external 'agent rbc:boss'
  externalClient = external 'external client'
  bulkman -> cmdRbc 'CLI'
  boss -> cmdRbc 'CLI'
  externalClient -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
  cmdRbc -> harness 'library'
  bulker -> frontmatter 'library'
  bulker -> rbcversion 'library'
  bulker -> infix 'library'
  bulker -> goyaml 'library'
}
```

- CLI API of package `cmd/rbc`, subcommand `bulker` — modified

```
rbc bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]
                                         at least one of --yaml, --markdown, --if-exists
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--json] [--dry-run]       (new)
rbc bulker --help | --version
<target>     an epic folder, <slug>.epic.md, <slug>.bulk.md or <slug>.bulk.yaml (new)
<bulk file>  <slug>.bulk.md or <slug>.bulk.yaml on disk; --to names the other form
files        <slug>.bulk.yaml (YAML form), <slug>.bulk.md (Markdown form), in the epic folder
exit         0 done, 1 usage or refused gathering or conversion, 2 outside the project,
             3 preflight of resolve, 4 write
stdout       the report; --json: one object, version 2
```

`--if-exists`, on a gathering as on `resolve`: with no form on disk, exit 0 at once, no source read, nothing written. Alone on a gathering, it writes the forms on disk and creates none: a Markdown-only bulk stays without YAML file, a YAML-only bulk without Markdown file. With `--yaml` or `--markdown` and a form on disk, the gathering runs as without it.

Refusals, nothing written in every case:

- none of `--yaml`, `--markdown`, `--if-exists` on a gathering: 1, `a gathering names its form: --yaml, --markdown, or --if-exists to rebuild the forms on disk`, then the usage (no target: `no target given`, as today)
- `--yaml` or `--markdown` on `resolve` or `convert`; `--if-exists` on `convert` (`--if-exists applies to a gathering or resolve only`); `--to` missing, unknown, or the form of `<bulk file>`; `<bulk file>` not a bulk file: 1
- target outside the Claude project: 2
- a form on disk unreadable (R-BULKERYAML-29, R-BULKERYAML-43): 3 in `resolve`, 1 in a gathering or a conversion
- a 0.1 bulk, a top-level `bulkFormat` key: same codes, message `bulk format 0.1 (bulkFormat: <value>) is not read: rebuild the bulk with rbc bulker <target> --yaml`
- two different filled Answers for one entry across the forms (`conflict`): same codes
- a YAML text the Markdown cannot carry, bound for the Markdown form or a source (`unrepresentable`, R-BULKERYAML-65): same codes
- `no-key`, `drift`: 3 in `resolve`, as today
- I/O failure while writing: 4, as today

YAML form, the 0.2 template; the comments below are not written:

```yaml
rbc: 0.1.0-rc.4                    # plain, always written by bulker
project: HARBOR                    # kept, never produced
module: CRANES                     # kept, never produced
epic: "crane-watch"
infix: "CRANE_WATCH"
title: "Watch the cranes"
featureStatement: "As a dispatcher, I want…"
context: |
  First paragraph.

  Second paragraph.
reviewer: "nico"                   # unknown key, kept in place
questions:
  - source: "crane-feed/crane-feed.story.md"
    key: "OQ-CRANE_FEED-3"
    question: "Which feed wins on a tie?"
    proposition: "The newest."
    rationale: "Ties are rare."
    rloq: "true"
    route: "storyman"
    answer: "no"
    rbc: 0.1.0-rc.3
    priority: 2                    # unknown key, kept in place
```

Markdown form, today's header and entries; the two `Yaml` lines appear only when they carry a key (R-BULKERYAML-42):

```md
**Last update:** 2026-12-19
**Epic:** crane-watch
**Yaml:** {project: HARBOR, module: CRANES, reviewer: nico}

- OQ-CRANE_FEED-3: Which feed wins on a tie?
- Proposition: The newest.
- Rationale: Ties are rare.
- Rloq: true
- Route: storyman
- Yaml: {rbc: 0.1.0-rc.3, priority: 2}
- Answer: no
```

The JSON report keeps `version: 2`: `bulk` stays the Markdown form, and `bulkYaml`, same shape, is the YAML form, present when the run asks for it or finds it on disk (R-BULKERYAML-121).

Client code, `agents/bulkman.md` and `agents/boss.md`, changed by this story; an external client calls the CLI or `rbc:bulkman <epic> yaml`, and creates the YAML form:

```
"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" bulker <epic folder> --markdown --json            bulkman, rbc:bulkman <epic>
"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" bulker <epic folder> --yaml --json                bulkman, rbc:bulkman <epic> yaml
"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" bulker resolve <epic folder> --if-exists --json   boss, the Answers
"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" bulker <epic folder> --if-exists                  boss, the resync
```

- library API of package `internal/bulker` — modified

Types:

```ts
type Form = "yaml" | "markdown"; // new
type Options = {
  Version: string;   // new: "" takes rbcversion.Current(); the rbc of the YAML form
  Today: string;     // YYYY-MM-DD, the Markdown Last update
  IfExists: boolean; // Gather and Resolve: no form on disk, returns at once, exit 0
  // … Cwd, DryRun, unchanged
};
type Report = {
  Phase: "refresh" | "resolve" | "convert"; // convert is new
  Bulk: BulkOutcome;      // the Markdown form, as today
  BulkYaml?: BulkOutcome; // new, json "bulkYaml", omitted when the run neither asks for nor finds the YAML form
  Refused: RefusedEntry[]; // reasons no-key, drift, and new: conflict, unrepresentable
  // … version 2, target, exitCode, applied, pending, skipped, unparsable, warnings, followUps
};
type BulkOutcome, RefusedEntry; // unchanged
type Command = {   // implements cli.Command
  Cwd: string;     // "" reads the working directory
  Today: string;   // "" takes the current UTC date
  Version: string; // new: "" takes rbcversion.Current()
};
```

Interfaces:

```ts
interface Bulker {
  /** was Gather(target, opts); writes each form of `forms` and rewrites each form on disk; empty `forms`: the forms on disk with `IfExists`, else a usage refusal, exit 1 */
  Gather(target: string, forms: Form[], opts: Options): Report;
  /** reads every form on disk, copies the filled Answers into their sources, rebuilds or deletes each form on disk */
  Resolve(target: string, opts: Options): Report;
  /** new: writes the `to` form of the bulk of `bulkFile`, from the forms on disk and the epic, and rewrites each form on disk */
  Convert(bulkFile: string, to: Form, opts: Options): Report;
}
interface CliCommand { // cli.Command, unchanged
  Name(): string;                            // "bulker"
  Run(args: string[], stdio: Stdio): number; // parses, runs, prints the report, returns its exit code
}
```

No function throws: every outcome is `Report.ExitCode`, 0 to 4. The bulk model and its two adapters are internal code.

Client code, in package `cmd/rbc`:

```ts
import { Command as BulkerCommand } from 'internal/bulker';

const commands = [versionCommand, frontmattercmd.Command(), hookCommand, BulkerCommand(), harnessCommand, configCommand, runCommand];
return cli.Dispatch(commands, args, stdio);
```

- CLI API of package `cmd/rbc`, subcommand `harness check clean` — modified

```
rbc harness check clean [--target <path>[,<path>…]] [--classify]   usage, exit and stdout unchanged
--target <epic>   tolerates <slug>.bulk.yaml as it tolerates <slug>.bulk.md
--classify        classes <slug>.bulk.yaml `target` under such a target, else `epic:<slug>` of its epic
```

Client code: `agents/boss.md` (Phase 2 Target, the commit of §Resolve, §Prepare), which names no form of the bulk.

- library API of package `internal/harness` — modified

```ts
type CleanState, DirtyPath; // unchanged

interface Harness {
  /** tracked paths that differ from HEAD, minus the Compound documents of the targets; <slug>.bulk.yaml is one (new) */
  CheckClean(dir: string, ...targets: string[]): string[];
  /** each dirty tracked path with its class; <slug>.bulk.yaml takes the class of a Compound document (new) */
  ClassifyClean(dir: string, ...targets: string[]): CleanState;
}
```

Errors unchanged: a directory outside a git repository, a target that is none of a story file, an epic file, an epic folder.

Client code, in package `cmd/rbc`:

```ts
import { CheckClean } from 'internal/harness';

const paths = CheckClean(c.dir(), ...targets);
```

Outside the figure, in package `agents` of the plugin:

- CLI API of package `agents`, agent `rbc:bulkman` — modified

```
rbc:bulkman <epic>           gathers into the Markdown form (--markdown)
rbc:bulkman <epic> yaml      gathers into the YAML form (--yaml), new
rbc:bulkman resolve <epic>   unchanged, reads each form on disk
```

Client code: the human, an external client.

## Technical Constraints

- Go 1.23, `go.yaml.in/yaml/v3` v3.0.6, already in `go/go.mod`. The YAML form is read and written as `yaml.Node` trees: key order and scalar style are set per node, never through a Go map.
- Checked on v3.0.6: no line wrapping of long scalars; a `!!str` node with no style writes `no`, `on`, `yes`, `y`, `off` plain, strings for YAML 1.2 and booleans for a YAML 1.1 reader; a literal style asked for a one-line text still writes a block; a literal block that cannot hold the text (a space before a line break, a control character) falls back to double quotes; invalid UTF-8 cannot be written as `!!str` (encoder error); decoding into a `yaml.Node` keeps repeated keys, anchors, aliases and tags without error.
- Block scalars are never typed implicitly, under YAML 1.1 or 1.2.
- The Markdown entry grammar (`grammar.go`, `entries.go`) splits lines on LF and CR only, and its line patterns stop at U+2028 and U+2029: R-BULKERYAML-65.
- `rbcversion.Current()` is `0.0.0-dev` under `go test`: a test of another version sets `Options.Version` or `Command.Version`.
- Both forms are written LF, through the existing temporary sibling and rename.

## Requirements

Forms and commands:

- R-BULKERYAML-01: A gathering writes the forms named by `--yaml`, `--markdown` or both, and every form on disk (R-BULKERYAML-02); `--if-exists` alone names none and writes only the forms on disk. With none of the three options it is refused with exit 1 before any file is read, the message naming the three (AC-BULKERYAML-8). The hidden alias `refresh` follows the same rule.
- R-BULKERYAML-02: Every write of bulker, gathering, conversion or resolve, reads every form on disk before writing anything, then writes the forms asked and every form on disk. A form is written only when its bytes change, its stamps aside (R-BULKERYAML-27, R-BULKERYAML-45). Any refusal of §Boundaries writes nothing.
- R-BULKERYAML-03: Each form is deleted, or not created, when it would hold no entry: a YAML form whose remaining entries are all keyless is deleted while the Markdown form keeps them.
- R-BULKERYAML-04: `--if-exists`, on a gathering as on `resolve`, returns exit 0 at once when no form is on disk: no source read, nothing written, `bulk`, and `bulkYaml` when `--yaml` is named, reported `none`. Without it, with no form on disk, `resolve` gathers into the Markdown form, as today, and never creates the YAML form. `--if-exists` on `convert` is a usage error, exit 1.
- R-BULKERYAML-05: `convert` builds its model from every form on disk, `<bulk file>` included, reads the epic for the header fields and no source document, writes the `--to` form and rewrites every other form on disk.
- R-BULKERYAML-06: `<target>` accepts `<slug>.bulk.yaml` as it accepts `<slug>.bulk.md`; the slug, the epic folder and the project boundary are resolved as today.
- R-BULKERYAML-07: The bulk has one model in package `bulker`, internal; the YAML adapter and the Markdown adapter each parse and render it. `render.go`, `bulkparse.go` and the bulk side of `grammar.go` become the Markdown adapter.

YAML form:

- R-BULKERYAML-21: `<slug>.bulk.yaml` is one YAML 1.2 document, LF, indented by two spaces, with no `---` marker, comment, anchor, alias or tag. Top-level order: `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, the unknown keys in their read order, `questions`. A field bulker cannot fill is absent.
- R-BULKERYAML-22: An entry carries, in order: `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route`, `answer`, `rbc`, then its unknown keys in their read order. A text field is present when its line is in the entry, an empty line giving `""`; `answer` only when filled; `rbc` only when the source document has one, with no warning otherwise.
- R-BULKERYAML-23: `rbc` is a plain scalar. Every other value bulker writes is a string: one line in double quotes, several lines in a literal block with the chomping and indentation indicators the text needs, double quotes when the encoder refuses the block. `no`, `on`, `2026`, `1e10` and `null` stay strings for any YAML reader.
- R-BULKERYAML-24: The value of a field is the text after its separator, minus one leading space when there is one, then its continuation lines, joined by LF; the question is the head line's text after the key, likewise. `rloq` is that text (`"true"`), never a boolean. `source` is the path the Markdown heading records: relative to the bulk, forward slashes.
- R-BULKERYAML-25: Entries follow the order of the Markdown form. A keyless entry never enters the YAML form, nor an entry with a text that is not valid UTF-8; each is named once in the report, by the warning a keyless entry gets today, extended with `left out of the YAML form` when the run writes that form.
- R-BULKERYAML-26: The reading is lenient. A text field reads as the text of its scalar whatever tag YAML resolves (`answer: 2026` reads `2026`); a `!!null` reads absent. `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context` and the unknown keys are never checked: absent, of another type or of another version, they read without error, refusal or warning, and no version is compared.
- R-BULKERYAML-27: `rbc` is written with `Options.Version` at each write of the YAML form. The comparison that decides the write reads the file with its own `rbc`, so a run with nothing else to change writes nothing, whatever its version, and `rbc` keeps the version of the last write (AC-BULKERYAML-3).
- R-BULKERYAML-28: `project`, `module` and the unknown keys, of the bulk or of an entry, keep their YAML value, type included; their presentation may change between the forms. Aliases are expanded, anchors and tags dropped. bulker never validates nor produces `project` or `module`.
- R-BULKERYAML-29: A YAML form is unreadable when it is not YAML, repeats a key in one mapping, has a root that is not a mapping, has no `questions` sequence of mappings, has an entry without `source`, `key` or `question`, a text field that is not a scalar, a `key` outside the entry key grammar, or a `key` twice. A top-level `bulkFormat` key is the 0.1 refusal.

Markdown form:

- R-BULKERYAML-41: Gathered from the sources, the Markdown form is rendered as today: header, synthesis, sections, entries, separators and texts byte for byte. The reference files of `testdata/golden`, `testdata/resolve` and `testdata/synthetic`, reports included, stay byte for byte, the tests adding `--markdown` to their gatherings (AC-BULKERYAML-7); `testdata/cli` follows the new usage (AC-BULKERYAML-8).
- R-BULKERYAML-42: The Markdown form carries what bulker does not rebuild from the epic, only when present: a `**Yaml:**` line after `**Epic:**` with `project`, `module` and the unknown keys of the bulk, in that order; a `- Yaml:` line after Route and before Answer with the entry's `rbc`, then its unknown keys. Each value is one YAML flow mapping on one line.
- R-BULKERYAML-43: The `Yaml` lines are read in the bulk only: a source document still refuses a `- Yaml:` line as an unrecognised field line. A `Yaml` value that is not a flow mapping makes the Markdown form unreadable, like any line the bulk grammar refuses today.
- R-BULKERYAML-44: Parsing then rendering a Markdown form bulker wrote gives the same bytes: the parse keeps the `Last update`, the epic slug, the `# Epic` infix, the `## Story` names, the separators and the raw texts. Rendered from the YAML form alone, the `# Epic` infix is `infix`, else the infix of the first key; a `## Story` name is the infix of the first key of its group; a field line is `- <Label>:`, then one space and the first line when it is not empty.
- R-BULKERYAML-45: `Last update` keeps its stamp when nothing else changes, as today; a Markdown form created from the YAML takes the run's date.

Answers across the forms and resolve:

- R-BULKERYAML-61: An entry is the same across the forms by its key; a keyless entry, which only the Markdown form holds, by its source path and question text.
- R-BULKERYAML-62: An Answer filled in one form is kept. Filled in both and equal once surrounding whitespace is trimmed, the Markdown text is kept; different, the run is refused (`conflict`).
- R-BULKERYAML-63: When both forms carry an entry, its texts and `source` come from the Markdown form, and the unknown keys and `project`, `module` are the union of both, the YAML value winning on a difference. In a gathering and in the rebuild of `resolve`, texts and entry `rbc` come from the sources, as today; in a conversion, from the forms.
- R-BULKERYAML-64: `resolve` applies the filled Answers of the merged forms. Its preflight checks, before any write: the forms readable, no `conflict`, then `no-key`, `drift` (question values compared) and `unrepresentable` on each entry to apply; one edit per entry, as today. The line written is the raw Markdown text when the Answer comes from the Markdown form, else one space and the YAML value, its line breaks giving continuation lines, under the separator the source line already has.
- R-BULKERYAML-65: A YAML text bound for the Markdown form or a source loses its trailing line breaks; one that still holds a blank line, a line the entry grammar reads (an entry head, a field line, a `- Word:` line, a heading), a CR, U+2028 or U+2029 is refused (`unrepresentable`). A run that writes only the YAML form never refuses it. `go/internal/bulker/BULK-FORMAT.md` states this rule for external clients.
- R-BULKERYAML-66: A source Answer already filled wins and is never replaced: the entry leaves both forms and is reported `answered-in-source` when the bulk Answer differs, as today.

Epic header fields:

- R-BULKERYAML-81: The epic is the `.epic.md` the target resolves to today. `epic` is its frontmatter key `epic`, else the slug of its file; `infix` is its infix read as for a source (frontmatter, bold marker, first key), absent when none. Its frontmatter is never embedded.
- R-BULKERYAML-82: A folder with no epic writes no `epic`, `title`, `featureStatement` nor `context`, with no error or warning; `infix` is then the infix of `<slug>.story.md` when the folder has one, absent otherwise.
- R-BULKERYAML-83: `title` is the first level-1 heading of the epic body, outside fenced blocks: the text after `Epic :` or `Epic:`, the whole text when it has no such prefix, trailing spaces trimmed; `# Epic` alone, or no heading, gives no `title`.
- R-BULKERYAML-84: `featureStatement` is the body of `## Feature Statement`, else of `## Epic`; `context` the body of `## Context`, else of `## Contexte & architecture cible` or `## Context & target architecture`. A body runs from the line after its heading to the next level-1 or level-2 heading outside a fenced block, leading and trailing blank lines dropped, lines joined by LF; empty, it is absent. The new title wins when the epic carries both.
- R-BULKERYAML-85: The legacy titles appear in Go only in this reader and in the Go test data: the exception to AC-EPICSECTIONS-4 that R-EPICSECTIONS-61 leaves to this story.

Report:

- R-BULKERYAML-121: The report stays `version: 2`: `bulk` names the Markdown form as today, `bulkYaml`, same shape, the YAML form when the run asks for it or finds it on disk, omitted otherwise, `phase` is `convert` for a conversion, `refused` takes `conflict` and `unrepresentable`, in a refused gathering or conversion too. The prose report adds `bulk yaml: <action> (<path>)` under `bulk:` in the same case.
- R-BULKERYAML-122: An unreadable YAML form and the 0.1 refusal are reported in `unparsable`, path and line, as an unreadable Markdown form is today.

Distributed files:

- R-BULKERYAML-141: In `agents/`, `skills/` and `references/`, only `agents/bulkman.md` names the YAML form or `<slug>.bulk.yaml`: `rbc:bulkman <epic>` gathers with `--markdown`, `rbc:bulkman <epic> yaml` with `--yaml`. `agents/boss.md` applies the Answers with `rbc bulker resolve <epic folder> --if-exists` and resyncs with `rbc bulker <epic folder> --if-exists`, naming no form, and commits the bulk whatever its forms; `agents/donebot.md` deletes every `<slug>.bulk.*` of the epic it archives, without the Go. Every call of `rbc bulker` that gathers, in `agents/`, `skills/`, `references/`, `README.md` and `go/`, names its form or `--if-exists`.
- R-BULKERYAML-142: The README of the repository, in a section for external clients, `go/internal/bulker/README.md` and `go/internal/bulker/BULK-FORMAT.md` describe the YAML form and its two accesses, `rbc:bulkman <epic> yaml` and `rbc bulker <epic> --yaml`. They, the usage and messages of `bulker`, and every passage the story writes name no specific client tool and no other project.
- R-BULKERYAML-143: `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md` and `rb-compound.archi.md` list `rbc bulker` as §Boundaries states (the forms, `--if-exists`, `convert`, `<slug>.bulk.yaml` as a target); the implementation updates them, docman does not.

Harness:

- R-BULKERYAML-161: `harness check clean` counts `<slug>.bulk.yaml` as a Compound document, like `<slug>.bulk.md`: an epic target of `--target` tolerates it, `--classify` classes it `target` under such a target, else `epic:<slug>` of the epic above it. The suffixes of the Compound documents in package `internal/harness` gain `.bulk.yaml`; nothing else of `check clean` changes.

## Acceptance Criteria

- AC-BULKERYAML-1 : Given les entrées en attente d'un epic, When `rbc bulker <epic> --yaml` tourne, Then il écrit `<epic>.bulk.yaml` dans le dossier de l'epic, un document YAML 1.2 sans anchor, alias ni tag, plat (tous les champs au premier niveau, dans l'ordre `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions`), dont bulker écrit `rbc` (la version de l'exécutable, AC-VERSIONKEY-1), `epic`, `infix`, `title`, `featureStatement` et `context` à partir de l'epic (sans y embarquer son frontmatter ; `featureStatement` et `context` pris du nouveau titre de section, sinon de l'ancien, absents quand l'epic n'a ni l'un ni l'autre), et, par entrée, `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route` (seulement quand l'entrée porte une ligne Route), `answer` (absent tant que la question est en attente) et `rbc` (la valeur de la clé `rbc` du document source, absente sans avertissement quand il n'en a pas) ; avec `--markdown` il écrit `<epic>.bulk.md` sous son en-tête actuel, avec les mêmes entrées et, seulement quand ils sont présents, les champs que bulker ne reconstruit pas depuis l'epic (`project`, `module`, clés inconnues, `rbc` d'une entrée) ; avec les deux options, les deux fichiers
- AC-BULKERYAML-3 : Given un bulk YAML 0.2, complété par Skyscraper (`project` et `module`, infixes en majuscules, underscores permis, champs connus de bulker) ou portant d'autres clés inconnues, au niveau du bulk ou d'une entrée, When `rbc bulker` le convertit en Markdown puis le reconvertit en YAML (et inversement), ou le rassemble à nouveau après le changement d'une source, Then question, Proposition, Rationale, Rloq, Route et Answer sont inchangées, octet pour octet, `project` et `module` sont conservés avec leur valeur, les clés inconnues aussi avec leur valeur sans erreur ni avertissement, celles d'une entrée tant qu'elle reste au bulk, le `rbc` de chaque entrée reste tel quel, absent compris, `rbc` en tête est réécrit avec la version de bulker quand le fichier change, et un second passage n'écrit rien, même par un bulker d'une autre version, `rbc` gardant la version de la dernière écriture
- AC-BULKERYAML-5 : Given un bulk aux Answers remplies, sous forme YAML, Markdown ou les deux sur disque, When `rbc bulker resolve <epic>` tourne, Then chaque Answer est copiée dans la ligne `Answer:` vide de sa source, comme aujourd'hui (préflight sans écriture, code 3, rapport `version: 2`, une seule édition par entrée), une Answer remplie dans une forme et vide dans l'autre comprise, puis les formes présentes sur disque sont reconstruites, ou supprimées quand plus aucune entrée n'y reste ; un rassemblement ou une conversion lit de même les Answers de chaque forme sur disque et réécrit chaque forme présente en plus de celle demandée, sans perdre une Answer tapée dans l'autre
- AC-BULKERYAML-6 : Given les cas limites, When ils sont rejoués, Then une entrée sans clé reste dans le Markdown comme aujourd'hui, signalée une fois au rapport, et n'entre pas dans le YAML, une conversion vers le YAML l'écartant en la nommant ; une question, une Proposition ou une Answer qui se lit en YAML comme un booléen, un nombre, une date ou null (`no`, `on`, `2026`, `1e10`, `null`) revient à l'identique, relue par un parseur YAML ; un YAML invalide est refusé sans qu'aucune source ne soit écrite ; une Answer déjà remplie dans la source l'emporte sur celle du bulk, jamais remplacée en silence ; quand les deux formes sont sur disque, des Answers remplies différentes pour une même entrée arrêtent l'écriture sans rien écrire, et une forme seule se lit sans condition ; un bulk 0.1 de Skyscraper (`bulkFormat: 1`) est refusé avec un message qui nomme ce format ; chaque refus sort en code 3 dans `resolve` (préflight, rien d'écrit) et en code 1 dans un rassemblement ou une conversion, comme un rassemblement sur un bulk illisible aujourd'hui ; un dossier de feature seul, sans epic, rassemblé en YAML, donne un bulk sans `epic`, `title`, `featureStatement` ni `context`, sans erreur ni avertissement ; un bulk ou une entrée sans `rbc`, sans `project`, `module`, `epic`, `infix`, `title`, `featureStatement` ou `context`, ou d'une autre version, se lit et se convertit sans erreur, refus ni avertissement ; la version n'est jamais comparée, des versions différentes se mélangent
- AC-BULKERYAML-7 : Given le corpus gelé de `testdata/`, When bulker le rassemble en Markdown, en YAML ou le convertit, Then le rendu Markdown actuel reste identique octet pour octet et aucun fichier de référence ne change ; les deux formes gardent les règles du rassemblement (une clé présente dans deux documents n'est gardée qu'une fois, selon le rang epic, story, design puis brainstorm, avec un avertissement de doublon ; une ligne de trace `- <key> — <question> → story`, sous `## Questions reportées` / `## Moved questions` d'un brainstorm, n'est pas une entrée) ; chaque conversion passe par une sous-commande de `rbc`
- AC-BULKERYAML-8 : Given le bulk d'une epic sur disque sous une forme ou les deux, When boss applique ses Answers puis le resynchronise après ses resolves, par des appels de `rbc bulker` qui ne nomment aucune forme (`rbc bulker <epic> --if-exists`), ou que donebot archive l'epic, Then au resync chaque forme présente est reconstruite et aucune n'est créée (un bulk en Markdown seul reste sans fichier YAML, un bulk en YAML seul sans fichier Markdown), sans forme sur disque rien n'est écrit et la sortie est 0, une forme YAML suivie par git, remplie par un client externe ou reconstruite par le resync, est tolérée et commitée par boss comme la forme Markdown, et l'archivage ne laisse aucune forme du bulk sur disque ; lancée sans `--yaml`, `--markdown` ni `--if-exists`, `rbc bulker <epic>` échoue par une erreur d'usage (code 1) qui nomme les trois options et n'écrit aucun fichier
- AC-BULKERYAML-9 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/` après la story, When on les lit, Then dans `agents/`, `skills/` et `references/`, seul `agents/bulkman.md` nomme la forme YAML du bulk ou `<epic>.bulk.yaml` (`rbc:bulkman <epic>` rassemble en Markdown, `rbc:bulkman <epic> yaml` en YAML) ; chaque appel de `rbc bulker` qui rassemble nomme sa forme ou `--if-exists` ; le README du dépôt, dans une section pour les clients externes, `go/internal/bulker/README.md` et `go/internal/bulker/BULK-FORMAT.md` décrivent la forme YAML et ses deux accès, `rbc:bulkman <epic> yaml` et `rbc bulker <epic> --yaml`, et, comme tout passage que la story écrit, ne nomment ni outil client précis ni autre projet ; hors `headers.md` et des jeux d'essai Go, les anciens titres d'epic n'apparaissent que dans le code de bulker qui les lit de façon tolérante, l'exception à AC-EPICSECTIONS-4 que R-EPICSECTIONS-61 laisse à cette story

Edge cases to test:

- Both forms on disk, an Answer filled in the YAML and empty in the Markdown: `resolve` copies it, then rebuilds or deletes both forms.
- Both forms on disk, two different filled Answers for one entry: `resolve` exits 3, a gathering or a conversion exits 1, no file written.
- Both forms on disk, every entry answered: `resolve` deletes both files.
- An external client added `project`, `module` and other keys, at bulk and entry level: a regather after a source change keeps them, an entry's keys leaving with the entry.
- Answers `no`, `on`, `2026`, `1e10`, `null`: written in double quotes, read back as the same text.
- A source line `- Proposition : …` gathered in Markdown, converted to YAML, the Markdown deleted, converted back: the line returns as `- Proposition: …`, its text unchanged.
- A YAML Answer ending with a line break is copied without it; one holding a blank line is refused `unrepresentable`, no file written.
- An epic with the new section titles, the legacy ones, both, or neither; an epic titled `# Epic` alone; a feature folder with no epic.
- A bulker of another version over an unchanged bulk: nothing written, `rbc` keeps the last writer's version.
- A 0.1 bulk (`bulkFormat: 1`): refused naming the format, exit 3 in `resolve`, 1 in a gathering or a conversion.
- A YAML form with an entry without `key`, or a key repeated in one mapping: refused as unreadable, no source written.
- A keyless entry gathered with `--yaml --markdown`: in the Markdown form only, named once in the report; a conversion of the YAML back to Markdown keeps it, the Markdown form being on disk.
- An epic whose remaining entries are all keyless, gathered with `--yaml`: no YAML file.
- A resync `rbc bulker <epic> --if-exists` over a bulk only in Markdown: no YAML file appears; over a bulk only in YAML: no Markdown file appears; over a bulk whose entries are all answered in their sources: each form deleted.
- `rbc bulker <epic> --if-exists`, and `--yaml --if-exists`, with no form on disk: exit 0, nothing written.
- A tracked `<slug>.bulk.yaml` modified by an external client: `harness check clean --target <epic>` exits 0, `--classify` classes it `target`, and without `--target` `epic:<slug>`.

## Dependencies

- Depends on: `answer-resolve` (DONE, the `answer` name), `version-key` (SUBMITTED, `internal/rbcversion` in place). Reads the section titles of `epic-sections` (SUBMITTED) without depending on it.
- Blocks: an external client's reading of the YAML form, through `go/internal/bulker/BULK-FORMAT.md`.
