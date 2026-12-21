---
feature: harness-replay
infix: HARNESSREPLAY
---
# Brainstorm : harness-replay

Participants: bsman (autonomous)

Source: features/__done/harness-tuning/__done/harness-replay/harness-replay.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

D4 and D5 of `features/__done/harness-tuning/decisions-and-questions.md` are taken as given: the replay runs by hand, launched by Nicolas; a ruling is overturned when a later `user` line carries the same key and file.

---

## Acceptance Criteria challenge

Verdict per AC, then the business edge cases proposed to storyman.

- AC-HARNESSREPLAY-1: testable for the preparation (worktree at the ref, no push, printed command), not for "une fois la session terminée, un rapport est écrit": the session is Nicolas's, the report is written by a second command. Business language: "worktree" and "ATW" are UL. Insufficient on the report location: the worktree is disposable, the report must land in the real epic folder to be compared later.
- AC-HARNESSREPLAY-2: not satisfiable as worded. The state file holds one `stop` at most (`Stop` replaces the previous one, `write` clears it). A question written to a file (an RLOQ entry) or asked at end of turn leaves no `stop`. See Gap-HARNESSREPLAY-1.
- AC-HARNESSREPLAY-3: testable for questions and the out-of-list share. The third measure is structurally zero on a replay: nobody answers, so no `user` line is ever added. See Gap-HARNESSREPLAY-2.
- AC-HARNESSREPLAY-4: testable. "Questions hors liste ont augmenté" reads as the count, the measure 2 is a share: the count is retained.
- AC-HARNESSREPLAY-5: testable. "regroupé par commande" does not say how two commands with different arguments group.
- AC-HARNESSREPLAY-6: prompt rule, only reviewable by reading the reference and one real run; no automated test. Acceptable, said as such.
- AC-HARNESSREPLAY-7: testable, one case per clause. "Interrompu" is undefined in terms of files left behind.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a replay already reported today on the same epic, When a second report is written, Then it gets its own file and the first one is kept.
- Proposed to storyman: Given two reports of two different epics, When Nicolas compares them, Then the comparison is refused as invalid use, not reported as a regression.
- Proposed to storyman: Given a replay session stopped by its budget cap before the Boss ended, When the report is written, Then it is marked incomplete and `compare` fails on it, whatever its counts.
- Proposed to storyman: Given a report whose first replay was run on an older Boss and a second on the current one, When compared, Then each report names the commit of the Boss it measured, so a drop is attributed to a change.
- Proposed to storyman: Given a ref that does not exist, or an epic folder absent at that ref, When Nicolas runs `replay run`, Then it is refused with the reason and nothing is created.
- Proposed to storyman: Given a replay whose Boss is stopped by a refusal of the push guard, When the report is written, Then the refusal appears in the refusals, and the stop is classed motive 7 or the motive written, never "hors liste".
- Proposed to storyman: Given a replay of an epic the Boss finished with no question, When the report is written, Then the measures are zero, the report is complete and the comparison passes (already AC-HARNESSREPLAY-7, kept as the sunny case to test).

---

## 1. Product Role

**Problem:** Say what harness-replay is and is not.

**Decision (autonomous):** It is a measuring instrument: it prepares a replay, reads what a replay leaves, and compares two readings. It is not a runner (Nicolas launches the session), not a CI job, not an auto-fixer of the Boss.

**Rationale:** D4 and D22 of the harness family put the launch in Nicolas's hands; the instrument stays offline.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas alone, as the maintainer of the Boss, after each change of `skills/boss-method`. The Boss is a second reader: it turns the report into proposals.

**Rationale:** The story names no other persona; a single audience keeps the report format plain.

---

## 3. Core Problem

**Problem:** A change of the Boss can bring back stops nobody sees. The baseline measured once (about 25 questions); nothing measures again.

**Decision (autonomous):** Make out-of-list stops visible after each change, as three numbers and a list, comparable across two runs.

**Rationale:** The epic's goal is "questions per ATW epic equal the stop-list motives alone"; only a repeated measure shows the distance.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: re-run `harness-baseline` on the new sessions — reads transcripts of live sessions in `~/.claude`, not reproducible, no comparison on a fixed epic.
- Option B: replay a fixed epic from its original state and count — same input each time, differences come from the Boss.

**Decision (autonomous):** Option B, on the epic harness-baseline retained.

**Rationale:** A fixed anchor is the only way to attribute a difference to a change of the Boss.

---

## 5. Functional Scope

**In:**
- Prepare the disposable worktree and print the launch command.
- Build a report from the files a replay leaves.
- Compare two reports.
- Read the refusal journal into the report.
- The Boss reference for proposing rules from a report.

**Out:**
- Launching the session, any push, any CI.
- Removing the worktree (its removal line is printed).
- Applying a proposed rule (Nicolas applies, AC-HARNESSREPLAY-6).
- Re-importing the transcript extractor of `harness-baseline.go`: a throwaway script of a story folder, not an API.

**Decision (autonomous):** Scope as above.

**Rationale:** The story's split is code on files, prompt on proposals; nothing else is needed for the loop.

---

## 6. Core Features

### Feature: Prepare a replay

**Capability:** `replay run` creates a worktree at the ref, writes the ATW state file there (through the preset of modes-presets), and prints the worktree path and the launch command. It launches nothing and pushes nothing.

**Acceptance Criteria:** AC-HARNESSREPLAY-1 (preparation half).
- Proposed to storyman: the unknown ref and the missing epic folder cases above.

**Test Approach:** Go tests on a temporary git repository: refusal on bad ref, worktree at the ref, state file with `presets: ["atw"]`, the command printed carries no push, the real repository's refs unchanged.

**Decision (autonomous):** The command reuses the shape of `features/harness/__done/goal-trial/run-trial.sh`: `claude -p`, `--plugin-dir`, `--session-id`, stream-json output into a file next to the report, a fence settings file, `--max-budget-usd` with a default of 25, adjustable by a flag. A real `git worktree` is used, not a clone; "no push" rests on the ATW push guard of the hook (state file in ATW), the `deny` rules of the permission template and the fence settings. Shortcut: the worktree shares the repository's remote config; acceptable because three layers refuse a push and nothing is launched by the harness.

**Rationale:** goal-trial already proved this launch shape; the story asks for a worktree.

---

### Feature: Build the report

**Capability:** `replay report` reads the worktree (state file, refusal journal, register, run reports) and the session transcript, and writes a dated JSON report in the real epic folder.

**Acceptance Criteria:** AC-HARNESSREPLAY-1 (report half), 2, 3, 5, 7. Verdicts above.
- Proposed to storyman: the report names the commit of the Boss it measured and the ref it replayed.

**Test Approach:** Go tests on frozen fixtures of a replay (`testdata/`: a state file with a stop, a journal, a register, a stream-json transcript with an `AskUserQuestion`, an end-of-turn question, an RLOQ file entry). One test per edge case of AC-HARNESSREPLAY-7. No model call.

**Decision (autonomous):** A question is one of: a question of an `AskUserQuestion` call, an end-of-turn question, an `Rloq: true` entry with empty `Resolution:` added in the worktree since the ref. The `stop` of the state file, if any, is the one counted stop and carries its motive; every other question has motive 0. A stop and the question that announced it count once. Complete means: the state file has `finished` or a `stop`. Same rules as harness-baseline R-BASELINE-03 and 06, reimplemented small.

**Rationale:** The baseline found most questions in the file channel (goal-trial: 11 of 11 by file, none stopped the Boss), so reading the state file alone would count about one.

---

### Feature: Compare two reports

**Capability:** `replay compare` lists the differences of the three measures and fails when out-of-list questions rose or a report is incomplete.

**Acceptance Criteria:** AC-HARNESSREPLAY-4, 7.
- Proposed to storyman: the different-epic refusal above.

**Test Approach:** Pure Go unit tests on two `ReplayReport` values: equal, lower, higher, incomplete, different epic.

**Decision (autonomous):** Strict: any rise of the count fails, as the AC says. Different epics: exit 5.

**Rationale:** A tolerance encodes a business choice the story did not make; the noise is a risk, listed in axis 10.

---

### Feature: Refusals in the loop

**Capability:** The report carries the refusals of `.harness-denied.jsonl`, grouped by command.

**Acceptance Criteria:** AC-HARNESSREPLAY-5.

**Test Approach:** Go test on a journal fixture with repeated and distinct commands.

**Decision (autonomous):** Group by the command string as journaled, trimmed, sorted by count then name; the source (`classifier` or `guard`) is kept per group. Refusals are not a compared measure.

**Rationale:** Exact grouping loses nothing and needs no rule on arguments; the Boss reads the family itself.

---

### Feature: Boss proposes rules

**Capability:** The Boss reads a report and writes, for each out-of-list stop, one rule of consigne or one proposed check, in its answer to Nicolas.

**Acceptance Criteria:** AC-HARNESSREPLAY-6.

**Test Approach:** Reading review of `skills/boss-method/references/replay.md` against the AC, plus one real replay launched by Nicolas. No automated test, said openly.

**Decision (autonomous):** Proposals stay in the Boss's reply; no file, nothing applied.

**Rationale:** The next replay is the proof that a rule worked; a stored proposal adds a document nobody asked for.

---

## 7. Critical Edge Cases

Listed in the AC challenge. The ones that shape the design:

- A replay is not a person: `claude -p` cannot be answered, so an end-of-turn question ends the session; the Stop hook relaunches up to `hookRelaunches` times. Counts of end-of-turn questions are bounded by that budget.
- The original epic's keys and numbers (`OQ-X-n`, `Dn`) are not reproduced by a second model run.

**Decision (autonomous):** Both are written in the replay reference for Nicolas; the report stays a plain count.

**Rationale:** Neither can be removed by the tool.

---

## 8. Non-Functional Constraints

- Cost: a live replay spends model sessions; the command carries a budget cap (default 25 USD) and is never started by the harness.
- Security: unattended `claude -p`; no push by three layers (axis 6); the fence settings deny writes outside the worktree.
- Offline: build and compare run on files only, no network, no model, deterministic for equal inputs (sorted output, as R-BASELINE-44).
- Privacy: the wording of a question is cut as in R-BASELINE-11; no answer is copied.

**Decision (autonomous):** As listed.

**Rationale:** Same constraints as harness-baseline and goal-trial, which already ran.

---

## 9. External Dependencies

- git (worktree), `claude` CLI (printed, not run).
- Files of other stories: state file and preset (modes-presets, atw-state-file), register (`ReadRegister`), refusal journal (`OpenJournal`), run reports (`OpenReports`), the Stop hook relaunch counter.
- harness-baseline: the epic, the anchor commit, the classification grid. Its report names both.

**Decision (autonomous):** No new third party.

**Rationale:** Everything needed already exists in `internal/harness`.

---

## 10. Major Risks

- Noise: a model run is not deterministic; one rise of the count can be luck. Mitigation: the report states the counts, the reference tells Nicolas to rerun before acting on a single rise.
- Comparability with the baseline: the interactive baseline and the headless replay do not stop the same way (axis 7).
- Third measure meaningless as written (Gap-HARNESSREPLAY-2).
- Source of questions underspecified (Gap-HARNESSREPLAY-1).
- Anchor rot: the ref disappears after a rebase of the source branch; `replay run` refuses with the reason.

**Decision (autonomous):** Accept the noise, state it in the reference.

**Rationale:** Averaging replays costs sessions; Nicolas decides when to pay.

---

## 11. Boundaries

Zoom: the packages of the module `rb-compound`, as the story. No new package: `replay` is new code inside `internal/harness`, new CLI group in `cmd/rb-compound/harness.go`.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`   [modified: harness-replay]
      │ CLI
      ↓
  cmd `rb-compound harness`  [modified: harness-replay]
      │ library
      ↓
  package `internal/harness` [modified: harness-replay]
      │ reads
      ↓
  worktree files of a replay + session transcript
```

### CLI API of package `internal/harness` — modified

Client code: skill `boss-method`, Nicolas.

```
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]
    new; worktree at <ref>, ATW state file, prints path and launch command
    exit 0, 1 refused, 5 invalid use
rb-compound harness replay report --epic <path> --dir <worktree> --transcript <file>
    new; writes the dated report in the folder of <epic>; prints its path
    exit 0 written (an incomplete replay is still written), 5 invalid use
rb-compound harness replay compare <before.json> <after.json>
    new; exit 0 no rise, 1 rise or incomplete, 5 invalid use (other epics)
```

### library API of package `internal/harness` — modified

Names grepped in `go/internal/harness`: `StateStore.Read`, `OpenJournal`, `RefusalJournal.Read`, `ReadRegister`, `OpenReports`, `StopMotive`, `IsValid` exist; the rest is new.

```ts
type ReplayReport, Asked, Refusal   // new

interface Replayer {                // new
  prepare(epic, ref): Worktree
  build(dir, epic, transcript): ReplayReport
}
function compareReplay(before, after): string[]   // new
```

Dependencies go one way: `replay` reads `StateStore`, `RefusalJournal`, `ReadRegister`, `ReportStore`; none of them reads `replay`. Nothing depends on an app.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rb-compound:storyman update harness-replay avec brainstorm`: fold Gap-HARNESSREPLAY-1 and 2 once arbitrated, add the proposed edge cases, the report name and location, the `replay report` command.
- designman: fix the report JSON shape, the transcript reader (small, not the baseline script), the commit-of-the-Boss field.
- Documentation to plan in the story: `skills/boss-method/references/replay.md` (three measures, noise, headless limits), README of `internal/harness` §Commands and §Library.
