---
feature: lgtm-ok
infix: OKANSWER
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'fab1571'
sources: '[story](./lgtm-ok.story.md), [brainstorm](./lgtm-ok.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---
# Design: `ok` reads as `lgtm` in an Answer

Status note: validated by boss atw

## Goal

The value of an entry's `Answer:` line gets a second spelling of acceptance, `ok`, with a tolerant reading (case, surrounding spaces, final `.` or `!`). The rule is written once, in `skills/open-question/SKILL.md` §Rules; every other mention that defines the human's value points to it, every agent signature stays `lgtm (<agent>)`. Prose only. Why: [story](./lgtm-ok.story.md).

## Boundaries

No API touched: no library, CLI, HTTP or MCP API changes, no Go code. `bulker resolve` copies an Answer verbatim and `isFilled` in `go/internal/bulker` counts any non-empty value as filled, so an `ok` enters the resolve path like a `lgtm`. No figure, no definition.

The contract that changes is a format agents read: the value of the `Answer:` line, defined in `skills/open-question/SKILL.md` §Rules.

Reading of an Answer value, surrounding whitespace trimmed:

- empty: pending. A legacy `Note: lgtm` line reads as an empty Answer.
- `ok` or `lgtm`, any case, optionally followed by a final `.` or `!` (spaces before it allowed): the Proposition accepted as written. One rule covers both spellings: `LGTM`, `lgtm.` and `ok !` all accept.
- `lgtm (<agent>)`, `lgtm (boss)`, `lgtm (boss atw)`: signed acceptance, unchanged.
- `lgtm (boss atw) : <option>`: boss's option, unchanged.
- anything else: free text, the human's own arbitration. Includes `ok ?`, `ok mais …`, `ok : <option>`, `lgtm` followed by text, `okay`, `oui`, `yes`, `ok (<agent>)`.

Mentions, after the change:

- `skills/open-question/SKILL.md` §Rules (line 53): the single definition, the reading above in one or two sentences.
- `skills/open-question/SKILL.md` §Lifecycle (line 69): a tool writes `lgtm`, `ok` or the free text; points to §Rules for the meaning.
- `skills/compound-routine/references/ubiquitous-language.md` (line 37): the Answer field points to `open-question` §Rules, no restated meaning.
- `skills/compound-routine/SKILL.md` §Words (line 81): `lgtm` keeps its conversation meaning; its Answer meaning points to `open-question` §Rules. No `ok` line.
- `agents/tddman.md` (line 94, applying a ruling) and `agents/boss.md` (line 28, rloq mode): they read a human value, they point to `open-question` §Rules instead of naming `lgtm` alone.
- `README.md` (line 91): a user summary, outside the skills and agents of AC-OKANSWER-3; already states `lgtm` or `ok`. Its wording is docman's, per the story's documentation plan.
- Unchanged, signatures only: the `lgtm (<agent>)` and `lgtm (boss atw)[ : <option>]` forms in `agents/boss.md`, `designman.md`, `storyman.md`, `epicman.md`, `bsman.md`, `skills/relevant-oq/SKILL.md`; the conversation trigger of `skills/brainstorm/SKILL.md` (line 64); the comment of `go/internal/bulker/section.go:5`.

## Technical Constraints

- The readers are LLM agents applying prose: the rule must be applicable by reading §Rules alone, with no tool and no lookup table elsewhere.
- No migration: existing `lgtm` Answers, signatures and `Note: lgtm` lines keep their meaning; Go tests and testdata keep `lgtm`.

## Requirements

- R-OKANSWER-01: An Answer `ok` resolves like `lgtm`: the Proposition is carried as written and the entry deleted; when the Proposition contradicts an AC, the entry stays and the report names it.
- R-OKANSWER-02: The acceptance values are read with case ignored, surrounding whitespace ignored and one final `.` or `!` ignored; a final `?` is not ignored.
- R-OKANSWER-03: Any other value is free text, the human's arbitration: `ok` or `lgtm` followed by text, `ok ?`, `okay`, `oui`, `yes`, `ok (<agent>)`.
- R-OKANSWER-21: `skills/open-question/SKILL.md` §Rules is the only place that defines the meaning of an Answer value.
- R-OKANSWER-22: The mentions in `open-question` §Lifecycle, `ubiquitous-language.md`, `compound-routine` §Words, `agents/tddman.md` and `agents/boss.md` that describe the human's value point to §Rules.
- R-OKANSWER-41: Agents sign `lgtm (<agent>)` and `lgtm (boss atw)[ : <option>]` only, never `ok`.
- R-OKANSWER-42: `ok` is not a §Words entry and keeps its ordinary meaning in conversation.
- R-OKANSWER-43: A legacy `Note: lgtm` line reads as an empty Answer; no document is migrated.

## Acceptance Criteria

- AC-OKANSWER-1 : Given une entrée, Open Question ou Gap, dont l'`Answer:` vaut `ok`, When la story, le design ou l'epic est resolve, Then la Proposition est portée comme pour `lgtm`, l'entrée est supprimée; si la Proposition contredit un AC, l'entrée reste et le rapport la nomme, comme pour `lgtm`.
- AC-OKANSWER-2 : Given `ok` suivi de texte (`ok mais …`, `ok : <option>`), When l'entrée est resolve, Then c'est un texte libre, l'arbitrage propre de l'humain, comme `lgtm` suivi de texte.
- AC-OKANSWER-3 : Given la règle de l'Answer, When on lit les skills et les agents, Then elle n'est définie qu'une fois, dans `open-question` §Rules; les autres mentions y renvoient ou restent `lgtm` seul quand elles décrivent la signature d'un agent.
- AC-OKANSWER-4 : Given une conversation ou §Words, When l'humain écrit « ok », Then rien ne change : `ok` n'est pas un mot de routine et n'a de sens spécial que comme valeur d'`Answer:`.
- AC-OKANSWER-5 : Given les cas limites, When ils sont rejoués, Then `OK`, `Ok` et `ok` valent la même chose; les espaces autour et une ponctuation finale (`ok.`, `ok !`) sont ignorés; `ok ?`, `okay`, `oui` et `yes` sont du texte libre, seul `ok` est l'alias, et un `?` final n'est pas ignoré (une question n'est pas un oui); les agents signent toujours `lgtm (<agent>)`, jamais `ok (<agent>)`, et une ligne `ok (<agent>)` est du texte libre; l'ancienne ligne `Note: lgtm` reste lue comme une Answer vide.

Edge cases to test:

- An `ok` typed in the epic bulk, copied by `bulker resolve` into its source, then resolved by the owner like `lgtm`.
- A review RLOQ of a design answered `ok`: tddman applies the Proposition.
- An `ok` on an entry whose Proposition contradicts an AC: the entry stays, the report names it.
- ` Ok ! ` and `OK.`: acceptance. `ok ?` and `ok (designman)`: free text.

## Dependencies

- Blocks: no-slang (it then deletes §Words of `skills/compound-routine/SKILL.md`, the `lgtm` line included).
