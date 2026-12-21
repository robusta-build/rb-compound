---
feature: bulker-yaml
infix: BULKERYAML
---
# Brainstorm: bulker writes the bulk in YAML 0.2 or Markdown and converts both ways

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/frontmatter/__done/bulker-yaml/bulker-yaml.story.md` (ACTIVE), epic `features/frontmatter/frontmatter.epic.md`, code `go/internal/bulker`.

---

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-BULKERYAML-1: testable, in the language of the product (the format is the product). Dense: it carries the YAML form, the Markdown form and both together; storyman may split it. "que tout parseur relit à l'identique" cannot be tested as written, since a test names a parser; edge case 4 below gives it a testable form. Its "même contenu" for the Markdown form collides with AC-BULKERYAML-7 on the frozen corpus (Gap-BULKERYAML-4). It names no file for the YAML form (Gap-BULKERYAML-6), no key for the entry version (Gap-BULKERYAML-9), and its entry fields leave out the Route line the Markdown bulk copies (Gap-BULKERYAML-7).
- AC-BULKERYAML-3: testable (round trip, a second pass writes nothing). Insufficient: it covers a conversion, not a regather over a YAML bulk the client tool completed (edge case 1). A Markdown → YAML → Markdown round trip and keyless entries: Gap-BULKERYAML-5.
- AC-BULKERYAML-5: testable. Insufficient on two cases: an Answer filled in one form and empty in the other (edge case 5), and the end of the bulk once every entry is applied (edge case 6). Gathering and conversion with both forms on disk: OQ-BULKERYAML-10.
- AC-BULKERYAML-6: testable. The exit code of each refusal is not named (edge case 8). "une entrée sans clé est écartée" contradicts the frozen corpus, which shows keyless entries in the Markdown bulk (Gap-BULKERYAML-5). The 0.1 refusal agrees with the version rule: it detects a former format by its `bulkFormat` key and never compares an `rbc` value.
- AC-BULKERYAML-7: half technical. "un seul modèle partagé par les deux adaptateurs" is a design constraint for designman's requirements; "aucun agent n'intervient dans une conversion" holds by construction and no test can show it. Proposed business wording: the Markdown bulk a human reads keeps its rendering, the gathering rules hold in both forms, each conversion is a subcommand of `rbc`. Its byte-for-byte clause collides with AC-BULKERYAML-1 (Gap-BULKERYAML-4) and AC-BULKERYAML-6 (Gap-BULKERYAML-5).
- AC-BULKERYAML-8: testable, sufficient.
- AC-BULKERYAML-9: testable by grep. Its file list is short of the files that still name a gathering without its form or `<epic>.bulk.md` alone (Next Steps).

Business edge cases the AC miss, proposed to storyman:

1. Proposed to storyman: Given a YAML bulk to which the client tool added `project`, `module` and other keys, at bulk and entry level, When `rbc bulker <epic> --yaml` regathers after a source changed, Then those keys keep their values, an entry's keys staying with it as long as the entry stays in the bulk.
2. Proposed to storyman: Given a feature folder standing alone, with no epic, When it is gathered with `--yaml`, Then the bulk is written without `epic`, `title`, `featureStatement` and `context`, with no error or warning.
3. Proposed to storyman: Given an epic carrying `## Feature Statement` and `## Context`, only the legacy titles, both, or neither, When it is gathered in YAML, Then `featureStatement` and `context` come from the new title when present, else from the legacy one, and are absent when the epic has neither.
4. Proposed to storyman: Given an Answer, a Proposition or a question whose text reads as a YAML boolean, number, date or null (`no`, `on`, `2026`, `1e10`, `null`), When the bulk is written in YAML and read back by any YAML parser, Then the same text comes back.
5. Proposed to storyman: Given both forms on disk and an entry answered in one form, empty in the other, When `rbc bulker resolve <epic>` runs, Then the filled Answer is applied and the preflight passes.
6. Proposed to storyman: Given both forms on disk and every entry answered, When `resolve` applies them, Then both forms are deleted, as a bulk left with no entry is today.
7. Proposed to storyman: Given a bulk whose content would not change, When a bulker of another version gathers or converts it, Then nothing is written and `rbc` keeps the version of the last write.
8. Proposed to storyman: Given each refusal of AC-BULKERYAML-6, When it occurs, Then its exit code is the one of today: 3 in `resolve` (preflight, nothing written), 1 in a gathering or a conversion, as a gathering over an unparsable bulk.
9. Proposed to storyman, following the Proposition of Gap-BULKERYAML-8: Given an epic whose bulk exists only in Markdown, When boss resyncs it after its resolves, Then it gathers with `--markdown` and no YAML file appears.

---

## 1. Product Role

**Problème:** the bulk exists twice, a Markdown one from `bulker` and a YAML 0.1 one rendered by hand on the client tool's side, for the same questions.

**Décision (autonome):** `bulker` is the only producer and translator of the epic bulk, in two forms of one model: it gathers, converts and resolves. It is not a source of truth (the documents keep the questions and the Answers), not a version checker, not a sync service, not an agent, and it never invents `project` or `module`. The story's word "source" for the YAML form becomes "forme de base": "source" already names the document an entry comes from.

**Rationale:** one producer removes the drift between two renderings; the documents stay the truth, as the bulk guarantees already say.

---

## 2. Target Audience

**Décision (autonome):** three consumers, one human.

- Nicolas: arbitrates in the Markdown with an editor, or from his phone through the relay. One power user, Windows at work.
- Agents `rbc:bulkman` and `rbc:boss`: run the CLI, read the `--json` report.
- Client tools (Skyscraper, the relay): programs that read the YAML, add `project` and `module`, write Answers, and validate the same template.

**Rationale:** the Markdown serves the human, the YAML serves the programs; neither consumer is dropped.

---

## 3. Core Problem

**Problème:** a conversion between the Markdown and the YAML done by an agent costs tokens and rewrites text; a question rewritten by one character no longer matches its source, and `resolve` refuses it (drift, exit 3). Two producers of the bulk drift apart by construction.

**Décision (autonome):** every conversion is code in `go/internal/bulker`, deterministic, byte for byte on the entry text.

**Rationale:** the drift refusal of `resolve` turns any lossy conversion into a blocked round trip, so fidelity is the product.

---

## 4. Unique Value Proposition

**Options considérées:**

- A, `bulker` owns both forms (the story): one grammar, one test corpus.
- B, the client tool parses the Markdown itself: the entry grammar written twice, in two codebases.
- C, an agent converts: tokens per run, reformulation, drift refusals.
- D, YAML only: the human loses the editor round trip.

**Décision (autonome):** A.

**Rationale:** the grammar of an entry already lives in `bulker`; a second reader elsewhere is a second grammar to keep in step.

---

## 5. Functional Scope

**Décision (autonome):**

- In: gathering into the YAML form, the Markdown form or both, the form always named; a lenient read of either form; `convert` between the forms; `resolve` from either form or both; the epic header fields; the agents and the docs naming the form; `BULK-FORMAT.md` for the client tools.
- Out: reading the 0.1 format (refused); comparing, checking or migrating versions; writing `project` or `module` (kept, never produced); any change on the client tool's side; a frontmatter on `.bulk.md` (excluded by the epic); a default form.

**Rationale:** the story's AC cover the in-list; the out-list follows the version rule and the epic's decision on `.bulk.md`.

---

## 6. Core Features

### Feature: Gathering in a named form

**Capability:** `rbc bulker <epic> --yaml`, `--markdown`, or both, writes the bulk forms asked; no flag is a usage error. The gathering rules (one occurrence per key by rank, trace lines are no entries, idempotence) hold in both forms.

**Acceptance Criteria:** AC-BULKERYAML-1, AC-BULKERYAML-7, AC-BULKERYAML-8.
- Proposed to storyman: edge cases 1, 2, 4 and 7.

**Test Approach:** golden files on the frozen corpus and on synthetic epics, one per form; a CLI test per exit code; a YAML test that decodes the output and walks its nodes to show no anchor, alias or tag and every scalar a string where the text is one.

---

### Feature: Epic header fields

**Capability:** bulker writes `rbc` (version of the executable), `epic` and `infix` (epic frontmatter), `title`, `featureStatement` and `context` (epic sections, new title first, legacy title as fallback). The epic frontmatter is not embedded.

**Acceptance Criteria:** AC-BULKERYAML-1, AC-BULKERYAML-9 (legacy titles read only by bulker's code).
- Proposed to storyman: edge cases 2 and 3.

**Test Approach:** synthetic epics with new titles, legacy titles, both and neither; one corpus epic in the legacy form.

---

### Feature: Conversion between the forms

**Capability:** `rbc bulker convert <bulk file> --to yaml|md` translates one form into the other, keeping the entry text byte for byte, `project`, `module`, unknown keys and entry versions; `rbc` is rewritten with bulker's version. The Markdown `**Last update:**` line belongs to the Markdown form only: the YAML template has no date.

**Acceptance Criteria:** AC-BULKERYAML-3, AC-BULKERYAML-6.
- Proposed to storyman: edge cases 4 and 7.

**Test Approach:** round-trip tests YAML → Markdown → YAML and the reverse on the corpus and on hostile texts (continuation lines, trailing spaces, tabs, `: `, ` #`, a leading `-`, CRLF sources, non-ASCII); a second pass asserts no write.

---

### Feature: Resolve from either form or both

**Capability:** `rbc bulker resolve <epic>` reads the forms on disk, copies each filled Answer into the empty `Answer:` of its source, then rebuilds the forms on disk; two different filled Answers for one entry fail the preflight.

**Acceptance Criteria:** AC-BULKERYAML-5, AC-BULKERYAML-6.
- Proposed to storyman: edge cases 5, 6 and 8.

**Test Approach:** the existing resolve fixtures replayed with the YAML form alone, the Markdown form alone and both; a conflict fixture asserting exit 3 and zero writes.

---

### Feature: Agents and docs name the form

**Capability:** `agents/bulkman.md` runs `--markdown`; `agents/boss.md` passes `--yaml` when it exchanges with a client tool; every gathering call in the distributed files names its form; no distributed passage the story writes names a client tool or another project.

**Acceptance Criteria:** AC-BULKERYAML-9.
- Proposed to storyman: edge case 9.

**Test Approach:** a grep over `agents/`, `skills/`, `references/`, `README.md` and `go/` for a gathering call without a form flag and for the client tool names, excluding `headers.md` and the Go test data.

---

## 7. Critical Edge Cases

The business edge cases are numbered in §Acceptance Criteria challenge. The one that shapes the product is the two forms on disk, Answers typed in both, which leaves two paths (OQ-BULKERYAML-10):

```
  Both forms on disk, Answers typed in the Markdown and in the YAML.

  Path A, the forms stay in sync
    gather --yaml → read the Answers of both forms
                  → rewrite both forms, Answers merged
                  → two different filled Answers: exit 3, nothing written

  Path B, each form on its own
    gather --yaml → read the Answers of the YAML form only
                  → rewrite the YAML form, the Markdown left stale
    resolve       → the only merge point; a stale question fails on drift
```

**Décision (autonome):** path A, as proposed in OQ-BULKERYAML-10.

**Rationale:** path B lets `convert` overwrite the Answers of the form it replaces.

---

## 8. Non-Functional Constraints

**Décision (autonome):** the current guarantees of `go/internal/bulker/README.md` extend to the YAML form, unchanged.

- Determinism: sorted scans, fixed key order, no wall clock (the CLI passes the date).
- Safety: preflight before any write, temporary sibling then rename, a `convert` input outside the Claude project refused with exit 2 like any target.
- Fidelity: CRLF and BOM kept per source on `resolve`; YAML scalars written so the text survives any parser, no anchor, alias or tag.
- Platforms: one Go executable for macOS, Windows and Linux, no Node, no network.
- Performance: an epic holds a few dozen documents and about a hundred entries; a run stays under a second, as today.
- Distribution: the distributed files name no client tool.

**Rationale:** the YAML form adds a reader and a writer, not a new trust model.

---

## 9. External Dependencies

**Décision (autonome):** no new library.

- `go.yaml.in/yaml/v3`, already in `go/go.mod`, reads and writes the YAML form.
- `internal/rbcversion` (story `version-key`, SUBMITTED, code in place): `Key` and `Current` give the `rbc` line.
- `internal/frontmatter`: already reads a source's `infix`; it gives its `rbc` too.
- Story `epic-sections` (SUBMITTED): the `## Feature Statement` and `## Context` titles; story `answer-resolve` (DONE): the `answer` name.
- Client tools: Skyscraper adds `project` and `module`, the relay reads the YAML; Rooftop's story `oq-bulk-format` consumes the format and validates the same template.

**Rationale:** the library in place is maintained by the YAML organisation and already parses the frontmatter.

---

## 10. Major Risks

**Décision (autonome):** the risks below are accepted with their mitigation.

- Two forms diverge when Answers are typed in both: mitigated by OQ-BULKERYAML-10.
- Byte fidelity through YAML (multi-line questions, trailing spaces, ambiguous scalars): mitigated by round-trip tests on hostile texts and edge case 4.
- Format drift with the client tools: a name chosen on one side alone (file name, entry version, Route) breaks the other side's validator; `BULK-FORMAT.md` is the single description, Gaps 6, 7 and 9 settle the names.
- Golden corpus churn: Gap-BULKERYAML-4 bounds what changes.
- An agent or a skill left on the old command fails with exit 1 and a message naming both flags, never silently.
- A client tool name leaking into a distributed file: the AC-BULKERYAML-9 grep.

**Rationale:** each risk has a test or an entry; none needs a new mechanism.

---

## 11. Boundaries

Zoom: the packages of module `go`. `cmd/rbc` carries the CLI of the executable `rbc` (`go/cmd/rbc/rbc.archi.md`); the `bulker` subcommand is `bulker.Command` in `internal/bulker/command.go`.

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
}
model {
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  bulker = package 'internal/bulker' {
    #modified
  }
  frontmatter = package 'internal/frontmatter'
  rbcversion = package 'internal/rbcversion'
  infix = package 'internal/infix'
  goyaml = external 'go.yaml.in/yaml/v3'
  bulkman = external 'agent rbc:bulkman'
  boss = external 'agent rbc:boss'
  clientTool = external 'client tool (Skyscraper, relay)'
  bulkman -> cmdRbc 'CLI'
  boss -> cmdRbc 'CLI'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
  bulker -> frontmatter 'library'
  bulker -> rbcversion 'library'
  bulker -> infix 'library'
  bulker -> goyaml 'library'
}
```

Dependencies go one way, from the agents and the client tool to the CLI, then from `bulker` to the packages it reads; nothing points back into `bulker` or `cmd/rbc`. The arrows to `rbcversion` and `go.yaml.in/yaml/v3` are new; those to `frontmatter` and `infix` exist.

- CLI API of package `cmd/rbc`, subcommand `bulker` — modified

```
rbc bulker <target> (--yaml | --markdown) [--json] [--dry-run]
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--dry-run]      (new)
files: the YAML form (name: Gap-BULKERYAML-6), flat: rbc, project,
       module, epic, infix, title, featureStatement, context, questions
       the Markdown form, <epic>.bulk.md
exit: 0 done, 1 usage, 2 outside the project, 3 preflight, 4 write
stdout: the report, --json version 2
```

Client code: `agents/bulkman.md`, `agents/boss.md`, the client tool.

- library API of package `internal/bulker` — modified

```ts
// exists, internal/bulker/command.go; registered by cmd/rbc
interface Command {
  Name   // the subcommand name, `bulker`
  Run    // gathers in the named forms, resolves or converts; exit code
}
// exported: Gather, Resolve (exist); Convert, one bulk file (new)
```

Client code: `cmd/rbc`, which only calls `Command`. The bulk model and its two adapters, YAML and Markdown, sit behind it as internal code (OQ-BULKERYAML-11); the Markdown adapter takes over today's `render.go`, `bulkparse.go` and `grammar.go`.

Read-only boundaries, no definition: `frontmatter.Parse` (a source's `infix` and `rbc`), `rbcversion.Key` and `rbcversion.Current`, `infix.Valid`.

**Décision (autonome):** one figure at the package zoom of module `go`; the story's figure, which mixes the app and a package and points into the app, is redrawn by storyman on this zoom.

**Rationale:** one zoom per figure and no arrow into an app, per the boundaries notation.

---

## Open Questions & Gaps

## Questions reportées

- Gap-BULKERYAML-4 — The Markdown bulk must carry the same fields as the YAML, yet its current rendering must stay byte for byte on the frozen corpus: which gives way? → story
- Gap-BULKERYAML-5 — Keyless legacy entries leave the bulk, yet the frozen corpus shows them in the Markdown bulk: dropped from both forms, or from the YAML only? → story
- Gap-BULKERYAML-6 — No file name is given for the YAML bulk, which client tools must find: `<epic>.bulk.yaml` beside `<epic>.bulk.md`, or another name? → story
- Gap-BULKERYAML-7 — An entry may carry a Route line that the bulk copies as is, but a YAML entry has no field for it: add an optional `route`, or drop the line? → story
- Gap-BULKERYAML-8 — Boss must pass the YAML form "when it exchanges with a client tool", but nothing tells boss when that is: what signal decides? → story
- Gap-BULKERYAML-9 — A YAML entry carries its source document's version, but no key is named for it: reuse `rbc` inside the entry, or another name? → story
- OQ-BULKERYAML-10 — With both forms on disk, does a gathering in one form rebuild the other with merged Answers, or leave it stale until resolve? → story
- OQ-BULKERYAML-11 — Are the bulk model and its YAML and Markdown adapters part of the package's library API, or internal code behind the subcommand? → story

---

## Next Steps

- `rbc:storyman update bulker-yaml with brainstorm`: carries the decisions into the story, moves the pending entries, takes up edge cases 1 to 9 and the AC wording proposals (AC-BULKERYAML-1 testable form, AC-BULKERYAML-7 business wording), and redraws `## Boundaries` on the package zoom of §11.
- Storyman widens `## Documentation updates`, the files AC-BULKERYAML-9 reads: `references/designman/bulk.md` (a gathering call without form, "sole writer of `<epic>.bulk.md`"), `skills/compound-routine/references/ubiquitous-language.md` §Workflow verbs (`bulkman <epic>` into `<epic>.bulk.md`), `skills/compound-routine/SKILL.md` (the `rbc:bulkman <epic>` line), `go/cmd/rbc/rbc.archi.md` §Boundaries (the CLI listing).
- Designman: how the Markdown form carries the new fields, the YAML scalar style that keeps the text byte for byte, the reader of the epic sections and of the epic title, the exit code of each refusal.
- Boss, in atw: arbitrates Gap-BULKERYAML-4 to Gap-BULKERYAML-9 and OQ-BULKERYAML-10.
