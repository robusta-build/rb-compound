---
feature: free-spike
infix: FREESPIKE
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'e9fc022'
sources: '[story](free-spike.story.md), [brainstorm](free-spike.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---
# Design: remove the spike notion from the agents

Status note: validated by boss atw

## Goal

Delete every spike mention from `agents/codebot.md` and `agents/boss.md`, and reduce the launch rule of boss to one readable fact: the story has a design file (tddman) or not (codebot). The why is in the [story](free-spike.story.md).

## Boundaries

No API touched: two agent prompt files change, `agents/codebot.md` and `agents/boss.md`. The `Spike: yes/no` line of the codebot report is read by boss only; no Go code, hook or skill reads it (`grep -rni spike go/ hooks/ skills/` returns nothing).

## Technical Constraints

- The `description` key of `agents/codebot.md` is one YAML double-quoted string with `\n` escapes and an `<example>` block. The edit keeps it a single valid line; the example stays unchanged.
- Agent files stay in English.

## Requirements

### codebot

- R-FREESPIKE-01: The `description` of `agents/codebot.md` reads "For a story without design file, or an API not yet clear enough for test-first." in place of "For spikes, prototypes, or an API not yet clear enough for test-first."; the rest of the string is unchanged.
- R-FREESPIKE-02: The opening paragraph loses the sentence "Often the work is a spike."
- R-FREESPIKE-03: The Implementation First principle loses "No test for throwaway spike code"; the rule "add tests only where they pay" stays as written.
- R-FREESPIKE-04: §Writing code loses "A spike follows the same rules."; the `rbc:code-comments` call on every run stays as written.
- R-FREESPIKE-05: The completion report template loses the `Spike: yes/no` line; no line replaces it.

### boss

- R-FREESPIKE-21: Phase 6 step 1 of `agents/boss.md` reads "Launch tddman when the story has a design file, codebot when it has none:". The prompt template under it is unchanged.

### Chain

- R-FREESPIKE-41: No spike key, marker or report line exists in a story, a design, the frontmatter schema, a hook or the Go harness: after the change, `grep -rni spike agents/ skills/ hooks/ go/ README.md` returns nothing.

## Acceptance Criteria

- AC-FREESPIKE-4 : Given une story, When elle suit la chaîne, Then toutes les gates s'appliquent sans exception: aucune clé ni aucun marqueur de spike ne les lève.
- AC-FREESPIKE-5 : Given codebot, When on lit sa description, ses règles et son rapport, Then il se présente comme l'agent code-first d'une story sans design ou d'une API pas encore claire, sans mention de spike ni ligne `Spike: yes/no`.
- AC-FREESPIKE-6 : Given une story sans design file, When boss choisit l'agent de code, Then il lance codebot; avec un design file, il lance tddman; aucune branche ne dépend d'un spike.
- AC-FREESPIKE-7 : Given les cas limites métier, When on les rejoue, Then une story sans design file à API claire passe quand même par codebot: l'absence de design suffit ; une story avec design file dont l'API reste floue reste chez tddman, le retour vers codebot passe par un nouveau design ; du code écrit à côté, committé tel quel, n'est arrêté par aucune gate, car ce n'est pas une story et aucun agent n'est lancé

Edge cases to test:

- A story without design file whose API is clear: boss launches codebot.
- A story with a design file whose API turns out unclear while coding: tddman goes on; codebot comes back only through a new design.
- Code written aside and committed as is: no gate runs, no agent is launched.
