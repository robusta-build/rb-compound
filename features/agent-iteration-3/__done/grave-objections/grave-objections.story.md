---
feature: grave-objections
epic: agent-iteration-3
infix: GRAVEOBJECTION
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : Les objections graves du reviewer remontent à Nicolas en atw

## Story

En tant que Nicolas, je veux que les objections graves du reviewer me parviennent même en `boss atw`, sans arrêter le run, afin que le regard extérieur du reviewer ne soit pas effacé quand boss décide à ma place.

## Context & goal

Décision de Nicolas du 2026-12-11 (OQ-QUALITYGATES-4) : les objections graves remontent à lui même en atw, sans arrêter le run. reviewbot porte maintenant la gravité sur l'objection, tddman la transmet jusqu'à la RLOQ de revue et à son rapport, boss la liste dans son rapport final avec décision et signature.

## Delivered

### Requirements

- R-GRAVEOBJECTION-01: An objection line of the Review carries `grave` after its judgement when reviewbot judges it grave; an unmarked line is not grave; a `withdrawn` line never carries the mark.
- R-GRAVEOBJECTION-02: Grave means an AC not met, a data loss or corruption, or a security flaw; style and duplication never are; reviewbot alone judges, with no threshold per AC.
- R-GRAVEOBJECTION-03: In the reply call, reviewbot reads the mark of each `Objection` line, re-judges the gravity of each kept objection on the current diff, and writes the mark of this call.
- R-GRAVEOBJECTION-21: The `Objection` line of the reply prompt carries the mark of the last Review.
- R-GRAVEOBJECTION-22: The gravity of an objection is the mark of the last Review that holds it.
- R-GRAVEOBJECTION-23: The review RLOQ of a grave objection reads `reviewbot holds a grave <judgement> objection on <path>` in its head line, and its Rationale opens on `<path>:<line>`.
- R-GRAVEOBJECTION-24: The report holds one `Grave objection: O<n> <judgement> — <path>:<line> — <review RLOQ key>` line per grave objection kept after the second response; an objection without evidence stays among the ignored, without the mark.
- R-GRAVEOBJECTION-41: In atw, every grave review RLOQ of a story the run advances, ruled by boss or found answered by a human, reaches the human by the run's final message, whatever that channel is named.
- R-GRAVEOBJECTION-42: The final message carries a `Grave objections` block after `Against the story`, one line per entry: key, file, `<judgement> <path>:<line>`, decision, signature; the entry is not repeated under `Decided by boss atw`.
- R-GRAVEOBJECTION-43: A grave review RLOQ is ruled like any review RLOQ (Phase 6 step 6); its gravity is no stop motive, listed under §Stop list §Not a stop.
- R-GRAVEOBJECTION-44: A grave review RLOQ already answered by a human gets no Answer and no `D<n>` line from boss; boss reads it, with its answer, before the `rbc:designman resolve` or `update` that would delete it.
- R-GRAVEOBJECTION-45: The `D<n>` line of a ruled grave objection opens its `Why:` with `grave <judgement> objection at <path>:<line>`.
- R-GRAVEOBJECTION-46: Outside atw, boss's handling of a review RLOQ does not change.

### Acceptance Criteria

- AC-GRAVEOBJECTION-1 : Given une revue, When le reviewer juge qu'une objection est grave, Then il la marque du mot `grave` après le jugement (`O2 quality grave kept: …`) dans son message final ; une objection sans marque n'est pas grave. Est grave une objection qui montre un AC non tenu, une perte ou corruption de données, ou une faille de sécurité ; le style et les doublons ne le sont jamais. Le reviewer seul juge, sans seuil supplémentaire par AC.
- AC-GRAVEOBJECTION-2 : Given une objection grave encore tenue à la fin de la boucle de tddman, When tddman rend son rapport, Then le rapport la nomme avec sa gravité, son `<path>:<line>` et la clé de la RLOQ de revue ; si la gravité diffère entre les deux appels du reviewer, la marque du dernier appel fait foi.
- AC-GRAVEOBJECTION-3 : Given un run `boss atw` où boss tranche la RLOQ de revue d'une objection grave, When le run se termine, Then le rapport final de boss liste l'objection, la décision prise et sa signature.
- AC-GRAVEOBJECTION-4 : Given le rapport final de boss remplacé un jour par un autre canal, When une objection grave existe, Then elle remonte par ce canal : la règle vise le rapport tant qu'il existe, jamais son nom.
- AC-GRAVEOBJECTION-5 : Given une objection grave tenue en atw, When boss la tranche, Then le run continue : rien n'est arrêté ni bloqué à cause de la gravité.
- AC-GRAVEOBJECTION-6 : Given les cas limites, When ils sont rejoués, Then une objection retirée ne remonte pas, même grave ; une grave corrigée puis retirée non plus ; une objection sans preuve reste nommée comme aujourd'hui, jamais grave ; hors atw rien ne change, la RLOQ attend Nicolas dans le design ; deux graves tenues sur une story figurent chacune au rapport final avec sa décision et sa signature ; une grave dont la RLOQ de revue est déjà répondue par Nicolas n'est pas retranchée par boss et remonte avec sa réponse comme décision ; une ligne déjà remontée au rapport d'un run reste après qu'un run ultérieur a levé l'objection.

## Boundaries

Le prompt et le message final d'un agent sont l'API bibliothèque du package `agents`, comme dans tdd-review-loop. Modifiée : la grammaire de la Review (mot `grave`, `agents/reviewbot.md`) et les lignes de rapport de tddman et de boss (`agents/tddman.md`, `agents/boss.md`). Aucun code Go ne lit la Review.

## Decisions

- 2026-12-12 — Livrée avec le commit d'implémentation 47c341d, tddman et reviewbot verts. Why: validation par `boss atw agent-iteration-3`.

## Documentation updates

- changed la grammaire de la Review, mot `grave` et critères de gravité in `agents/reviewbot.md`
- changed la boucle de revue et le rapport in `agents/tddman.md`
- changed le rapport final et le Decision register in `agents/boss.md`
- added l'entrée grave in `skills/compound-routine/references/ubiquitous-language.md`
- added le bloc `Grave objections` in `docs/boss.md`, blocs du rapport
