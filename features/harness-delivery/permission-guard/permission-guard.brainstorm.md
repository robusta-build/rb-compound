---
lastUpdate: '2026-11-29'
feature: permission-guard
infix: PERMISSIONGUARD
---
# Brainstorm : Garde de permissions contre le push direct sur une branche protégée

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/harness-delivery/permission-guard/permission-guard.story.md`. Epic `harness-delivery`, batch B10. Code read: `go/internal/hook` (`atw.go` `outputOf`, `event.go`), `go/internal/harness` (`state.go`, `store.go` `excludeFromGit`), `hooks/hooks.json`. Retained upstream: D12 (guard is a `rb-compound hook` event, check is `harness check permissions`) and D13 (mode read from `presets`: `pmf` present means the guard steps aside; `atw` alone or an unreadable state file means it refuses) in `features/harness-delivery/decisions-and-questions.md`. Gap-PERMISSIONGUARD-1 is answered by D13: the story folds it, the brainstorm does not reopen it.

Hook payloads (Claude Code hooks reference, from knowledge: context7 was not reachable in this run, to be re-checked by designman before coding):

- `PreToolUse` stdin: `hook_event_name`, `cwd`, `tool_name` (`Bash`), `tool_input.command`, `tool_use_id`, plus `agent_id` / `agent_type` inside a sub-agent. The current way to refuse is `hookSpecificOutput.permissionDecision: "deny"` with `permissionDecisionReason`. A top-level `decision: "block"` is the deprecated form for this event. The repo already does the right thing for `PreToolUse` in `outputOf` (`go/internal/hook/atw.go`).
- `PermissionDenied` stdin: common fields, `tool_name`, `tool_input`, `tool_use_id`, `reason` (the classifier's reason). It fires only when the auto mode classifier denies a call. It does not fire for a `PreToolUse` hook refusal, nor for a `permissions.deny` rule. The hook can only answer `retry`; it can neither change nor cancel the denial.

---

## Acceptance Criteria challenge

- AC-PERMISSIONGUARD-1: testable (a table of commands and verdicts). Sufficient for the shapes listed. In business language, except "n'importe quelle forme", which AC-7 bounds. Verdict: keep.
- AC-PERMISSIONGUARD-2: testable. Verdict: keep.
- AC-PERMISSIONGUARD-3: testable. "En PMF" now has a definition (D13, `pmf` in `presets`); storyman rewords it. Verdict: keep, reword.
- AC-PERMISSIONGUARD-4: "sans modifier la décision" is testable (the hook prints nothing). "`harness-replay` peut la relire" is not testable here: the replay story is another story. Verdict: keep, test the reading with a reader of the same file in this story, and cut the replay clause.
- AC-PERMISSIONGUARD-5: mixes two things (the template, the check). "En trop" is undefined, and "échoue si l'une manque" disagrees with the Boundaries block (exit 1 on any listed line). Verdict: split in two, define "en trop" (see OQ-PERMISSIONGUARD-3).
- AC-PERMISSIONGUARD-6: testable only through a three-OS CI run of the same table. A path with a drive letter after `-C` is part of the table. Verdict: keep.
- AC-PERMISSIONGUARD-7: testable. The sentence "une commande que le hook ne sait pas lire et qui contient `git push` en branche protégée" is ambiguous: protected current branch, or protected target? See OQ-PERMISSIONGUARD-2. Verdict: keep, reword.

Business edge cases proposed to storyman:

- Given a push whose target is `--all` or `--mirror`, When the Boss runs it in ATW, Then the hook refuses with the protected branch named. A `--tags`-only push passes (already AC-7).
- Given a push written `git push origin +develop`, `git push origin feature:refs/heads/develop` or `git push origin :develop`, When the Boss runs it, Then the hook refuses (forced, qualified and delete forms).
- Given a push `git push origin HEAD` while the worktree is on develop, When the Boss runs it, Then the hook refuses; the same command on the feature branch passes.
- Given a sub-agent (codeman, fixman) runs a push of a protected branch, When ATW is on, Then the hook refuses too: the guard binds every caller, not only the Boss.
- Given the hook itself refuses a push, When the refusal happens, Then a journal line is written, since `PermissionDenied` never fires for a hook refusal (OQ-PERMISSIONGUARD-4).
- Given a state file with `finished: true`, When a push of develop is run, Then the guard's behaviour is stated (OQ-PERMISSIONGUARD-1).
- Given a merge requested on the forge (`gh pr merge`, `gh api`), When it targets a protected branch, Then it is out of the guard: the story names `git push` only. The forge protection remains the barrier.

---

## 1. Product Role

Problem: in auto mode nothing agent-side stops a push to develop or main; a prefix `deny` rule is bypassed by `git -C <dir> push`.

Decision (autonomous): a local, early, traced refusal of `git push` to a protected branch while an ATW run is active, plus a log of classifier refusals and a narrow permission template with a read-only check. It is not the forge protection and not a sandbox: it stops the honest mistake and the honest retry with another shape, not a hostile agent.

Rationale: the forge stays the only barrier independent of the agent (story); the guard refuses early and leaves a trace.

---

## 2. Target Audience

Decision (autonomous): Nicolas, who copies the template into his settings, and the Boss (and sub-agents) in ATW, who see the refusal reason. The Boss prompt (what to do after a refusal) lives in `atw-instructions`, not here.

Rationale: the story splits code and prompt this way.

---

## 3. Core Problem

Problem: the Boss can write to a protected branch if it tries. Settings cannot cover it: `autoMode` is read only in user, managed or `--settings` files, and a plugin cannot ship it.

Decision (autonomous): two layers. A hook that reads the whole command (no prefix match), and a template Nicolas installs by hand, checked by a command.

Rationale: a hook ships with the plugin; settings cannot.

---

## 4. Unique Value Proposition

Options considered:
- Option A: `permissions.deny` rules only: simple, bypassed by `-C`, `cd &&`, `HEAD:develop`.
- Option B: a hook reading the full command, plus narrow rules as a second net: robust, a bit more code.

Decision (autonomous): option B.

Rationale: the rules alone fail on the very shapes AC-1 lists.

---

## 5. Functional Scope

In:
- Refusal of `git push` to a protected branch, any shape of AC-1, AC-7 and the edge cases above, for every caller, while an ATW state file is present and `pmf` is absent from `presets`.
- Log of classifier refusals (any mode, state file present) and of the guard's own refusals.
- Permission template in `hooks/`, and `rb-compound harness check permissions`.

Out:
- Anything other than `git push` (`gh pr merge`, `gh api`, `git update-ref`, a local `git merge` into develop): the forge protection covers the remote.
- The Boss behaviour after a refusal (`atw-instructions`).
- The replay of the log (harness-replay).
- Delivering `autoMode`.

Decision (autonomous): scope as above.

Rationale: KISS; each out item has another owner or another barrier.

---

## 6. Core Features

### Feature: Push refusal

Capability: `rb-compound hook PreToolUse` on the `Bash` tool reads the command, resolves the push target (literal refspecs, current branch for a push without refspec, `-C` and `cd` directories, `bash -c` / `sh -c` wrappers, chained commands), and refuses with a reason naming the branch. It refuses in the `outputOf` form already used by the repo (`permissionDecision: "deny"`). It exits silently without a state file or with `pmf` in `presets`. A state file it cannot read means ATW and refuses (D13).

Acceptance Criteria: AC-PERMISSIONGUARD-1, -2, -3, -6, -7. Proposed to storyman: the `--all`, `--mirror`, `+develop`, `:develop`, `HEAD`-on-develop and sub-agent cases above.

Test Approach: one table of (command, state, cwd branch, verdict) run as Go unit tests; the same table on a three-OS CI matrix (AC-6). Path cases with a drive letter after `-C`.

---

### Feature: Refusal journal

Capability: `rb-compound hook PermissionDenied` appends one JSON line (date, tool, command, reason) to a journal at the worktree root, next to the state file, excluded from git by the same `excludeFromGit` helper as the state file. The PreToolUse guard appends its own refusals to the same file with a source field. No state file: nothing written. The decision is never touched.

Acceptance Criteria: AC-PERMISSIONGUARD-4, -3 (last clause). Proposed to storyman: the guard's own refusals are journaled.

Test Approach: Go tests on the two events with a temp worktree; a reader in the same package reads back what was written; a git check that the file is ignored.

---

### Feature: Permission template and check

Capability: a template file in `hooks/` holding `allow` and `deny` lists, with no wildcard on `git push`. `rb-compound harness check permissions` reads the settings files, lists missing and extra rules, one per line, exit 0 when conforming, 1 otherwise, 5 on invalid use (like the other checks). Read-only.

Acceptance Criteria: AC-PERMISSIONGUARD-5 (to split), -6.

Test Approach: Go tests with fixture settings files (complete, one rule missing, a wildcard push rule present); exit codes and stdout lines compared.

---

## 7. Critical Edge Cases

Decision (autonomous): the list in the AC challenge. The three that need a human are entries below: finished state, target not readable, scope of the check.

Rationale: the rest follows AC-7 mechanically.

---

## 8. Non-Functional Constraints

- Verdicts identical on Windows, macOS, Linux: Go binary, no shell, the command is parsed, never executed. Resolving the current branch for a push without refspec runs `git`, as the other checks do.
- Fast: the hook runs on every `Bash` call; it exits before any parsing when there is no state file or when the command has no `git` word. Hook timeout stays 10 s.
- Fail mode: unreadable state refuses (D13); an unreadable command containing `git push` refuses (AC-7).

Decision (autonomous): as above.

Rationale: a hook on every Bash call must cost nothing when idle.

---

## 9. External Dependencies

- Claude Code hook events `PreToolUse` and `PermissionDenied` (payloads above; re-check against the current docs at design time).
- The `git` binary, already required by the other checks.
- The state file of atw-state-file (Dep 1) and `hooks/hooks.json`, shared with atw-stop-hook (Dep 2).

Decision (autonomous): no new dependency.

Rationale: the guard is client of the state file and of the project's CLAUDE.md only.

---

## 10. Major Risks

- A new shell form slips through: accepted, the forge protection is the barrier, the story says so.
- False refusals stop the Boss: mitigated by AC-2 and AC-7 (`develop-2`, `feature/develop`, tags).
- `hooks.json` conflict with atw-stop-hook: the existing `PreToolUse` entry has the matcher `AskUserQuestion|SubagentHandback`. The guard adds a second `PreToolUse` entry with the matcher `Bash` and a new `PermissionDenied` entry; the existing entries stay untouched.
- The `PreToolUse` chain of `go/internal/hook/atw.go` runs every guard on every tool; the new guard answers only for `Bash`, as the others answer only for their tool.
- `harness-replay` (other story) names a Node script while the harness is Go (D3): not this story's defect, to be aligned there.

Decision (autonomous): risks accepted as listed.

Rationale: none is blocking; the forge protection backs the first.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  Claude Code (PreToolUse, PermissionDenied)
        │ CLI, event on stdin
        ↓
  package `hook` [modified]  ──── library ────→  package `harness`
        │                                        [modified]
        │ reads                                    │ reads
        ↓                                          ↓
  state file, CLAUDE.md                     settings files, template
                                            in `hooks/` [new]
```

### CLI API of package `hook` in `go/internal/hook` — modified

```
rb-compound hook PreToolUse        stdin: event JSON, tool Bash
    refusal: stdout hookSpecificOutput permissionDecision deny + reason, exit 0
    otherwise: nothing, exit 0
rb-compound hook PermissionDenied  stdin: event JSON
    appends one line to the journal, exit 0
```

The story sketch writes `{ "decision": "block" }` for `PreToolUse`: the repo form is the `permissionDecision` one; storyman corrects the sketch.

### library API of package `harness` in `go/internal/harness` — modified

```ts
type RefusalLine, PermissionTemplate

interface RefusalJournal {
  /** appends one line; no-op without state file */
  append(line: RefusalLine): void;
  /** reads the file back, for tests and harness-replay */
  read(): RefusalLine[];
}
```

Names exist already: `StateFile`, `State.Presets`, `excludeFromGit` (`store.go`). New: the journal, the permission check.

### CLI API of package `harness` — modified

```
rb-compound harness check permissions
    exit 0 conforming, 1 one or more lines, 5 invalid use
    stdout: one line per missing or extra rule
```

### Template in `hooks/` — new

A data file, not an API: `{ allow: string[]; deny: string[] }`. Its name and format are fixed by designman.

---

## Open Questions & Gaps

---

## Next Steps

- storyman update permission-guard avec brainstorm: reword AC-3, AC-4, AC-5 (split), AC-7; add the edge cases above; correct the `PreToolUse` output sketch; fold D13 (Gap-PERMISSIONGUARD-1 deleted).
- designman: re-check both payloads against the current hooks reference, fix names (journal, template, refusal line), fix the command parser's shapes.
- tddman: the table of commands of AC-1, AC-2, AC-7 and the edge cases, run on three OS.
