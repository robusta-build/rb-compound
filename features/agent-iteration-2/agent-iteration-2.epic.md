---
lastUpdate: '2026-12-08'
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

Aucune frontière créée, modifiée ou supprimée : les trois stories touchent des fichiers de prose du plugin.

## Fait

- [lean-epic](lean-epic/lean-epic.story.md) — epic réduite à une ligne par story, `decisions-and-questions.md` hors lecture courante de boss — submitted
- [lean-reading](lean-reading/lean-reading.story.md) — lecture par grep ou plage de lignes, boss ne revérifie plus — submitted
- [boundaries-likec4](boundaries-likec4/boundaries-likec4.story.md) — Boundaries en schéma LikeC4 et liste de définitions — submitted

## À faire


## Décisions structurantes

- 2026-12-08 — Ordre : lean-epic, lean-reading, boundaries-likec4. lean-reading attend lean-epic, les deux modifient `agents/boss.md`, jamais en parallèle.

## Hors scope

- Les tests et le harnais Go ne changent pas.
- Les leviers propres à un projet (le lancer en pmf, geler ses documents de théorie).
