---
feature: lgtm-ok
epic: agent-iteration-3
infix: OKANSWER
status: ACTIVE
resolved: '2026-12-12'
---
# Story : `ok` vaut `lgtm` comme valeur d'Answer

## Story

En tant que Nicolas, je veux que `ok` écrit dans l'`Answer:` d'une Open Question ou d'un Gap vaille `lgtm`, la Proposition acceptée telle qu'écrite, afin de répondre en deux lettres sans retenir un mot de jargon.

## Context & goal

Aujourd'hui seul `lgtm` signifie « la Proposition acceptée telle qu'écrite » comme valeur d'Answer. La règle vit dans `skills/open-question/SKILL.md` §Rules (ligne 53) et se recopie ailleurs : `SKILL.md` ligne 69 (un outil écrit `lgtm` ou le texte libre), `skills/compound-routine/references/ubiquitous-language.md` ligne 37 (les champs d'une entrée), `skills/compound-routine/SKILL.md` ligne 81 (§Words).

Aucun code Go n'interprète `lgtm` : `bulker resolve` copie l'Answer verbatim, la seule mention est un commentaire hérité dans `go/internal/bulker/section.go:5`. Le changement est de la prose, dans les skills et les agents.

`ok` est une valeur saisie par l'humain. Seul `ok` est l'alias : `okay`, `oui`, `yes` sont du texte libre. Les signatures des agents restent `lgtm (<agent>)` et `lgtm (boss atw)[ : <option>]`. `ok` n'entre pas dans §Words : en conversation, « ok » garde son sens ordinaire et ne veut jamais dire « fais la chose dont on vient de parler ».

## Acceptance Criteria

- AC-OKANSWER-1 : Given une entrée, Open Question ou Gap, dont l'`Answer:` vaut `ok`, When la story, le design ou l'epic est resolve, Then la Proposition est portée comme pour `lgtm`, l'entrée est supprimée; si la Proposition contredit un AC, l'entrée reste et le rapport la nomme, comme pour `lgtm`.
- AC-OKANSWER-2 : Given `ok` suivi de texte (`ok mais …`, `ok : <option>`), When l'entrée est resolve, Then c'est un texte libre, l'arbitrage propre de l'humain, comme `lgtm` suivi de texte.
- AC-OKANSWER-3 : Given la règle de l'Answer, When on lit les skills et les agents, Then elle n'est définie qu'une fois, dans `open-question` §Rules; les autres mentions y renvoient ou restent `lgtm` seul quand elles décrivent la signature d'un agent.
- AC-OKANSWER-4 : Given une conversation ou §Words, When l'humain écrit « ok », Then rien ne change : `ok` n'est pas un mot de routine et n'a de sens spécial que comme valeur d'`Answer:`.
- AC-OKANSWER-5 : Given les cas limites, When ils sont rejoués, Then `OK`, `Ok` et `ok` valent la même chose; les espaces autour et une ponctuation finale (`ok.`, `ok !`) sont ignorés; `ok ?`, `okay`, `oui` et `yes` sont du texte libre, seul `ok` est l'alias, et un `?` final n'est pas ignoré (une question n'est pas un oui); les agents signent toujours `lgtm (<agent>)`, jamais `ok (<agent>)`, et une ligne `ok (<agent>)` est du texte libre; l'ancienne ligne `Note: lgtm` reste lue comme une Answer vide.

## Boundaries

Aucune API touchée : prose de skills et d'agents, aucun code Go ne change.

## Documentation updates

- change la règle de l'Answer, `ok` égale `lgtm`, casse et ponctuation, texte libre in `skills/open-question/SKILL.md` §Rules (ligne 53) — why: définition unique
- change la phrase « un outil écrit `lgtm` ou le texte libre » in `skills/open-question/SKILL.md` (ligne 69) — why: renvoyer à §Rules, valeur `lgtm` ou `ok`
- change la définition de `lgtm` comme Answer in `skills/compound-routine/references/ubiquitous-language.md` (ligne 37) — why: renvoyer à `open-question` §Rules au lieu de recopier
- change la mention de `lgtm` comme Answer in `skills/compound-routine/SKILL.md` §Words (ligne 81) — why: renvoyer à §Rules, sans ajouter `ok` aux mots de routine
- change la mention « `lgtm` or `ok` takes the Proposition as written » in `README.md` (ligne 91) — why: renvoyer à `open-question` §Rules ou rester un résumé utilisateur
- agents (`boss`, `storyman`, `designman`, `epicman`, `bsman`, `tddman`), `skills/brainstorm/SKILL.md`, `skills/relevant-oq/SKILL.md` : inchangés tant qu'ils décrivent une signature `lgtm (<agent>)`; une mention qui définit la valeur de l'humain renvoie à §Rules
