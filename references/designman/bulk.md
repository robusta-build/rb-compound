# Bulk — one-pass arbitration at epic level

The bulk is a productivity tool, not a source of truth. Truth lives in the compound documents (story, brainstorm, design, epic); the bulk mirrors their pending Gaps and Open Questions so a human can arbitrate a whole epic in one pass, then it disappears. It has two forms in the epic folder: the YAML form `<epic>.bulk.yaml` (`${CLAUDE_PLUGIN_ROOT}/go/internal/bulker/BULK-FORMAT.md`) and the Markdown form `<epic>.bulk.md` (§Format).

## Responsibilities

- The `bulker` command reads the compound documents and writes the bulk, sole writer of both forms, deletion included. Gathering (`bulker <target> --markdown`, `--yaml` or both) never modifies a source document; `bulker resolve` copies each filled Answer into the empty `Answer:` line of its source entry, one edit per entry, then rebuilds each form on disk in the same run. Every run reads the Answers of each form on disk and rewrites each form on disk. The `rbc:bulkman` agent only resolves the target, runs it and reads the report back.
- The owner agents resolve the answered entries of their own file and modify that file only: storyman for stories and brainstorms, designman for design docs, epicman for epic-level entries. The bulk is never an input; they never write it.
- Nobody creates truth in the bulk: an entry is born in a compound document and is resolved there.

## Authority rule

- The source document owns the question and the answer; the bulk carries the Answer until `resolve` copies it.
- `Answer:` is born empty in the bulk too: nothing is ever prefilled. An entry signed `lgtm (<agent>)` or `lgtm (<agent> <mode>)[ : <option>]` in its source never enters the bulk. The human fills what they can during the arbitration pass; an acceptance value (`ok` or `lgtm`, see `open-question` §Rules) takes the Proposition as-is. Partial arbitration is the normal mode: entries left empty stay pending, they never block the integration of the filled ones.
- On refresh, questions are rewritten from the sources and Answers already filled in either form are preserved; two different filled Answers for one entry refuse the run, nothing written. An Answer already filled in the source wins: the entry leaves the bulk, and the report names it once when the bulk carried a different answer.

## Entry identity

An entry is identified by its key, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, carried in its own head line. An entry written before the key existed falls back to source path plus verbatim question text: enough for gathering into the Markdown form, which never writes a source, while the YAML form leaves it out and `resolve` refuses it rather than risk a wrong match. Each doc section of the bulk carries the relative path of its source document. Questions, propositions and rationales are copied exactly: reformulating breaks identity.

## Format

```markdown
# Epic <INFIX>

**Last update:** YYYY-MM-DD
**Epic:** <epic-slug>

<Synthesis, 3-5 lines, pending arbitrations only: n blocking gaps, n open questions, which stories are blocked. Never a second epic summary — bulk = worklist, epic = memory.>

### Epic OQ (<epic>.epic.md)

<The epic file's own open entries, if any. Owner: epicman.>

## Story <INFIX>

<One line: what the story does.>

### Story OQ (relative/path/to/story.md)

Gaps:

- Gap-<INFIX>-1: <verbatim from the source>
- Proposition: <verbatim>
- Rationale: <verbatim>
- Rloq: <verbatim, when the source carries it>
- Answer:

Open Questions:

- OQ-<INFIX>-2: <verbatim>
- Proposition: <verbatim>
- Rationale: <verbatim>
- Rloq: <verbatim, when the source carries it>
- Answer:

### Brainstorm OQ (relative/path/to/brainstorm.md)

### Design OQ (relative/path/to/design.md)

## Story <INFIX>

<same structure for each story>
```

Omit empty subsections and story sections with no entries. Inside each document section, keep the open-question skill order: all Gaps first, then the Open Questions.

A `**Yaml:**` line after `**Epic:**` and a `- Yaml:` line before `- Answer:` carry the keys of the YAML form the epic does not give, only when there is one (`${CLAUDE_PLUGIN_ROOT}/go/internal/bulker/README.md` §Markdown form).

## Resolve rules

- `bulker resolve` copies verbatim (`lgtm` stays `lgtm`), every document kind alike: question, Proposition and Rationale stay in the source, no decision line is written.
- Apply an entry only if its Answer is filled in the bulk, its source Answer is empty, AND the bulk question still matches the source verbatim. A question that drifted in its source refuses the whole resolve, nothing written: gather again with `rbc:bulkman <epic>`, then re-read the question.
- Entries with an empty Answer are skipped: they stay pending in the bulk and in their source. A half-arbitrated bulk is a normal state.
- Resolving follows the normal lifecycle, launched by the human or by `boss resolve`: the owner (`rbc:storyman resolve`, `rbc:designman resolve`, `rbc:epicman resolve`) carries each answered entry of its own document into the body and deletes the entry. The report of `bulker resolve` names the `resolve` to run per written document.
- Brainstorm entries are resolved downstream: the brainstorm is a disposable one-shot, its truth returns to the story's Decisions (`## Décisions` / `## Decisions`, either series, `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/headers.md`) by default — or the epic's structuring decisions when the outcome constrains the epic beyond one story — never back into the .brainstorm.md. `bulker resolve` copies the Answer into the brainstorm like any source; storyman resolves it only when asked (`rbc:storyman update <feature> with brainstorm`, or `avec brainstorm`, same meaning).

## Lifecycle

Ephemeral. The Markdown form is created on demand by `rbc:bulkman <epic>`, the YAML form by a client tool running `rbc bulker <target> --yaml`. Each form on disk is rebuilt on every gathering, conversion and resolve: an entry leaves the bulk when its question is gone from its source or its source carries a filled Answer, and a form is deleted when empty. Pending entries (Answer empty in the source) survive as many runs as needed. Right after a resolve, the bulk lists only entries with an empty Answer. A stale bulk is the worst state: when in doubt, run `rbc:bulkman <epic>` before answering.
