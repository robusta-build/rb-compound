# Brainstorm : harness-baseline

**Date :** 2026-11-28
**Participants :** bsman (autonomous)
**Infix :** BASELINE
**Source :** features/harness/__done/harness-baseline/harness-baseline.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-BASELINE-1: testable (a count per candidate epic, one retained). Gap in the sufficiency: "candidate epic" and "most questions" say nothing on a tie, nor on an epic whose start commit no longer exists (see the proposals below and OQ-BASELINE-1).
- AC-BASELINE-2: testable and in business language. Sufficient: the date, story, channel and abbreviated wording are all readable from a transcript.
- AC-BASELINE-3: testable once the seven reasons are readable in `harness.epic.md`. Weak on one point: the class is a judgement, so the totals of AC-BASELINE-4 only repeat if the judgement is recorded (AC-BASELINE-7 requires identical totals on two runs). Not an AC defect, a design constraint taken in OQ-BASELINE-3.
- AC-BASELINE-4: testable, arithmetic on AC-BASELINE-3. Sufficient for actions 1 to 6; the plan's third measure (rulings cancelled afterwards) is out, it needs a register that does not exist yet.
- AC-BASELINE-5: testable by reading the conclusion against the channel totals of AC-BASELINE-2. "Which channels a `Stop` hook does not see" is a claim about Claude Code, not about the data; goal-trial (B5) checks it, the report states what the transcripts show and nothing more.
- AC-BASELINE-6: testable (a commit hash and a branch name that exist in git). Sufficient only if the commit is reachable; see the proposals.
- AC-BASELINE-7: testable, the richest AC. It mixes five cases in one line; each is its own scenario in the test plan. Missing: an unanswered question and a question posed in a sub-agent session.

Business edge cases proposed to storyman:

- Proposed to storyman: Given two candidate epics with the same number of questions, When the report retains one, Then it retains the most recent and names the other with its count.
- Proposed to storyman: Given the epic with the most questions whose branch was deleted or squash-merged so that no start commit can be named, When the report is closed, Then it says the epic cannot be replayed and retains the next replayable candidate (OQ-BASELINE-1).
- Proposed to storyman: Given a question asked by a sub-agent (storyman, designman) and relayed by the Boss to Nicolas, When the totals are computed, Then it counts once, under the channel Nicolas saw it on (extends AC-BASELINE-7, first clause).
- Proposed to storyman: Given a question Nicolas never answered (session interrupted), When the totals are computed, Then it counts as asked and is marked unanswered.
- Proposed to storyman: Given a Boss session that mixes ATW and non-ATW turns, When the report totals by mode, Then the questions of each mode are given apart (OQ-BASELINE-4).

---

## 1. Product Role

**Problem:** the plan rests on an impression ("about 25 questions"); nothing in the repo confirms it.

**Decision (autonomous):** the story is a measurement and a classification of one past epic, delivered as a report. It is not a tool of the plugin, not a hook, not the replay harness (harness-replay, B13), not a rule rewrite.

**Rationale:** the story states it writes no file of the plugin; keeping it a one-off report keeps it cheap and honest.

---

## 2. Target Audience

**Decision (autonomous):** one reader, Nicolas, who reviews the classification before B2 starts. Downstream readers are the authors of stop-list, decision-register, atw-instructions, rloq-atw, reintegration-steps (the reasons and causes) and goal-trial (the replayable epic).

**Rationale:** the report is an input to later stories, not a product.

---

## 3. Core Problem

**Problem:** B2 to B4 rewrite the Boss's rules without knowing which of its questions were real stops. A closed list of seven reasons risks being tuned to an impression.

**Options considered:**
- Option A: count only, no classification — cheap, but says nothing on which rule to write.
- Option B: count and classify each question against the seven reasons and a cause — more work, gives the starting point of actions 1 to 6.

**Decision (autonomous):** option B, as the story says.

**Rationale:** the classification by cause is what turns the number into a rule to write.

---

## 4. Unique Value Proposition

**Decision (autonomous):** the value is a baseline built from the transcripts, where the question text lives, with a script that repeats and an agent that judges. The alternative (reading the action-audit journal) was set aside by D2 of the epic log: the journal carries no `AskUserQuestion` line and no question text, so it only finds the Boss sessions.

**Rationale:** this is the only source that holds both the text and the channel.

---

## 5. Functional Scope

In:
- Find the Boss sessions per project, date and target through the journal; read the transcripts.
- Count questions per candidate epic, retain one, list its questions with date, story, channel, abbreviated wording.
- Classify each against the seven reasons and a cause; totals per class, per cause, per channel.
- Name the start commit and branch.

Out:
- No file of the plugin touched; no hook; no replay (B13).
- No measure of rulings cancelled afterwards (action 11, third measure): no register yet.
- No fix of any Boss behaviour found.

**Decision (autonomous):** the above scope.

**Rationale:** it is the story's own scope, narrowed on the one measure that cannot exist yet.

---

## 6. Core Features

Two paths exist: the code extracts and counts, the agent judges. They meet in the report.

```
  transcripts + journal           classification file
        │                               ▲
        ↓                               │
  [script: extract, count]      [agent: classify]
        │                               │
        └────────────┬──────────────────┘
                     ↓
            [script: totals]
                     ↓
         baseline report (markdown)
```

### Feature: Question extraction and count

**Capability:** from the journal, find the Boss sessions of each recent epic; from the transcripts, extract every question posed to Nicolas with date, story, channel (end of turn, question tool, file, relayed by the calling session); dedupe a relayed question; count per epic and per channel.

**Acceptance Criteria:** AC-BASELINE-1, AC-BASELINE-2, AC-BASELINE-7 (from the story). Verdict: testable; the channel detection of "end of turn" is a heuristic (a question mark closing the last assistant text), so the script lists candidates and the agent confirms them.
- Proposed to storyman: see the sub-agent relay and unanswered-question cases above.

**Test Approach:** a small fixture transcript per case of AC-BASELINE-7 (relayed, re-asked, purged, non-ATW), and a double run asserting identical totals.

---

### Feature: Classification

**Capability:** the agent assigns each question a stop reason 1 to 7 with one sentence, or "decision to settle", and a cause among RLOQ in ATW, fixable bug, brainstorm reintegration, other. The result is written to a file the totals read.

**Acceptance Criteria:** AC-BASELINE-3, AC-BASELINE-4.
- Proposed to storyman: Given a question that fits two reasons, When it is classified, Then it carries the lowest-numbered reason and the other is named in the sentence.

**Test Approach:** no automated test of the judgement; a check that every question has exactly one class and one cause, and Nicolas's review before B2.

---

### Feature: Report and replay anchor

**Capability:** the report gives totals, the channel conclusion, and the start commit and branch of the retained epic.

**Acceptance Criteria:** AC-BASELINE-5, AC-BASELINE-6.
- Proposed to storyman: see the unreachable start commit case above.

**Test Approach:** `git cat-file -e` on the named commit and `git branch --contains` on the named branch; a read-through of the conclusion against the channel totals.

---

## 7. Critical Edge Cases

**Decision (autonomous):** the proposals of the AC challenge are the list: tie between epics, retained epic not replayable, sub-agent question relayed, unanswered question, mixed ATW and non-ATW session. One more on the source: a transcript purged by Claude Code's retention is detected and the total is stated as a lower bound (already AC-BASELINE-7).

**Rationale:** these are the domain situations where two runs or two readers could count differently.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Repeatability: two runs give the same totals; the script is deterministic and reads the classification from a file.
- Privacy: transcripts stay local; the report quotes abbreviated wording only, never a full answer or unrelated content.
- Cost: no network, no model call in the script; one agent pass for the classification.
- No dependency on Node or Python for anything the harness keeps (OQ-BASELINE-2).

**Rationale:** the story demands repeatability; the others follow the epic constraints.

---

## 9. External Dependencies

**Decision (autonomous):**
- The Claude Code transcript format under `~/.claude/projects/`, undocumented and subject to change; the script reads defensively and says what it could not read.
- The action-audit journal `~/.claude/action-audit/<month>.jsonl` to locate sessions.
- Transcript retention: sessions older than the retention period are gone, hence the lower bound of AC-BASELINE-7.
- git, for the start commit.

**Rationale:** all are local files; nothing to install.

---

## 10. Major Risks

- Retention: the best candidate epic may already be purged, which leaves a smaller baseline. Mitigation: AC-BASELINE-7 states a lower bound.
- Judgement drift: the classification is one agent's reading. Mitigation: Nicolas reviews it before B2.
- Format drift: a transcript change breaks the extraction. Mitigation: a fixture per channel.
- Selection bias: the epic with the most questions may be atypical. Accepted: it gives the worst case, which is what the harness must beat.

**Decision (autonomous):** accept these, with the mitigations.

**Rationale:** none justifies more than the review step.

---

## 11. Boundaries

**Decision (autonomous):** no boundary crossed or created. The story reads local traces and writes a report in its own folder; the throwaway script lives in the story folder, outside every app, module and package, and exposes no API. The `harness/` package does not exist yet (`ls harness` fails); harness-replay (B13) takes up the idea there later. No block, no figure: a boundary invented here would be a guess.

**Rationale:** the story states "Aucune API touchée"; the code agrees.

---

## Open Questions & Gaps

---

## Next Steps

- storyman update harness-baseline with brainstorm: fold the proposed edge cases into AC-BASELINE-1, -6 and -7, delete the entries once answered.
- designman: design the script, the classification file and the report layout.
- Nicolas: arbitrate OQ-BASELINE-1 before design.
