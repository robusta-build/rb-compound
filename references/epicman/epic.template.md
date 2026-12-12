# Template — epic

Owner: `rbc:epicman`. The agent reads this file at every write and never copies it.

- Mandatory: Feature Statement, Boundaries, Done, To do, Structuring decisions. Before writing, the agent checks that none is missing; a mandatory section missing from an existing document is recreated, never left missing.
- Optional: the others. Omitted when they bring nothing, never left empty.
- The order of the sections is the template's. No section outside the template unless truly necessary.
- `ticket`: optional tracker key of the epic, written only from a request, never copied into a story.
- `version`: the current version of the epic. `dependsOn`: the epic ids separated by `, `, omitted when empty, never an empty value.
- Done and To do are always two separate sections, never a mixed checkbox list. The epic is an index: no `## Stories of the epic`, no delivery history.

The headers below are the English series. In a French project each header and label is written through the French series of `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/headers.md`, except the headers that file lists in §Shared: they are copied verbatim, never translated.

---- Start of the template

```markdown
---
epic: <epic-slug>
infix: <INFIX>
version: <POC | MVP | V1 | V2>
dependsOn: <epic ids>
---

# Epic : <Short, telling title>

## Feature Statement

<As a <role>, I want <capability> so that <benefit>. A narrative wording is acceptable if the format sounds wrong.>

## Context

<Optional. The minimum to understand the epic without opening the stories: the problem, the target architecture (a short ASCII diagram if useful), the major constraints. Condense as the epic moves forward — what is delivered no longer needs to be justified here.>

## Boundaries

<Mandatory. The boundaries the epic crosses, in the format of the `rbc:boundaries` skill (load it before writing), at sketch zoom by default, opened by the LikeC4 figure, tagged elements naming their stories. No mapping imposed between the epic and a module.>


## Done

<One line per story submitted or done, in delivery order. Grammar, the same in both series, the status words never translated: `- [<slug>](<path>) — <goal, 20 words at most> — <status>`. Status `submitted` or `done`, derived from the story, which is authoritative. An archived story links `__done/<slug>/<slug>.story.md`. No date, no commit, no history: they live in the story.>

- [schema](schema/schema.story.md) — Relational schema of the catalog, migrations included — done

## To do

<One line per story still to deliver, in run order, same grammar. Status `not-ready`, `ready`, `brainstorm` or `design-file`. A story to write has no link: `- <slug> — <goal> — not-ready`; a hand-off or pmf detail longer than 20 words goes in indented sub-bullets under it. A story's wait lives in its `dependsOn`, never here.>

- [landing-page](landing-page/landing-page.story.md) — Public landing page with the pricing block — design-file
- [seo](seo/seo.story.md) — Meta tags and sitemap of the landing page — ready
- prospection — Outbound mailing to the first customers — not-ready
  - Hand-off: reuse the contact list exported by schema.


## Open Questions & Gaps

<Optional. The arbitrations still open at epic level, in the format of the `rbc:open-question` skill (an RLOQ's `Answer:` born empty, answered by the human or, in atw, by boss — never an inline marker). A settled question migrates to Structuring decisions.>

## Out of scope

<Optional. What the epic does not cover, in short bullets.>
```

---- End of the template
