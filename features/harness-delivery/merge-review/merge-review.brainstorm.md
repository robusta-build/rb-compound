---
lastUpdate: '2026-11-29'
feature: merge-review
infix: MERGEREVIEW
---
# Brainstorm : Relecteur indépendant avant la porte de merge

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-delivery/merge-review/merge-review.story.md`. Epic `harness-delivery`, batch B9. Code read: `go/internal/harness` (`report.go` RunReport, `boundaries_epic.go`), `go/cmd/rb-compound/harness.go` (existing `check boundaries`), `agents/fixman.md` (thin agent pattern).

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-MERGEREVIEW-1: testable only on the prompt the Boss builds, not on the reviewer's behaviour. Sufficient if the method forbids reading the author's narrative; business language, ok. Weak point: the reviewer has `Read` and `Bash` on the worktree, so it can open `.harness-reports/`, the decisions log or the commit messages. The AC holds by method and by the input list, not by a technical wall.
- AC-MERGEREVIEW-2: testable, mechanical. Two holes: the diff has no stated base, and "commandes du rapport" (the deliverable names files and commands) cannot be compared to a diff, only files can.
- AC-MERGEREVIEW-3: testable. The deliverable says "un modèle économique" checks coverage, while the AC titles it a mechanical stage: the two disagree.
- AC-MERGEREVIEW-4: testable, depends on `check boundaries` (exists). Missing: the case where the epic has `Mode :` lines but no `roadmap.yaml` (Dep 1 says the check fails); the failure must read as a boundaries failure, not as a review failure.
- AC-MERGEREVIEW-5: testable by reading the agent frontmatter (`model:` of the high tier, no model id in the method). The two verdicts are testable by shape. Order stage 1 then stage 2 is not enforceable by the harness alone.
- AC-MERGEREVIEW-6: testable, depends on `fixman-budgets`. Missing: the Boss must tell a failed verdict (go to Fixman) from a missing or stale one (launch the review), and `check verdict` has one exit code 1 for all three.
- AC-MERGEREVIEW-7: four cases in one AC, hard to test as one; each is testable alone. Suggest splitting. A verdict `fail` with no gap, or a verdict with one kind only, is not covered.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a sub-agent reported a file, then a later fix reverted it, When stage 1 compares report and diff, Then the file is not a mismatch (report set = the current, non-archived reports).
- Proposed to storyman: Given the branch was tidied (rebase, new head with the same tree) after a `pass`, When the Boss reads the verdict, Then it is stale and a full new review runs; the delivery phase runs the tidy before the review.
- Proposed to storyman: Given a reviewer returns a verdict `fail` with an empty gap list, or only one of the two kinds, When the harness reads it, Then the file is invalid and counts as no verdict.
- Proposed to storyman: Given a story of the epic has no AC (legacy), When stage 1 runs, Then the story is named as a gap of stage 1; no AC is invented.
- Proposed to storyman: Given the verdict is missing, stale or failed, When `check verdict` fails, Then its first stdout line says which of the three, so the Boss picks review or Fixman.
- Proposed to storyman: Given a story whose diff is documentation only, When the review runs, Then it is a review like another (no exemption).

---

## 1. Product Role

**Problem:** the end of an epic rests on the author's word.

**Decision (autonomous):** the feature is a gate input: it produces a checkable verdict file; it never merges, fixes or edits code. It is not the merge gate (`merge-gate`, B11) and not a CI.

**Rationale:** one role keeps B11 a pure reader of the verdict.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, through the Boss in ATW; no human reader of the verdict in the normal path, he reads it only when the Boss stops (motive 7).

**Rationale:** the story's role and the harness epic make the Boss the only client.

---

## 3. Core Problem

**Problem:** the author's report is a claim; the Boss and its sub-agents grade their own work.

**Decision (autonomous):** compare the claim to the raw pieces (diff, tests, stories) mechanically first, then judge what only a reader can judge, in a fresh context.

**Rationale:** what a script proves is never given to a model.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: the Boss self-reviews at the end, cheap, but the same context and the same blind spots.
- Option B: two stages, a script and a high-tier reviewer in fresh context.

**Decision (autonomous):** Option B, as the story says.

**Rationale:** independence comes from the fresh context and the fixed inputs, not from a stronger prompt.

---

## 5. Functional Scope

In:
- `rb-compound harness check report <epic>`: report vs diff, AC coverage, boundaries when the epic has `Mode :`.
- `rb-compound harness check verdict <epic>`: both verdicts pass and current.
- The reviewer agent and its method skill; the verdict file; the delivery phase of `boss-method`.

Out:
- Fixing gaps (Fixman loop of `fixman-budgets`), the merge decision (`merge-gate`), tidy (`branch-tidy`), the model tier file `compound.yaml`.
- Per-story review during the epic (`reintegration-check` exists).

**Decision (autonomous):** the scope above; stage 1 gets no model call.

**Rationale:** smallest scope that satisfies AC 1 to 7 (see OQ-MERGEREVIEW-2).

---

## 6. Core Features

### Feature: Mechanical stage

**Capability:** `check report` compares the files of the current reports (`.harness-reports/`) to the diff `develop...HEAD`, checks that each AC id of each story of the epic appears in a test or in a report, runs `check boundaries` when the epic carries `Mode :`. One stdout line per mismatch.

**Acceptance Criteria:** AC-MERGEREVIEW-2, AC-MERGEREVIEW-3, AC-MERGEREVIEW-4, AC-MERGEREVIEW-7 (missing report, empty diff). Verdict of Step 1: testable, with the proposals above.

**Test Approach:** Go unit and integration tests in `go/internal/harness` on a throwaway git repo fixture: one case per AC, plus reverted file, missing report, empty diff, no `Mode :`.

---

### Feature: Adversarial stage

**Capability:** thin agent `reviewer` (tier `high`, `model:` in its frontmatter), method in a skill. Inputs: stories with AC, the branch diff, test results, the report as an index. Output: two verdicts, conformity and quality, each `pass` or `fail` with gaps (story, AC, evidence).

**Acceptance Criteria:** AC-MERGEREVIEW-1, AC-MERGEREVIEW-5.

**Test Approach:** structural checks (frontmatter has a `model:` of the high tier and no model id in the skill; the skill lists the allowed inputs and forbids the narrative); a dry run on a seeded epic with a known gap, by hand, reported in the story's done note. A model's judgement is not unit-testable.

---

### Feature: Verdict file and its read

**Capability:** `.harness-verdict.json` at the worktree root, untracked, next to `.harness-state.json` (D4 of `harness-delivery`). It holds the two verdicts and the sha of the reviewed head. `check verdict` reads it: exit 0 only if both pass and the sha is the current head.

**Acceptance Criteria:** AC-MERGEREVIEW-6, AC-MERGEREVIEW-7 (stale, fix after verdict).

**Test Approach:** Go tests: missing, stale, fail, invalid shape, pass; the first stdout line names the state.

---

### Feature: Delivery phase in the Boss

**Capability:** `boss-method` runs `check report`, then the reviewer, then `check verdict`; a failure goes to the Fixman loop and a fix forces a new full review.

**Acceptance Criteria:** AC-MERGEREVIEW-6.

**Test Approach:** documentation change checked by reading; the loop itself is tested in `fixman-budgets`.

---

## 7. Critical Edge Cases

See the proposals of the first section. Beyond them: an epic with `Mode :` lines but no `roadmap.yaml` makes `check boundaries` fail by Dep 1; the output keeps that failure under the boundaries line.

**Decision (autonomous):** the edge cases above go to storyman; none changes the scope.

**Rationale:** they are business situations of the delivery, not input validation.

---

## 8. Non-Functional Constraints

- Cost: stage 1 is free of model calls, the single high-tier call is the review; a fix means a second full review, bounded by the Fixman budgets.
- Security: the reviewer reads, never writes the repository; it returns its verdict and the harness writes the file.
- Determinism: same worktree, same `check report` output.

**Decision (autonomous):** the above.

**Rationale:** the fix budgets already cap repeats.

---

## 9. External Dependencies

- `boundaries-gate` (`check boundaries`, exists) and `run-report` (`.harness-reports/`, exists), both in `go/internal/harness`.
- `git` for diff and head sha; the Claude Code agent mechanism for the reviewer.
- `fixman-budgets` for the loop.

**Decision (autonomous):** no new external service.

**Rationale:** everything is in the module already.

---

## 10. Major Risks

- Narrative leak: the reviewer opens the author's files. Mitigation: method and input list; accepted, not enforced by tooling.
- False mismatches (generated files, Boss's own edits) make the gate cry wolf and drain the Fixman budget. See OQ-MERGEREVIEW-1.
- AC coverage by id citation proves a citation, not a test; the high-tier conformity verdict is the real judge. See OQ-MERGEREVIEW-2.
- The reviewer's fail may be wrong; no appeal path in the story, and none added.

**Decision (autonomous):** list kept as is.

**Rationale:** each risk has an owner entry or is accepted.

---

## 11. Boundaries

Zoom: packages of the plugin, as in the story. Existing names checked in code: package `harness` (`go/internal/harness`), `RunReport`, `ReportStore`, `ReadEpicBoundaries`, command `rb-compound harness check boundaries` in `go/cmd/rb-compound/harness.go`, agent pattern `agents/fixman.md`.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  skill `boss-method` [modified]
      │                 │
      │ CLI             │ launches
      ↓                 ↓
  package `harness`   agent `reviewer` [new]
  [modified]              │ reads
      ↑                   ↓
      │ CLI          story, diff, tests
      └── writes verdict ─┘
```

### CLI API of package `harness` in module `rb-compound` — modified

Client code: skill `boss-method`, agent `reviewer`.

```
rb-compound harness check report <epic>   [new]  exit 0 / 1; one line per mismatch
rb-compound harness check verdict <epic>  [new]  exit 0 / 1; first line: missing | stale | fail
rb-compound harness verdict write <epic>  [new]  stdin: two verdicts; the harness stamps the head sha
```

### library API of package `harness` — modified

```ts
type Verdict, Gap

interface ReviewChecker {
  /** report vs diff, AC coverage, boundaries; one string per mismatch */
  checkReport(epic: string): string[]
  /** missing, stale, fail or pass */
  checkVerdict(epic: string): string
}

interface VerdictStore {
  write(epic: string, verdicts: Verdict[]): void   // stamps the real head sha
  read(epic: string): Verdict[]
}
```

Direction: `boss-method` and `reviewer` depend on `harness`; `harness` depends on `report.go` and `boundaries_epic.go` of itself; nothing depends on `boss-method`.

### agent `reviewer` — new

Thin agent, `skills: rb-compound:<reviewer>-method`, `model:` of the high tier, tools limited to read and the CLI. Name fixed by designman (OQ-HARNESS-14).

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rb-compound:storyman update merge-review avec brainstorm`: fold the edge cases, split AC-MERGEREVIEW-7, add `verdict write` and the `check verdict` states to the boundaries, reconcile the deliverable with OQ-MERGEREVIEW-2.
- `rb-compound:designman merge-review`: name the agent and skill, fix the verdict JSON shape, the exemption list and the stdout formats.
- Check at design time that `go/bin` rebuild rules (fingerprint) stay consistent with the new command.
