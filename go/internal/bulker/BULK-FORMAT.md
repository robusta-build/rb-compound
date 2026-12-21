# Bulk format 0.2

**Last updated:** 2026-12-21

The YAML form of an epic's bulk. The external client gets it two ways ([README.md](README.md)):

- On stdout, by `rbc bulker show <target>`, with no file written. It is built from the sources alone: no `answer`, `project`, `module` nor unknown key, and `questions: []` for an epic with no pending question. The client answers on the `Answer:` line of the source document.
- As a file, `<epic>.bulk.yaml`, in the epic folder next to the Markdown form `<epic>.bulk.md`, by `rbc:bulkman <epic> yaml` in a Claude Code session or by `rbc bulker <target> --yaml`. The client fills its `answer` fields, then `rbc bulker resolve <target>` copies them into their sources. Once on disk, it is rewritten by every run of `rbc bulker` but `show`; `rbc bulker <target> --if-exists` rebuilds the forms on disk and creates none.

## Template

One YAML 1.2 document, LF, indented by two spaces, with no `---` marker, comment, anchor, alias or tag. Every key sits at the top level or in an entry of `questions`:

```yaml
rbc: 0.1.0-rc.4
project: HARBOR
module: CRANES
epic: "crane-watch"
infix: "CRANE_WATCH"
title: "Watch the cranes"
featureStatement: "As a dispatcher, I want…"
context: |-
  First paragraph.

  Second paragraph.
reviewer: "nico"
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
    priority: 2
```

## Top-level keys

In this order, each absent when there is no value:

- `rbc` — the version key: the version of `rbc` that last wrote the file, or printed the bulk, a plain scalar ([frontmatter.md](../../../skills/compound-routine/references/frontmatter.md) §Writing). A run that changes nothing else keeps it.
- `project`, `module` — infixes ([ubiquitous-language.md](../../../skills/compound-routine/references/ubiquitous-language.md) §Identifiers). Written by the external client; `rbc bulker` keeps them and never produces them.
- `epic`, `infix`, `title`, `featureStatement`, `context` — rebuilt from the epic at each write; its frontmatter is not embedded. `epic` is the epic's frontmatter key `epic`, else the slug of its file; `infix` its infix. `title` is its first level-1 heading, without an `Epic :` or `Epic:` prefix. `featureStatement` and `context` are the bodies of its `## Feature Statement` and `## Context` sections, else of the legacy titles of [headers.md](../../../skills/compound-routine/references/headers.md) §Legacy markers. A feature folder with no epic gives only `infix`, the infix of its story; a folder with no Compound document, or an epic document that does not open, gives none of the five.
- Unknown keys — kept with their value, in their read order.
- `questions` — the entries.

## Entry keys

In this order:

- `source` — the path of the source document, relative to the epic folder, forward slashes.
- `key` — `Gap-<INFIX>-n` or `OQ-<INFIX>-n`. An entry without a key, or whose text is not UTF-8, stays in the Markdown form and never enters this one.
- `question`, `proposition`, `rationale`, `rloq` — present when the source entry carries the line, `""` for an empty one. `rloq` is a string (`"true"`), never a boolean.
- `route` — present only when the source entry carries a Route line.
- `answer` — present once filled.
- `rbc` — the `rbc` key of the source document, absent when it has none.
- Unknown keys — kept with their value, in their read order, while the entry stays in the bulk.

## Values

`rbc` is a plain scalar. Every other value `rbc bulker` writes is a string: one line in double quotes, several lines in a literal block. `no`, `on`, `2026`, `1e10` and `null` stay strings for any YAML reader.

## Reading

The reading is lenient. A text field reads as the text of its scalar whatever type YAML resolves (`answer: 2026` reads `2026`); `null` reads absent. The keys outside the entry texts (`source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route`, `answer`) are never checked: absent, of another type or of another version, they read without error, refusal or warning. Versions are never compared.

Refused, nothing written, exit 3 in `rbc bulker resolve` and 1 in a gathering or a conversion:

- a file that is not YAML, repeats a key in one mapping, has a root that is not a mapping or no `questions` sequence of mappings;
- an entry without `source`, `key` or `question`, a text field that is not a scalar, a `key` outside the entry key grammar, a `key` in two entries;
- a top-level `bulkFormat` key: format 0.1, not read;
- `conflict`: with both forms on disk, two different filled Answers for one entry;
- `unrepresentable`: §Representability.

## Representability

A YAML text bound for the Markdown form or a source loses its trailing line breaks. One that still holds a blank line, a line the entry grammar reads (an entry head, a field line, a `- Word:` line, a heading), a CR, U+2028 or U+2029 is refused (`unrepresentable`). A run that writes only the YAML form never refuses it. The external client keeps an Answer to one paragraph, in the file or in a source.
