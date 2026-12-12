---
feature: grave-objections
epic: agent-iteration-3
infix: GRAVEOBJECTION
status: ACTIVE
resolved: '2026-12-12'
---
# Story : Les objections graves du reviewer remontent à Nicolas en atw

## Story

En tant que Nicolas, je veux que les objections graves du reviewer me parviennent même en `boss atw`, sans arrêter le run, afin que le regard extérieur du reviewer ne soit pas effacé quand boss décide à ma place.

## Context & goal

Décision de Nicolas du 2026-12-11, réponse à OQ-QUALITYGATES-4 (`features/__done/quality-gates-epic/quality-gates.epic.md`) : les objections graves remontent à lui même en atw, sans arrêter le run ; par le rapport s'il existe encore, sinon par le canal qui l'a remplacé.

Aujourd'hui `rbc:reviewbot` rend des objections `O<n> <jugement> new|kept|withdrawn`, sans gravité. `rbc:tddman` y répond en boucle ; une objection encore tenue après sa seconde réponse devient une RLOQ de revue dans le design. En atw, boss tranche cette RLOQ comme les autres : l'objection se perd dans `decisions-and-questions.md`. Le reviewer étant le seul regard extérieur de la chaîne, une objection grave doit rester visible à la fin du run.

Le but : une gravité portée par l'objection, et un relais jusqu'au rapport final de boss. Le run continue ; remonter n'est pas arrêter.

## Acceptance Criteria

- AC-GRAVEOBJECTION-1 : Given une revue, When le reviewer juge qu'une objection est grave, Then il la marque du mot `grave` après le jugement (`O2 quality grave kept: …`) dans son message final ; une objection sans marque n'est pas grave. Est grave une objection qui montre un AC non tenu, une perte ou corruption de données, ou une faille de sécurité ; le style et les doublons ne le sont jamais. Le reviewer seul juge, sans seuil supplémentaire par AC.
- AC-GRAVEOBJECTION-2 : Given une objection grave encore tenue à la fin de la boucle de tddman, When tddman rend son rapport, Then le rapport la nomme avec sa gravité, son `<path>:<line>` et la clé de la RLOQ de revue ; si la gravité diffère entre les deux appels du reviewer, la marque du dernier appel fait foi.
- AC-GRAVEOBJECTION-3 : Given un run `boss atw` où boss tranche la RLOQ de revue d'une objection grave, When le run se termine, Then le rapport final de boss liste l'objection, la décision prise et sa signature.
- AC-GRAVEOBJECTION-4 : Given le rapport final de boss remplacé un jour par un autre canal, When une objection grave existe, Then elle remonte par ce canal : la règle vise le rapport tant qu'il existe, jamais son nom.
- AC-GRAVEOBJECTION-5 : Given une objection grave tenue en atw, When boss la tranche, Then le run continue : rien n'est arrêté ni bloqué à cause de la gravité.
- AC-GRAVEOBJECTION-6 : Given les cas limites, When ils sont rejoués, Then une objection retirée ne remonte pas, même grave ; une grave corrigée puis retirée non plus ; une objection sans preuve reste nommée comme aujourd'hui, jamais grave ; hors atw rien ne change, la RLOQ attend Nicolas dans le design ; deux graves tenues sur une story figurent chacune au rapport final avec sa décision et sa signature ; une grave dont la RLOQ de revue est déjà répondue par Nicolas n'est pas retranchée par boss et remonte avec sa réponse comme décision ; une ligne déjà remontée au rapport d'un run reste après qu'un run ultérieur a levé l'objection.

## Boundaries

Le prompt et le message final d'un agent sont l'API bibliothèque du package `agents`, comme dans tdd-review-loop. Modifiée ici : la grammaire de la Review (mot `grave`, `agents/reviewbot.md`) et les lignes de rapport de tddman et de boss (`agents/tddman.md`, `agents/boss.md`). Aucun code Go ne lit la Review.

## Documentation updates

- change la grammaire de la Review, mot `grave` et critères de gravité in `agents/reviewbot.md` — why: le reviewer est seul à marquer
- change la boucle de revue et le rapport in `agents/tddman.md` — why: porter la marque dans l'`Objection` de la boucle et nommer les graves tenues
- change le rapport final et le Decision register in `agents/boss.md` — why: lister les objections graves tranchées en atw
- ajoute l'entrée objection, la marque grave in `skills/compound-routine/references/ubiquitous-language.md` — why: le mot `grave` entre dans le langage commun
- ajoute le bloc `Grave objections` in `docs/boss.md`, blocs du rapport — why: documenter ce que Nicolas lit à la fin d'un run atw
