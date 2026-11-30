# Brainstorm : atw-instructions

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** ATWINSTRUCTIONS
**Source :** features/harness/atw-instructions/atw-instructions.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-ATWINSTRUCTIONS-1: testable by reading `atw.md` (four named contents) and `SKILL.md` (pointer, precedence). Sufficient. Business language, one technical word (`atw.md` path) that is the deliverable itself. Kept as is.
- AC-ATWINSTRUCTIONS-2: testable by reading the four launch prompts of `SKILL.md` and the four methods. The literal `Mode: atw` makes it checkable. Gap in the Given: nothing says what happens in `pmf`, which implies ATW (epic decision, OQ-HARNESS-4). Proposed below.
- AC-ATWINSTRUCTIONS-3: testable: the first line of the final message is `Status: <one of four>`. Kept as is.
- AC-ATWINSTRUCTIONS-4: testable, but silent on a `decide` entry (Rloq: false): it is not a concern. Proposed below.
- AC-ATWINSTRUCTIONS-5: "le Boss répond ou la rattache à un motif" has no bound: a Boss answer that does not satisfy the agent loops forever. The bound is not in the story; see Gap-ATWINSTRUCTIONS-5.
- AC-ATWINSTRUCTIONS-6: testable by diff: no line of the normal path moves. Kept as is.
- AC-ATWINSTRUCTIONS-7: a list of cases, each testable by reading; it covers four of the six cases below. Kept as is.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a run launched by `boss pmf`, When the Boss launches storyman, bsman, designman or tddman, Then the prompt carries `Mode: atw` as in any ATW run (pmf implies ATW).
- Proposed to storyman: Given a sub-agent in ATW that wrote only `decide` entries (`Rloq: false`, signed by itself), When it ends, Then its status is DONE, not DONE_WITH_CONCERNS.
- Proposed to storyman: Given a sub-agent that returns DONE while its document holds an empty-Resolution entry with `Rloq: true`, When the Boss reads the result, Then it decides the entry anyway (the Boss sorts after every writing agent) and does not trust the status alone.
- Proposed to storyman: Given a DONE_WITH_CONCERNS naming no key (a concern that is not an entry, such as a fragile test), When the Boss reads it, Then the concern is logged as a decision of the run and is not a stop.
- Proposed to storyman: Given codeman, epicman or docman, outside the four agents, that returns a question in an ATW run, When the Boss reads it, Then it answers as it would a NEEDS_CONTEXT and does not relay it to the human.
- Proposed to storyman: Given tddman in ATW facing a signature that cannot hold (its method says "stop and report a Gap"), When it ends, Then it returns BLOCKED with the cause, not a question.

---

## 1. Product Role

**Problem:** the Boss reads ATW as an exception inside a text written for the human (RLOQ stays for the human), and the sub-agents do not know the mode.

**Decision (autonomous):** `atw.md` is the Boss's own instruction in ATW: a text that wins over `SKILL.md`. It is not a hook, not a state file, not a report. The four sub-agent methods get one short section each.

**Rationale:** the story delivers text; what must be exact is read later by B7 and B8, and those fix only the words.

---

## 2. Target Audience

**Decision (autonomous):** two readers. The Boss in ATW (a model, long session, tends to drift to the general rule) and the four sub-agents (short context, they see only their prompt and their method). The later readers are the `SubagentStop` hook (first line of the final message) and Nicolas (the register).

**Rationale:** the first line `Status:` and the line `Mode: atw` are the only things a script reads, so they are literal and at fixed places.

---

## 3. Core Problem

**Problem:** about 25 questions per epic, from two sources: the Boss itself, and sub-agents that return a pending question the Boss relays.

**Decision (autonomous):** attack both on the same page: forbidden questions named in `atw.md`, a closed return contract for the sub-agents.

**Rationale:** naming the forbidden questions works better than a general principle, and a contract closed at four statuses leaves no place for a question.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: keep ATW as a paragraph and reinforce it — cheap, loses against the general rule.
- Option B: a separate instruction file loaded on `boss atw` — one more file, the precedence is stated once.

**Decision (autonomous):** option B, as the story says.

**Rationale:** one place that wins by declaration; cleanup of the normal-mode sentences stays with rloq-atw.

---

## 5. Functional Scope

In:
- `skills/boss-method/references/atw.md` (new); the pointer and the precedence sentence in `SKILL.md`.
- The `Mode: atw` line in the launch prompts of the Boss, at every launch and relaunch.
- The four statuses, and a section in the methods of storyman, bsman, designman, tddman.
- The README description of the atw mode, if there is one (there is: line 66).

Out:
- hooks, state file, report (B6, B7, B8, B9); codeman, epicman, docman; the cleanup of the normal-mode phrases (rloq-atw); the budgets (fixman-budgets); the motive list and the ruling format (B2), only cited.

**Decision (autonomous):** scope as the story states it.

**Rationale:** it keeps the batch order of the epic.

---

## 6. Core Features

### Feature: separate ATW instruction

**Capability:** `atw.md`, read by the Boss on `boss atw`, with four contents: path of the stop list (not copied), decision protocol (applies decision-register's format and three costs), mandatory updates (the folds already in `SKILL.md`, named), forbidden questions by name.

**Acceptance Criteria:** AC-ATWINSTRUCTIONS-1, 7 (from the story)
- Proposed to storyman: as in the section above, pmf case.

**Test Approach:** read the file against the four contents; a replay of the three forbidden questions in a transcript-based trial (goal-trial); a grep that `atw.md` holds the stop-list path and none of the seven labels.

---

### Feature: the mode travels to the sub-agents

**Capability:** `Mode: atw` as the first line of each prompt to storyman, bsman, designman, tddman, at launch and relaunch. A prompt without the line is normal mode.

**Acceptance Criteria:** AC-ATWINSTRUCTIONS-2, 6 (from the story)
- Proposed to storyman: Given a launch with no `Mode:` line inside an ATW run (an agent forgotten), When the sub-agent starts, Then it behaves as normal mode and the Boss reads this as a defect of the launch, not a stop.

**Test Approach:** grep the four launch templates of `SKILL.md`; replay one run with the line and one without.

---

### Feature: the four statuses

**Capability:** a sub-agent in ATW ends with `Status: <status>` first line. DONE: nothing to say. DONE_WITH_CONCERNS: entries written and keys named. NEEDS_CONTEXT: what is missing. BLOCKED: the cause. The Boss reads the status and the documents.

**Acceptance Criteria:** AC-ATWINSTRUCTIONS-3, 4, 5, 7 (from the story)
- Proposed to storyman: the `decide`-only and DONE-with-pending-RLOQ cases above.

**Test Approach:** four sampled replays, one per status; a status outside the four is read as BLOCKED (AC-7). A drift test between the statuses of the text and the future Go constants is raised in OQ-ATWINSTRUCTIONS-7.

---

## 7. Critical Edge Cases

Listed in the AC challenge: pmf, decide-only entries, DONE with pending RLOQ, concerns without key, an agent outside the four, tddman facing a Gap.

**Decision (autonomous):** these go to storyman as proposals; none needs its own mechanism.

**Rationale:** each one is solved by a sentence in `atw.md` or a method.

---

## 8. Non-Functional Constraints

- Length: `atw.md` is read at each start of a run and after a long session; it stays short, a page. The four methods get a section of a few lines each.
- Language: English, like the plugin.
- No duplication: the motives live in `stop-list.md`, the ruling format in `decision-register.md`, the statuses in one place of `atw.md`; the four methods cite, do not redefine (story boundary).
- No cost, no security issue; no network.

**Decision (autonomous):** these constraints.

**Rationale:** the stop-list test of B2 already guards the single-place rule for the motives; the statuses should follow the same discipline.

---

## 9. External Dependencies

- stop-list (B2, approved, not coded): `references/stop-list.md` path, the seven numbers.
- decision-register (B2, approved, not coded): the line format and the three costs.
- rloq-atw and reintegration-steps (B4): rewrite other sections of `SKILL.md`; `atw.md` names them without defining them.
- Superpowers: source of the four statuses (plan, action 3).

**Decision (autonomous):** write `atw.md` against the two designs as they stand, citing paths and names only.

**Rationale:** both designs are approved; their files may not exist at the time of this story's design, so the text cites and the story's tests run after them.

---

## 10. Major Risks

- Adoption: the Boss reads `atw.md` once and drifts back to the general rule as the session grows. Mitigation outside this story: the state file and the hook (B6, B7). Inside: the precedence sentence at the head of both files.
- Sub-agent ignores the first line: mitigated by a section at the top of each method, not at the end.
- Loop NEEDS_CONTEXT / BLOCKED with no bound: Gap-ATWINSTRUCTIONS-5.
- The methods of the four agents contain their own "return the question" sentences (tddman `Asking Questions (Isolated Context)`, and its early return line "Should we still test first"). In ATW these must yield to the section; the section states that it wins.
- Drift of the status words between text and the later hook: OQ-ATWINSTRUCTIONS-7.

**Decision (autonomous):** accept these; the two open ones go to the entries below.

**Rationale:** the hook is the real guard and it comes later.

---

## 11. Boundaries

Overview. Zoom: skills and the module `go`. The dotted arrow is future.

```
  Arrow = depends on, from client code to the API it uses.

  the Boss in ATW (skill `boss-method`)
  [modified: SKILL.md pointer, references/atw.md (new)]
      │                       │
      │ file format           │ file format (cites)
      │ (launch line)         ↓
      │                 `references/stop-list.md`, `decision-register.md`
      ↓                 [B2, new]
  skills storyman-method, bsman-method, designman-method, tddman-method
  [modified: one ATW section each]
      ·
      · file format (first line of the final message)
      ↓
  package `internal/harness` in module `go`  [future: B7, B8; not here]
```

The sub-agents depend on nothing in `boss-method`: they receive the mode in their prompt and cite the status contract by its words. No loop.

### file format API of skill `boss-method` — modified

Client code: the Boss in ATW; later the `SubagentStop` hook (reads line 1 only).

Sketch of what `atw.md` holds, by role:

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
// unchanged, from the epic

// Launch prompt of a sub-agent in ATW, first line:
//   Mode: atw
// Final message of a sub-agent in ATW, first line:
//   Status: <Status>
```

Sections of `references/atw.md` (new): scope and precedence; stop list (path); decision protocol (ruling format by path); mandatory updates; forbidden questions; sub-agent contract (the four statuses and what the Boss does with each).

Names found in the code: `skills/boss-method/references/` holds `prepare.md`, `roadmap.md` today; `stop-list.md` and `decision-register.md` are new (B2).

### file format API of the sub-agent methods — modified

Client code: the Boss, which launches them; the sub-agent itself reads its own method.

Each of `skills/storyman-method`, `bsman-method`, `designman-method`, `tddman-method` gets a short section placed at the top: on `Mode: atw` as first line of the prompt, the final message starts with `Status: <Status>`; no question returned; RLOQ entries written as usual with DONE_WITH_CONCERNS naming the keys; without the line, nothing changes. The section cites the contract of `atw.md` and does not redefine it.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update atw-instructions with brainstorm`: fold the six proposed edge cases and the decided entry, and add the bound of the relaunches after Gap-ATWINSTRUCTIONS-5.
- `rb-compound:designman update stop-list` if Gap-ATWINSTRUCTIONS-5 keeps its Proposition (motive 7 case).
- `rb-compound:epicman update harness`: align the line of `atw-instructions` with the files it touches (Gap-ATWINSTRUCTIONS-6).
- Design of atw-instructions after the fold: sections of `atw.md`, the exact text of the section of the four methods.
