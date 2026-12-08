---
lastUpdate: '2026-12-08'
feature: lean-reading
infix: LEANREADING
status: IMPLEMENTED
statusDate: '2026-12-08'
commit: 'f3f881e'
sources: '[story](lean-reading.story.md), [brainstorm](lean-reading.brainstorm.md), [epic](../agent-iteration-2.epic.md)'
---

# Design: Targeted reading, and a Boss that does not redo

Status note: validated by boss atw

## Goal

Four agent methods change, prose only: tddman reads code and documents by Grep or by line range; storyman and bsman write figures as orders of magnitude, run no probe, and keep a precise figure already written; boss trusts a green checkbot with a Review and reruns nothing. No hook, no Go change, no test change. Why: [story](lean-reading.story.md).

## Boundaries

### library API of package `agents` in app `rbc` — modified

An agent's API is its name, its `tools` line, the prompt it accepts and its final message. All four stay as they are; only the methods below change. Types cited by name, unchanged: `TddmanReport` (files, checkbot result, Review, `Review RLOQ:` keys, Progress counts), `SubmitReport`, `Story`, `Brainstorm`.

Interfaces:

```ts
interface TddMan {
  /** Reads code and documents by Grep (with context lines) or by a line range
      (Read with offset/limit, `sed -n 'a,bp'`). A file under 50 lines may be read whole.
      A larger file is never read whole: no `cat`, no Read without limit, no `sed` without range.
      The design file follows the same rule: headings by Grep `^## `, then each section by range. */
  implement(designPath: string): TddmanReport;
}

interface StoryMan {
  /** Figures it writes are orders of magnitude ("about a hundred files"). No probe runs to measure.
      A precise figure already in a story, brainstorm, epic or prompt is copied as written.
      A measurement the human's request asks for explicitly is made. */
  update(target: string, event?: string): Story;
  /** Step 3 condenses the story with its figures as written: no figure corrected, rounded or remeasured,
      even when the code shows another count. */
  submit(feature: string): SubmitReport;
}

interface BsMan {
  /** Same figure rule as StoryMan.update, for the brainstorm. */
  brainstorm(storyPath: string): Brainstorm;
}

interface Boss {
  /** Phase 6 step 5. Report with a green checkbot and a Review: commit; no test run, no comparison of
      test outputs, no reread of the code, tests or design tddman and checkbot checked.
      Reads the report, and the Review RLOQ entries by key (step 6).
      Red or absent checkbot, or no Review: step 5 as written, never a check by boss in place of the relaunch.
      A verification the human's request asks for explicitly is made. */
  implement(story: string): void;
}
```

Client code, boss at Phase 6 (launch prompt unchanged):

```ts
const report = await launch('rbc:tddman', `${designPath} LFG fast`);
if (request.asksVerification) verify(report);              // explicit human request only
if (report.checkbot === 'green' && report.review) {
  commit(report.files);                                    // no test rerun, no output compare, no reread
} else {
  relaunchOrStop(report);                                  // step 5 as written: BLOCKED, relaunch counted, wip, fix loop in atw
}
```

## Technical Constraints

- `go/internal/harness/register_test.go` and `stopmotive_test.go` read `agents/boss.md` by section title: `## Decision register` and `## Stop list` keep their title and content. `## ATW instructions` keeps its title (the hook text of `go/internal/hook/atw.go` names it).
- The Edit tool needs a prior Read of the file in the session; a Read with `offset` and `limit` covering the edited lines is enough, so the reading rule never forces a whole-file Read before an Edit.
- lean-epic edits `agents/boss.md` first. The edits of this story anchor on section titles and step numbers, never on line numbers, and apply to the text lean-epic leaves.
- Rules are prose in the agent files: no hook, no harness check enforces them.

## Requirements

Boss (`agents/boss.md`):

- R-LEANREADING-01: Phase 6 step 5 gains one sentence: once tddman's report holds a green checkbot and a Review, boss runs no test, compares no test output, and rereads neither the code, the tests nor the design those agents checked. It reads the report, and the entries named by `Review RLOQ:` by their keys (step 6 unchanged).
- R-LEANREADING-02: The same sentence keeps one exception: the human's request names a verification explicitly; boss makes it.
- R-LEANREADING-03: A red or absent checkbot, or a report without a Review, follows step 5 as written (BLOCKED, relaunch counted, `wip` after two retries, fix loop in atw); boss never checks the code itself in place of the relaunch.
- R-LEANREADING-04: §Sub-agent contract, bullet DONE: "The status alone is never trusted" stays; one clause adds that the trust goes to the report, and that a tddman report with a green checkbot is read per Phase 6 step 5, without a recheck.
- R-LEANREADING-05: No other passage of `agents/boss.md` changes.

Tddman (`agents/tddman.md`):

- R-LEANREADING-21: §Gathering Context gains the reading rule of the `TddMan` block: Grep or line range for code and documents, whole read under 50 lines only, never `cat` nor a Read without limit on a larger file.
- R-LEANREADING-22: Step 1 of §Gathering Context ("Read the design file") reads the design by its sections, per R-LEANREADING-21.
- R-LEANREADING-23: Test output, the checkbot and reviewbot launches, and the final report are unchanged.

Storyman (`agents/storyman.md`):

- R-LEANREADING-41: §Discovery of the project context gains the figure rule: orders of magnitude; no probe (a command run only to count, as `find | wc -l`, `wc -c` or a transcript count); a precise figure already in a document copied as written; a measurement made only when the human's request asks for it.
- R-LEANREADING-42: submit step 3 states that the condensation copies figures as written and corrects none.

Bsman (`agents/bsman.md`):

- R-LEANREADING-61: §Hard Constraints gains the figure rule of R-LEANREADING-41, for the brainstorm; a precise figure of the story is cited as written.

Scope:

- R-LEANREADING-81: Unchanged: `go/` (harness and tests), `agents/codebot.md`, `agents/checkbot.md`, `agents/reviewbot.md`, `agents/docman.md`, `hooks/`, `skills/`. `go test ./...` run in `go/` stays green.

## Acceptance Criteria

- AC-LEANREADING-1 : Given une story ou un brainstorm, When on cherche des chiffres, Then ce sont des ordres de grandeur (« une centaine de fichiers ») ; aucune sonde n'est lancée pour mesurer, et submit ne corrige aucun chiffre.
- AC-LEANREADING-2 : Given tddman, When il lit un fichier de code ou de document, Then il passe par grep ou par une plage de lignes ; un fichier de quelques lignes peut être lu en entier, un gros fichier jamais par `cat`.
- AC-LEANREADING-3 : Given un run où checkbot est vert et tddman a terminé, When boss reprend la main, Then il ne relance pas les tests, ne compare pas leurs sorties et ne relit pas les documents que ces agents ont déjà vérifiés ; la règle ne couvre que le cas vert, un checkbot rouge ou absent du rapport suit les règles de reprise et de BLOCKED existantes.
- AC-LEANREADING-4 : Given les cas limites, When ils sont rejoués, Then un chiffre précis déjà présent dans un document reste tel quel et est cité tel qu'écrit, sans remesure ; une vérification demandée explicitement par l'humain est faite ; un checkbot vert sans Review de tddman relance tddman (règle existante) et boss ne vérifie pas lui-même ; aucun test n'est modifié et la suite reste verte.

Edge cases to test:

- A story holding "48 %" is updated, then submitted: the figure stays "48 %", not "about half".
- At submit, the code shows a different count than the story: the story figure is untouched.
- A boss request asks to verify the tests: boss runs them after a green checkbot.
- A tddman report with a green checkbot and no Review: tddman is relaunched, boss runs no test.
- A tddman report with a red or absent checkbot: step 5 retries, then `wip`, or the fix loop in atw.
- Tddman reads a 10-line file whole, and a 500-line file by Grep or range only.

## Dependencies

- Depends on: [lean-epic](../lean-epic/lean-epic.story.md), committed first; both edit `agents/boss.md` (epic decision of 2026-12-08).
- Blocks: [boundaries-likec4](../boundaries-likec4/boundaries-likec4.story.md), per the epic order.
