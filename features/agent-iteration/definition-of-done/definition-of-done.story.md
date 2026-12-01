---
lastUpdate: '2026-12-01'
feature: definition-of-done
infix: DEFINITIONDONE
status: ACTIVE
reintegration: '2026-12-01'
---

# Story : Une seule Definition of Done, tenue par donebot, distincte des Acceptance Criteria

## Story

En tant que Nicolas, je veux que la Definition of Done soit une liste unique, commune à toutes les stories et tenue par donebot, et que la story ne porte que ses Acceptance Criteria, afin qu'on ne confonde plus « la story fait ce qu'elle promet » (submit) et « la story est mergée, testée, archivable » (DONE).

## Contexte & objectif

La Definition of Done d'une story, c'est « done de chez done » : mergée sur la branche d'intégration, testée, documentée. Elle est la même pour toutes les stories et n'a pas à être écrite dans la story. Ce qui est propre à une story, ce sont ses AC, que le template porte déjà (`## Acceptance Criteria`, aucune section Definition of done).

Aujourd'hui les deux se mélangent :

- `skills/commit/SKILL.md` propose `rbc:storyman submit` quand la « Definition of done looks met » ; la soumission dépend des AC.
- Deux listes de critères DONE divergent, chacune annoncée comme duplication assumée. `agents/storyman.md` §done (« the only definition of the criteria ») porte le merge sur la branche d'intégration et le lancement de checkbot. `agents/donebot.md` §1 Finished and tested est la plus large (design IMPLEMENTED, aucune entrée ouverte, epic en Done, ligne `Checkbot: green <sha>`, fix ouvert) mais n'a pas le critère merge. `agents/epicman.md` mode 3 lit celle de storyman.
- `features/storyman/storyman.story.md` portait une section `## Definition of done` remplie de tâches propres à la story : exactement la confusion visée. Elle est archivée telle quelle sous `features/__done/storyman/`.

La Definition of Done unique vit dans `agents/donebot.md` §1 Finished and tested, qui absorbe le critère merge (`git merge-base --is-ancestor`, branche d'intégration lue dans le CLAUDE.md du projet, sinon `develop`, `main`, `master`). `rbc:storyman done` et `rbc:epicman done` la lisent avec Read, sans la recopier. Chaque critère est une puce au nom court, réutilisé par les trois sorties. Contenu : story SUBMITTED ou DONE (LANDED se lit SUBMITTED) ; commit du submit sur la branche d'intégration ; design IMPLEMENTED ; `## Documentation updates` au passé (passe à vide s'il n'y en a pas) ; aucune entrée ouverte dans la story ni le design ; l'epic la liste en Done ; ligne `Checkbot: green <sha>` égale à HEAD ; aucun fix ouvert qui la nomme.

`rbc:storyman` §done garde la séquence de pilotage (précondition, lancement de checkbot puis de donebot, écriture des clés de statut, refus et forçage), plus la liste. Le critère tests est le seul qu'un lecteur n'évalue pas seul : epicman n'a pas l'outil Agent, il lit `Checkbot: green <sha>` dans son prompt comme donebot, et sans elle rend `Launch: rbc:checkbot after <paths>` à son appelant, qui le lance et le relance (Réf : Gap-DEFINITIONDONE-1).

Les stories sous `__done/` et les fixtures de `go/internal/bulker/testdata` qui portent une section Definition of done ne changent pas : archives et données de test.

## Acceptance Criteria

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

## Documentation updates

- change §1 Finished and tested dans `agents/donebot.md` — why : devient la seule Definition of Done, merge sur la branche d'intégration absorbé, sans « deliberate duplication »
- change §done dans `agents/storyman.md` — why : garde la séquence, les critères sont lus chez donebot
- change la lecture des critères DONE et du critère tests dans `agents/epicman.md` — why : elle pointe vers donebot et rend `Launch: rbc:checkbot after <paths>` sans la ligne `Checkbot`
- change la ligne de proposition de submit dans `skills/commit/SKILL.md` — why : la soumission dépend des AC
- change les règles d'écriture des AC dans `agents/storyman.md` — why : une section Definition of done reçue devient des AC
- change l'étape 8 (Done) dans `skills/compound-routine/SKILL.md` — why : elle recopie en partie les critères DONE (refus sur fix ouvert) ; elle pointe vers donebot §1
- change la règle de dépendance de `done` dans `agents/epicman.md` (« a story that depends on a non-SUBMITTED story of the epic stays where it is ») — why : retirée, la liste unique de donebot ne la porte pas, les trois sorties rendent le même verdict (Réf : Gap-DEFINITIONDONE-3)
- create l'entrée Definition of Done, distincte d'Acceptance Criteria, dans `skills/compound-routine/references/ubiquitous-language.md` — why : terme confondu aujourd'hui

## Dependencies

- Dep 1 : agent-levels (doneman devient donebot, checker devient checkbot) — lifted, SUBMITTED.
- Dep 2 : submit-with-fix (fix ouvert dans `rbc:storyman done`, `rbc:epicman done` et donebot) — lifted, SUBMITTED ; la liste unique reprend son critère fix ouvert.
