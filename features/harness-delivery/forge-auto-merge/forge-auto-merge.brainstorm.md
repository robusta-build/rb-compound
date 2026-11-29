---
lastUpdate: '2026-11-29'
feature: forge-auto-merge
infix: FORGEAUTOMERGE
---
# Brainstorm : Forge auto-merge, the Boss opens the pull request and requests the auto-merge

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-delivery/forge-auto-merge/forge-auto-merge.story.md`. Epic `harness-delivery`, batch B12. Read: `go/internal/harness` (`tidy.go` `TidyPush`, `state.go` `Delivery`, `gitRun`), `merge-gate.design.md` (`CIReader`, `GitHubCI`, `check gate` exit codes, §Delivery of `boss-method`), `permission-guard.design.md` (journal), D20, D29, D31, D35. `merge-gate` and `permission-guard` are designed or being coded: `CIReader`, `GitHubCI` and the journal do not exist in the tree yet. `gh` 2.89 is installed on this machine, `glab` is not.

---

## Acceptance Criteria challenge

- AC-FORGEAUTOMERGE-1 (open the PR, reuse an open one): testable, business language. Insufficient on two points: the base of a reused PR is not checked, and a closed PR for the branch is not mentioned (see edge cases 1 and 2).
- AC-FORGEAUTOMERGE-2 (request after the gate, stop, re-request after a correction): testable, but it rests on a false premise on GitHub and on a mechanism that cannot work on GitLab. The gate waits for a green CI, so at request time the PR is usually already mergeable, and GitHub refuses to arm an auto-merge on a PR that is in clean status (`Pull request is in clean status`); AC-7 treats this as an edge case when it is the common case (Gap-FORGEAUTOMERGE-3). On GitLab, a push option needs a push, and after `tidy push` there is nothing left to push (Gap-FORGEAUTOMERGE-1). "Re-request after a correction" holds for GitLab, which cancels; on GitHub the auto-merge stays armed across a push (Gap-FORGEAUTOMERGE-4).
- AC-FORGEAUTOMERGE-3 (missing settings listed, nothing modified, stop on motive 3): testable, sufficient on its list except one setting: the rules apply to administrators (Gap-FORGEAUTOMERGE-2). The detail line grammar is for designman.
- AC-FORGEAUTOMERGE-4 (the forge merges, direct push refused): business language, but only verifiable live on a real forge. Test approach below: offline for the check, a live replay for the rest.
- AC-FORGEAUTOMERGE-5 (GitLab reader answers like the GitHub one): testable offline with the helper-process pattern of merge-gate. Sufficient.
- AC-FORGEAUTOMERGE-6 (classifier measured with and without `allow`): testable only in a live unattended session. It is a report, not an automated check. Precedent: D41 of `harness-mechanics`, submit on code, measure left to a replay.
- AC-FORGEAUTOMERGE-7 (edge cases): mixes four situations, each its own Given/When/Then at design time. "Already mergeable, direct merge refused, motivated stop" is the sunny day of GitHub (Gap-FORGEAUTOMERGE-3). The classifier refusal needs the journal of `permission-guard` and a stop motive: motive 2 or 3 (permission, forge side effect) is for designman.

Business edge cases proposed to storyman:

1. Given an open pull request for the delivery branch whose base is not develop, When the Boss opens the pull request, Then it is not reused: refusal with the base found, no request.
2. Given a pull request for the branch that is closed or already merged, When the Boss opens the pull request, Then a new one is opened, never the closed one reused.
3. Given an auto-merge armed on GitHub and a fix pushed afterwards, When the new head turns the CI green, Then the forge must not merge a head the reviewer never reviewed: the Boss cancels the auto-merge before the push and re-requests it after the gate on the new head.
4. Given an armed auto-merge, When develop moves and the PR conflicts, Then the forge never merges and nothing tells the Boss: the request report names the mergeable state read at request time.
5. Given a required check that never runs on the PR (path filter), When the gate waits, Then the CI stays pending: stop on motive 7 with `ci: pending`, never a merge.
6. Given Nicolas's own `gh` login is the Boss's login, When the repository lets administrators bypass the rules, Then the agent could merge or push directly: the check lists the missing setting (Gap-FORGEAUTOMERGE-2).

---

## 1. Product Role

Problem: the last mile of delivery. After the gate, something must put the epic in develop without Nicolas, and without the agent being the one who merges.

Decision (autonomous): the feature is the Boss's three forge calls (open the PR, request the auto-merge, cancel it) plus a read-only check of the forge settings. It is not a merge tool, not a settings writer, not a release.

Rationale: the forge is the one barrier independent of the agent; the story's role is to arm it, never to replace it.

---

## 2. Target Audience

Problem: who uses it.

Decision (autonomous): the Boss in an ATW run (calls), Nicolas by hand (setup, `check forge`). Single developer, GitHub first, GitLab at work.

Rationale: Gap-HARNESS-3 of the epic.

---

## 3. Core Problem

Problem: without it, an ATW epic stops at `tidy push` and Nicolas opens, watches and merges by hand; with a naive merge by the Boss, the only barrier is the agent's word.

Decision (autonomous): open the PR early (D31), request the auto-merge, stop, and let the forge's rules (required checks, protected branch) do the merge. The agent never merges.

Rationale: story and D35; the problem is solved by delegating the act, not by checking harder.

---

## 4. Unique Value Proposition

Problem: why not `gh pr merge` at the end of the run.

Options considered:
- Boss merges after the gate: simple, but no barrier survives a wrong agent.
- Boss requests the auto-merge: the forge decides, the settings are verified first.

Decision (autonomous): the second.

Rationale: the whole epic exists for it.

---

## 5. Functional Scope

In:
- `check forge`: read the settings, list the missing ones, write nothing.
- `forge open-pr`: open the PR of `delivery.branch`, reuse an open one.
- `forge auto-merge`: request it, never merge; cancel it (Gap-FORGEAUTOMERGE-4).
- The GitLab `CIReader` of merge-gate.
- The Boss prompt of the delivery phase.
- The measurement report of the classifier.

Out: setting the forge settings (Nicolas does it by hand), pushing (only `tidy push` pushes), merging, release to main, merge queue, approvals by a reviewer on the forge.

Decision (autonomous): this scope.

Rationale: the story; the settings stay Nicolas's, D35.

---

## 6. Core Features

### Feature: check forge

Capability: reads repository auto-merge, protection of the integration branch, required checks, "Pipelines must succeed" on GitLab, GitLab version at least 17.7; lists each missing setting; exit 1; writes nothing. A read that fails (no right to read the protection, `gh` or `glab` absent) is a missing setting `unreadable`, never a pass.

Acceptance Criteria: AC-FORGEAUTOMERGE-3, AC-FORGEAUTOMERGE-7 (GitLab before 17.7)
- Proposed to storyman: Given the Boss's login cannot read the protection of develop, When the check runs, Then it lists `unreadable`, never passes.

Test Approach: offline, helper-process pattern of merge-gate (`Gh` / `Glab` is the test binary, canned JSON in `testdata/`); one case per missing setting, one per read error. The shape of the real output is checked by hand once.

---

### Feature: open the pull request

Capability: opens the PR of `delivery.branch` against the integration branch, or reports the open one.

Acceptance Criteria: AC-FORGEAUTOMERGE-1
- Proposed to storyman: edge cases 1 and 2.

Test Approach: offline, a fake `gh` with canned cases: none open, one open, one open on another base, one closed. The command never runs without a state file carrying `delivery.branch`.

---

### Feature: request and cancel the auto-merge

Capability: arms the auto-merge of the PR, stops; cancels it before a new push; reports the mergeable state it read.

Acceptance Criteria: AC-FORGEAUTOMERGE-2, AC-FORGEAUTOMERGE-4, AC-FORGEAUTOMERGE-7
- Proposed to storyman: edge cases 3 and 4.

Test Approach: offline for the commands and their refusals (clean status, closed PR, conflict). The merge itself and the refused direct push are a live replay on a real repository, left out of the unit tests like AC-6.

---

### Feature: GitLab reader of the CI

Capability: the second `CIReader` (`GitLabCI`), same reading as `GitHubCI`.

Acceptance Criteria: AC-FORGEAUTOMERGE-5

Test Approach: offline, fixtures; any read error is an unreadable forge.

---

### Feature: Boss delivery phase and classifier measurement

Capability: prompt order open PR, gate, request, stop, cancel then re-request on each correction; a refused request is journaled and stops with a motive. The measurement report says per case (with and without `allow`) whether the classifier passes.

Acceptance Criteria: AC-FORGEAUTOMERGE-6, AC-FORGEAUTOMERGE-7

Test Approach: the prompt is reviewed, not tested. The measurement is a live unattended session; the code ships with a report whose measured part stays to run (D41 precedent).

---

## 7. Critical Edge Cases

Listed in the Acceptance Criteria challenge (edge cases 1 to 6).

Decision (autonomous): the six are proposed to storyman; the clean-status case, the GitLab push and the armed-across-a-push case are Gaps below because they change the story's mechanism.

Rationale: a case of the domain goes to the story; a case that contradicts a stated mechanism needs the human.

---

## 8. Non-Functional Constraints

- Security: no shell (`exec.Command`), `gh` and `glab` use their own login, no token read or printed (as merge-gate); a command that writes on the forge runs only with a `delivery.branch` in the state file and never on develop, main or master.
- Cost: none, one forge call per command.
- Tests offline: no real `gh` or `glab` call, as the epic says.
- Any change under `go/` ships with `go/bin` rebuilt, `fingerprint.txt` rewritten.

Decision (autonomous): these four.

Rationale: reuse of the constraints of merge-gate and branch-tidy.

---

## 9. External Dependencies

- `gh` (GitHub), `glab` for GitLab 17.7 or later: executables on the PATH, absent is `unreadable` or a refusal, never a crash.
- Claude Code auto mode classifier (AC-6) and the journal of `permission-guard`.
- Forge settings set by Nicolas by hand.

Decision (autonomous): GitLab through `glab api`, not through `gh`, not through raw HTTP and a token.

Rationale: the same "own login, no token" rule as `gh`; a raw HTTP client brings token handling.

---

## 10. Major Risks

- A request that passes in the story but is refused in practice (clean status, push option with nothing to push): Gap-FORGEAUTOMERGE-1 and 3. Highest risk of the story.
- A forge barrier that the agent's own admin login bypasses: Gap-FORGEAUTOMERGE-2.
- An armed auto-merge merging a head never reviewed: Gap-FORGEAUTOMERGE-4.
- GitLab code without a GitLab to test on: shipped and tested offline only; Nicolas verifies at work (Gap-HARNESS-3). Acceptable, and stated in the report.
- The classifier measure is live and may show the request blocked: then the `allow` rule goes in the template of `permission-guard`.

Decision (autonomous): carry the four Gaps to the boss; ship GitLab offline-tested.

Rationale: none of them can be settled from the code.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop, nothing into an app.

  skill `boss-method` [modified: §Delivery]
      │ CLI
      ↓
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: new forge.go, new ci_gitlab.go]
      │
      ├──→ State (Delivery), TidyPush's git helpers (same package, unchanged)
      ├──→ gh (process: `pr list|create|view|merge`, `api`)
      └──→ glab (process: `mr`, `api`)
```

### CLI API of package `cmd/rb-compound` (`rb-compound harness`) — modified

Client code: skill `boss-method`, Nicolas by hand. Names are sketches.

```
rb-compound harness check forge [github|gitlab]
    exit 0 all settings in place, 1 otherwise, 5 invalid use
    stdout: one line per missing setting; reads the forge, writes nothing

rb-compound harness forge open-pr
    exit 0 opened or reused, 1 refused, 5 invalid use
    stdout: one line, the PR (number, url, opened or reused)

rb-compound harness forge auto-merge [--cancel]
    exit 0 requested (or cancelled), 1 refused, 5 invalid use
    stdout: one line, the outcome and the mergeable state; never merges
```

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`. New names only, sketch.

```go
type ForgeKind, ForgeSetting, PullRequest

interface ForgeReader {
  // one entry per missing setting; an error is a setting `unreadable`
  Settings(dir string) ([]ForgeSetting, error)
}

interface ForgeWriter {
  OpenPR(dir, branch string) (PullRequest, error)
  RequestAutoMerge(dir, branch string) error
  CancelAutoMerge(dir, branch string) error
}

// the second CIReader of merge-gate
GitLabCI.Read(dir, branch string) (CIReading, error)
```

Two adapters per interface, GitHub (`gh`) and GitLab (`glab`); the choice by the forge kind of the remote. Dependencies go one way: `cmd/rb-compound` to `internal/harness` to the processes; `forge` never calls `tidy push`, the Boss chains them.

### library API of skill `boss-method` — modified

Phase of delivery: after `tidy push`, `forge open-pr`; then the gate; then `check forge` and `forge auto-merge` (timing: Gap-FORGEAUTOMERGE-3); before each correction push, `forge auto-merge --cancel`; stop after the request. Reads `Delivery` of the state file; no new type.

Decision (autonomous): these blocks.

Rationale: three commands on one `forge` family keep the CLI close to the story's names; interfaces at the Go level so GitHub and GitLab and the tests share one path.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update forge-auto-merge avec brainstorm`: fold the six edge cases and the resolved Gaps into the Acceptance Criteria; AC-2 and AC-7 are the ones that change.
- `rb-compound:designman` after that: forge detection, line grammar of `check forge`, stop motive of a classifier refusal (2 or 3), the `Glab` helper-process fixtures.
- Measure AC-6 in a live unattended session after the code lands; its report goes to `features/harness-delivery/forge-auto-merge/` and feeds `hooks/permissions.template.json`.
