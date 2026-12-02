---
lastUpdate: '2026-12-02'
feature: epic-story-deps
infix: EPICSTORYDEPS
status: ACTIVE
reintegration: '2026-12-02'
---

# Story : Le dependsOn d'une epic accepte des stories

## Story

En tant que Nicolas, je veux qu'une epic puisse attendre une story d'une autre epic, afin que l'epic B parte dès que la partie de A dont elle a besoin est SUBMITTED, sans attendre la fin de A ni lister sept stories.

## Contexte & objectif

Le `dependsOn` d'une epic n'accepte aujourd'hui que des ids d'epic : B n'est débloquée que lorsque A est entièrement faite. Quand B ne dépend que d'une partie de A, les agents écrivent de longues listes (2026-12-02, un autre projet : une Proposition d'OQ d'epicman listait sept stories d'une autre epic comme dépendances). Le `dependsOn` d'une story accepte déjà des slugs de story, résolus dans tout le dépôt (`features/`, `__done`, `__future`) et satisfaits à SUBMITTED, LANDED ou DONE (`go/internal/harness/stories.go`) ; l'epic n'a pas cette forme.

Décisions de Nicolas, 2026-12-02, tenues pour exigences :

- Le `dependsOn` d'une epic accepte des slugs de story en plus des ids d'epic.
- Un item story est satisfait dès que cette story est SUBMITTED, LANDED ou DONE, ou archivée (registre D45). Les stories qui la précèdent dans l'ordre de À faire de l'autre epic ne sont pas vérifiées. Risque accepté : si l'humain livre les stories de A dans le désordre, B peut partir trop tôt.
- Règle d'écriture, pour epicman et pour la Proposition d'une Open Question sur une dépendance : 2 items au plus ; pour une chaîne de stories, nommer seulement la dernière story nécessaire, dans l'ordre de À faire de l'autre epic, jamais la liste entière.
- La limite de 2 est une règle d'écriture, pas une erreur de `rbc frontmatter check`.
- Un id qui est à la fois un id d'epic et un slug de story se lit comme l'epic (le sens actuel de la clé).
- Un slug porté par plusieurs fichiers story hors `__done` est ambigu : l'item se lit bloqué, comme le fait le harnais.

## Acceptance Criteria

- AC-EPICSTORYDEPS-1 : Given une epic B dont le `dependsOn` nomme une story de l'epic A, When Pick cherche l'epic suivante, Then B est débloquée dès que cette story est SUBMITTED, LANDED ou DONE, même si A compte encore des items À faire.
- AC-EPICSTORYDEPS-2 : Given une epic B qui attend une story de A encore ACTIVE, ou rouverte après avoir été SUBMITTED, When Pick cherche l'epic suivante, Then B est bloquée et le message nomme la story attendue ; une B déjà lancée n'est pas arrêtée.
- AC-EPICSTORYDEPS-3 : Given une story attendue introuvable dans le dépôt, ou dont le slug est porté par deux fichiers story hors `__done`, When Pick la résout, Then B se lit bloquée, et le message nomme l'ambiguïté dans le second cas.
- AC-EPICSTORYDEPS-4 : Given un `dependsOn` d'epic mêlant ids d'epic et slugs de story, When `rbc frontmatter check` le lit, Then il est valide, y compris au-delà de 2 items.
- AC-EPICSTORYDEPS-5 : Given epicman écrit le `dependsOn` d'une epic, ou la Proposition d'une OQ sur une dépendance, When B n'a besoin que d'une chaîne de stories de A, Then il écrit au plus 2 items et nomme la dernière story nécessaire, dans l'ordre de À faire de A.
- AC-EPICSTORYDEPS-6 : Given un item qui est à la fois un id d'epic et un slug de story, When il est résolu, Then il se lit comme l'epic ; un item sans id d'epic correspondant et avec un slug de story se lit comme cette story.
- AC-EPICSTORYDEPS-7 : Given les cas limites, When ils sont rejoués, Then une story de A livrée dans le désordre débloque B sans contrôle de l'ordre ; une story attendue archivée sous `__done` ou rangée sous `__future` est résolue par son statut ; un `dependsOn` qui mêle l'id de A et une story de A reste bloqué tant que A n'est pas faite (les deux items doivent tenir) ; un cycle entre epics via des stories, y compris B qui attend une story de B, se lit comme un cycle `dependsOn`.

## Boundaries

Aucune API de code touchée : le texte des agents et des références change. Le schéma Go accepte déjà tout item sans espace ni virgule ; il n'est modifié que si la lecture d'un `dependsOn` d'epic y exige un id d'epic.

## Documentation updates

- change la ligne `dependsOn` de `.epic` in skills/compound-routine/references/frontmatter.md — why: ids d'epic ou slugs de story
- change les entrées story et epic in skills/compound-routine/references/ubiquitous-language.md — why: l'epic peut attendre une story
- change §Dependencies in agents/epicman.md — why: résolution des items, règle des 2 items, id ambigu lu comme l'epic
- change Pick (pmf) in agents/boss.md — why: une epic est débloquée quand ses items epic sont done et ses items story SUBMITTED ou DONE
- change la ligne `boss` seul in README.md — why: même règle de déblocage

## Dependencies

Aucune.
