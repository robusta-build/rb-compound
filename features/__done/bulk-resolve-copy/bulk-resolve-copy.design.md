---
lastUpdate: '2026-10-31'
feature: bulk-resolve-copy
infix: BULKRESOLVE
status: IMPLEMENTED
statusDate: '2026-10-31'
commit: 'b7e5b33'
sources: '[story](bulk-resolve-copy.story.md), [better-bulkman design](../better-bulkman/better-bulkman.design.md) (the contract amended here), [bulk-oq-flow design](../open-question-epic/__done/bulk-oq-flow/bulk-oq-flow.design.md) (the resolve rebuild this feature builds on), [bulk skill](../../../skills/bulk/SKILL.md), [open-question skill](../../../skills/open-question/SKILL.md), [ubiquitous-language.md](../../../ubiquitous-language.md). No brainstorm, no epic.'
---
# Design: bulker resolve copies the Resolution, the owner integrates


## Goal

`bulker resolve` edits a source document on one line only: the empty `Resolution:` of each matched entry receives the bulk's Resolution verbatim. The source is authoritative over the bulk: one removal rule in `planRefresh` drops every entry whose source already carries a filled Resolution, so `refresh` and `resolve` (which rebuilds through `planRefresh`, R-BULKFLOW-03) leave in the bulk only what still waits for an answer or a copy. CONFLICT leaves the bulk format and the code. Why is in the [story](bulk-resolve-copy.story.md).

This supersedes R-BULKER-62, 63 and 64 of the better-bulkman design, replaces the CONFLICT clause of R-BULKER-42 by the source-wins rule, and narrows R-BULKER-65: a drifted question is a preflight refusal, CONFLICT no longer exists. The other R-BULKER hold, and so do R-BULKFLOW-03, 04 and 07 except where R-BULKRESOLVE-82 adds to `skipped`.

## Ubiquitous Language

Used as `ubiquitous-language.md` defines them: bulk, entry, entry key, Proposition, Rationale, Resolution, edit, fold, integrator, preflight, resolve, source document. The `edit` and `integrator` entries are rewritten by the story's Documentation updates.

## Boundaries

```
  agent `bulkman`                     Vitest suites
         │ CLI                              │ library
         ▼                                  ▼
  app `bulker` [modified] ──library──▶ module `bulker` [modified]
```

### CLI API of app `bulker` — modified

```
bulker <target> [--json] [--dry-run]
bulker resolve <target> [--json] [--dry-run]
```

Invocation, target resolution, `--dry-run`, exit codes 0 to 4 and the write order of R-BULKFLOW-03 (sources, then the bulk) are unchanged. What changes:

- On a source document, `resolve` writes one edit per applied entry: the entry's `Resolution:` line receives the bulk Resolution verbatim, continuation lines included, keeping the source's own separator (`:` or ` :`). No other byte moves. An entry with no `Resolution:` line (legacy `Note: lgtm`) receives one, appended as its last field line. Brainstorms are treated like every other kind. `lgtm` is copied as `lgtm`, never replaced by the Proposition.
- Removal rule, shared by gathering and `resolve`: an entry leaves the bulk when its question is gone from its source, or when its source entry carries a filled Resolution, equal to the bulk's or not. The bulk left with no entry is deleted. After a successful `resolve`, the bulk lists only entries with an empty Resolution.
- A source entry whose Resolution is already filled is never written. The source wins; when the bulk carried a different answer, the run that drops the entry names it once in `skipped`, reason `answered-in-source`, refresh phase included. Same answer on both sides: dropped, named nowhere.
- Preflight refusals (`route-registrar`, `no-key`, `drift`) apply to entries to apply only: Resolution filled in the bulk, and no filled Resolution in the source entry found by key. A drifted question among them refuses the whole run: exit 3, nothing written, the key named in `refused`.
- The bulk format loses its `CONFLICT` field; the report loses the CONFLICT warning and the `conflict` skip reason.
- `--json`: `Report` keeps version `2` and its field names; `SkipReason` narrows.

```ts
type SkipReason =
  | 'empty-resolution'
  | 'not-in-source'        // key or document gone: typically integrated by its owner
  | 'answered-in-source'   // the source carried another answer: the source wins, the bulk answer is dropped
type RefusalReason = 'route-registrar' | 'no-key' | 'drift'
```

`followUps`, one line per source document written by this run, in bulk document order (epic first, then lexicographic path), as R-BULKFLOW-09 words them:

- story → `storyman update <feature> — <n> entries resolved in <path>`
- brainstorm → `storyman update <feature> avec brainstorm — <n> entries resolved in <path>`
- design → `designman update <feature> — …`
- epic → `epicman update <epic> — …`

A run that writes no source, the second resolve included, has no follow-up.

Invariants:

- For every source document, the diff of a `resolve` run touches only `Resolution:` lines inside `## Open Questions & Gaps`, plus the appended line of the legacy case.
- Source and bulk Resolutions are compared trimmed, both for "filled" and for "different".
- A second `resolve` on unchanged sources writes no source and exits 0.

### library API of module `bulker` — modified

Client code: `src/pipeline.ts` and the Vitest suites, through `src/index.ts`. Published as `@robusta/bulker`: removing a field label, an `Entry` field and a `RefreshPlan` field breaks the library API.

Types:

```ts
type FieldLabel = 'Proposition' | 'Rationale' | 'Resolution' | 'Route'   // 'CONFLICT' removed

type Entry = {
  key: EntryKey | null
  question: string
  resolution: string | null
  route: string | null
  // … `conflict` removed, the other fields unchanged
}

type RefreshPlan = {
  bulkAction: 'written' | 'unchanged' | 'deleted' | 'none'
  pending: EntryRef[]
  keyless: EntryRef[]
  answeredInSource: EntryRef[]   // replaces `conflicts`: dropped while the bulk carried another answer
  // … edits, bulk unchanged
}
```

`ResolutionCopy`, `DocumentEdit`, `ResolveOptions`, `ResolvePlan` and `RefreshOptions` are unchanged. `ResolvePlan.skipped` no longer carries a source-answered entry: `RefreshPlan.answeredInSource` is its single reporter.

Functions, signatures unchanged:

```ts
/** Drops every source entry whose Resolution is filled; deletes the bulk when nothing remains. */
declare function planRefresh(sources: SourceDoc[], existing: Bulk | null, options: RefreshOptions): Result<RefreshPlan, ParseError[]>

/** Copies only into an empty source Resolution; preflight over the entries to apply. */
declare function planResolve(bulk: Bulk, sources: SourceDoc[], options: ResolveOptions): Result<ResolvePlan, PreflightFailure>
```

Internal code following the contract: `FIELD_LABELS` in `grammar.ts` keeps `Note` and loses `CONFLICT`, `parse-entries.ts` stops reading the field, `render-bulk.ts` drops it from the field order and its synthesis line, `report.ts` drops its skip label.

Client code, in `src/pipeline.ts`:

```ts
import { planRefresh, planResolve } from './index.js'

const plan = planResolve(bulk, sources, { relativise, unparsable })
if (!plan.ok) return refused(plan.error)
const rebuild = planRefresh(postCopy, bulk, refreshOptions(target, deps))
if (!rebuild.ok) return refused({ unparsable: rebuild.error })
const named = rebuild.value.answeredInSource.map((ref) => ({ ...ref, reason: 'answered-in-source' as const }))
const skipped = [...plan.value.skipped, ...named]
```

## Technical Constraints

- Byte fidelity (R-BULKER-25) bounds a single line splice: line ending, BOM, final newline and trailing whitespace of every other line stay as found, CRLF included.
- `@robusta/bulker` moves from 0.3.0 to 0.4.0, in `package.json` and `VERSION` of `src/cli.ts`.
- A bulk on disk still carrying a `- CONFLICT:` line now fails `parseBulk` as an unrecognised field line: gathering refuses to rebuild it (exit 1), `resolve` refuses (exit 3), both naming `path:line`. The fix is deleting the line by hand. No bulk of this repository carries one.

## Requirements

- R-BULKRESOLVE-01: on a source document, `bulker resolve` writes Resolution copies only; the bulk is written by the rebuild of R-BULKFLOW-03 alone.
- R-BULKRESOLVE-02: per applied entry, the one edit is the source `Resolution:` line receiving the bulk Resolution verbatim, continuations included, with the source's separator; an entry without a `Resolution:` line receives one as its last field line.
- R-BULKRESOLVE-03: `lgtm` is copied as `lgtm`, never replaced by the Proposition.
- R-BULKRESOLVE-04: every document kind, brainstorm included, receives the same edit; no decision line is written anywhere.
- R-BULKRESOLVE-21: a bulk entry whose source entry already carries a filled Resolution is never copied, whatever the bulk answer; `planResolve` reports nothing for it.
- R-BULKRESOLVE-22: an entry whose key or document is absent from the sources is skipped as `not-in-source`.
- R-BULKRESOLVE-23: an entry to apply whose source question differs from the bulk question is refused at preflight with reason `drift`, exit 3, zero writes.
- R-BULKRESOLVE-24: the preflight refusals apply to entries to apply only: Resolution filled in the bulk, no filled Resolution in the source entry found by key.
- R-BULKRESOLVE-41: `followUps` carries one line per written source document naming its integrator, its slug, its entry count and its path, in bulk document order, worded as R-BULKFLOW-09.
- R-BULKRESOLVE-42: `Report.version` is `2`; its field names are unchanged.
- R-BULKRESOLVE-43: `decisionLineOf`, `decisionSectionFor` and `decisionTextOf` are absent from the library API.
- R-BULKRESOLVE-44: `@robusta/bulker` is 0.4.0.
- R-BULKRESOLVE-61: integrators fold only the Resolutions filled in their own document; the bulk is never an integration input.
- R-BULKRESOLVE-81: `planRefresh` drops from the bulk every source entry whose Resolution is filled (trimmed), equal to the bulk's or not, and deletes the bulk when no entry remains; `resolve` inherits the rule through its rebuild.
- R-BULKRESOLVE-82: an entry dropped while its bulk Resolution was filled and different (trimmed) from the source's is listed in `RefreshPlan.answeredInSource`, and the run's report names it once in `skipped` with reason `answered-in-source`, refresh and resolve alike.
- R-BULKRESOLVE-83: CONFLICT leaves the code: no `CONFLICT` field label, no `Entry.conflict`, no `conflict` skip reason, no `RefreshPlan.conflicts`, no rendering in the bulk, its synthesis or the report.

## Acceptance Criteria

- AC-BULKRESOLVE-1 : Given un bulk où j'ai répondu en texte libre à une question d'une story, When je lance `bulker resolve`, Then l'entrée de la story garde sa question, sa Proposition et son Rationale, et sa ligne `Resolution:` porte ma réponse mot pour mot ; aucune ligne de décision n'est ajoutée ailleurs dans la story.
- AC-BULKRESOLVE-2 : Given une entrée arbitrée par `lgtm`, When je lance `bulker resolve`, Then la source porte `Resolution: lgtm`, pas le texte de la Proposition.
- AC-BULKRESOLVE-3 : Given une story dont une entrée a reçu sa Resolution, When je lance `storyman refine` sur cette story, Then la décision est écrite dans le corps de la story, lisible sans la question, et l'entrée quitte Open Questions & Gaps ; il en va de même pour designman sur un design doc et epicman sur un epic.
- AC-BULKRESOLVE-4 : Given un resolve qui a touché trois documents, When bulkman rend son compte-rendu, Then il nomme chaque document à intégrer et l'agent à lancer, par exemple « 3 entrées résolues dans la story X → storyman refine X ».
- AC-BULKRESOLVE-5 : Given une entrée dont la source porte la même Resolution que le bulk, pas encore intégrée par son propriétaire, When je lance `bulker resolve` ou `bulker refresh`, Then l'entrée quitte le bulk et la source garde question, Proposition et Resolution ; juste après un resolve, le bulk ne montre plus que les entrées à Resolution vide ; le bulk devenu vide est supprimé.
- AC-BULKRESOLVE-6 : Given les cas limites métier, When on les rejoue, Then une entrée de brainstorm reçoit sa Resolution et quitte le bulk comme toute source, et n'est intégrée à la story que si l'humain demande explicitement à storyman refine de tenir compte du brainstorm ; une source dont la `Resolution:` est déjà remplie d'une autre réponse n'est pas écrasée, la source l'emporte, l'entrée quitte le bulk et le compte-rendu la nomme une fois ; aucun bulk ne porte plus de marque CONFLICT ; un second resolve sur des entrées déjà recopiées ne réécrit aucune source ; une entrée déjà intégrée par son propriétaire, donc absente de sa source, est ignorée sans bloquer le run ; une entrée dont la question diffère de sa source bloque tout le resolve sans aucune écriture, contrairement à aujourd'hui où elle est seulement sautée.

Edge cases to test:

- A multi-line free-text Resolution lands in the source with its continuation lines intact, in a CRLF story.
- The last pending entries copied by one `resolve`: the bulk is deleted in the same run (the `it.todo` of `test/resolve.spec.ts`).
- A bulk left by an older resolve, its copied entries still listed (trwg case): the next `refresh` or `resolve` drops them, writes no source, names none of them.
- A second `resolve` right after the first: no source written, the copied entries no longer in the bulk, no follow-up.
- An exit 4 on the bulk write: the next `resolve` writes no source and rebuilds the bulk without the entries copied by the failed run.
- A source entry answered by hand with another value: source untouched, entry gone from the bulk, named once `answered-in-source`, the other entries of the same document still copied; the following run names nothing.
- A Resolution filled in the bulk only, source empty: `refresh` keeps the entry and its answer, waiting for `resolve`.
- An entry carrying `Route: registrar` whose source already holds a Resolution: no refusal, the entry leaves the bulk.
- `resolve` after the owner integrated the entry, before any `refresh`: skipped `not-in-source`, the run does not fail.
- One drifted question among several filled entries: nothing written in any document, bulk included.

## Dependencies

- Depends on: bulk-oq-flow (commit 57508be), whose `runResolve` rebuilds the bulk through `planRefresh`. Amends the landed better-bulkman contract.
