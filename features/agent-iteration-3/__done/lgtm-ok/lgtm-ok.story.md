---
feature: lgtm-ok
epic: agent-iteration-3
infix: OKANSWER
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : `ok` vaut `lgtm` comme valeur d'Answer

## Story

En tant que Nicolas, je veux que `ok` écrit dans l'`Answer:` d'une Open Question ou d'un Gap vaille `lgtm`, la Proposition acceptée telle qu'écrite, afin de répondre en deux lettres sans retenir un mot de jargon.

## Context & goal

Seul `lgtm` signifiait « la Proposition acceptée telle qu'écrite » comme valeur d'Answer, et la règle était recopiée en plusieurs endroits. `ok` est désormais un alias saisi par l'humain, défini une seule fois dans `skills/open-question/SKILL.md` §Rules; les autres mentions y renvoient. Prose seulement, aucun code Go ne change; les agents signent toujours `lgtm (<agent>)`, et `ok` n'entre pas dans §Words.

## Delivered

### Requirements

- R-OKANSWER-01: An Answer `ok` resolves like `lgtm`: the Proposition is carried as written and the entry deleted; when the Proposition contradicts an AC, the entry stays and the report names it.
- R-OKANSWER-02: The acceptance values are read with case ignored, surrounding whitespace ignored and one final `.` or `!` ignored; a final `?` is not ignored.
- R-OKANSWER-03: Any other value is free text, the human's arbitration: `ok` or `lgtm` followed by text, `ok ?`, `okay`, `oui`, `yes`, `ok (<agent>)`.
- R-OKANSWER-21: `skills/open-question/SKILL.md` §Rules is the only place that defines the meaning of an Answer value.
- R-OKANSWER-22: The mentions in `open-question` §Lifecycle, `ubiquitous-language.md`, `compound-routine` §Words, `agents/tddman.md` and `agents/boss.md` that describe the human's value point to §Rules.
- R-OKANSWER-41: Agents sign `lgtm (<agent>)` and `lgtm (boss atw)[ : <option>]` only, never `ok`.
- R-OKANSWER-42: `ok` is not a §Words entry and keeps its ordinary meaning in conversation.
- R-OKANSWER-43: A legacy `Note: lgtm` line reads as an empty Answer; no document is migrated.

### Acceptance Criteria

- AC-OKANSWER-1 : Given une entrée, Open Question ou Gap, dont l'`Answer:` vaut `ok`, When la story, le design ou l'epic est resolve, Then la Proposition est portée comme pour `lgtm`, l'entrée est supprimée; si la Proposition contredit un AC, l'entrée reste et le rapport la nomme, comme pour `lgtm`.
- AC-OKANSWER-2 : Given `ok` suivi de texte (`ok mais …`, `ok : <option>`), When l'entrée est resolve, Then c'est un texte libre, l'arbitrage propre de l'humain, comme `lgtm` suivi de texte.
- AC-OKANSWER-3 : Given la règle de l'Answer, When on lit les skills et les agents, Then elle n'est définie qu'une fois, dans `open-question` §Rules; les autres mentions y renvoient ou restent `lgtm` seul quand elles décrivent la signature d'un agent.
- AC-OKANSWER-4 : Given une conversation ou §Words, When l'humain écrit « ok », Then rien ne change : `ok` n'est pas un mot de routine et n'a de sens spécial que comme valeur d'`Answer:`.
- AC-OKANSWER-5 : Given les cas limites, When ils sont rejoués, Then `OK`, `Ok` et `ok` valent la même chose; les espaces autour et une ponctuation finale (`ok.`, `ok !`) sont ignorés; `ok ?`, `okay`, `oui` et `yes` sont du texte libre, seul `ok` est l'alias, et un `?` final n'est pas ignoré (une question n'est pas un oui); les agents signent toujours `lgtm (<agent>)`, jamais `ok (<agent>)`, et une ligne `ok (<agent>)` est du texte libre; l'ancienne ligne `Note: lgtm` reste lue comme une Answer vide.

## Boundaries

Aucune API touchée : prose de skills et d'agents, aucun code Go ne change.

## Decisions

- 2026-12-12 — `ok` est un alias de `lgtm` défini une seule fois dans `open-question` §Rules, les autres mentions y renvoient. Why: définition unique, signatures des agents inchangées.

## Documentation updates

- changed la règle de l'Answer (`ok` égale `lgtm`, casse et ponctuation, texte libre) in `skills/open-question/SKILL.md` §Rules
- changed la phrase sur la valeur écrite par un outil in `skills/open-question/SKILL.md`, renvoi à §Rules
- changed la définition de `lgtm` comme Answer in `skills/compound-routine/references/ubiquitous-language.md`, renvoi à §Rules
- changed la mention de `lgtm` comme Answer in `skills/compound-routine/SKILL.md` §Words, sans ajouter `ok`
- kept la mention « `lgtm` or `ok` takes the Proposition as written » in `README.md`, résumé utilisateur
- changed la restatement de la valeur d'acceptation in `references/designman/bulk.md`, renvoi à `open-question` §Rules
- agents, `skills/brainstorm/SKILL.md`, `skills/relevant-oq/SKILL.md` : inchangés tant qu'ils décrivent une signature `lgtm (<agent>)`
