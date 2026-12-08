---
lastUpdate: '2026-12-08'
feature: lean-epic
infix: LEANEPIC
---
# Brainstorm : Fichier d'epic court

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration-2/lean-epic/lean-epic.story.md`, epic `agent-iteration-2` (infix AGENTLEAN).

---

## Acceptance Criteria challenge

- AC-LEANEPIC-1 (format): testable by reading an epic written by epicman. Sufficient for the line format. Gap: the story to write (no file, so no link) has no place in the format; boss reads those lines today (`agents/boss.md` line 136). See Gap-LEANEPIC-1.
- AC-LEANEPIC-2 (boss does not read `decisions-and-questions.md`): testable by reading `agents/boss.md`. Wording gap: boss also appends to the file (§Decision register), and appending is not reading. The AC should say "does not read", which it does; no change, but the story should state that appending stays.
- AC-LEANEPIC-3 (edge cases): mixes three claims (history moved, `submitted` stays in Fait, suite green). Testable, but "moved, never lost" has no business scenario in the story.

Business edge cases proposed to storyman:

- Given an epic carrying "Faits établis le 2026-11-02" with three facts, When epicman puts the epic back in shape (mode 1), Then the facts appear in the matching stories and none remains in the epic.
- Given a hand-off in an À faire line for a story with no story file yet, When the epic is shortened, Then the hand-off waits where the story will be written, named in the line of that story to write, not dropped.
- Given a story SUBMITTED, When the QA passes it to DONE, Then its line moves from Fait to nothing or stays with `done`, and the epic does not grow a delivery history.
- Given a story archived in `__done/`, When epicman writes the epic, Then its line links `__done/<story>/…`, and a story in `__future/` keeps no line in Fait or À faire.
- Given a story whose frontmatter `status` differs from the status in its epic line, When epicman updates the epic, Then the story wins and the line is rewritten.
- Given an epic whose line exceeds 20 words, When epicman rewrites it, Then the line is cut to 20 words and the lost detail stays in the story.

No requirement `R-` is written here.

---

## 1. Product Role

Problem: the epic file is the document read most often by the agents; it grows with each delivery.

Décision (autonome): the epic is an index (one line per story) plus structuring decisions and boundaries. It is not a delivery log, not a requirements store.

Rationale: the story and design own the detail; the epic only routes.

---

## 2. Target Audience

Décision (autonome): Nicolas as the paying user, and the agents (boss, epicman, storyman, donebot) as readers of the file.

Rationale: the cost is tokens re-read per turn; nobody else is affected.

---

## 3. Core Problem

Problem: 85 reads of a 2.6 MB epic, in a measure of 3.76 billion cache-read tokens; cost follows turns multiplied by context size.

Décision (autonome): cut the size of the file read at each turn, not the number of turns.

Rationale: turns are the subject of the sibling story `lean-reading`.

---

## 4. Unique Value Proposition

Options considered:

- Option A: one line per story, history moved to stories. Smallest file; history stays next to what it describes.
- Option B: keep the history in a separate `epic.history.md`. Keeps the epic file short but adds a file nobody reads.

Décision (autonome): option A, as the story says.

Rationale: no new file, nothing lost.

---

## 5. Functional Scope

In: format of `## Fait` and `## À faire`, removal of `## Stories de l'epic`, statuses, history and hand-offs moved to stories, boss no longer reads `decisions-and-questions.md` in routine.

Out: Go harness and tests, the register format, the other epic sections (Décisions structurantes, Boundaries), the other agents' reading habits (lean-reading).

Décision (autonome): the scope above.

Rationale: the Go harness parses `decisions-and-questions.md` (`harness.ReadRegister`) and no Go code parses the epic sections; checked by grep, only bulker testdata carries the old headings.

---

## 6. Core Features

### Feature: Epic line format

Capability: Fait and À faire list one line per story: link, 20 words at most, status among `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`.

Acceptance Criteria: AC-LEANEPIC-1 (challenged above).
- Proposed to storyman: Given a story to write with no file, When epicman writes the line, Then the format has an explicit form for it (see Gap-LEANEPIC-1).
- Proposed to storyman: Given a story whose frontmatter status moves, When epicman updates the epic, Then the line follows the story.

Test Approach: replay of epicman on a sample epic (an old-format fixture) and reading of the result; the Go suite stays untouched and green.

---

### Feature: History and hand-offs move to stories

Capability: epicman mode 1 moves "Faits établis/vérifiés" text and hand-offs into the story concerned.

Acceptance Criteria: AC-LEANEPIC-3.
- Proposed to storyman: the scenarios of the challenge section (history moved, hand-off of an unwritten story).

Test Approach: replay of mode 1 on an epic with history and hand-offs; diff shows each fact present in a story, absent from the epic.

---

### Feature: boss leaves `decisions-and-questions.md` out of routine reading

Capability: boss reads the file only for a contested decision, a stop or a replay; it keeps appending to it.

Acceptance Criteria: AC-LEANEPIC-2.

Test Approach: read the instructions of `agents/boss.md` for every point that reads the file; a routine run reads none.

---

## 7. Critical Edge Cases

Listed in the challenge section. Main ones: the unwritten story, the story archived or ignored, the status drift between story and epic line, the history of an already existing epic.

Décision (autonome): these go to storyman as proposals; none is settled here.

Rationale: the story owns its AC.

---

## 8. Non-Functional Constraints

- Cost: the goal itself; target an epic of a few KB for 17 stories.
- No loss: nothing deleted that was not copied to a story.
- Compatibility: epics already written in the old format keep working until epicman puts them back in shape (mode 1); a section outside the template stays byte for byte (existing rule of epicman).

Décision (autonome): no new constraint beyond these.

Rationale: prose files only.

---

## 9. External Dependencies

None. `harness.ReadRegister` reads `decisions-and-questions.md` and must keep working: the file keeps its format.

Décision (autonome): none to manage.

Rationale: story states the harness does not change.

---

## 10. Major Risks

- Information loss while moving history to stories: mitigated by the AC-LEANEPIC-3 scenarios.
- Status drift: a status in the line duplicates the story frontmatter. Décision: epicman rewrites it from the story at each pass; the story is authoritative.
- Documents citing the old format and missing from the story's documentation plan: `agents/storyman.md`, `agents/donebot.md`, `skills/compound-routine/SKILL.md`, `skills/compound-routine/references/headers.md` (`storiesOfEpic`). Agent action, see Next Steps.
- boss reads the stories of an epic from the To do bullets (`agents/boss.md` line 136) and `epicman` mode 3 re-reads the "Stories of the epic" list: both change with the format.

Décision (autonome): accept; the first is handled by AC-3, the others by the documentation plan.

Rationale: all prose, reversible by git.

---

## 11. Boundaries

No API touched, as the story states. Nothing to sketch: the format of the epic document is the only contract, and it is read by agents, not by a program (grep of `go/` finds the old headings only in bulker testdata).

```
 epicman (agent) --writes--> *.epic.md [modified format] <--reads-- boss, storyman, donebot
 harness (Go) --reads--> decisions-and-questions.md [unchanged]
```

Décision (autonome): no Boundaries section in the story beyond its current sentence.

Rationale: no app, module or package is crossed.

---

## Open Questions & Gaps

### Gaps


### Open Questions


---

## Next Steps

- `rbc:storyman update lean-epic avec brainstorm`: take in the edge cases, the no-append clarification of AC-LEANEPIC-2, and complete the documentation plan with `agents/storyman.md`, `agents/donebot.md`, `skills/compound-routine/SKILL.md`, `skills/compound-routine/references/headers.md` (`storiesOfEpic`), `agents/epicman.md` mode 3 and mode 2, and `agents/boss.md` line 136 (the stories of an epic).
- Then `rbc:designman` on lean-epic.
