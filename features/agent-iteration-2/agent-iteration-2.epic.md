---
epic: agent-iteration-2
infix: AGENTLEAN
version: MVP
---
# Epic : Agents plus légers à relire sur une grande epic

## Epic

En tant que Nicolas, je veux que les agents relisent moins de tokens à chaque tour sur une grande epic, sans toucher aux tests, afin de réduire le coût d'un cycle Compound.

## Contexte & architecture cible

Mesure sur une autre epic (17 stories) : l'epic, les designs et le README sont relus à chaque tour, et le Boss revérifie ce que checkbot et tddman ont déjà vérifié. Trois leviers : une epic courte, une lecture ciblée, des Boundaries plus courtes à lire.

## Boundaries

Les trois premières stories touchent des fichiers de prose du plugin ; answer-resolve modifie le format d'entrée CLI du module `bulker` (la ligne `Answer:` remplace `Resolution:`) ; resolved-key modifie le schéma de frontmatter et la porte `resolved` du module `go` (`go/internal/frontmatter`, `go/internal/harness`, `go/cmd/rbc` et leurs tests).

## Done

- [lean-epic](lean-epic/lean-epic.story.md) — epic réduite à une ligne par story, `decisions-and-questions.md` hors lecture courante de boss — done
- [lean-reading](lean-reading/lean-reading.story.md) — lecture par grep ou plage de lignes, boss ne revérifie plus — done
- [boundaries-likec4](boundaries-likec4/boundaries-likec4.story.md) — Boundaries en schéma LikeC4 et liste de définitions — done
- [answer-resolve](answer-resolve/answer-resolve.story.md) — Resolution devient Answer, un seul verbe resolve (bulkman, storyman, designman, epicman, boss) — submitted
- [resolved-key](resolved-key/resolved-key.story.md) — clé `reintegration` renommée `resolved`, date du dernier resolve, porte du harnais et lecture de l'ancienne clé — done

## To do

- [integration](integration/integration.story.md) — `boss resolve <integration-source>` intègre une source (MCP, page, epic) via la politique de resolve de chaque agent, sans faire grossir boss.md
- [infix-grammar](infix-grammar/infix-grammar.story.md) — règle unique pour écrire un INFIX (18 caractères au plus, underscores entre les mots, bijectif avec le slug des fichiers), alignée dans les agents, les références et la grammaire Go

## Décisions structurantes

- 2026-12-08 — Ordre : lean-epic, lean-reading, boundaries-likec4. lean-reading attend lean-epic, les deux modifient `agents/boss.md`, jamais en parallèle.
- 2026-12-10 — resolved-key change le schéma de frontmatter et la porte `resolved` du module `go` : l'exception hors scope de answer-resolve s'étend à resolved-key, AC-4, AC-6 et AC-7 ne tiennent pas sans le changement Go. Réf : Gap-RESOLVEDKEY-1

## Hors scope

- Les tests et le harnais Go ne changent pas, sauf pour answer-resolve (`go/internal/bulker` et ses tests) et resolved-key (`go/internal/frontmatter`, `go/internal/harness`, `go/cmd/rbc` et leurs tests).
- Les leviers propres à un projet (le lancer en pmf, geler ses documents de théorie).
