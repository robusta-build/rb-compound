---
feature: fix-red-test
epic: agent-iteration-3
infix: FIXREDTEST
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : Un fix commence par un test rouge, sinon le Boss s'arrête

## Story

En tant que Nicolas, je veux qu'un fix passe par tddman avec un test rouge qui reproduit le bug, et que le Boss s'arrête sans réessayer quand ce test ne s'écrit pas, afin que chaque correction soit prouvée avant d'être faite et que je tranche seul le passage en force sans test.

## Contexte & objectif

Le cycle fix laissait tddman ou codebot implémenter l'entrée de fix sans imposer de reproduire le bug par un test rouge. Décision de Nicolas (OQ-QUALITYGATES-2, 2026-12-11) : tddman écrit un test rouge, sauf si aucun test runner ne couvre les fichiers. Si le test ne s'écrit pas, pas de nouvel essai : le Boss s'arrête, sans tentative comptée (motif 7 existant), et propose trois solutions dont le passage en force sans test.

## Livré

### Requirements

- R-FIXREDTEST-01: A fix entry is covered when at least one of its files is source or test code of an app or module whose build manifest, CLAUDE.md or README names a test command (`go test` for a `go.mod`, a `test` script of a `package.json`, Maven surefire for a `pom.xml`). Documentation and agent prose (`*.md`, `agents/`, `skills/`, `references/`) are never covered, even when a test reads them.
- R-FIXREDTEST-02: The caller, the main agent outside a Boss run or the Boss in atw, reads the entry and the project's test configuration and picks the agent before launching it: covered → tddman; not covered → codebot; in doubt → tddman.
- R-FIXREDTEST-03: The fix-cycle paragraph of `SKILL.md` §Routine states: tddman with a red test reproducing the bug, codebot only when no test runner covers the files, its fix stamped `- Fixed:` by the caller after a green checkbot, never by codebot (R-FIXREDTEST-43); a red test tddman cannot write stops the caller without retry, which offers the three solutions of R-FIXREDTEST-63 in order and picks none. Outside atw the stop carries no motive and the entry stays open. Nicolas's choice runs through this fix cycle, outside any Boss run.
- R-FIXREDTEST-21: On a fix entry, step 3 of §Implementation Process writes one red test before any correction, on the covered part when only part of the files is covered. It is run and seen failing, then passing after the correction.
- R-FIXREDTEST-22: tddman alone judges the test adequate: it fails before the correction for the reason of the bug the entry's `### Problem` describes, and passes after. A test that passes at once is not adequate; on a fix, step 3's "say why it was already green" exit does not apply.
- R-FIXREDTEST-23: Prompt line `Red test only`: tddman writes and runs the red test, changes no production code, launches no `rbc:checkbot after`, and hands back. Prompt line `Red test: <path>::<test name>`: the test exists (an earlier launch, or Nicolas); tddman runs it first, judges it per R-FIXREDTEST-22, then corrects. Neither line: one launch writes the test, then corrects.
- R-FIXREDTEST-24: Report line once the test is seen red: `Red test: <path>::<test name> — <failure seen, one line>`.
- R-FIXREDTEST-25: No adequate red test: no second try. tddman removes from the tree every test it wrote or changed in the run (a test given by `Red test:` stays), changes no production code, leaves `- Fixed:` empty, and reports `Red test: impossible — <cause, one line>` then `Tried: <what, one line>`. In atw the status is BLOCKED.
- R-FIXREDTEST-26: An entry reopened by `fixman reopen` follows R-FIXREDTEST-21 to R-FIXREDTEST-25: a new red test is written, the previous one having passed.
- R-FIXREDTEST-41: codebot takes a fix entry in two cases only: no test runner covers its files (R-FIXREDTEST-01), or the prompt carries `No red test: forced by Nicolas`. It writes no red test.
- R-FIXREDTEST-42: Its report on a fix carries the doc lines the fix made false as `path:line`, `Fixed without test: <key>` when forced, and ends with `Launch: rbc:checkbot after <paths>` as today. codebot writes nothing in the fix document.
- R-FIXREDTEST-43: The caller launches that checkbot; green, it writes `- Fixed: YYYY-MM-DD` on the entry and the `status` key CLOSED when no entry is left open, the two lines of tddman step 10. Its own report says the fix passed without test when forced.
- R-FIXREDTEST-61: Entry rule: the Boss routes per R-FIXREDTEST-02. On a covered entry, before attempt 1, one red-test launch: `Mode: atw`, `<fix path> <key>`, `Red test only`, tddman's frontmatter model. No `harness attempt` precedes it, it counts no round, and it is not a relaunch under §Sub-agent contract's bound.
- R-FIXREDTEST-62: Each attempt then runs `harness attempt` and launches tddman with `Red test: <ref>` copied from the red-test report, under `LFG fast`. On an uncovered entry no red-test launch runs and each attempt launches codebot, then the checkbot it returns.
- R-FIXREDTEST-63: A rule next to "No reproduction": a `Red test: impossible` report means no relaunch, no `harness attempt`, `harness stop --motive 7 --detail "<fix key>: test rouge impossible"` (`--story <story>` when the bug belongs to a story); §Submit with fix does not apply. Three solutions, in this order, as commands for Nicolas:
- R-FIXREDTEST-64: The "No reproduction" rule is unchanged: captured, no attempt, the run goes on. A reopened entry keeps its key and its counted rounds; its red-test launch counts none.
- R-FIXREDTEST-65: Solution 1 restarts at tddman with `Red test:`, no round counted for what happened before the test: the failed red test counted none.
- R-FIXREDTEST-81: Phase 6 and §Sub-agent contract: a tddman BLOCKED report carrying `Red test: impossible` is tied to motive 7 at once per R-FIXREDTEST-63, never relaunched, the cause never "removed" by the Boss.
- R-FIXREDTEST-82: §Stop list §Rules, the "Motive 7 covers" sentence adds a red test tddman cannot write on a fix entry.
- R-FIXREDTEST-83: The three solutions are not an RLOQ: §Decision protocol does not apply, the Boss signs nothing and picks none.
- R-FIXREDTEST-84: Phase 8: the stop line reads `Stopped: motive 7 — <story> — <fix key>: test rouge impossible`, the story line `red test impossible <fix key>`, and a block `Red test impossible` lists per key the fix document, the cause and `Tried:` from tddman's report, then the three commands of R-FIXREDTEST-63 in order. Omitted when empty.

### Acceptance Criteria

- AC-FIXREDTEST-1 : Given une entrée de fix dont au moins un fichier est couvert par un test runner, When le fix est implémenté, Then c'est tddman qui l'implémente, un test rouge qui reproduit le bug est écrit et vu échouer avant la correction, puis vert après; le test porte sur la partie couverte.
- AC-FIXREDTEST-2 : Given une entrée de fix dont aucun test runner ne couvre les fichiers (documentation et prose d'agent comprises), When le fix est implémenté, Then il passe par codebot sans test, comme aujourd'hui, avec le tampon `Fixed:` et le rapport des lignes de doc périmées. L'appelant (main agent ou Boss) lit la configuration de test du projet et fait ce choix avant de lancer l'agent; dans le doute, tddman.
- AC-FIXREDTEST-3 : Given tddman qui ne parvient pas à écrire un test rouge adéquat sur un fix, When il le constate, Then il n'essaie pas à nouveau, retire de l'arbre tout test inadéquat écrit, rend sa main sans corriger le code et nomme la cause et ce qu'il a tenté dans son rapport. Lui seul juge le test adéquat : il échoue avant la correction pour la raison du bug décrit dans l'entrée, puis passe après.
- AC-FIXREDTEST-4 : Given le rapport de tddman sur ce cas, When le Boss le lit, Then il s'arrête sans relancer ni compter de tentative, avec le motif 7 en atw (détail `<clé du fix>: test rouge impossible`), et propose trois solutions dans cet ordre : Nicolas écrit ou indique le test; le fix reste capturé et ouvert; passage en force par codebot sans test. Il n'en choisit aucune seul. Hors atw, même arrêt et mêmes trois solutions, sans motif, le fix reste ouvert.
- AC-FIXREDTEST-5 : Given les solutions proposées, When Nicolas choisit le passage en force, Then codebot corrige sans test et le fix est tamponné `Fixed:` une fois checkbot vert; le rapport dit que le fix est passé sans test.
- AC-FIXREDTEST-6 : Given les cas limites, When ils sont rejoués, Then un test qui passe d'emblée n'est pas un test rouge adéquat; un bug sans reproduction reste capturé sans tentative, comme aujourd'hui; l'échec du test n'use aucun budget de `harness attempt`; une entrée de fix rouverte par `fixman reopen` suit la même règle; quand Nicolas écrit ou indique le test, le fix repart chez tddman avec ce test comme point de départ, sans tentative comptée d'avant le test.

## Boundaries

Aucune API touchée : prose d'agents et de références, aucun code Go ne change.

## Documentation updates

- changé le cycle fix, test rouge par tddman sauf sans test runner, arrêt du Boss sans retry in `skills/compound-routine/SKILL.md` §Routine (ligne 34)
- changé la règle d'entrée et la ligne « No reproduction » in `skills/compound-routine/references/fix-loop.md`
- changé l'étape Tests et la tâche fix in `agents/tddman.md`
- changé la voie de fix sans test runner in `agents/codebot.md`
- changé les phases Fix in `agents/boss.md`
- changé la phrase du cycle fix in `docs/agents.md` (docman)
- changé la phrase « tddman fills it » in `agents/fixman.md` §The fix document (docman)
