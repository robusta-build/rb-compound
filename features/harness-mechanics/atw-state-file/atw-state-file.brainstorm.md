# Brainstorm : Le fichier d'état du harnais ATW

**Date:** 2026-11-28
**Participants:** bsman (autonomous)
**Infix :** ATWSTATEFILE
**Source:** [atw-state-file.story.md](atw-state-file.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-ATWSTATEFILE-1: testable, business language. Sufficient once the file name and the root rule are fixed (axis 6). "git l'ignore" is checkable by `git status`. Keep.
- AC-ATWSTATEFILE-2: testable only as a prompt behaviour (the Boss rereads the file after a compaction). The code part is `read` returning the whole state; the prompt part is verified by a replay, not by a unit test. Keep, tagged as prompt.
- AC-ATWSTATEFILE-3: testable. "lu tel quel par tout lecteur" is met by a round trip write then read. Keep.
- AC-ATWSTATEFILE-4: testable by comparing the key sets of an `atw` file and a `pmf` file. Keep.
- AC-ATWSTATEFILE-5: testable, with one hole: a relaunch on a state whose stop is motive 7 (see edge case 1).
- AC-ATWSTATEFILE-6: six cases in one criterion. Testable but dense: storyman may split it (absent, invalid, interrupted write, two worktrees, negative counter). "Écriture interrompue" is testable by a failing write step, not by killing a process.

Missing business edge cases, proposed to storyman:

- Edge case 1: Given a state whose stop is motive 7 and whose counters are spent, When Nicolas relaunches `boss atw` on the same batch without `--reset`, Then the Boss resumes, finds the budget spent and stops again at once with a detail that names `--reset`.
- Edge case 2: Given a run that ended normally (batch delivered, no stop), When Nicolas works in that worktree in a plain session, Then the hooks do not push the Boss back to work. See Gap-ATWSTATEFILE-2.
- Edge case 3: Given a state file with the preset `pmf`, When the Boss ends its turn, Then no hook blocks it: the hooks read the settings, never the preset label.
- Edge case 4: Given a state written for batch B6, When Nicolas launches `boss atw B7`, Then a fresh state replaces it and the counters of B6 are gone, with the old batch named in the output.
- Edge case 5: Given the Boss and a `SubagentStop` hook both writing the file in the same second, When both finish, Then no write is lost (OQ-ATWSTATEFILE-3).
- Edge case 6: Given a plugin version that adds a field, When an older file is read, Then the missing field takes its default and nothing is refused. Without it a plugin update invalidates the file of a run in progress.
- Proposed to storyman: add `bump hookRelaunches` to the story (Gap-ATWSTOPHOOK-1, Proposition followed here); `attempt` stays with fixman-budgets.

---

## 1. Product Role

**Problem:** the mode ATW lives in a paragraph of the Boss skill and loses against the general rule on a long session.

**Decision (autonomous):** the state file is a data contract, not a feature: one JSON file per worktree, one writer, readers in the Boss prompt and in the hooks. It does not decide anything, it does not enforce anything (the hooks do), it does not log decisions (the decision register does).

**Rationale:** a file that decides would duplicate the hooks and the register.

---

## 2. Target Audience

**Decision (autonomous):** four readers, in order: the Boss (prompt), the Stop and SubagentStop hooks, the checks (reintegration, boundaries), Nicolas reading the file by eye. A human can read and diff it, so the JSON is indented, keys in a fixed order.

**Rationale:** the file is also the first debugging tool of a run that went wrong.

---

## 3. Core Problem

**Problem:** state kept in the conversation is lost at compaction, and no code can read it.

**Decision (autonomous):** mode, batch, delivery, budgets, counters and stop move to a file that survives compaction and that code reads.

**Rationale:** it is the story's own problem; nothing to change.

---

## 4. Unique Value Proposition

**Options considered:**
- Option A: state in the conversation, reinforced by a longer prompt — no code, loses on long sessions, already the failing situation
- Option B: a state file written by one tool — small, readable by hooks and prompt alike

**Decision (autonomous):** Option B.

**Rationale:** the only option a hook can read.

---

## 5. Functional Scope

**Decision (autonomous):**
- In: schema, `write`, `stop`, `read`, `bump hookRelaunches`, validation, atomic write, git exclusion, the few lines of `boss-method`, `harness/README.md`.
- Out: hooks (atw-stop-hook), `attempt` and the exhaustion rule (fixman-budgets), the stop list text (stop-list), delivery behaviour (harness-delivery), the preset catalogue (harness-tuning).

**Rationale:** `bump` is needed by B7 and costs ten lines next to `write`; `attempt` carries a rule (same model, nothing changed) that belongs to fixman-budgets.

---

## 6. Core Features

### Feature: Write the state

**Capability:** `write --preset atw|pmf --batch <Bn> [--reset]` creates or resumes the file; same batch keeps counters and clears only the handled stop, another batch or `--reset` writes a fresh state.

**Acceptance Criteria:** AC-ATWSTATEFILE-1, AC-ATWSTATEFILE-4, AC-ATWSTATEFILE-5 (verdicts above)
- Proposed to storyman: edge cases 1 and 4.

**Test Approach:** Go unit tests on a temporary directory initialised with `git init`: first write, relaunch, other batch, `--reset`; key set identical between `atw` and `pmf`.

### Feature: Record a stop

**Capability:** `stop --motive 1..7 --detail "<text>"` validates and writes; on error nothing changes and the faulty field is named.

**Acceptance Criteria:** AC-ATWSTATEFILE-3
- Proposed to storyman: none beyond Gap-ATWSTATEFILE-2 (a normal end is not a motive).

**Test Approach:** unit tests: motives 0, 8, "3x", empty detail, whitespace detail; byte comparison of the file before and after a refusal. The motive check uses `StopMotive` and `Parse` of `internal/harness`, so the stop-list comparison test already covers the numbers.

### Feature: Read the state

**Capability:** `read` prints the JSON (exit 0), exit 3 when absent, exit 1 when unreadable or out of schema, naming the field. Library: `ReadState` returns the state or an `ErrAbsent` that readers test.

**Acceptance Criteria:** AC-ATWSTATEFILE-2, AC-ATWSTATEFILE-6
- Proposed to storyman: edge cases 3 and 6.

**Test Approach:** unit tests per case of AC-6; a replay of a compacted session for AC-2, judged by the run log.

### Feature: Count a hook relaunch

**Capability:** `bump hookRelaunches` increments the counter and prints the remaining relaunches; refuses a negative result.

**Acceptance Criteria:** none in the story yet (Gap-ATWSTOPHOOK-1 Proposition, open in atw-stop-hook).
- Proposed to storyman: Given a state with 3 relaunches allowed, When the hook bumps three times, Then the fourth `bump` exits with the budget exhausted and the counter stays at 3.

**Test Approach:** unit test, and a concurrent test (edge case 5).

### Feature: The Boss prompt

**Capability:** `boss atw <batch>` runs `write`; the Boss runs `read` at each step and `stop` to stop.

**Acceptance Criteria:** AC-ATWSTATEFILE-2

**Test Approach:** a replay run of the harness-baseline kind, read in the run log; no unit test.

---

## 7. Critical Edge Cases

See §Acceptance Criteria challenge, edge cases 1 to 6. Two more, kept in the body:

- Root of the worktree: the command resolves it with `git rev-parse --show-toplevel` from the current directory; a hook uses the `cwd` of its stdin. Outside a git repository, `write` fails with a named error and `read` answers absent.
- Exclusion: the file name is appended once to the exclude file given by `git rev-parse --git-path info/exclude`. In a linked worktree `.git` is a file, and that exclude file belongs to the common directory, so the name is ignored in every worktree of the repository. Acceptable: the name is reserved for the harness.

**Decision (autonomous):** both rules are asserted in the design; no entry.

**Rationale:** verifiable in git.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Standard library only, five platforms, no shell: same constraints as the other subcommands.
- Write: temporary file in the same directory, `fsync`, rename over the target (replaces on Windows too). An interrupted write leaves the old file valid.
- Concurrent writers: a lock file with `O_EXCL`, short retry, then a clear error (OQ-ATWSTATEFILE-3).
- No secret in the file; `detail` is free text from the Boss, so the README says not to put a credential in it.
- The file stays under a few KB; `attempts` from fixman-budgets are bounded by the correction budget.

**Rationale:** the file is written by hooks that must stay under their timeout.

---

## 9. External Dependencies

**Decision (autonomous):** `git` on the PATH (already required by the Boss), Claude Code hook stdin for `cwd`. goal-trial report §8 retains the hook `command`, so the hooks run the plugin executable: no dependency on `/goal` or on a Node runtime. The Boss reaches the executable as the bulkman skill does, `"${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound"` (`.exe` on Windows); its `allowed-tools` line gets the same two patterns for `harness`.

**Rationale:** verifiable in `skills/bulkman-method/SKILL.md` and `hooks/hooks.json`.

---

## 10. Major Risks

- A schema change breaks a run in progress: mitigated by defaults for missing fields (edge case 6) and a `version` integer in the file, checked.
- The Boss forgets to reread the file: the hooks still read it, so the harm is bounded; the prompt part is the weak one.
- Hand editing leaves an invalid file: `read` fails and names the field, never "absent".
- The file outlives the run and keeps hooks active (Gap-ATWSTATEFILE-2).
- Rewrites of sibling stories: five stories name `.mjs` paths (Gap-ATWSTATEFILE-1).

---

## 11. Boundaries

Where the state package lives: Go, in the executable already shipped for hooks. Reasons:

- The decision of `harness` of 2026-11-28 puts the programs and hooks of the harness in Go, one binary per platform, no Node; the `.mjs` of the stories are "à réécrire en Go".
- `go/internal/harness` already holds `StopMotive`, `IsValid`, `Parse` and the register reader; the motives 1 to 7 validated here are the same constants, with no second copy and no cross-language test.
- `hooks/hooks.json` already launches `go/bin/rb-compound hook`; the goal-trial retains a hook `command`, so a hook calls the same binary and reads the state as a library, which removes the second writer risk.
- The cost is a rebuild of the five binaries in the commit (`go run ./cmd/build build`), the rule R-STOPLIST-44 already applies.

Alternative considered: `.mjs` as the story sketches. It needs Node 20 on the user machine, which `harness` dropped, and a cross-language test of the motives.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  skill `boss-method`          package `hooks`  [modified later:
  [modified: atw-state-file]    hooks.json, atw-stop-hook]
      │                              │
      │ CLI                          │ CLI (`rb-compound hook`)
      ↓                              ↓
  module `go`  cmd/rb-compound [modified: atw-state-file]
                    │
                    ↓
              internal/cli
                    │ library
                    ↓
              internal/harness [modified: atw-state-file]
```

### CLI API of module `go` — modified

Client code: skill `boss-method`; the checks and hooks of the next stories call the library directly.

```
rb-compound harness write --preset atw|pmf --batch <Bn> [--reset]
                                          exit 0 state written
rb-compound harness stop --motive 1..7 --detail "<text>"
                                          exit 0 stop recorded, 1 refused (field named)
rb-compound harness read                  exit 0 prints JSON, 3 absent, 1 invalid
rb-compound harness bump hookRelaunches   exit 0 counted, 1 budget exhausted
```

New names: `harness` as a subcommand of `rb-compound`. Exit codes 2 (not in a git repository) and 4 (write failure) follow the convention of `frontmatter` and `bulker`; designman fixes them. `attempt` is added by fixman-budgets.

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`, later the hook `Stop` and the checks.

```ts
// existing: StopMotive, IsValid, Parse, Ruling, ReadRegister
type Stop = { motive: StopMotive; detail: string }
type Budgets = { fixRounds: number; hookRelaunches: number; minutes: number }
type Delivery = { branch: string; merge: string; tidy: boolean }
type HarnessState = { version: number; presets: string[]; batch: string; budgets: Budgets; stop: Stop | null }
// … delivery, settings (action 10), counters

interface StateStore {
  read(root: string): HarnessState           // ErrAbsent when no file, error naming the field when invalid
  write(root: string, state: HarnessState): void   // atomic, validated
  stop(root: string, stop: Stop): void
  bump(root: string, counter: string): number     // remaining, ErrBudgetExhausted
}
```

Direction: `cmd/rb-compound` and later `internal/hook` depend on `internal/harness`; `internal/harness` depends on nothing of the repository.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- storyman update atw-state-file with this brainstorm: Boundaries and Documentation updates in Go (after Gap-ATWSTATEFILE-1), `bump` and `finish` ACs, split AC-6, edge cases 1 to 6.
- storyman update atw-stop-hook and fixman-budgets: replace the `.mjs` paths once Gap-ATWSTATEFILE-1 is answered.
- designman atw-state-file: JSON schema with `version`, exit codes, lock and atomic write steps.
- Add `harness` to the `allowed-tools` line of `boss-method` when the prompt part is coded.
