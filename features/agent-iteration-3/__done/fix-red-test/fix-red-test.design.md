---
feature: fix-red-test
infix: FIXREDTEST
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '6eea983'
sources: '[story](fix-red-test.story.md), [brainstorm](fix-red-test.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---
# Design: a fix starts from a red test, otherwise the caller stops

Status note: validated by boss atw

## Goal

A fix entry covered by a test runner goes to tddman, which writes a red test reproducing the bug before any correction. When that test cannot be written, tddman hands back without retrying and its caller stops: motive 7 in atw, no `harness attempt`, three solutions offered to Nicolas, none picked. A fix no test runner covers, or one Nicolas forces, goes to codebot without test. The why is in the [story](fix-red-test.story.md).

## Boundaries

No API touched: five prose files change, `skills/compound-routine/SKILL.md` §Routine, `skills/compound-routine/references/fix-loop.md`, `agents/tddman.md`, `agents/codebot.md`, `agents/boss.md`; no Go code changes. The changed contracts are agent prompt and report lines: the prompt lines `Red test only`, `Red test: <ref>` (tddman) and `No red test: forced by Nicolas` (codebot), the report lines `Red test: …`, `Tried: …` (tddman) and `Fixed without test: <key>` (codebot), the Boss stop detail `<fix key>: test rouge impossible` and the Phase 8 block `Red test impossible` (R-FIXREDTEST-21 to R-FIXREDTEST-84).

## Technical Constraints

- `harness attempt` counts one round per accepted call (`go/internal/harness/attempt.go`, `FixRounds[bug] + 1`): no call may precede the red test, or its failure spends budget (AC-FIXREDTEST-6).
- Motive 7 already exists in `go/internal/harness/stopmotive.go` (1 to 7): `harness stop --motive 7` needs no change.
- The status block of a final message is unchanged (`go/internal/hook/status.go` validates it); the new `Red test:` and `Tried:` lines sit in the body.
- `go/internal/harness/register_test.go` and `go/internal/hook/atw_test.go` read `agents/boss.md` §Decision register and §ATW instructions: their titles and template lines stay byte for byte; `go test ./...` from `go/` runs after the boss.md edit.
- Agent and reference files stay in English; the stop detail `test rouge impossible` is the AC's string, kept verbatim.

## Requirements

### Routing

- R-FIXREDTEST-01: A fix entry is covered when at least one of its files is source or test code of an app or module whose build manifest, CLAUDE.md or README names a test command (`go test` for a `go.mod`, a `test` script of a `package.json`, Maven surefire for a `pom.xml`). Documentation and agent prose (`*.md`, `agents/`, `skills/`, `references/`) are never covered, even when a test reads them.
- R-FIXREDTEST-02: The caller, the main agent outside a Boss run or the Boss in atw, reads the entry and the project's test configuration and picks the agent before launching it: covered → tddman; not covered → codebot; in doubt → tddman.
- R-FIXREDTEST-03: The fix-cycle paragraph of `SKILL.md` §Routine states: tddman with a red test reproducing the bug, codebot only when no test runner covers the files, its fix stamped `- Fixed:` by the caller after a green checkbot, never by codebot (R-FIXREDTEST-43); a red test tddman cannot write stops the caller without retry, which offers the three solutions of R-FIXREDTEST-63 in order and picks none. Outside atw the stop carries no motive and the entry stays open. Nicolas's choice runs through this fix cycle, outside any Boss run.

### tddman

- R-FIXREDTEST-21: On a fix entry, step 3 of §Implementation Process writes one red test before any correction, on the covered part when only part of the files is covered. It is run and seen failing, then passing after the correction.
- R-FIXREDTEST-22: tddman alone judges the test adequate: it fails before the correction for the reason of the bug the entry's `### Problem` describes, and passes after. A test that passes at once is not adequate; on a fix, step 3's "say why it was already green" exit does not apply.
- R-FIXREDTEST-23: Prompt line `Red test only`: tddman writes and runs the red test, changes no production code, launches no `rbc:checkbot after`, and hands back. Prompt line `Red test: <path>::<test name>`: the test exists (an earlier launch, or Nicolas); tddman runs it first, judges it per R-FIXREDTEST-22, then corrects. Neither line: one launch writes the test, then corrects.
- R-FIXREDTEST-24: Report line once the test is seen red: `Red test: <path>::<test name> — <failure seen, one line>`.
- R-FIXREDTEST-25: No adequate red test: no second try. tddman removes from the tree every test it wrote or changed in the run (a test given by `Red test:` stays), changes no production code, leaves `- Fixed:` empty, and reports `Red test: impossible — <cause, one line>` then `Tried: <what, one line>`. In atw the status is BLOCKED.
- R-FIXREDTEST-26: An entry reopened by `fixman reopen` follows R-FIXREDTEST-21 to R-FIXREDTEST-25: a new red test is written, the previous one having passed.

### codebot

- R-FIXREDTEST-41: codebot takes a fix entry in two cases only: no test runner covers its files (R-FIXREDTEST-01), or the prompt carries `No red test: forced by Nicolas`. It writes no red test.
- R-FIXREDTEST-42: Its report on a fix carries the doc lines the fix made false as `path:line`, `Fixed without test: <key>` when forced, and ends with `Launch: rbc:checkbot after <paths>` as today. codebot writes nothing in the fix document.
- R-FIXREDTEST-43: The caller launches that checkbot; green, it writes `- Fixed: YYYY-MM-DD` on the entry and the `status` key CLOSED when no entry is left open, the two lines of tddman step 10. Its own report says the fix passed without test when forced.

### Fix loop

- R-FIXREDTEST-61: Entry rule: the Boss routes per R-FIXREDTEST-02. On a covered entry, before attempt 1, one red-test launch: `Mode: atw`, `<fix path> <key>`, `Red test only`, tddman's frontmatter model. No `harness attempt` precedes it, it counts no round, and it is not a relaunch under §Sub-agent contract's bound.
- R-FIXREDTEST-62: Each attempt then runs `harness attempt` and launches tddman with `Red test: <ref>` copied from the red-test report, under `LFG fast`. On an uncovered entry no red-test launch runs and each attempt launches codebot, then the checkbot it returns.
- R-FIXREDTEST-63: A rule next to "No reproduction": a `Red test: impossible` report means no relaunch, no `harness attempt`, `harness stop --motive 7 --detail "<fix key>: test rouge impossible"` (`--story <story>` when the bug belongs to a story); §Submit with fix does not apply. Three solutions, in this order, as commands for Nicolas:
  1. Nicolas writes or names the test: `rbc:tddman <fix path> <key> LFG fast` with the line `Red test: <path>::<test name>`.
  2. The fix stays captured and open: nothing to run.
  3. Forced, without test: `rbc:codebot <fix path> <key> LFG fast` with the line `No red test: forced by Nicolas`.
- R-FIXREDTEST-64: The "No reproduction" rule is unchanged: captured, no attempt, the run goes on. A reopened entry keeps its key and its counted rounds; its red-test launch counts none.
- R-FIXREDTEST-65: Solution 1 restarts at tddman with `Red test:`, no round counted for what happened before the test: the failed red test counted none.

### Boss

- R-FIXREDTEST-81: Phase 6 and §Sub-agent contract: a tddman BLOCKED report carrying `Red test: impossible` is tied to motive 7 at once per R-FIXREDTEST-63, never relaunched, the cause never "removed" by the Boss.
- R-FIXREDTEST-82: §Stop list §Rules, the "Motive 7 covers" sentence adds a red test tddman cannot write on a fix entry.
- R-FIXREDTEST-83: The three solutions are not an RLOQ: §Decision protocol does not apply, the Boss signs nothing and picks none.
- R-FIXREDTEST-84: Phase 8: the stop line reads `Stopped: motive 7 — <story> — <fix key>: test rouge impossible`, the story line `red test impossible <fix key>`, and a block `Red test impossible` lists per key the fix document, the cause and `Tried:` from tddman's report, then the three commands of R-FIXREDTEST-63 in order. Omitted when empty.

## Acceptance Criteria

- AC-FIXREDTEST-1 : Given une entrée de fix dont au moins un fichier est couvert par un test runner, When le fix est implémenté, Then c'est tddman qui l'implémente, un test rouge qui reproduit le bug est écrit et vu échouer avant la correction, puis vert après; le test porte sur la partie couverte.
- AC-FIXREDTEST-2 : Given une entrée de fix dont aucun test runner ne couvre les fichiers (documentation et prose d'agent comprises), When le fix est implémenté, Then il passe par codebot sans test, comme aujourd'hui, avec le tampon `Fixed:` et le rapport des lignes de doc périmées. L'appelant (main agent ou Boss) lit la configuration de test du projet et fait ce choix avant de lancer l'agent; dans le doute, tddman.
- AC-FIXREDTEST-3 : Given tddman qui ne parvient pas à écrire un test rouge adéquat sur un fix, When il le constate, Then il n'essaie pas à nouveau, retire de l'arbre tout test inadéquat écrit, rend sa main sans corriger le code et nomme la cause et ce qu'il a tenté dans son rapport. Lui seul juge le test adéquat : il échoue avant la correction pour la raison du bug décrit dans l'entrée, puis passe après.
- AC-FIXREDTEST-4 : Given le rapport de tddman sur ce cas, When le Boss le lit, Then il s'arrête sans relancer ni compter de tentative, avec le motif 7 en atw (détail `<clé du fix>: test rouge impossible`), et propose trois solutions dans cet ordre : Nicolas écrit ou indique le test; le fix reste capturé et ouvert; passage en force par codebot sans test. Il n'en choisit aucune seul. Hors atw, même arrêt et mêmes trois solutions, sans motif, le fix reste ouvert.
- AC-FIXREDTEST-5 : Given les solutions proposées, When Nicolas choisit le passage en force, Then codebot corrige sans test et le fix est tamponné `Fixed:` une fois checkbot vert; le rapport dit que le fix est passé sans test.
- AC-FIXREDTEST-6 : Given les cas limites, When ils sont rejoués, Then un test qui passe d'emblée n'est pas un test rouge adéquat; un bug sans reproduction reste capturé sans tentative, comme aujourd'hui; l'échec du test n'use aucun budget de `harness attempt`; une entrée de fix rouverte par `fixman reopen` suit la même règle; quand Nicolas écrit ou indique le test, le fix repart chez tddman avec ce test comme point de départ, sans tentative comptée d'avant le test.

Edge cases to test:

- A fix whose files are partly covered: tddman, the red test on the covered part.
- A fix touching only documentation or agent prose: codebot, even when a Go test reads that prose file.
- A new test that passes at once: not adequate, not kept in the tree.
- tddman wrote an inadequate test before handing back: the tree no longer holds it, the entry stays open.
- A bug without reproduction: captured, no attempt, the run goes on.
- A red test that cannot be written in atw: `FixRounds` of that key unchanged, no `attempts` line added.
- An entry reopened by `fixman reopen`: a new red test, the counted rounds kept.
- A test Nicolas wrote, judged inadequate by tddman: the same `Red test: impossible` report, his test left in the tree.

## Dependencies

- Depends on: none. Shares `agents/codebot.md` and `agents/boss.md` Phase 6 step 1 with free-spike, `agents/tddman.md` with grave-objections and review-security: textual overlap only.
