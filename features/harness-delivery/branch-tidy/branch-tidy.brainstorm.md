---
lastUpdate: '2026-11-29'
feature: branch-tidy
infix: BRANCHTIDY
---
# Brainstorm : Ranger la branche de feature avant la fusion

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-delivery/branch-tidy/branch-tidy.story.md`. Epic `harness-delivery`, batch B10. Code read: `go/internal/harness` (`state.go` `Delivery{Branch, Merge, Tidy}`, `boundaries.go` `mergeBase`, `store.go` `runGit`, `verdict.go`), `go/cmd/rb-compound/harness.go`, `skills/boss-method/SKILL.md` (§Commits, "NEVER push", pmf). The harness is Go: the story's `check.mjs` / `tidy.mjs` sketch is stale (D3 of `harness-delivery`, D3 of `harness-mechanics`).

## Acceptance Criteria challenge

- AC-BRANCHTIDY-1: testable by reading the history (`fixup! <subject>` commit, rejection reason in the body). Business language, sufficient. Who finds the target is not said: the Boss, by the story's `feat(<story>)` commit.
- AC-BRANCHTIDY-2: not sufficient as written. "Un commit propre par story" is not what an autosquash produces: a story leaves several commits (`docs`, `feat`, submit closing commit), and the epic flow wants 4 to 5 readable commits per feature, not one per story. See Gap-BRANCHTIDY-1.
- AC-BRANCHTIDY-3: testable and mechanical (tree sha equality). Sufficient.
- AC-BRANCHTIDY-4: testable. "Revient à l'état d'avant" needs the pre-tidy sha to be kept by the command, not by the Boss.
- AC-BRANCHTIDY-5: testable with a refused push on develop, main, another branch. "Livraison explicite" is read from `delivery.branch` of the state file, which is a Go-side fact: say it in the AC.
- AC-BRANCHTIDY-6: not testable by the harness alone (CI is a forge). Testable as an order rule in `boss-method`: tidy and push come before the review step and before any CI trigger. See Axis 6.
- AC-BRANCHTIDY-7: groups four cases in one AC; testable one by one, to be split by storyman if the design wants one test per case.

Missing business edge cases, proposed to storyman:

- Given a fixup whose target commit is before the merge-base (already in develop), When the Boss tidies, Then the tidy fails and the branch is intact: autosquash cannot absorb it, a `fixup!` would stay in the history.
- Given a branch holding a merge commit from develop, When the Boss tidies, Then the rebase flattens it; the tree check decides, a differing tree rolls the branch back.
- Given a branch already tidied and pushed, When the Boss tidies again, Then nothing is rewritten and the head sha is unchanged, so a verdict of `merge-review` stays valid.
- Given a tidy that changes the head sha, When a merge-review verdict exists, Then the verdict reads `stale` and the review restarts (the tree is identical, but `check verdict` compares shas).
- Given a worktree with uncommitted changes, When the Boss tidies, Then the tidy refuses and touches nothing.
- Given no state file, or `delivery.branch` empty (no explicit delivery), When the Boss pushes, Then the push is refused.

---

## 1. Product Role

**Problème:** a rebase that loses code is invisible, and nobody tidies the branch before it enters develop.

**Decision (autonomous):** two harness commands and one check: `tidy run` (autosquash the fixups, prove the tree, roll back on failure), `tidy push` (force-with-lease, feature branch only), `check tree` (compare two shas). It is not a merge gate (B11), not a history editor beyond autosquash, not a CI.

**Rationale:** the judgement (which commit a fix belongs to) stays with the Boss; the proof and the guard are mechanical.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas through the Boss in ATW; in PMF the feature does nothing (`delivery.tidy` false).

**Rationale:** the story and Gap-HARNESS-1 make the Boss the only client.

---

## 3. Core Problem

**Problème:** the history of an epic branch carries the correction trail of CI and review; developing it as is would pollute develop, and rewriting it by hand is unsafe.

**Decision (autonomous):** the trail stays during the work (fixup commits), disappears at delivery (autosquash), and a tree comparison proves nothing else moved.

**Rationale:** readable history in develop, no code lost, no human reading a rebase.

---

## 4. Unique Value Proposition

**Options considérées:**
- Option A: `git merge --squash` at merge time — one commit per epic, loses the 4 to 5 readable commits Nicolas wants.
- Option B: fixup during the work, autosquash before the merge, tree proof — keeps the commits, drops the trail.

**Decision (autonomous):** Option B, as the story says.

**Rationale:** it keeps Nicolas's flow and the proof is a single sha comparison.

---

## 5. Functional Scope

In: fixup rule in `boss-method` and `commit`; `tidy run`; `check tree`; `tidy push`; rollback; refusal rules (PMF, non-feature branch, lease).

Out: squash by story, reword of commit messages, rebase onto a newer base, push of develop or main (PMF pushes by Boss's own rule, not by this command), the review and the merge gate.

**Decision (autonomous):** the scope above.

**Rationale:** autosquash only is the lightest rewrite whose result a tree check can prove.

---

## 6. Core Features

### Feature: Fixup commits during the work

**Capability:** a correction after a CI or review rejection is committed `git commit --fixup <sha of the story's feat commit>`, the rejection reason in the body. Rule written in `skills/boss-method/SKILL.md` §Commits and in `skills/commit/SKILL.md` (the `fixup!` subject is exempt from `type(scope): description`). The fixman loop's own corrections stay folded in the story commit, unchanged.

**Acceptance Criteria:** AC-BRANCHTIDY-1 (testable, sufficient).
- Proposed to storyman: Given a fixup whose target is before the merge-base, When the Boss tidies, Then the tidy fails, branch intact.

**Test Approach:** documentation change checked by reading; the history shape is exercised by the Go tests of `tidy run`.

---

### Feature: Tidy

**Capability:** `harness tidy run` refuses on a dirty worktree, on `delivery.tidy` false and when no state exists; computes the base (`mergeBase`, develop else main); with no `fixup!` in `base..HEAD` it exits 0 and rewrites nothing; otherwise runs `git rebase -i --autosquash <base>` with `GIT_SEQUENCE_EDITOR=true` (no shell, no editor), then checks the tree with the same function as `check tree`, then checks that no `fixup!` subject remains. A conflict, a differing tree or a leftover fixup rolls the branch back to the sha before (`rebase --abort`, or `reset --hard <before>`) and exits 1. It prints the sha before on success.

**Acceptance Criteria:** AC-BRANCHTIDY-2, AC-BRANCHTIDY-4, AC-BRANCHTIDY-7 (no fixup, conflict, PMF). Verdict of Step 1: AC-2 insufficient, see Gap-BRANCHTIDY-1.
- Proposed to storyman: Given a branch already tidied, When the Boss tidies again, Then nothing is rewritten and the head is unchanged.
- Proposed to storyman: Given uncommitted changes, When the Boss tidies, Then it refuses and touches nothing.

**Test Approach:** Go tests in `go/internal/harness` on throwaway git repos: fixups absorbed, no fixup, conflict, tree differs (an injected change), leftover fixup, dirty worktree, PMF.

---

### Feature: Tree check

**Capability:** `harness check tree --before <sha> --after <sha>` compares `rev-parse <sha>^{tree}`; on difference, one path per line (`git diff --name-only --no-renames`). Read-only; exits 0 pass, 1 fail, 5 invalid use (same codes as the other checks).

**Acceptance Criteria:** AC-BRANCHTIDY-3, AC-BRANCHTIDY-4 (files named).

**Test Approach:** Go tests: identical trees with different commits (pass), one file differing, a file added, a file deleted.

---

### Feature: Push of the feature branch

**Capability:** `harness tidy push` reads the state file; it pushes only when `delivery.branch` is set, equals the current branch, and is neither `develop` nor `main`. It runs `git push --force-with-lease=<branch>:<sha of origin/<branch>>`, taking the expected sha from the remote-tracking ref without fetching first. A first push (no remote ref) is a plain push. A refused lease exits 1 and overwrites nothing.

**Acceptance Criteria:** AC-BRANCHTIDY-5, AC-BRANCHTIDY-6, AC-BRANCHTIDY-7 (lease, PMF).
- Proposed to storyman: Given no state file or `delivery.branch` empty, When the Boss pushes, Then the push is refused.

**Test Approach:** Go tests with a bare repository as remote: pushed, remote moved (lease refused, remote intact), refused on develop, main, another branch, empty `delivery.branch`.

---

### Feature: Order in the delivery

**Capability:** `boss-method` runs, in the delivery: `tidy run`, then `tidy push`, then the merge-review step (`check report`, reviewman, `check verdict`). A correction after a rejection is a fixup, then back to `tidy run`: a new head, so a full review (rule of `merge-review`). CI and review therefore see the tidied head.

**Acceptance Criteria:** AC-BRANCHTIDY-6.
- Proposed to storyman: Given a tidy that changes the head, When a verdict exists, Then it is stale and the review restarts.

**Test Approach:** documentation checked by reading; the stale rule is already tested in `verdict_test.go`.

---

## 7. Critical Edge Cases

Listed in the AC challenge above: orphan fixup, merge commit from develop, second tidy, stale verdict after tidy, dirty worktree, push without explicit delivery.

**Decision (autonomous):** these go to storyman; none changes the scope.

**Rationale:** they are situations of the delivery, not input validation.

---

## 8. Non-Functional Constraints

- Git through `exec` without a shell, as `runGit` (the story's `execFile`).
- Go standard library and the `git` executable only; any change under `go/` ships with `go/bin` rebuilt and `fingerprint.txt` rewritten (`go run ./cmd/build build`).
- The only rewrite is of the feature branch; the rollback is guarded by a clean worktree.

**Decision (autonomous):** the above.

**Rationale:** same constraints as the rest of `internal/harness`.

---

## 9. External Dependencies

`git` (rebase `--autosquash`, `--force-with-lease`), the remote of the feature branch. The permission-guard story (same batch) refuses direct pushes to develop and main by hook; `tidy push` pushes from inside the harness, so the hook sees one `rb-compound harness tidy push` call. Its entry goes in the `allowed-tools` of `boss-method`.

**Decision (autonomous):** no new dependency; no ordering constraint with permission-guard.

**Rationale:** both guards say the same thing from two sides.

---

## 10. Major Risks

- A rewrite that loses code: the tree check and the rollback cover it; a bug in the check itself is the residual risk, hence the Go tests with an injected change.
- A lease that protects nothing because a fetch ran before: the command never fetches.
- Boss's own `git push` outside the command: out of the harness's reach, handled by the permission-guard hook.
- A rebase of a branch with a merge commit: caught by the tree check.

**Decision (autonomous):** list kept as is.

**Rationale:** each risk has a test or a neighbour story.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method` [modified: branch-tidy]
      │ CLI
      ↓
  package `harness` (Go) [modified: branch-tidy]

  Prose only, no arrow: `commit` (convention of the fixup subject)
```

### CLI API of package `harness` in module `rb-compound` — modified

Client code: skill `boss-method`. New: `check tree`, `tidy run`, `tidy push`. Names are the epic's; the base and the state file are read by the command.

```
rb-compound harness check tree --before <sha> --after <sha>
    exit 0 pass; 1 fail, stdout one path per differing file; 5 invalid use
rb-compound harness tidy run
    exit 0 tidied or nothing to do, stdout the sha before;
         1 refused or rolled back (conflict, tree differs, fixup left, dirty worktree, delivery.tidy false), stdout the reason, the differing paths included;
         5 invalid use, no state file
rb-compound harness tidy push
    exit 0 pushed; 1 refused (not delivery.branch, develop or main, no explicit delivery, lease rejected), stdout the reason; 5 invalid use
```

Existing, reused: `mergeBase(top, ref)` of `boundaries.go`, `runGit` of `store.go`, `State.Delivery` of `state.go`.

### Documentation boundary

`skills/boss-method/SKILL.md` (§Commits, the "NEVER push" rule becomes: push only through `tidy push`, or in PMF) and `skills/commit/SKILL.md` (the `fixup!` exemption). Dependency direction: skills depend on the harness, never the reverse.

**Decision (autonomous):** the blocks above.

**Rationale:** one CLI, one client, no cycle.

---

## Open Questions & Gaps

## Next Steps

- `rb-compound:storyman update branch-tidy avec brainstorm`: fold Gap-BRANCHTIDY-1 and Gap-BRANCHTIDY-2, the edge cases above, the Go commands in place of `check.mjs` / `tidy.mjs`, the split of AC-BRANCHTIDY-7.
- `rb-compound:designman` after the story: the signatures of `TidyRun`, `TidyPush`, `CheckTree` in `go/internal/harness`, the exit codes, the `boss-method` order.
- Documentation plan: `skills/boss-method/SKILL.md`, `skills/commit/SKILL.md`, `go/internal/harness/README.md` and `harness.archi.md`.
