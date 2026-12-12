---
feature: fix-red-test
epic: agent-iteration-3
infix: FIXREDTEST
status: ACTIVE
resolved: '2026-12-12'
---
# Story : Un fix commence par un test rouge, sinon le Boss s'arrête

## Story

En tant que Nicolas, je veux qu'un fix passe par tddman avec un test rouge qui reproduit le bug, et que le Boss s'arrête sans réessayer quand ce test ne s'écrit pas, afin que chaque correction soit prouvée avant d'être faite et que je tranche seul le passage en force sans test.

## Context & goal

Le cycle fix de `skills/compound-routine/SKILL.md` §Routine (ligne 34) laisse tddman ou codebot implémenter l'entrée de fix, et tampons `Fixed:` une fois checkbot vert. Rien n'impose que le bug soit d'abord reproduit par un test rouge : codebot corrige sans test, et un test écrit après coup ne prouve rien.

Décision de Nicolas (OQ-QUALITYGATES-2 de l'epic `quality-gates`, 2026-12-11) : le fix passe par tddman avec un test rouge qui reproduit le bug, sauf si aucun test runner ne couvre les fichiers. Si tddman n'arrive pas à écrire un test adéquat, on ne réessaie pas : le Boss s'arrête et propose des solutions, dont le passage en force sans test.

Le changement est de la prose dans les agents et la référence de la boucle fix. L'échelle de `fix-loop.md` (retry-with-change, fixman, stronger-model, nicolas) compte les tentatives de correction une fois le test rouge écrit; l'échec d'écriture du test n'y entre pas : aucun `harness attempt`, aucune relance. Il se range sous le motif 7 existant (escalade vers Nicolas), validé en Go de 1 à 7 : aucun nouveau motif, aucun changement de `go/internal/harness/stopmotive.go`.

## Acceptance Criteria

- AC-FIXREDTEST-1 : Given une entrée de fix dont au moins un fichier est couvert par un test runner, When le fix est implémenté, Then c'est tddman qui l'implémente, un test rouge qui reproduit le bug est écrit et vu échouer avant la correction, puis vert après; le test porte sur la partie couverte.
- AC-FIXREDTEST-2 : Given une entrée de fix dont aucun test runner ne couvre les fichiers (documentation et prose d'agent comprises), When le fix est implémenté, Then il passe par codebot sans test, comme aujourd'hui, avec le tampon `Fixed:` et le rapport des lignes de doc périmées. L'appelant (main agent ou Boss) lit la configuration de test du projet et fait ce choix avant de lancer l'agent; dans le doute, tddman.
- AC-FIXREDTEST-3 : Given tddman qui ne parvient pas à écrire un test rouge adéquat sur un fix, When il le constate, Then il n'essaie pas à nouveau, retire de l'arbre tout test inadéquat écrit, rend sa main sans corriger le code et nomme la cause et ce qu'il a tenté dans son rapport. Lui seul juge le test adéquat : il échoue avant la correction pour la raison du bug décrit dans l'entrée, puis passe après.
- AC-FIXREDTEST-4 : Given le rapport de tddman sur ce cas, When le Boss le lit, Then il s'arrête sans relancer ni compter de tentative, avec le motif 7 en atw (détail `<clé du fix>: test rouge impossible`), et propose trois solutions dans cet ordre : Nicolas écrit ou indique le test; le fix reste capturé et ouvert; passage en force par codebot sans test. Il n'en choisit aucune seul. Hors atw, même arrêt et mêmes trois solutions, sans motif, le fix reste ouvert.
- AC-FIXREDTEST-5 : Given les solutions proposées, When Nicolas choisit le passage en force, Then codebot corrige sans test et le fix est tamponné `Fixed:` une fois checkbot vert; le rapport dit que le fix est passé sans test.
- AC-FIXREDTEST-6 : Given les cas limites, When ils sont rejoués, Then un test qui passe d'emblée n'est pas un test rouge adéquat; un bug sans reproduction reste capturé sans tentative, comme aujourd'hui; l'échec du test n'use aucun budget de `harness attempt`; une entrée de fix rouverte par `fixman reopen` suit la même règle; quand Nicolas écrit ou indique le test, le fix repart chez tddman avec ce test comme point de départ, sans tentative comptée d'avant le test.

## Boundaries

Aucune API touchée : prose d'agents et de références, aucun code Go ne change.

## Documentation updates

- change le cycle fix, test rouge par tddman sauf sans test runner, arrêt du Boss sans retry in `skills/compound-routine/SKILL.md` §Routine (ligne 34) — why: règle visible à l'entrée du cycle
- change la règle d'entrée et la ligne « No reproduction » in `skills/compound-routine/references/fix-loop.md` — why: dire que l'échec du test rouge est motif 7, sans tentative comptée
- change l'étape Tests et la tâche fix in `agents/tddman.md` — why: test rouge obligatoire sur une entrée de fix, rendre la main sans réessayer
- change la voie de fix sans test runner in `agents/codebot.md` — why: codebot ne prend un fix que sans test runner ou en passage en force
- change les phases Fix in `agents/boss.md` — why: lecture du rapport de tddman, arrêt, solutions proposées
- change la phrase du cycle fix (« tddman or codebot implements it and stamps `Fixed:` ») in `docs/agents.md` — why: tddman par défaut, codebot sans test runner ou en passage en force, et l'appelant qui a lancé l'agent tamponne `Fixed:` après un checkbot vert
- change la phrase « tddman fills it » in `agents/fixman.md` §The fix document — why: `Fixed:` est écrit par l'appelant qui a lancé l'agent, après un checkbot vert, non par tddman seul
