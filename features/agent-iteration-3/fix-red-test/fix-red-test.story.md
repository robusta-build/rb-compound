---
feature: fix-red-test
epic: agent-iteration-3
infix: FIXREDTEST
status: ACTIVE
---
# Story : Un fix commence par un test rouge, sinon le Boss s'arrête

## Story

En tant que Nicolas, je veux qu'un fix passe par tddman avec un test rouge qui reproduit le bug, et que le Boss s'arrête sans réessayer quand ce test ne s'écrit pas, afin que chaque correction soit prouvée avant d'être faite et que je tranche seul le passage en force sans test.

## Context & goal

Le cycle fix de `skills/compound-routine/SKILL.md` §Routine (ligne 34) laisse tddman ou codebot implémenter l'entrée de fix, et tampons `Fixed:` une fois checkbot vert. Rien n'impose que le bug soit d'abord reproduit par un test rouge : codebot corrige sans test, et un test écrit après coup ne prouve rien.

Décision de Nicolas (OQ-QUALITYGATES-2 de l'epic `quality-gates`, 2026-12-11) : le fix passe par tddman avec un test rouge qui reproduit le bug, sauf si aucun test runner ne couvre les fichiers. Si tddman n'arrive pas à écrire un test adéquat, on ne réessaie pas : le Boss s'arrête et propose des solutions, dont le passage en force sans test.

Le changement est de la prose dans les agents et la référence de la boucle fix. L'échelle de `fix-loop.md` (retry-with-change, fixman, stronger-model, nicolas) compte les tentatives de correction une fois le test rouge écrit; l'échec d'écriture du test n'y entre pas : aucun `harness attempt`, aucune relance. Il se range sous le motif 7 existant (escalade vers Nicolas), validé en Go de 1 à 7 : aucun nouveau motif, aucun changement de `go/internal/harness/stopmotive.go`.

## Acceptance Criteria

- AC-FIXREDTEST-1 : Given une entrée de fix dont les fichiers sont couverts par un test runner, When le fix est implémenté, Then c'est tddman qui l'implémente, un test rouge qui reproduit le bug est écrit et vu échouer avant la correction, puis vert après.
- AC-FIXREDTEST-2 : Given une entrée de fix dont aucun test runner ne couvre les fichiers, When le fix est implémenté, Then il passe par codebot sans test, comme aujourd'hui, avec le tampon `Fixed:` et le rapport des lignes de doc périmées.
- AC-FIXREDTEST-3 : Given tddman qui ne parvient pas à écrire un test rouge adéquat sur un fix, When il le constate, Then il n'essaie pas à nouveau, rend sa main sans corriger le code et nomme la cause dans son rapport.
- AC-FIXREDTEST-4 : Given le rapport de tddman sur ce cas, When le Boss le lit, Then il s'arrête sans relancer ni compter de tentative, avec le motif 7 en atw, et propose des solutions dont le passage en force sans test; il n'en choisit aucune seul.
- AC-FIXREDTEST-5 : Given les solutions proposées, When Nicolas choisit le passage en force, Then codebot corrige sans test et le fix est tamponné `Fixed:` une fois checkbot vert; le rapport dit que le fix est passé sans test.
- AC-FIXREDTEST-6 : Given les cas limites, When ils sont rejoués, Then un test qui passe d'emblée n'est pas un test rouge adéquat; un bug sans reproduction reste capturé sans tentative, comme aujourd'hui; l'échec du test n'use aucun budget de `harness attempt`; une entrée de fix rouverte par `fixman reopen` suit la même règle.

## Boundaries

Aucune API touchée : prose d'agents et de références, aucun code Go ne change.

## Open Questions & Gaps

- OQ-FIXREDTEST-1 : Quel motif d'arrêt couvre « tddman n'écrit pas de test adéquat » : le 7 existant, ou un nouveau motif 8 ?
- Proposition: le motif 7, escalade vers Nicolas, avec le détail `<clé du fix>: test rouge impossible`.
- Rationale: le Boss rend déjà la main à Nicolas par le 7 quand l'échelle est épuisée; un motif 8 obligerait à toucher la validation Go 1 à 7 sans rien apporter.
- Rloq: false
- Answer: lgtm (storyman)

- OQ-FIXREDTEST-2 : Qui juge qu'un test est adéquat pour un fix ?
- Proposition: tddman seul : le test échoue avant la correction pour la raison du bug décrit dans l'entrée, puis passe après.
- Rationale: reviewbot ne tourne pas sur un fix (tddman lance checkbot seul); ajouter un juge allongerait le cycle.
- Rloq: false
- Answer: lgtm (storyman)

- OQ-FIXREDTEST-3 : Quelles solutions le Boss propose-t-il à l'arrêt ?
- Proposition: trois, dans cet ordre : Nicolas écrit ou indique le test; le fix reste capturé et ouvert; passage en force par codebot sans test.
- Rationale: couvre la décision de Nicolas, dont le passage en force, sans autre option inventée.
- Rloq: false
- Answer: lgtm (storyman)

## Documentation updates

- change le cycle fix, test rouge par tddman sauf sans test runner, arrêt du Boss sans retry in `skills/compound-routine/SKILL.md` §Routine (ligne 34) — why: règle visible à l'entrée du cycle
- change la règle d'entrée et la ligne « No reproduction » in `skills/compound-routine/references/fix-loop.md` — why: dire que l'échec du test rouge est motif 7, sans tentative comptée
- change l'étape Tests et la tâche fix in `agents/tddman.md` — why: test rouge obligatoire sur une entrée de fix, rendre la main sans réessayer
- change la voie de fix sans test runner in `agents/codebot.md` — why: codebot ne prend un fix que sans test runner ou en passage en force
- change les phases Fix in `agents/boss.md` — why: lecture du rapport de tddman, arrêt, solutions proposées
