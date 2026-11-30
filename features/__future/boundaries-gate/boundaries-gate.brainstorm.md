---
lastUpdate: '2026-11-29'
feature: boundaries-gate
infix: BOUNDARIESGATE
---
# Brainstorm : Porte des boundaries d'épique

Participants: bsman (autonomous)
Source: [boundaries-gate.story.md](boundaries-gate.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-BOUNDARIESGATE-1: testable (exit 0, empty stdout). Sufficient only if the diff is defined: base, committed and uncommitted changes (axis 6). Keep.
- AC-BOUNDARIESGATE-2: testable, one line per module. Business wording is thin ("sort en 1 (code 5 pour un usage invalide)" mixes two cases); the exit 5 half has no Given. Keep, split the 5 into a proposal.
- AC-BOUNDARIESGATE-3: testable. The second half ("le Boss écrit l'arrêt motif 5") is a Boss behaviour, not a gate output: it applies equally to AC-2 and AC-5. Proposal: one AC on the Boss, covering every failure.
- AC-BOUNDARIESGATE-4: business language, testable by the register. It is a Boss-prompt rule, not a gate rule, and "boundary interne" is not defined next to the epic ones: a boundary of the epic is decided by the human, an internal one by the Boss; the AC should say how the Boss tells them apart (Gap-BOUNDARIESGATE-1 gives the answer).
- AC-BOUNDARIESGATE-5: testable, strong (no default pass). Names two data; a third is missing, the path of a package-zoom boundary (Gap-BOUNDARIESGATE-2).
- AC-BOUNDARIESGATE-6: four cases in one AC, hard to fail separately. The last case ("le hook qui appelle la porte") names a hook that no Boundaries block draws (Gap-BOUNDARIESGATE-3). Proposal: one AC per case.

Business edge cases proposed to storyman:

- Given an epic whose boundaries all carry a mode but a module touched sits inside a declared module at a deeper path (nested manifest), When the gate runs, Then the longest path wins and the deepest module's mode applies.
- Given a diff that deletes a file of a `read-only` module, When the gate runs, Then the module counts as touched.
- Given a diff that only adds an untracked, uncommitted file in a `read-only` module, When the Boss runs the gate before committing, Then the module counts as touched.
- Given a diff that changes only files outside every module (features/, skills/, docs), When the gate runs, Then it passes: the epic documents are never a boundary breach.
- Given a gate that fails, When the Boss has written the motive 5 and the human fixes the epic mode, When the run resumes, Then the gate runs again from scratch: no memory of the previous failure.
- Given an epic with no boundary at all, When the gate runs, Then it fails naming the missing data, never a pass.
- Given a `read-only` boundary and a `modifiable-by-this-epic` one declaring the same module, When the gate runs, Then it fails naming the conflicting data.
- Given a story that creates a new module (a new manifest) in the diff, When the gate runs, Then the module is unknown in `roadmap.yaml` and the gate fails until the roadmap lists it.

---

## 1. Product Role

**Problème:** The only barrier against an agent editing the neighbour side of a contract is the Boss's judgement.

**Decision (autonomous):** The gate is a mechanical check on the diff: it answers pass or fail, one line per failed fact, and never judges. It is not a reviewer of design quality, not a permission system (it blocks no edit, it reports after the fact), not a boundary renderer.

**Rationale:** The epic's principle puts the data and the check in code, the decision to stop in the prompt.

---

## 2. Target Audience

**Problème:** Who reads the gate?

**Decision (autonomous):** Primary client is the Boss in ATW (it reads the exit code and the lines); secondary, merge-review and merge-gate (B9, B11); Nicolas reads the lines when a motive 5 stops the run. Epicman is the writer of the data.

**Rationale:** No end user touches the gate; its output must be readable by an agent and by a tired human in a stop message.

---

## 3. Core Problem

**Problème:** An agent under pressure edits the module next door to pass its test. The contract moves under the other side's feet and nobody notices until the merge.

**Decision (autonomous):** Treat it as a data plus diff problem: the epic declares what it may change, the diff is compared to it.

**Rationale:** The comparison needs no judgement, so it needs no agent.

---

## 4. Unique Value Proposition

**Options considered:**
- Prompt-only rule for the Boss ("do not touch read-only modules"): free, but it is the status quo and an agent under pressure ignores it.
- Pre-commit or permission hook blocking edits: stops the edit, but cannot tell the planned epic work from a breach and belongs to `permission-guard` (epic `harness-delivery`).
- Post-hoc check on the diff: cheap, deterministic, runs on demand.

**Decision (autonomous):** Post-hoc check on the diff, run by the Boss at each story end and by merge-gate.

**Rationale:** It is the lightest option that does not depend on the agent's good will.

---

## 5. Functional Scope

**Decision (autonomous):**

- In: the mode per epic boundary (`Mode :` line), the module to path mapping through `roadmap.yaml`, `rb-compound harness check boundaries`, its exit codes and failure lines, the Boss path (decide internal boundaries, run the gate, motive 5), the notation in the skills `boundaries` and `epicman-method`.
- Out: the full YAML format of epic boundaries and its diagram rendering (epic out of scope), a hook that blocks the edit, any change to `roadmap.yaml` (the gate only reads it, `boss roadmap` owns it), migration of existing epics (an `epicman update` per epic), merge-review and merge-gate themselves.

**Rationale:** The story and the epic already draw this line; the diff base is the one point left to fix (axis 6).

---

## 6. Core Features

### Feature: Mode per epic boundary

**Capability:** Each boundary block of an epic carries `Mode : read-only` or `Mode : modifiable-by-this-epic` under its title. Epicman writes it at creation, the skill `boundaries` documents it.

**Acceptance Criteria:** AC-BOUNDARIESGATE-5 (missing mode fails), AC-BOUNDARIESGATE-1 (all boundaries carry a mode)
- Proposed to storyman: Given a boundary block with a `Mode :` value outside the two, When the gate runs, Then it fails naming the boundary and the value.

**Test Approach:** Go unit tests on the parser with epic fixtures: mode present, absent, misspelled, duplicated.

---

### Feature: Module to path resolution

**Capability:** The gate reads `id` and `path` of `roadmap.yaml` (`go.yaml.in/yaml/v3`) and maps each touched file to its module, longest path first. A package-zoom boundary carries its own path (Gap-BOUNDARIESGATE-2).

**Acceptance Criteria:** AC-BOUNDARIESGATE-5, AC-BOUNDARIESGATE-6 (file outside any module, rename)
- Proposed to storyman: Given two modules whose paths nest, When a file lies under both, Then the deepest module owns it.

**Test Approach:** Go unit tests with `roadmap.yaml` fixtures; a table of files and the module expected.

---

### Feature: Gate on the diff

**Capability:** `harness check boundaries [--epic <path>] [--base <ref>]` lists the files changed from the base (renames with both paths), resolves their modules and applies the rule: `modifiable-by-this-epic` passes, `read-only` fails, undeclared fails.

**Acceptance Criteria:** AC-BOUNDARIESGATE-1, AC-BOUNDARIESGATE-2, AC-BOUNDARIESGATE-3, AC-BOUNDARIESGATE-6
- Proposed to storyman: Given a diff of committed changes plus uncommitted and untracked files, When the Boss runs the gate before committing, Then all of them count.

**Test Approach:** Integration tests on a temporary git repository, as `reintegration_test.go` does: one scenario per AC, exit codes 0, 1, 5 asserted, stdout exact.

---

### Feature: Boss path

**Capability:** The Boss decides the internal boundaries alone (register line with cost, design file updated), runs the gate, and on exit 1 writes `rb-compound harness stop --motive 5` (motive 5 is `BrokenEpicBoundary` in the code).

**Acceptance Criteria:** AC-BOUNDARIESGATE-3 (second half), AC-BOUNDARIESGATE-4
- Proposed to storyman: Given a gate failure caused by a `read-only` module, When the Boss stops, Then the stop detail carries the gate lines as written.

**Test Approach:** Prompt rule, checked by replay of a run (epic `harness-tuning`) and by reading the register; the gate part stays under Go tests.

---

## 7. Critical Edge Cases

**Problème:** The story's AC miss several domain situations (see the proposals in the AC challenge).

**Decision (autonomous):** Four weigh most. A package-zoom boundary inside a module (Gap-BOUNDARIESGATE-2, OQ-BOUNDARIESGATE-4). A repository with no `roadmap.yaml`, this one included (Gap-BOUNDARIESGATE-5). A `read-only` boundary has no block today since the skill lists only new or modified APIs (Gap-BOUNDARIESGATE-6). A conflict between two modes on the same module fails, never resolved silently.

**Rationale:** Each can make the gate pass when it should fail, or fail on every epic.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** Read-only on the repository: the gate writes nothing, not even the state file (the Boss writes the stop). Runs in under a second on a branch of a few hundred files (one `git diff --name-status`, one YAML read). No network, no secret. Output is stable: sorted by module, then by file, so a motive 5 detail is reproducible.

**Rationale:** The gate runs at each story end and must stay free.

---

## 9. External Dependencies

**Decision (autonomous):** `git` on the PATH (as `check reintegration`), `go.yaml.in/yaml/v3` (already used by `internal/frontmatter`), `roadmap.yaml` kept by `boss roadmap`, the state file and `harness stop` (atw-state-file, atw-stop-hook).

**Rationale:** Nothing new enters the module.

---

## 10. Major Risks

**Decision (autonomous):**

- Adoption: every existing epic lacks `Mode :` lines, so the gate fails on all of them until epicman updates them (Next Steps).
- Self-application: this repository has no `roadmap.yaml`, so the gate cannot pass here (Gap-BOUNDARIESGATE-5).
- False comfort: a gate that passes says the declared modules held, not that the contracts did; it is not a design review.
- Motive 5 fatigue: a too strict undeclared rule stops runs for files the epic obviously needed (OQ-BOUNDARIESGATE-4).

**Rationale:** Strict by default is the story's choice (AC-5); the cost is migration work, which is visible and bounded.

---

## 11. Boundaries

Zoom: the packages of the module `rb-compound`, as in the story. Names read from the code: `go/internal/harness` (`CheckReintegration`, `ReadRegister`, `StopMotive`), `go/cmd/rb-compound/harness.go` (dispatch of `check reintegration`), `go/internal/frontmatter`.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  ──CLI──→  package `harness`
  [modified: boundaries-gate]    [modified: boundaries-gate]
                                     │ library
                                     ↓
                                 package `frontmatter`
                                 (YAML library, unchanged)

  Reads, no arrow: `roadmap.yaml`, the epic file, git.
  Prose only, no arrow: skills `boundaries`, `epicman-method`
```

### CLI API of package `harness` — modified

Client code: skill `boss-method`, through the executable `rb-compound`; merge-gate later.

```
rb-compound harness check boundaries [--epic <path>] [--base <ref>]   [new subcommand of `check`]
    exit 0 pass, stdout empty
    exit 1 failed check, stdout: one line per failed fact
    exit 5 invalid use, stderr: one line
```

Exit 5 is the one `check reintegration` already uses; the failure line formats stay with the story.

### library API of package `harness` — modified

```ts
type BoundaryFailure, EpicBoundary, Module

interface BoundariesChecker {
  /** failed facts of the diff against the epic; empty means pass */
  check(epicPath: string, base: string): BoundaryFailure[]
}
```

Sketch only: the new function sits beside `CheckReintegration` and returns failures in the same way. The package `frontmatter` is not changed; the parser of the `Mode :` lines and the `roadmap.yaml` reader belong to `harness`.

### library API of skill `boundaries` — modified

Prose only: the notation of the `Mode :` line and of a block that is neither new nor modified (Gap-BOUNDARIESGATE-6).

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update boundaries-gate avec brainstorm`: fold the AC verdicts and edge cases above, fix the "hook" case of AC-BOUNDARIESGATE-6, fold the arbitrated entries.
- `rb-compound:designman` after the story: fix the Go names, the failure line formats, the `Path :` and `Mode :` parser, the conflict rule.
- After delivery: one `rb-compound:epicman update` per active epic to add the `Mode :` lines (the epic `harness-mechanics` first), then `boss roadmap` at the root of this repository.
