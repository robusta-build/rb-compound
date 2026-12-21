---
feature: free-spike
epic: agent-iteration-3
infix: FREESPIKE
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : Retirer la notion de spike des agents

## Story

En tant que Nicolas, je veux que les agents ne connaissent plus la notion de spike, afin que le harness reste hors du sujet: un spike est du code fait à côté, hors du pipeline, et aucune gate ne se lève pour lui.

## Contexte & objectif

Un spike n'est pas une story: du code fait à côté, committé tel quel, sans déclaration de spike ni marqueur. codebot reste l'agent code-first d'une story sans design ou d'une API pas encore claire, sans « spike » ni ligne `Spike: yes/no`; boss lance codebot quand la story n'a pas de design file.

## Livré

### Requirements

- R-FREESPIKE-01: The `description` of `agents/codebot.md` reads "For a story without design file, or an API not yet clear enough for test-first." in place of "For spikes, prototypes, or an API not yet clear enough for test-first."; the rest of the string is unchanged.
- R-FREESPIKE-02: The opening paragraph loses the sentence "Often the work is a spike."
- R-FREESPIKE-03: The Implementation First principle loses "No test for throwaway spike code"; the rule "add tests only where they pay" stays as written.
- R-FREESPIKE-04: §Writing code loses "A spike follows the same rules."; the `rbc:code-comments` call on every run stays as written.
- R-FREESPIKE-05: The completion report template loses the `Spike: yes/no` line; no line replaces it.
- R-FREESPIKE-21: Phase 6 step 1 of `agents/boss.md` reads "Launch tddman when the story has a design file, codebot when it has none:". The prompt template under it is unchanged.
- R-FREESPIKE-41: No spike key, marker or report line exists in a story, a design, the frontmatter schema, a hook or the Go harness: after the change, `grep -rni spike agents/ skills/ hooks/ go/ README.md` returns nothing.

### Acceptance Criteria

- AC-FREESPIKE-4 : Given une story, When elle suit la chaîne, Then toutes les gates s'appliquent sans exception: aucune clé ni aucun marqueur de spike ne les lève.
- AC-FREESPIKE-5 : Given codebot, When on lit sa description, ses règles et son rapport, Then il se présente comme l'agent code-first d'une story sans design ou d'une API pas encore claire, sans mention de spike ni ligne `Spike: yes/no`.
- AC-FREESPIKE-6 : Given une story sans design file, When boss choisit l'agent de code, Then il lance codebot; avec un design file, il lance tddman; aucune branche ne dépend d'un spike.
- AC-FREESPIKE-7 : Given les cas limites métier, When on les rejoue, Then une story sans design file à API claire passe quand même par codebot: l'absence de design suffit ; une story avec design file dont l'API reste floue reste chez tddman, le retour vers codebot passe par un nouveau design ; du code écrit à côté, committé tel quel, n'est arrêté par aucune gate, car ce n'est pas une story et aucun agent n'est lancé

## Boundaries

Aucune API touchée. Deux fichiers d'agents changent: `agents/codebot.md` et `agents/boss.md`. Aucun marqueur de spike n'est introduit dans les stories ni dans le harness, qui reste hors du sujet.

## Décisions

- 2026-12-11 — un spike ne passe par aucune quality gate, par définition. Why: réponse à OQ-QUALITYGATES-1.
- 2026-12-12 — un spike n'est pas une story et n'a pas de déclaration (ni clé ni marqueur). Why: personne n'a besoin de le connaître. Réf : OQ-FREESPIKE-1
- 2026-12-12 — la story devient le retrait de la notion de spike des agents; boss lance codebot sans design file, sans branche spike. Why: le harness reste hors du sujet. Réf : OQ-FREESPIKE-2

## Documentation updates

- changed `agents/codebot.md`: retiré les mentions de spike et `Spike: yes/no` du rapport
- changed `agents/boss.md`: la règle de lancement est « tddman, ou codebot quand la story n'a pas de design file »
- changed `docs/boss.md`: étape 6, « codebot for a story without design »
- changed `docs/agents.md`: §codebot, « for a story without design, or an API not yet clear enough for test-first »
