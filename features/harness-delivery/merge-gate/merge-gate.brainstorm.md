---
lastUpdate: '2026-11-29'
feature: merge-gate
infix: MERGEGATE
---
# Brainstorm : Merge gate before the auto-merge request

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-delivery/merge-gate/merge-gate.story.md`. Epic `harness-delivery`, batch B11. Code read: `go/internal/harness` (`verdict.go` `CheckVerdict`, `boundaries.go` `CheckBoundaries` and `boundaries_epic.go` `ReadEpicBoundaries`, `register.go` `ReadRegister`, `Ruling`, `Problem`, `store.go` `runGit`, `state.go` `Delivery`), `go/cmd/rb-compound/harness.go`, `skills/boss-method/SKILL.md` §Delivery, `references/stop-list.md`. Decisions read: D8, D10, D25, D26 of `features/harness-delivery/decisions-and-questions.md`.

## Acceptance Criteria challenge

- AC-MERGEGATE-1: testable, business language. "Un contrôle des boundaries passé ou non lancé" is two states folded in one; fine.
- AC-MERGEGATE-2: testable (one fixture per failing condition, then all four). Sufficient on "no short-circuit". Silent on the exit code when one condition is pending and another fails: see the first edge case below.
- AC-MERGEGATE-3: testable only if the CI reader returns the sha the CI ran on. "Autre que la tête actuelle" covers two real situations: head moved locally since the push (fixup, tidy), and head pushed but the CI of the new push not started. The first is a stale line, the second is a missing CI line.
- AC-MERGEGATE-4: not sufficient as written. "Échec de CI" mixes a red job (Fixman can fix), a CI that never started and a forge that cannot be read (nothing to fix). See the edge case on CI reasons.
- AC-MERGEGATE-5: testable (boundaries failing on a `Mode :` epic, motive 5). Sufficient.
- AC-MERGEGATE-6: testable. Deadlocks once a human has arbitrated the stop: see Gap-MERGEGATE-1.
- AC-MERGEGATE-7: groups seven cases in one AC; testable one by one, storyman may split it for the tests. "Ligne du registre au coût inconnu ou illisible" maps to `Register.Problems` and to a ruling whose cost is not one of the three known values.

Missing business edge cases, proposed to storyman:

- Given a CI still running and the reviewer verdict failed, When the gate runs, Then it exits 1 with the reviewer line and `ci: pending`: pending wins only when every other condition passes.
- Given a CI red on a job, When the gate runs, Then the line is `ci: failed <job>`; Given no CI run on the head, a forge that cannot be read, or a head not pushed, Then the line carries its own reason and the Boss stops on motive 7 without Fixman (nothing to fix, no budget burned).
- Given a head just pushed whose CI run is not registered by the forge yet, When the gate runs, Then it fails with `ci: no run for <sha>`; the Boss waits and relaunches before concluding (see OQ-MERGEGATE-3).
- Given a head sha different from the sha the CI ran on because of a tidy after the push, When the gate runs, Then `ci: stale`, and the Boss pushes again (`tidy push`) before relaunching.
- Given a verdict on the head but an epic with no `Mode :` line, When the gate runs, Then no `boundaries:` line appears and the exit code ignores it (already AC-2, to be kept as its own test).
- Given the epic has no `decisions-and-questions.md` yet, When the gate runs, Then the registry condition passes: no rulings, nothing to stop on.
- Given a story reopened after SUBMITTED and a verdict written before, When the gate runs, Then `reviewer: stale` (head moved), never a pass on the old verdict.
- Given the gate relaunched after a Fixman correction, rangement and push, When the head changed, Then every condition is read again; nothing is cached between two runs.

---

## 1. Product Role

**Problème:** the Boss asks the forge for an auto-merge on its own word that CI, review, boundaries and decisions are fine.

**Decision (autonomous):** `harness check gate` is a read-only command answering pass, fail or pending, one line per failed condition. It is not the merge, not the auto-merge request (forge-auto-merge, B12), not a new check: it assembles `check verdict`, `check boundaries`, `ReadRegister` and the CI of the head.

**Rationale:** the pieces exist; the missing part is one place that evaluates them all and one exit code the Boss cannot misread.

---

## 2. Target Audience

**Decision (autonomous):** the Boss in an ATW run with an explicit delivery (primary), Nicolas running it by hand before pushing the button (secondary). Both read the same lines: `<check>: <reason>`.

**Rationale:** the story says the command is also called by hand, so the output stays human-readable and stable.

---

## 3. Core Problem

**Problème:** without a gate, an auto-merge request goes out on a CI that ran on another commit, a verdict of a previous head, or a decision that costs a stop. Each condition is checkable; none is checked together on the tidied head.

**Decision (autonomous):** one invocation, four conditions, all evaluated, tied to the current HEAD.

**Rationale:** a proof is worth only for the commit it was obtained on (AC-3); the gate compares every proof with HEAD.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: the Boss reads `gh pr checks`, `check verdict` and the register itself in its prompt — no code, but the Boss judges, which D8/D10 forbid.
- Option B: a CI-required branch protection on the forge — strong, but it is forge configuration the repository does not own and it ignores the verdict and the register.

**Decision (autonomous):** the gate command (story's choice).

**Rationale:** the only option that covers the reviewer verdict and the decision register, which no forge knows about.

---

## 5. Functional Scope

**Decision (autonomous):** in: read CI of the head, read verdict, run boundaries when the epic carries `Mode :`, read register, one line per failure, exit 0/1/2/5, README section, Boss delivery phase, motive 3 wording in the stop list. Out: merging, requesting the auto-merge, pushing, writing any file, waiting or polling inside the command (the Boss waits on exit 2), Fixman loop logic (prompt side), a GitLab reader (OQ-MERGEGATE-1).

**Rationale:** the gate answers instantly and never blocks; waiting belongs to the caller.

---

## 6. Core Features

### Feature: Evaluate the four conditions

**Capability:** reads CI, verdict, boundaries, register on the current head and prints one line per failed condition, `<check>: <reason>`, `check` in `ci | reviewer | boundaries | registry`.

**Acceptance Criteria:** AC-MERGEGATE-1, AC-MERGEGATE-2, AC-MERGEGATE-7 (from the story)
- Proposed to storyman: Given CI running and the reviewer failed, When the gate runs, Then exit 1 with both lines (fail beats pending).
- Proposed to storyman: Given no `decisions-and-questions.md`, When the gate runs, Then `registry` passes.

**Test Approach:** unit tests on the evaluation with one fake per condition (table: each failing alone, all failing, none failing); the verdict, boundaries and register conditions run on fixture repositories like the existing `check verdict` and `check boundaries` tests.

---

### Feature: Read the CI of the head, offline in tests

**Capability:** a CI reader answers success, failure, pending, none or unreadable, with the sha the CI ran on; the gate compares that sha with HEAD.

**Acceptance Criteria:** AC-MERGEGATE-3, AC-MERGEGATE-7 (from the story)
- Proposed to storyman: Given a head moved since the push, When the gate runs, Then `ci: stale`.
- Proposed to storyman: Given a forge that cannot be read (no `gh`, not logged in, no pull request for the branch), When the gate runs, Then `ci: unreadable: <reason>`, exit 1, never a pass.

**Test Approach:** the reader is a port (interface) of package `harness`; unit tests inject a fake returning canned readings (success, failure, pending, none, stale, unreadable). One CLI-level test runs the real GitHub adapter against a fake `gh`: the test binary re-executes itself as `gh` (helper-process pattern, as `os/exec` tests do) with canned JSON from `testdata`, which also works on Windows where a shell script on PATH does not. No test reaches the network; the adapter's real call is verified by hand on the first delivery.

---

### Feature: Stop on the right motive

**Capability:** the Boss prompt maps each line to its reaction: `ci: failed` and `reviewer` open Fixman with a `Mode :` line (motive 7 without); `boundaries` stops on motive 5; `registry` `touches-outside` stops on motive 3; exit 2 waits and relaunches.

**Acceptance Criteria:** AC-MERGEGATE-4, AC-MERGEGATE-5, AC-MERGEGATE-6 (from the story)
- Proposed to storyman: Given `ci: no run`, `ci: stale` or `ci: unreadable`, When the Boss reads it, Then no Fixman round is opened (stale: `tidy push` then relaunch; the others: stop on motive 7).

**Test Approach:** prompt behaviour, verified by reading the delivery phase of `skills/boss-method/SKILL.md` and by the existing prompt checks; the lines it keys on are fixed by the gate's tests.

---

## 7. Critical Edge Cases

See the list of the Acceptance Criteria challenge. The heavy ones: a pending CI next to a failed condition, a CI that has not started yet right after the push, a `user` ruling `touches-outside` that deadlocks the gate (Gap-MERGEGATE-1), a project with no forge CI at all (OQ-MERGEGATE-2).

**Decision (autonomous):** pending is the lowest priority exit: any failed line gives exit 1; only an all-green rest with a running CI gives exit 2.

**Rationale:** the Boss must not wait on a CI when a reviewer correction will change the head anyway.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Security: no token handled by the harness; the GitHub adapter relies on the user's `gh` login, never reads or prints a credential.
- Cost: one forge call per run, a few `git` and file reads.
- Performance: answers in a few seconds, no wait loop inside.
- Windows: no shell script, no path assumption; the CI test shim is a Go helper process.
- Purity: writes nothing, pushes nothing, merges nothing (AC-7); a test checks the tree and the refs are unchanged after a run.

**Rationale:** a gate that can change the state it judges proves nothing.

---

## 9. External Dependencies

**Decision (autonomous):** the `gh` CLI for GitHub (CI of the pull request of the branch, with the sha it ran on), absent from the repository's own tests. Every other input is already in the repository: `.harness-verdict.json`, the epic, the register, git. A CI counts green when every check run of the head is success, skipped or neutral; a cancelled or timed out run is red.

**Options considered:**
- Option A: `gh` CLI — already authenticated on Nicolas' machines, no token code.
- Option B: GitHub REST API with a token — more code, a secret to carry.

**Rationale:** the lightest sound choice; the port keeps B or a GitLab adapter possible later.

---

## 10. Major Risks

- A green CI that is not the required CI of the forge (a non-required job red, auto-merge then waits anyway): acceptable, the forge stays the last judge.
- The forge reports no run for a few seconds after a push: the gate fails and the Boss must wait, not open Fixman (edge cases; OQ-MERGEGATE-3).
- A project without CI cannot pass the gate (this repository has no CI and no forge): the gate is called only in a delivery to a forge (OQ-MERGEGATE-2).
- Drift between the gate and `check report`/`check boundaries`: the gate calls the library functions, never a copy of their rules.

**Decision (autonomous):** accept these four, mitigated as written.

**Rationale:** none is a reason to widen the gate beyond reading.

---

## 11. Boundaries

Zoom: one package. Existing names grepped in `go/internal/harness`: `CheckVerdict`, `CheckBoundaries`, `ReadEpicBoundaries`, `ReadRegister`, `Ruling`, `Register`, `runGit`. New: the gate, the CI reader.

```
 skills/boss-method (prompt)       cmd/rb-compound/harness.go
        |                                  |
        | CLI                              | library
        v                                  v
   harness check gate  [modified] --> package harness [modified]
                                         |        |        |
                              library    |        |        | process
                       CheckVerdict,     |        |        v
                       CheckBoundaries,  |        |     gh (GitHub)
                       ReadRegister      v        v
                                   existing   CIReader [new]
```

### CLI API of package `harness` — modified

Client code: `skills/boss-method` (delivery phase), Nicolas by hand.

```
rb-compound harness check gate [--epic <path>]
    exit 0 pass, 1 fail, 2 pending (CI running), 5 invalid use
    stdout on fail or pending: one line per failed check, `<check>: <reason>`
    check in: ci | reviewer | boundaries | registry
```

### library API of package `harness` — modified

Client code: `go/cmd/rb-compound/harness.go`, the tests.

```ts
type GateResult, GateLine, CIReading

interface CIReader {
  /** CI of the pull request of the branch, with the sha it ran on; no write */
  read(branch): CIReading
}

// new
CheckGate(dir, epic, reader: CIReader): GateResult

// existing, called by the gate, unchanged
CheckVerdict, CheckBoundaries, ReadEpicBoundaries, ReadRegister
```

Dependencies go one way: `cmd` and the prompt depend on `harness`; `harness` depends on `gh` only through `CIReader`; nothing in `harness` depends on `skills/boss-method`.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rb-compound:storyman update merge-gate avec brainstorm`: split AC-7, add the pending-versus-fail precedence, the CI reasons (AC-4), the `user` ruling (after Gap-MERGEGATE-1), the absent register file.
- `rb-compound:designman merge-gate`: fix the line grammar of each `ci:` reason, the `CIReader` shape, the `GateResult` encoding of exit codes, the fake `gh` helper.
- Docs to carry: `go/internal/harness/README.md` (`check gate`), `skills/boss-method/SKILL.md` §Delivery, `references/stop-list.md` motive 3.
- Code waits for the lock held by permission-guard; no code is touched by this brainstorm.
