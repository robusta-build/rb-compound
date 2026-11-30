---
lastUpdate: '2026-11-30'
feature: definition-of-done
infix: DEFINITIONDONE
status: ACTIVE
---

# Story : Une seule Definition of Done, tenue par doneman, distincte des Acceptance Criteria

## Story

En tant que Nicolas, je veux que la Definition of Done soit une liste unique, commune à toutes les stories et tenue par doneman, et que la story ne porte que ses Acceptance Criteria, afin qu'on ne confonde plus « la story fait ce qu'elle promet » (submit) et « la story est mergée, testée, archivable » (DONE).

## Contexte & objectif

La Definition of Done d'une story, c'est « done de chez done » : mergée sur la branche d'intégration, testée, documentée. Elle est la même pour toutes les stories et n'a pas à être écrite dans la story. Ce qui est propre à une story, ce sont ses AC, que le template porte déjà (`## Acceptance Criteria`, aucune section Definition of done).

Aujourd'hui les deux se mélangent :

- `skills/commit/SKILL.md` propose `rbc:storyman submit` quand la « Definition of done looks met » ; la soumission dépend des AC.
- La liste des critères DONE vit dans `agents/storyman.md` §done (« the only definition of the criteria »), `agents/epicman.md` la lit là, et `agents/doneman.md` en refait une version plus large (design IMPLEMENTED, aucune entrée ouverte, epic qui liste la story en Done) — « duplication accepted ». Deux listes qui divergent déjà.
- `features/storyman/storyman.story.md` portait une section `## Definition of done` remplie de tâches propres à la story : exactement la confusion visée. Elle est archivée telle quelle sous `features/__done/storyman/`.

La Definition of Done unique vit dans `agents/doneman.md` §Finished and tested (donebot après agent-levels) ; `rbc:storyman done` et `rbc:epicman done` la lisent avec Read, sans la recopier. Son contenu : story SUBMITTED ou DONE (LANDED, statut retiré, se lit SUBMITTED) ; commit du submit sur la branche d'intégration ; design IMPLEMENTED ; `## Documentation updates` au passé ; aucune entrée ouverte dans la story ni le design ; l'epic la liste en Done ; checker vert ; aucun fix ouvert qui la nomme.

Les stories sous `__done/` et les fixtures de `go/internal/bulker/testdata` qui portent une section Definition of done ne changent pas : archives et données de test.

## Acceptance Criteria

- AC-DEFINITIONDONE-1 : Given le plugin, When on cherche les critères qui font passer une story DONE, Then ils n'existent qu'à un seul endroit, `agents/doneman.md` §Finished and tested ; `rbc:storyman done` et `rbc:epicman done` les lisent sans les recopier, et plus aucun texte n'annonce une duplication acceptée.
- AC-DEFINITIONDONE-2 : Given une story SUBMITTED, When `rbc:storyman done`, `rbc:epicman done` ou `rbc:doneman` la vérifient, Then les trois appliquent la même Definition of Done unique et rendent le même verdict, la sortie nommant chaque critère en échec.
- AC-DEFINITIONDONE-3 : Given une feature dont les AC semblent tenus après un commit, When le skill `commit` conclut, Then il propose `rbc:storyman submit <feature>` au nom des Acceptance Criteria, jamais de la Definition of Done.
- AC-DEFINITIONDONE-4 : Given un texte brut ou une story existante qui porte une section Definition of done, When storyman l'écrit ou la met à jour, Then ses puces deviennent des AC en Given/When/Then (ou rejoignent le contexte ou les Boundaries quand ce ne sont pas des attentes), et la section n'est pas réécrite ; ce refus est une règle de prose de storyman, sans contrôle Go dans `rbc frontmatter check`.
- AC-DEFINITIONDONE-5 : Given `features/` hors `__done/`, When on cherche une section `## Definition of done` dans les stories, Then aucune n'en porte (`features/storyman/storyman.story.md` archivée telle quelle sous `features/__done/storyman/`), et les fichiers sous `__done/` et les fixtures de test sont inchangés.
- AC-DEFINITIONDONE-6 : Given les cas limites, When ils sont rejoués, Then une story LANDED se vérifie comme SUBMITTED ; une story déjà DONE hors `__done/` est seulement archivée ; une feature atteinte par le scan de doneman sans passer par `rbc:storyman done` reçoit le même verdict ; un DONE forcé à la demande de Nicolas reste possible ; une story sans AC (ancienne Definition of done) ne bloque ni bsman ni designman, qui nomment le `rbc:storyman update` à lancer.

## Boundaries

Zoom : les packages du plugin. Les agents et skills sont de la prose ; leur API est leur prompt et leur message final.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified]   (storyman, epicman, doneman)
      │ read
      └──────────→ package `skills` [modified]   (commit, compound-routine)
```

### library API of package `agents` — modified

Client code : `rbc:storyman done`, `rbc:epicman done`, le scan de doneman.

```ts
type DoneVerdict = { feature: string; passed: boolean; failed: string[] }   // failed: critères nommés

interface DefinitionOfDone {
  /** la liste unique, lue par storyman done et epicman done, appliquée par doneman */
  check(feature: string): DoneVerdict;
}
```

### library API of package `skills` — modified

`skills/commit/SKILL.md` : la proposition de submit se fonde sur les AC. `skills/compound-routine/references/ubiquitous-language.md` : Definition of Done et Acceptance Criteria distingués.

## Documentation updates

- change §done dans `agents/storyman.md` — why : les critères ne sont plus définis là, ils sont lus chez doneman
- change §Finished and tested dans `agents/doneman.md` — why : devient la seule Definition of Done, sans « deliberate duplication »
- change la lecture des critères DONE dans `agents/epicman.md` — why : elle pointe vers doneman
- change la ligne de proposition de submit dans `skills/commit/SKILL.md` — why : la soumission dépend des AC
- change les règles d'écriture des AC dans `agents/storyman.md` — why : une section Definition of done reçue devient des AC
- create l'entrée Definition of Done, distincte d'Acceptance Criteria, dans `skills/compound-routine/references/ubiquitous-language.md` — why : terme confondu aujourd'hui

## Dependencies

- Dep 1 : agent-levels renomme doneman en donebot ; cette story écrit sous le nom en place au moment du design.
- Dep 2 : submit-with-fix modifie les mêmes passages (`rbc:storyman done`, `rbc:epicman done`, doneman) pour le fix ouvert ; les deux designs s'accordent sur une seule liste.
