---
lastUpdate: '2026-11-29'
feature: modes-presets
infix: MODESPRESETS
---
# Brainstorm : ATW et PMF deviennent deux préréglages du fichier d'état

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-tuning/modes-presets/modes-presets.story.md`. Already settled, not reopened: OQ-HARNESS-4 (PMF implies ATW, `presets: ["atw","pmf"]`), OQ-HARNESS-5 (no protected-branch refusal in PMF), D1 to D5 of `decisions-and-questions.md`.

State of the code read for this brainstorm:

- `newState(preset, batch)` in `go/internal/harness/state.go` already writes the values of the story (pmf: `workBranch` current, `pullRequest` false, `review` light, plus `delivery.tidy` false).
- `store.Launch` in `store.go`: `--reset` rewrites, an absent file writes fresh, another batch replaces, the same batch resumes. A resume keeps `presets` and `settings` as found: it ignores `--preset`.
- No code outside `state.go` reads `settings.workBranch`, `settings.pullRequest`, `settings.review` or `delivery.tidy`. The only readers are the hooks, which read `presets` (push guard) and `finished`, and `Enforced()`, which reads `stopRight`. The Boss reads the file through `harness read` (`skills/boss-method/SKILL.md`, §Read).
- No code sets or reads a git tag.
- `skills/boss-method/SKILL.md` §pmf says pmf is on from a user message `pmf on` and that "nothing else sets it: no file".

---

## Acceptance Criteria challenge

- AC-MODESPRESETS-1: testable (read two state files). Sufficient for a fresh `write`. Gap: it lists the autonomy and delivery settings but the story's Valeurs omit `delivery.tidy`, which PMF sets to false.
- AC-MODESPRESETS-2: not testable as written. "Le Boss, un sous-agent et un hook se comportent d'après ce fichier" has no observable for the Boss and the sub-agents (prose), and the hooks read `presets`, not the settings (OQ-MODESPRESETS-5). Proposed split: one check per observable (no pull request opened, no tidy, review light, push guard open), each tied to the setting that drives it.
- AC-MODESPRESETS-3: testable, business language. Silent on the reverse switch (PMF back to ATW) and on what "seul le fichier change" covers for `delivery.branch` and the tag (OQ-MODESPRESETS-2, OQ-MODESPRESETS-4).
- AC-MODESPRESETS-4: testable. "Commit de départ" is ambiguous when PMF starts on a run already in progress under ATW (OQ-MODESPRESETS-4). "La commande de retour arrière tient en une ligne": who prints it is not said.
- AC-MODESPRESETS-6: testable for the tests-green and register parts; "arrêts sur l'irréversible et la sécurité tiennent" is only checkable through the stop list (`references/stop-list.md`) replayed under both presets. Sufficient, no change.
- AC-MODESPRESETS-7: testable, one Given/When/Then per case. Missing: the resume of a PMF run whose tag already exists (see below).

AC numbering skips 5 (left with OQ-HARNESS-5, D2): no gap to fill.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a PMF run interrupted after the tag was set, When Nicolas relaunches `boss pmf` on the same batch, Then the run resumes, the tag is kept where it is and no refusal names it.
- Proposed to storyman: Given a PMF run that pushed its commits, When Nicolas rolls back to `pmf/<epic>/avant`, Then the one-line command is stated for the local branch only, and the report says the remote needs his own forced push (the Boss never forces).
- Proposed to storyman: Given an epic started under ATW with fix rounds spent, When Nicolas passes to PMF on the same batch, Then `presets`, `settings` and `delivery.tidy` take the PMF values, and `counters`, `attempts`, `budgets` and `delivery.merge` are untouched.
- Proposed to storyman: Given a PMF run, When Nicolas returns to ATW on the same batch, Then the ATW values are rewritten, `pmf` leaves `presets`, the tag stays, and the push guard binds again.
- Proposed to storyman: Given a PMF run on a dirty worktree, When the tag is set, Then it sits on the last commit and the report warns that the uncommitted changes are outside the rollback.
- Proposed to storyman: Given two worktrees started in PMF on the same epic, When the second launches, Then it is refused by the existing tag (AC-MODESPRESETS-7 case), which also stops two PMF runs on one epic.

---

## 1. Product Role

**Problem:** ATW and PMF are prose in `SKILL.md`; sub-agents and hooks cannot see them.

**Decision (autonomous):** The state file is the only place a mode lives. A preset is a named set of values written once; nothing in the plugin branches on the mode name except the one documented exception of OQ-MODESPRESETS-5. It is not a general settings editor: no `--set` flag, no custom preset.

**Rationale:** Two presets cover the plan (action 10); a free editor is a feature nobody asked for.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, alone, running the Boss in one worktree per epic; the Boss, sub-agents and hooks are the machine readers.

**Rationale:** The story names no other persona.

---

## 3. Core Problem

**Problem:** Changing mode means rewriting instructions in several files, and a hook or sub-agent cannot know the mode. Also `boss-method` §pmf says no file sets pmf, which the story reverses (Gap-MODESPRESETS-1).

**Decision (autonomous):** The values are written by `harness write`; readers consult `harness read` / the library, never the prose.

**Rationale:** The state file and its writer already exist (B6); the work is to make it the sole source.

---

## 4. Unique Value Proposition

**Options considered:**
- Keep PMF as `pmf on` prose: no change, but invisible to hooks.
- Presets in the state file: one source, replayable by `harness-replay`.

**Decision (autonomous):** Presets in the state file.

**Rationale:** `harness-replay` needs the mode of a run readable from a file.

---

## 5. Functional Scope

- In: values of both presets; a switch of preset on a running batch; the local tag `pmf/<epic>/avant`; refusal cases; reduction of §pmf; documentation of the three READMEs.
- Out: a third preset, per-field overrides at the command line, pushing the tag, a protected-branch check, an automatic rollback command, a change to the stop list or to the register.

**Decision (autonomous):** As above.

**Rationale:** The story and OQ-HARNESS-5 say so.

---

## 6. Core Features

### Feature: Preset values on `write`

**Capability:** `write --preset atw|pmf` writes the values of the preset. On a resume with a different preset, it rewrites the preset-owned fields only: `presets`, `settings.*`, `delivery.tidy`. Everything else is kept. A resume with the same preset touches nothing, so a hand edit survives (OQ-MODESPRESETS-2).

**Acceptance Criteria:** AC-MODESPRESETS-1, AC-MODESPRESETS-3 (from the story)
- Verdict: AC-1 lacks `delivery.tidy`; AC-3 lacks the reverse switch (proposed above).

**Test Approach:** unit tests of `Launch` on temp repositories: fresh, switch ATW to PMF with counters set, switch back, same preset with a hand-edited setting, `--reset`.

---

### Feature: Rollback tag

**Capability:** Setting the local tag `pmf/<epic>/avant` on HEAD before the first PMF commit, atomically with the write: a refusal (detached HEAD, existing tag) writes nothing. The tag is never pushed (OQ-MODESPRESETS-3, OQ-MODESPRESETS-4).

**Acceptance Criteria:** AC-MODESPRESETS-4, AC-MODESPRESETS-7 (from the story)
- Verdict: the resume and the dirty-worktree cases are proposed above.

**Test Approach:** integration tests on a real temporary git repository: tag created on HEAD, absent from `git push --tags` simulation (no push), refusal on detached HEAD and on an existing tag with the tag's target unchanged.

---

### Feature: Readers of the file

**Capability:** The Boss reads `settings` through `harness read`; the push guard reads the file; `skills/boss-method/SKILL.md` §pmf shrinks to what a preset cannot say: epic pick, the To do loop, the push of the current branch, the report.

**Acceptance Criteria:** AC-MODESPRESETS-2, AC-MODESPRESETS-6 (from the story)
- Verdict: AC-2 split as proposed in the challenge.

**Test Approach:** hook tests with a PMF state file (push let through) and an ATW one (push blocked); a read-only review of `SKILL.md` and `references/atw.md` for any sentence that branches on the mode name; a replay of an epic under each preset (the `harness-replay` story).

---

## 7. Critical Edge Cases

See the proposals to storyman above. The ones that change code:

- Resume with another preset: today ignored silently, the user believes he is in PMF while the file says ATW.
- Existing tag on a legitimate resume.
- Tag on a worktree with uncommitted changes.

**Decision (autonomous):** Handled by OQ-MODESPRESETS-2, -3 and the proposals above.

**Rationale:** Each has a single sensible behaviour once the switch rule is fixed.

---

## 8. Non-Functional Constraints

- Security: PMF opens no gate but keeps the stop on irreversible and security; the tag is local, never pushed; no force push anywhere.
- Atomicity: the file write and the tag succeed or fail together (a tag set then a failed write leaves a tag that refuses the next launch).
- Cost: the mechanical checks cost no model.

**Decision (autonomous):** The tag is set after validation and before the file write; a failing write removes the tag it just set.

**Rationale:** Otherwise a retry is refused by its own leftover tag.

---

## 9. External Dependencies

`git` only (tag creation, HEAD state). No forge call: PMF opens no pull request and OQ-HARNESS-5 forbids a forge check.

**Decision (autonomous):** No new dependency.

**Rationale:** The Go package already shells to git elsewhere (tidy, gate).

---

## 10. Major Risks

- The settings are written but read by no code: the story's promise ("hooks read this file") is true only for the push guard. A reader that never lands leaves PMF as prose in disguise.
- A resume that ignores `--preset` makes the switch of AC-3 impossible today: the first delivery of the story must fix it, or AC-3 passes in the test and fails in the use.
- `git reset --hard` after a push cannot be pushed back without a force the Boss refuses.

**Decision (autonomous):** The three are covered by tests and by the proposals to storyman; none is a reason to widen the scope.

**Rationale:** Each has a small, local answer.

---

## 11. Boundaries

Zoom: the packages of the module `rb-compound`.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method`  [modified: modes-presets]  (skills/boss-method)
      │ CLI
      ↓
  package `cmd/rb-compound`  (go/cmd/rb-compound)  [modified: modes-presets]
      │ library
      ↓
  package `harness`  [modified: modes-presets]  (go/internal/harness)
      ↑ library
      │
  package `hook`  (go/internal/hook)   [modified: modes-presets, maybe]
```

### CLI API of package `harness` — modified

Client code: `boss-method`.

```
rb-compound harness write --preset atw|pmf --batch <Bn> [--epic <epic>] [--reset] [--deliver <branch>]
    new: --epic, required with pmf, names the tag pmf/<epic>/avant
    exit 0, prints fresh | resumed | reset | replaced, and, when it set the tag, the one-line rollback command
    exit 1, the reason: detached HEAD, existing tag (named), unknown preset
```

### library API of package `harness` — modified

Client code: `hook`, `cmd/rb-compound`.

```
Store (existing)
    Launch      modified: a resume with another preset rewrites the preset-owned fields only
    Read        unchanged
Tagger (new, internal to Launch)
    set the rollback tag on HEAD, refuse on detached HEAD or an existing tag
```

Direction: `hook` and `cmd` depend on `harness`; `harness` depends on nothing of them. `boss-method` is prose: it names commands, no code imports it.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rb-compound:storyman update modes-presets avec brainstorm`: fold the proposed edge cases, add `delivery.tidy` to the Valeurs, add `--epic` to the CLI block, split AC-MODESPRESETS-2.
- `rb-compound:designman` after the four pending entries are arbitrated: write the `Launch` switch rule, the atomic tag step and the readers of the file.
- Documentation plan unchanged: `skills/boss-method/SKILL.md` §pmf, `README.md` modes, `go/internal/harness/README.md` State file and `write`; add the hook README line of OQ-MODESPRESETS-5.
