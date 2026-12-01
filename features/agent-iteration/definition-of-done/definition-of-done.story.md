---
lastUpdate: '2026-12-01'
feature: definition-of-done
infix: DEFINITIONDONE
status: SUBMITTED
statusDate: '2026-12-01'
commit: '77039ff'
reintegration: '2026-12-01'
---

# Story : Une seule Definition of Done, tenue par donebot, distincte des Acceptance Criteria

## Story

En tant que Nicolas, je veux que la Definition of Done soit une liste unique, commune à toutes les stories et tenue par donebot, et que la story ne porte que ses Acceptance Criteria, afin qu'on ne confonde plus « la story fait ce qu'elle promet » (submit) et « la story est mergée, testée, archivable » (DONE).

## Contexte & objectif

Deux listes de critères DONE divergeaient (`agents/storyman.md` §done et `agents/donebot.md` §1), chacune annoncée comme duplication assumée, et le skill `commit` proposait le submit au nom de la Definition of Done. La liste unique vit dans `agents/donebot.md` §1 Finished and tested, merge sur la branche d'intégration compris ; `rbc:storyman done` et `rbc:epicman done` la lisent sans la recopier. La story ne porte que ses AC ; une section Definition of done reçue devient des AC.

## Livré

### Requirements

- R-DEFINITIONDONE-01: donebot §1 carries the eight criteria of §Boundaries, one bullet each, opened by its name, in that order, with the merge rule and the integration-branch rule absorbed from storyman.
- R-DEFINITIONDONE-02: donebot §1 states the verdict rules of §Boundaries: every failure named (no more "the first one that fails"), `tests` pending only when the others pass, DONE stories archived with their failures named.
- R-DEFINITIONDONE-03: "a deliberate duplication" and "repeat the `rbc:storyman done` list" leave donebot §1; its `description` cites the Definition of Done instead of listing criteria.
- R-DEFINITIONDONE-04: donebot names the open fix keys of a DONE story by reading its Decisions lines and the owner's fix document.
- R-DEFINITIONDONE-21: storyman §done reads donebot §1 and keeps the sequence of §Boundaries; its criteria bullets, its branch rule, "the only definition of the criteria" and "duplication accepted" go.
- R-DEFINITIONDONE-22: storyman done reads a `Checkbot: green <sha>` line from its prompt when present, and returns `Launch: rbc:checkbot after <paths>` without the Agent tool.
- R-DEFINITIONDONE-23: epicman mode 3 reads donebot §1 instead of storyman §done, reads the Checkbot line from its prompt, returns one `Launch:` line for the pending stories, and drops its own dependency rule.
- R-DEFINITIONDONE-41: the commit skill proposes `rbc:storyman submit` on the Acceptance Criteria.
- R-DEFINITIONDONE-42: storyman §Acceptance Criteria turns a received Definition of done section into AC, never rewrites the section.
- R-DEFINITIONDONE-43: the glossary gains the Definition of Done entry; `compound-routine/SKILL.md` step 8 cites the list.
- R-DEFINITIONDONE-44: no story under `features/` outside `__done/` carries `## Definition of done` (true today); `__done/` and `go/internal/bulker/testdata` are untouched.

### Acceptance Criteria

- AC-DEFINITIONDONE-1 : Given le plugin, When on cherche les critères qui font passer une story DONE, Then ils n'existent qu'à un seul endroit, `agents/donebot.md` §1 Finished and tested, merge sur la branche d'intégration compris ; `rbc:storyman done` et `rbc:epicman done` les lisent sans les recopier, et plus aucun texte n'annonce une duplication (« duplication accepted », « deliberate duplication »).
- AC-DEFINITIONDONE-2 : Given une même story SUBMITTED, When `rbc:storyman done`, `rbc:epicman done` ou le scan de `rbc:donebot` la vérifient, Then les trois appliquent la même liste et rendent le même verdict, la sortie nommant chaque critère en échec ; sans ligne `Checkbot: green <sha>` (ou avec un sha qui n'est plus HEAD), le critère tests n'est pas un échec : rien n'est archivé et la sortie rend `Launch: rbc:checkbot after <paths>`, le verdict final venant à la relance.
- AC-DEFINITIONDONE-3 : Given une feature dont les AC semblent tenus après un commit, When le skill `commit` conclut, Then il propose `rbc:storyman submit <feature>` au nom des Acceptance Criteria, jamais de la Definition of Done.
- AC-DEFINITIONDONE-4 : Given un texte brut ou une story existante qui porte une section Definition of done, When storyman l'écrit ou la met à jour, Then ses puces deviennent des AC en Given/When/Then (ou rejoignent le contexte ou les Boundaries quand ce ne sont pas des attentes), et la section n'est pas réécrite ; une story restée sans AC ne bloque ni bsman ni designman, qui nomment le `rbc:storyman update` à lancer. Ce refus est une règle de prose de storyman, sans contrôle Go dans `rbc frontmatter check`.
- AC-DEFINITIONDONE-5 : Given `features/` hors `__done/`, When on cherche une section `## Definition of done` dans les stories, Then aucune n'en porte (`features/storyman/storyman.story.md` archivée telle quelle sous `features/__done/storyman/`), et les fichiers sous `__done/` et les fixtures de test sont inchangés.
- AC-DEFINITIONDONE-6 : Given les cas limites de la liste, When ils sont rejoués, Then une story LANDED se vérifie comme SUBMITTED ; une story dont le commit n'existe que sur une branche non mergée échoue le critère merge, et le scan n'archive pas ; une story sans `## Documentation updates` passe le critère documentation à vide ; une story SUBMITTED au fix ouvert est refusée avec `open fix <key>`, une story DONE au fix ouvert est archivée et ses clés nommées dans le rapport.
- AC-DEFINITIONDONE-7 : Given une story dont Nicolas a forcé le DONE, ou déjà DONE hors `__done/`, When donebot est lancé, Then il l'archive comme toute story DONE hors `__done/`, la sortie nommant chaque critère en échec ; il ne refuse que la story pas encore DONE qui échoue la liste (Réf : OQ-DEFINITIONDONE-2).

## Boundaries

Zoom : les packages du plugin. Les agents et skills sont de la prose ; leur API est leur prompt et leur message final.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified]   (donebot, storyman, epicman)
      │ read
      └──────────→ package `skills` [modified]   (commit, compound-routine)
```

### library API of package `agents` — modified

Client code : `rbc:storyman done`, `rbc:epicman done`, le scan de `rbc:donebot`. La dépendance va de storyman et epicman vers donebot, jamais l'inverse : donebot n'appelle aucun agent.

```ts
type DoneVerdict = {
  feature: string
  passed: boolean
  failed: string[]   // critères nommés, une puce de donebot §1 chacun
  launch?: string    // `rbc:checkbot after <paths>` quand la ligne Checkbot est absente ou périmée
}

interface DefinitionOfDone {
  /** la liste unique de donebot §1, lue par storyman done et epicman done, appliquée par donebot */
  check(feature: string): DoneVerdict;
}
```

### library API of package `skills` — modified

`skills/commit/SKILL.md` : la proposition de submit se fonde sur les AC. `skills/compound-routine/references/ubiquitous-language.md` : Definition of Done et Acceptance Criteria distingués.

## Décisions

- 2026-12-01 — Le critère tests reste le seul qu'un lecteur n'évalue pas seul : sans ligne `Checkbot: green <sha>` égale à HEAD, le verdict est `Launch: rbc:checkbot after <paths>`, pas un échec. Why : epicman n'a pas l'outil Agent (Réf : Gap-DEFINITIONDONE-1).
- 2026-12-01 — La règle de dépendance de `epicman done` est retirée : la liste unique ne la porte pas, les trois sorties rendent le même verdict (Réf : Gap-DEFINITIONDONE-3).
- 2026-12-01 — donebot archive une story DONE forcée en nommant ses critères en échec ; il ne refuse que la story pas encore DONE (Réf : OQ-DEFINITIONDONE-2).

## Documentation updates

- changé §1 Finished and tested dans `agents/donebot.md` — why : devient la seule Definition of Done, merge sur la branche d'intégration absorbé, sans « deliberate duplication »
- changé §done dans `agents/storyman.md` — why : garde la séquence, les critères sont lus chez donebot
- changé la lecture des critères DONE et du critère tests dans `agents/epicman.md` — why : elle pointe vers donebot et rend `Launch: rbc:checkbot after <paths>` sans la ligne `Checkbot`
- changé la ligne de proposition de submit dans `skills/commit/SKILL.md` — why : la soumission dépend des AC
- changé les règles d'écriture des AC dans `agents/storyman.md` — why : une section Definition of done reçue devient des AC
- changé l'étape 8 (Done) dans `skills/compound-routine/SKILL.md` — why : elle recopie en partie les critères DONE (refus sur fix ouvert) ; elle pointe vers donebot §1
- changé la règle de dépendance de `done` dans `agents/epicman.md` (« a story that depends on a non-SUBMITTED story of the epic stays where it is ») — why : retirée, la liste unique de donebot ne la porte pas, les trois sorties rendent le même verdict (Réf : Gap-DEFINITIONDONE-3)
- créé l'entrée Definition of Done, distincte d'Acceptance Criteria, dans `skills/compound-routine/references/ubiquitous-language.md` — why : terme confondu aujourd'hui

## Dependencies

- Dep 1 : agent-levels (doneman devient donebot, checker devient checkbot) — lifted, SUBMITTED.
- Dep 2 : submit-with-fix (fix ouvert dans `rbc:storyman done`, `rbc:epicman done` et donebot) — lifted, SUBMITTED ; la liste unique reprend son critère fix ouvert.
