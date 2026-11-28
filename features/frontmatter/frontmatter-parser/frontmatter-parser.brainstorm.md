---
lastUpdate: '2026-11-28'
infix: FRONTPARSER
---
# Brainstorm : frontmatter-parser

**Participants :** bsman (autonomous)
**Source :** [frontmatter-parser.story.md](frontmatter-parser.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdicts per AC of the story.

- AC-FRONTPARSER-1 : testable, business language. Sufficient for the 14 known keys. Missing: what "known" means for the reader. The codec reads every key as text; "known" only matters for writing (order, quoting). Verdict: keep, no change.
- AC-FRONTPARSER-2 : testable, but "les valeurs que le schéma cite sont entre apostrophes simples" is vague. `frontmatter.md` §Writing quotes `lastUpdate`, `statusDate`, `commit`, `branch`, `sources` always, and another value only when its plain form starts with a YAML indicator or contains `: ` or ` #`. Proposed to storyman: name the five keys and the conditional rule in the AC, or cite `frontmatter.md` §Writing. "Conservées telles quelles" for unknown keys contradicts a text-only `Meta` (see Gap-FRONTPARSER-1).
- AC-FRONTPARSER-3 : testable. Insufficient on three points: a line that is not repairable (no colon at all), a repair that changes meaning, and where the repairs surface (the CLI has no command that prints them until `frontmatter-migrate`). Proposed below.
- AC-FRONTPARSER-4 : testable. Gap in the cases: a structured value inside a block that is also malformed (the fallback must still detect `key:` followed by an indented `- item`). Proposed below.
- AC-FRONTPARSER-5 : testable. Missing mixed line endings (CRLF frontmatter, LF body) and the line ending chosen when the file had no frontmatter. Proposed below.
- AC-FRONTPARSER-6 : testable by reading the skill, but weak: "ce que la sous-commande fait aujourd'hui" is an usage message and an exit code 1. Acceptable, it is the truth until `frontmatter-migrate`. Windows is not tested here (epic constraint); the AC proves the text, not the run.
- AC-FRONTPARSER-7 : bundles five rules in one AC, which makes a single failing case hard to name. Proposed to storyman: split into one AC per rule (no frontmatter, unclosed block, repeated key, empty value, canonical idempotence). "Une clé répétée garde la première" collides with strict YAML, which rejects duplicate keys: the file goes through the fallback, and the repetition should be reported as a repair.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a document whose first line is `---` used as a horizontal rule with a closing `---` later in the body, When it is read, Then it is read as a frontmatter block (the rule is a documented limit), and a block whose lines are not `key: value` is an error naming the line, never silently swallowed.
- Proposed to storyman: Given a frontmatter line `status` with no colon, When it is read, Then the read fails naming that line, and no other repair is applied to the block.
- Proposed to storyman: Given a block with a repeated key, When it is read, Then the first value is kept and the second line is reported as a repair with its number and text.
- Proposed to storyman: Given a frontmatter with a `# comment` line, When it is read and rewritten, Then the comment is [either kept or dropped, see Gap-FRONTPARSER-1] and the dropped line is reported.
- Proposed to storyman: Given a CRLF frontmatter followed by an LF body, When it is rewritten, Then the frontmatter keeps CRLF and the body is unchanged.
- Proposed to storyman: Given a file without frontmatter and without any line ending (one line, or empty), When metadata is written, Then the block uses LF and the body is unchanged.
- Proposed to storyman: Given a file whose closing `---` is the last line without a trailing newline, When it is read, Then the body is empty and the rewrite adds no newline that was not there.
- Proposed to storyman: Given a document with a status still written `LANDED` or `READY` (legacy), When it is read and rewritten, Then the value is kept as text; the codec never rewrites a status.
- Proposed to storyman: Given a value with an inline comment (`status: ACTIVE # old`), When it is read, Then the value is `ACTIVE` and the comment is not part of it.

---

## 1. Product Role

**Problem:** the epic needs one reader/writer of the `---` block shared by migrate, check, hook and bulker.

**Decision (autonomous):** `frontmatter-parser` is a text-in, text-out codec: it never opens a file, never knows a document kind, never changes a status. Its only schema knowledge is the key order and the quoting rule of `frontmatter.md` §Writing. It is not the validator (that is `check`, in `frontmatter-migrate`) and not the migrator.

**Rationale:** file I/O and per-kind rules belong to the callers; a pure function is testable with strings and reusable by the hook.

---

## 2. Target Audience

**Problem:** who consumes the codec.

**Decision (autonomous):** two audiences. Code readers: the packages `bulker`, `hook` and the future `migrate` and `check` (they call `Parse` and `Stringify`). Nicolas, who runs the executable by hand, mostly on Windows, with no Node and no Python, and reads the skill to find the command.

**Rationale:** the story names exactly these; no end user touches the library.

---

## 3. Core Problem

**Problem:** a hand-written frontmatter carries typos (`key:value`), and a naive YAML read changes types (`1e10234` becomes a float, `no` a boolean, `2026-11-28` a date). A `grep` on bold markers is what the agents do today.

**Options considered:**
- Option A: strict YAML only — standard, but one typo makes a whole project unmigratable.
- Option B: a home-made line parser only — tolerant, but a second YAML dialect to maintain; the epic decided against a home-made reader.
- Option C: strict YAML first, line-by-line `key: value` repair as fallback, repairs reported — the epic's own track.

**Decision (autonomous):** Option C.

**Rationale:** the epic decision of 2026-11-28 already fixes it; the brainstorm keeps it and does not reopen it.

---

## 4. Unique Value Proposition

**Decision (autonomous):** one reader that never lies: values come back as written, the body is returned byte for byte, every repair is reported with its line and original text, nothing is written on a read. Alternative considered: decode into `map[string]any` and format back, rejected because it changes `1e10234`, `no`, `null`.

**Rationale:** the guarantee that a migration diff is limited to the header is the whole product.

---

## 5. Functional Scope

**In:**
- Parse: strict read, fallback, repairs, structured-value error naming the line, no-frontmatter, unclosed block.
- Stringify: schema order, quoting rule, unknown keys, CRLF/LF and BOM, empty meta.
- The `frontmatter` subcommand registered in `internal/cli` (usage on stderr, exit 1).
- The skill `rb-compound:frontmatter`.
- The first dependency of `go/`: `go.yaml.in/yaml/v3`, and the rebuilt binaries.

**Out:**
- `migrate`, `check` (`frontmatter-migrate`), the markers-to-keys conversion, validation of presence per kind, status sets.
- Reading the bold markers (the fallback to bold markers stays in each reader, per epic).
- File reads and writes, backups.
- Structured values, anchors, tags, multi-document YAML.

**Decision (autonomous):** the scope above.

**Rationale:** the story's boundaries and the epic's batch order say so.

---

## 6. Core Features

### Feature: Strict then tolerant read

**Capability:** `Parse` reads a leading `---` block, strict YAML first, and if it fails a line-by-line `key: value` pass; it returns the metadata as text, the body unchanged and the repairs.

**Acceptance Criteria:** AC-FRONTPARSER-1, AC-FRONTPARSER-3, AC-FRONTPARSER-4, AC-FRONTPARSER-7 (from the story)
- Proposed to storyman: Given a block with a repeated key, When it is read, Then the first value wins and the repetition is reported as a repair.
- Proposed to storyman: Given a line with no colon, When it is read, Then the read fails naming that line.

**Test Approach:** table-driven Go unit tests on strings: valid, typo, invalid YAML, structured value in a valid and in a malformed block, repeated key, empty value, no frontmatter, unclosed block. The typed-scalar cases (`1e10234`, `no`, `null`, a date) are the regression core.

---

### Feature: Canonical write

**Capability:** `Stringify` writes the block in schema order, with the quoting rule, unknown keys after the known ones, and the same line ending as the source.

**Acceptance Criteria:** AC-FRONTPARSER-2, AC-FRONTPARSER-5, AC-FRONTPARSER-7 (from the story)
- Proposed to storyman: Given a CRLF frontmatter followed by an LF body, When it is rewritten, Then the frontmatter keeps CRLF and the body is unchanged.

**Test Approach:** property-style unit test: `Parse(Stringify(m, b)) == (m, b)` and `Stringify(Parse(canonical)) == canonical` byte for byte, over CRLF, LF, BOM, no trailing newline.

---

### Feature: Line endings and BOM preservation

**Capability:** the codec detects the BOM and the line ending of the source and gives them back; the body is never touched.

**Acceptance Criteria:** AC-FRONTPARSER-5 (from the story)
- Proposed to storyman: Given a file with no frontmatter and no line ending, When metadata is added, Then LF is used.

**Test Approach:** unit tests with fixtures containing `\r\n`, `﻿`, mixed endings; compare bytes.

---

### Feature: Subcommand `frontmatter` and the skill

**Capability:** the executable registers `frontmatter`, which prints its usage on stderr with exit 1; the skill gives the launch command per OS, from `go/README.md` §Launch.

**Acceptance Criteria:** AC-FRONTPARSER-6 (from the story)

**Test Approach:** a Go test of `cli.Dispatch` with the new command (usage, exit 1); a manual read of the skill by an author; Windows is not run here.

---

## 7. Critical Edge Cases

See the proposals in "Acceptance Criteria challenge". The main business situations:

- A document with `---` as a horizontal rule at the top and no frontmatter.
- A repeated key and a comment inside the block.
- A mixed-ending file edited on Windows.
- A legacy status (`LANDED`, `READY`) that the codec must not interpret.

**Decision (autonomous):** the codec treats a first line `---` as an opening and fails loudly when the block is not closed or not `key: value`; it never guesses a horizontal rule.

**Rationale:** a silent guess would swallow body text; a loud error is cheap to fix by hand.

---

## 8. Non-Functional Constraints

- Determinism: same input, same output bytes; no map iteration order leaks into the output.
- Portability: pure Go, no cgo, no shell; the same behavior under macOS, Linux, Windows (only macOS tested).
- Performance: a project has hundreds of documents; reading only the block, not parsing the body, keeps a run fast.
- Safety: a read writes nothing; no path is opened by the library.
- Supply chain: one new dependency, `go.yaml.in/yaml/v3`, pinned in `go.sum`.

**Decision (autonomous):** the constraints above, no extra benchmark.

**Rationale:** documents are small; the story gives no budget.

---

## 9. External Dependencies

- `go.yaml.in/yaml/v3`: the maintained successor of `gopkg.in/yaml.v3`. Chosen by the story and the epic.
- The Go toolchain `go1.23.2` already declared in `go/go.mod`; the library must compile with it.
- Network access to fetch the module once at build time; the committed binaries remove it for users.

**Decision (autonomous):** use the Node API of the library (text of the scalar node) rather than a decoded `any`, so the scalar text is exactly what was written.

**Rationale:** this is what makes `1e10234`, `no`, `null` and dates survive; it is a means, not a design, and designman fixes it.

---

## 10. Major Risks

- Typed scalars: any decode into `any` changes a sha or a branch. Mitigation: the regression tests of AC-FRONTPARSER-1.
- Repair too eager: a repair that changes meaning (a value containing `: ` split wrongly). Mitigation: every repair is reported with the original line, and `migrate` can `--dry-run`.
- Byte-for-byte promises (unknown keys, comments) conflict with a text-only `Meta`: see Gap-FRONTPARSER-1.
- Binaries out of sync: `go/bin/` must be rebuilt and `go run ./cmd/build check` run at submit, as `frontmatter-go` decided.
- Windows untested: CRLF behavior is covered by fixtures, the launch is not run.

**Decision (autonomous):** accept these with the mitigations; no extra risk story.

**Rationale:** each one is covered by a test or by an existing submit step.

---

## 11. Boundaries

Zoom: the package `frontmatter` and its entry in the executable. Real names read in `go/internal/cli/cli.go`: `Command` (methods `Name`, `Run`), `Stdio`, `Dispatch`.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`. Nothing points into an app, no loop.

  package `bulker`        package `hook`      commands migrate, check
  [later stories]         [later stories]     [frontmatter-migrate]
        │                       │                     │
        │ library               │ library             │ library
        ↓                       ↓                     ↓
        └──────────────→ package `frontmatter` ←──────┘
                         [new]
                              │ library
                              ↓
                         go.yaml.in/yaml/v3 [new dependency]

  executable `rb-compound` ── CLI ──→ package `cli` (existing)
  [modified: registers `frontmatter`]  package `frontmatter` [new]
```

### library API of package `frontmatter` in module `go` — new

Client code: packages `bulker`, `hook`, and the commands `migrate` and `check`.

```ts
type Meta, Repair

interface Codec {
  /** strict read, then line-by-line fallback; a structured value is an error naming the line */
  parse(text)
  /** schema order, quoting rule, source line ending; empty meta writes no block */
  stringify(meta, body)
}
```

`Meta` keeps unknown keys and their order (see Gap-FRONTPARSER-1). `Codec` is the name of the epic sketch; designman fixes it.

### CLI API of command `frontmatter` in module `go` — new

- Invocation: `go/bin/rb-compound frontmatter` (macOS, Linux), `go/bin/rb-compound.exe frontmatter` (Windows).
- No argument: usage on stderr, exit 1.
- Implements `cli.Command` (existing), registered in `go/cmd/rb-compound/main.go` next to `version`.

**Decision (autonomous):** the library depends on nothing of the plugin, only on the YAML dependency; `cli` and `frontmatter` do not know each other, the executable wires them.

**Rationale:** the dependency direction stays one way and the codec stays reusable by `hook` without the CLI.

---

## Open Questions & Gaps

### Gaps

### Open Questions

## Next Steps

- Run `rb-compound:storyman update frontmatter-parser avec brainstorm`: vague quoting wording of AC-FRONTPARSER-2, split of AC-FRONTPARSER-7, edge cases above.
- Arbitrate Gap-FRONTPARSER-1 before design: it changes the public shape of `Meta` that the epic sketches as `map[string]string`.
- Then `designman` for `frontmatter-parser`, with the blocks of Axis 11.
