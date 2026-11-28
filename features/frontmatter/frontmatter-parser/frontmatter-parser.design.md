---
lastUpdate: '2026-11-28'
feature: frontmatter-parser
infix: FRONTPARSER
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: 'a2c99ff'
sources: '[story](./frontmatter-parser.story.md), [brainstorm](./frontmatter-parser.brainstorm.md), [epic](../frontmatter.epic.md), [frontmatter-go design](../frontmatter-go/frontmatter-go.design.md), [schema reference](../../../skills/compound-routine/references/frontmatter.md)'
---
# Design: reading and writing the frontmatter in Go


## Goal

Package `internal/frontmatter` of module `go` turns a document text into its metadata, its body and the list of repaired lines, and back. It reads strict YAML through `go.yaml.in/yaml/v3`, falls back to a line-by-line `key: value` read, and never opens a file. The executable registers the subcommand `frontmatter`, which prints its usage until `frontmatter-migrate` adds `migrate` and `check`; the skill `rb-compound:frontmatter` documents its launch. Why: [story](./frontmatter-parser.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`.

  cmd/rb-compound [modified]       bulker, hook, migrate, check
        │ library                  [later stories]
        ↓                                 │ library
  internal/cli                            ↓
                                internal/frontmatter [new]
                                          │ library
                                          ↓
                                go.yaml.in/yaml/v3 [new dependency]
```

`cmd/rb-compound` does not import `internal/frontmatter` in this story: the subcommand prints its usage only. `internal/frontmatter` imports neither `internal/cli` nor any other package of the module (brainstorm §11).

`Meta` is an ordered list of entries, not the `map[string]string` of the epic sketch nor the `Partial<Record<Key, string>>` of the frontmatter-schema design: decision D25 of [decisions-and-questions.md](../decisions-and-questions.md) (Gap-FRONTPARSER-1 of the brainstorm). The story's `Codec` sketch becomes two package functions, `Parse` and `Stringify`, and a `Document` carrying the layout the write needs. `Schema` and `DocKind`, which the frontmatter-schema design assigns to this story, are implemented by `frontmatter-migrate` next to `check`, their only client: this package knows no document kind.

### library API of package `internal/frontmatter` in module `go` — new

Client code: packages `bulker` and `hook`, commands `migrate` and `check` (stories of batch B4).

Types:

```go
// Entry is one key of the block. Value is the text of the scalar as written, unquoted.
type Entry struct {
	Key   string
	Value string
	Raw   string // source line of an unknown key read without repair, written back as is; "" otherwise
}

type Meta []Entry // read order; one entry per key

// Document is a text split around its frontmatter.
type Document struct {
	Meta Meta
	Body string // every byte after the closing `---` line, unchanged
	// … unexported layout read: BOM present, line ending of the block, closing line without line ending
}

type RepairKind string // "repaired", "comment", "repeated-key", "blank", "empty-value"

// Repair is a block line the read repaired or dropped.
type Repair struct {
	Line int    // 1-based in the file, the opening `---` is line 1, the BOM counts for nothing
	Text string // the source line, without its line ending
	Kind RepairKind
}

type Reason string // "unclosed-block", "not-key-value", "structured-value", "unsupported-yaml"

// LineError is the only error of Parse; it implements error.
type LineError struct {
	Line   int
	Text   string
	Reason Reason
}
```

Functions:

```go
// Parse never writes, never opens a file; err is a *LineError.
func Parse(text string) (doc Document, repairs []Repair, err error)

// Stringify fails on a Meta it cannot write as one block: a key outside the key grammar,
// a repeated key, a value holding a line break.
func Stringify(doc Document) (string, error)

// Keys returns the 14 known keys in writing order (frontmatter.md §Writing).
func Keys() []string

// Get returns the value of key; false when absent.
func (m Meta) Get(key string) (string, bool)
// Set replaces the value in place and clears Raw, or appends; an empty value deletes. Used like append.
func (m Meta) Set(key, value string) Meta
// Delete removes the given keys. Used like append.
func (m Meta) Delete(keys ...string) Meta
```

Client code, in the command `migrate` (frontmatter-migrate):

```go
import "github.com/robusta-build/rb-compound/go/internal/frontmatter"

doc, repairs, err := frontmatter.Parse(text)
if err != nil {
	return err // names the line: "line 4: structured-value: tags:"
}
doc.Meta = doc.Meta.Set("status", "SUBMITTED").Delete("branch")
out, err := frontmatter.Stringify(doc)
```

Reading rules, both passes:

- Block: after an optional UTF-8 BOM, line 1 is exactly `---`, closed by the next line that is exactly `---`. A line 1 other than `---` means no frontmatter: empty `Meta`, the whole text after the BOM as `Body`.
- Strict pass first: the block is decoded into the library's node tree, never into a typed value; a value is the node's `Value`. When the library rejects the block, the line pass reads each line alone.
- A key is a letter followed by letters, digits, `_` or `-`. Known keys are the 14 of `Keys()`, whatever the document kind: a schema key outside its document's kind (`epic` in a story) is read and written as a known key. Any other key is unknown.
- A line of the line pass that YAML reads alone as the same `key: value` is not reported. Otherwise it is split at its first `:`, the key before, the value after, trimmed and unquoted, and reported `repaired`.

Errors of `Parse`, each naming one line; a failed read returns no repair:

- `unclosed-block`: line 1 is `---` and no closing `---` follows. Line 1.
- `not-key-value`: a block line without `:`, or whose text before the first `:` is not a key. No other repair is applied.
- `structured-value`: a sequence, a mapping, a block scalar (`|`, `>`), a value continued on an indented line, a value whose text holds a line break. The key's line.
- `unsupported-yaml`: an anchor, an alias or an explicit tag. The key's line.

Guarantees:

- `Parse` is pure: same input, same output, no global state, safe for concurrent use. `Body` is a substring of the input, never validated as UTF-8.
- `Parse(Stringify(doc))` gives back the same `Meta` and `Body`, with no repair.
- `Stringify(Parse(t))` equals `t` byte for byte when `t` holds a canonical frontmatter: known keys in order and in canonical quoting, then unknown keys.

### CLI API of executable `rb-compound` in module `go` — modified

Client code: Nicolas through the skill, `frontmatter-migrate` which adds the commands.

- `frontmatterCommand` in `cmd/rb-compound`, a `cli.Command` named `frontmatter`, registered after `version`. `internal/cli` is unchanged.
- `rb-compound frontmatter [args]`: stderr `usage: rb-compound frontmatter <command>` and the line `no command in this version`, exit 1, nothing on stdout. An argument is named first as `rb-compound frontmatter: unknown command "<arg>"`, as `cli.Dispatch` does for subcommands.
- The top-level usage lists `version, frontmatter`.

### Skill `rb-compound:frontmatter` — new

File `skills/frontmatter/SKILL.md`, written by docman from the story's documentation plan.

- Launch, entry file named directly, run by the Bash tool or the PowerShell tool, no script choosing the binary:
  - macOS, Linux: `"${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound" frontmatter`
  - Windows: `& "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe" frontmatter`
- Today: the subcommand prints its usage and exits 1; `migrate` and `check` are not delivered.

## Technical Constraints

- `go.yaml.in/yaml/v3` v3.0.6 (2026-10-13, latest on the Go proxy), `go 1.16` in its `go.mod`: compiles with the pinned `go1.23.2`. First dependency outside the standard library; `go.mod` and `go.sum` committed. The build needs the module cache or the proxy once.
- Behaviour of the node tree, measured on v3.0.6 on 2026-11-28, which the reader must make up for:
  - A repeated key is accepted, only a decode into a map rejects it: the reader detects repetition itself.
  - A plain value continued on an indented line folds into one value (`x y`) with no error: the reader detects the continuation line itself.
  - Comments hang on the nodes (`HeadComment`, `LineComment`) without their own line number: comment lines are reported from the lines of the block.
  - `Value` of a plain scalar is its text whatever the resolved tag (`!!int`, `!!null`, `!!timestamp`): `1e10234`, `no`, `null`, `2026-11-28` come back as written.
  - `a: foo:` and an unquoted `sources: [story](./a.md), [b](b.md)` are syntax errors: they go through the line pass.
  - Node line numbers count from the first line of the block, one less than the file line.
- `.gitattributes` sets `go/** text eol=lf`: a CRLF fixture file under `go/` would be normalised at checkout. CRLF and BOM fixtures are Go string literals, never `testdata/` files.
- `go.mod`, `go.sum` and the new sources change the fingerprint of `cmd/build`: `go/bin/` is rebuilt and committed, `go run ./cmd/build check` exits 0 at submit (frontmatter-go design).
- Only macOS runs here; Windows line endings are covered by the fixtures, the Windows launch is not run.

## Requirements

Read:

- R-FRONTPARSER-01: `Parse` reads a block opened by line 1 `---`, after an optional BOM, and closed by the next `---` line; `Body` is every byte after the closing line, unchanged.
- R-FRONTPARSER-02: A text whose line 1 is not `---` gives an empty `Meta`, its whole text after the BOM as `Body`, and no repair.
- R-FRONTPARSER-03: An opening `---` with no closing `---` fails with `unclosed-block` on line 1.
- R-FRONTPARSER-04: The strict pass decodes the block into the node tree; every value is the text of its scalar as written, quoted values unquoted, never a decoded type.
- R-FRONTPARSER-05: Entries keep read order; an unknown key read without repair keeps its source line in `Raw`.
- R-FRONTPARSER-06: An empty value reads as an absent key: no entry.
- R-FRONTPARSER-07: A structured value fails with `structured-value`, an anchor, alias or tag with `unsupported-yaml`, both on the key's line, in the strict pass and in the line pass.
- R-FRONTPARSER-08: `Parse` writes nothing, opens no file and holds no state.

Repair:

- R-FRONTPARSER-21: When the strict pass fails, each block line is read alone; a line YAML does not read as the same `key: value` is split at its first `:` and reported `repaired`.
- R-FRONTPARSER-22: A line without `:`, or whose text before the first `:` is not a key, fails with `not-key-value` naming it, and the read applies no other repair.
- R-FRONTPARSER-23: For a repeated key the first value wins; each later line is reported `repeated-key`.
- R-FRONTPARSER-24: A comment line is dropped and reported `comment`; a trailing ` #` comment outside quotes is removed from the value and its line reported `comment`.
- R-FRONTPARSER-25: A blank line is dropped and reported `blank`; an empty-value line is dropped and reported `empty-value`.
- R-FRONTPARSER-26: Each repair carries its file line number and its source text without line ending; repairs come in line order.

Write:

- R-FRONTPARSER-41: `Stringify` writes the known keys in the order of `Keys()`, then the unknown keys in `Meta` order; an entry with `Raw` is written as `Raw`, any other as `key: value`.
- R-FRONTPARSER-42: A value is single-quoted, an inner `'` doubled, always for `lastUpdate`, `statusDate`, `commit`, `branch` and `sources`; for another key when its plain form starts with an indicator (`-?:,[]{}#&*!|>'"%@` or a backtick), contains `: ` or ` #`, ends with `:`, or starts or ends with a space.
- R-FRONTPARSER-43: An empty `Meta` writes no block: the BOM if read, then `Body`.
- R-FRONTPARSER-44: `Parse(Stringify(doc))` returns the same `Meta` and `Body` and no repair; `Stringify(Parse(t))` equals a canonical `t` byte for byte.
- R-FRONTPARSER-45: `Stringify` fails, writing nothing, on a key outside the key grammar, a repeated key or a value holding a line break.

Line endings and BOM:

- R-FRONTPARSER-61: The BOM is written back when it was read, and only then.
- R-FRONTPARSER-62: The block is written with the line ending of the opening `---` read; without a block read, with the first line ending of `Body`, LF when `Body` has none.
- R-FRONTPARSER-63: A closing `---` read as the last line without a line ending gives an empty `Body`, and is written back without a line ending while `Body` stays empty.

Executable, skill and build:

- R-FRONTPARSER-81: `rb-compound frontmatter`, with or without arguments, prints its usage on stderr and exits 1.
- R-FRONTPARSER-82: The skill `rb-compound:frontmatter` gives the launch command of each OS, naming the entry file directly, and states what the subcommand does today.
- R-FRONTPARSER-83: `go.yaml.in/yaml/v3` v3.0.6 is the module's only dependency outside the standard library, imported by `internal/frontmatter` only; `go/bin/` is rebuilt with it.

## Acceptance Criteria

- AC-FRONTPARSER-1 : Given un document dont l'en-tête est un frontmatter valide, When on le lit, Then on obtient les clés connues comme texte (un sha `1e10234`, une branche `no` ou `null`, une date, reviennent tels qu'écrits), les clés inconnues, et le corps inchangé octet pour octet
- AC-FRONTPARSER-2 : Given des métadonnées lues, When on les réécrit, Then les clés connues suivent l'ordre du schéma, suivies des clés inconnues dans leur ordre de lecture et telles qu'écrites ; `lastUpdate`, `statusDate`, `commit`, `branch` et `sources` sont toujours entre apostrophes simples, une autre valeur seulement quand `frontmatter.md` §Writing l'exige ; relire le résultat redonne les mêmes métadonnées
- AC-FRONTPARSER-3 : Given un frontmatter mal formé (`status:ACTIVE`, valeur non quotée contenant `: `, YAML invalide, clé répétée, ligne `# commentaire`, commentaire en fin de valeur `status: ACTIVE # old`), When on le lit, Then les lignes réparables sont lues, la première valeur d'une clé répétée gagne, le commentaire est écarté de la valeur, et chaque ligne touchée ou écartée est rapportée avec son numéro et son texte d'origine, sans rien écrire ; une ligne sans deux-points fait échouer la lecture en la nommant, sans autre réparation
- AC-FRONTPARSER-4 : Given une valeur structurée (liste, objet, valeur sur plusieurs lignes), dans un bloc valide ou déjà mal formé, When on lit le document, Then la lecture échoue en nommant la ligne, au lieu de la déformer
- AC-FRONTPARSER-5 : Given un fichier avec fins de ligne CRLF ou un BOM, y compris un frontmatter CRLF suivi d'un corps LF, When on le lit puis le réécrit, Then le corps, les fins de ligne et l'absence ou la présence du BOM sont conservés, et le frontmatter écrit reprend les fins de ligne du frontmatter lu ; sur un fichier sans frontmatter, le bloc ajouté prend la première fin de ligne du corps, LF si le corps n'en a pas
- AC-FRONTPARSER-6 : Given le skill `rb-compound:frontmatter`, When un utilisateur sous macOS, Linux ou Windows le charge, Then il y lit la commande de lancement de l'exécutable pour son OS, sans shell, et ce que la sous-commande fait aujourd'hui
- AC-FRONTPARSER-7 : Given les cas limites métier, When ils sont rejoués, Then un fichier sans frontmatter donne des métadonnées vides et son corps entier, et une écriture l'ajoute en tête ; une première ligne `---` sans bloc valide et refermé est une erreur nommant la ligne, jamais une règle horizontale ni un corps avalé ; un `---` de fermeture en dernière ligne sans saut de ligne donne un corps vide et la réécriture n'ajoute aucun saut de ligne ; une valeur vide se lit comme une clé absente ; un statut hérité (`LANDED`, `READY`) est gardé tel quel ; relire puis réécrire un frontmatter déjà canonique ne change aucun octet

AC-FRONTPARSER-1 to 5 and 7 are table-driven unit tests of `Parse` and `Stringify` on strings. AC-FRONTPARSER-6 is a unit test of `frontmatterCommand` (usage, exit 1) plus a read of the skill; Windows is not run.

Edge cases to test:

- `commit: 1e10234`, `branch: no`, `branch: null`, `lastUpdate: 2026-11-28` plain: read as written, rewritten quoted.
- `status:ACTIVE` on line 3: `status` is `ACTIVE`, repair line 3 `repaired`.
- `title: Foo: bar` unquoted: value `Foo: bar`, repaired, rewritten `title: 'Foo: bar'`.
- An unquoted `sources: [story](./a.md), [b](b.md)`: read as that text, repaired, rewritten quoted.
- `tags: [a, b]` in a valid block, and `tags:` followed by `  - a` in a block holding `status:ACTIVE`: `structured-value` on the `tags` line.
- `status: ACTIVE # old`: `ACTIVE`, the line reported `comment`.
- `status` twice: the first value, the second line reported `repeated-key`.
- A block line `status` without colon, in a block also holding `infix:X`: `not-key-value` on that line, no repair returned.
- A document opening with a `---` horizontal rule, prose, then a later `---`: `not-key-value` on the first prose line; with no later `---`: `unclosed-block` on line 1.
- Closing `---` as the last line without line ending: empty `Body`, rewrite ends on `---` with no line ending.
- CRLF block followed by an LF body: rewrite keeps CRLF in the block, the body bytes unchanged.
- BOM and CRLF: BOM and CRLF kept; no BOM: none added.
- No frontmatter, CRLF body: the added block uses CRLF; no frontmatter, body of one line without line ending: LF.
- `branch:` with an empty value: no `branch` entry, the line reported `empty-value`.
- `status: LANDED` and `status: READY`: kept as written.
- An unknown key `foo:  "x"`: rewritten byte for byte after the known keys.
- A canonical frontmatter: `Stringify(Parse(t))` equals `t`.

## Dependencies

- Depends on: `frontmatter-schema`, `frontmatter-go` (delivered).
- Blocks: `frontmatter-migrate`, `frontmatter-hook`, `frontmatter-bulker` (batch B4).
