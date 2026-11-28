# Story : entry key — a stable identity for every Gap and Open Question

**Dernière mise à jour :** 2026-08-09
**Feature :** entry-key
**Infix :** ENTRYKEY
**Status :** LANDED (2026-08-09, commit 64b29ab)

## Story

As the maintainer of the Compound repo, I want every entry of an `## Open Questions & Gaps` section to carry a key of its own, so that a question can be found again by lookup instead of by matching its prose word for word.

## Contexte & objectif

An entry was labelled `Gap 1` / `Open Question 1`, a number belonging to its position rather than to itself, so the only identity left was the source path plus the exact question text — which is what forced the bulk contract into "verbatim or nothing". A key carried in the head line turns that matching into a lookup. The story was Dep 1 of `better-bulkman`, and the `bulker` command shipped on top of it in `c03710a`.

## Livré

- `skills/open-question/SKILL.md` : the entry format shows keyed head lines, `Gap-<INFIX>-n` / `OQ-<INFIX>-n`, and a new "The key" section carries the shared numbering sequence, the Infix each document type uses, the accepted duplicate-Infix case and the no-migration rule. The ownership rule now references an entry by key rather than by position.
- `agents/storyman.md` : the single literal entry template becomes `- OQ-<INFIX>-1 : <question>`.
- `skills/bulk/SKILL.md` : the key becomes entry identity, with source path plus verbatim question text kept as the keyless fallback; its own format template is keyed `Gap-<INFIX>-1` then `OQ-<INFIX>-2`, so the shared sequence shows in the example.
- `agents/bsman.md` and `skills/brainstorm/SKILL.md` : the brainstorm header gains an explicit `**Infix :**` line.
- Left out as planned: the legacy `## Open Questions` and `## Gaps / Open Questions` headings of `features/statusline/` and `features/poste-dev/` are not converted.

## Décisions

- 2026-08-08 — A brainstorm's entry keys carry the story's Infix quoted verbatim, and the `.brainstorm.md` header gains an explicit `**Infix :**` line. Pourquoi : it is the Infix `bsman` already uses for the `R-` it numbers, and a key must read without opening the story. A story and its brainstorm sharing an Infix is accepted, the bulk keeping them apart by source path. Arbitrage humain.
- 2026-08-08 — Numbering is a single sequence shared by both types inside one document. Pourquoi : the skill stated per-type numbering, against the epic's 2026-07-18 structuring decision and against what the live documents carry — this landed as a correction of that contradiction, not only as an addition.
- 2026-08-08 — Existing keyless entries are not migrated by a sweep. Pourquoi : the owning agent adds the key on its next pass, and no tool ever writes a key into a source document.

## Documentation updates

- changed `README.md`, commit `cb228d5` — the tour gained a subsection on how doubts travel: Gap vs Open Question, and the key as identity.
- create the `entry key` entry in the `<claude-config>` UL glossary — why: the term is defined today inside `better-bulkman.design.md` alone, while it becomes a format every writing agent emits. No glossary exists in this repo yet; epicman bootstraps it under item 6 of `features/design-pipeline-epic/design-pipeline.epic.md`.
