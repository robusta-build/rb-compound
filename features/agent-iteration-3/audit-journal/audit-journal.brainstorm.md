---
feature: audit-journal
infix: AUDITJOURNAL
---

# Brainstorm: audit-journal, the `rbc-audit/` journal enabled by `rbc.yaml`

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: features/agent-iteration-3/audit-journal/audit-journal.story.md

---

## Acceptance Criteria challenge

Verdict per AC:

- AC-AUDITJOURNAL-1: testable, sufficient. The "returns at once" half is a timing claim; the test checks that no file is created and no write is attempted, not a duration.
- AC-AUDITJOURNAL-2: testable. Add the month rollover: the first line of a new month creates `<AAAA-MM>.jsonl` in the existing folder.
- AC-AUDITJOURNAL-3: testable per kind. "Nom courant de l'agent" needs the list of current names to be a fixture (codebot, donebot, wkbot, `rbc:` prefix); an unknown name is the open case below.
- AC-AUDITJOURNAL-4: contradicts the story's line list. It says "une ligne `interruption` de kind `stop`", while the `Lignes du journal` section makes `stop`, `question`, `permission` the kinds. See Gap-AUDITJOURNAL-1.
- AC-AUDITJOURNAL-5: testable, strong. The word that triggers a `relaunch` is read to be matched, never kept: the test feeds a prompt and a commit message and greps the line.
- AC-AUDITJOURNAL-6: testable, depends on `project-config`. The value type of the key (boolean or other) is designman's, the AC does not fix it.
- AC-AUDITJOURNAL-7: five behaviours in one AC; it will be split into several tests. Business language is thin ("rejoués", `async`).

Business edge cases proposed to storyman (Given/When/Then):

- Given two sessions of two projects, both enabled, When they log in the same minute, Then the journal holds every line whole, none cut or mixed.
- Given the audit enabled in project A and off in project B, When a session of B runs, Then the journal gains no line with project B.
- Given `rbc.yaml` that turns the audit on mid-session, When the next event arrives, Then the line is written, no restart needed (follows from "sans cache").
- Given a prompt that starts with `lgtm` followed by a long text, When the user submits it, Then the line is a `relaunch` or not by a rule stated in the story, and the text is never kept.
- Given `${CLAUDE_PLUGIN_DATA}` unset or unwritable, When an event is logged, Then nothing is written, the session continues, the hook exits 0.
- Given a git worktree (`.git` is a file), When a session runs in it, Then `project` is the worktree root.
- Given an agent name absent from the current list (a stale or third-party agent), When it is called, Then the line is written with the name as received.
- Given the old `~/.claude/action-audit/` still hooked in `settings.json`, When both run, Then they write to separate places and neither reads the other (covered by the last clause of AC-7).

---

## 1. Product Role

Problem: say what the journal is.

Decision (autonomous): a per-user, opt-in, append-only record of actions and interruptions of Claude sessions, written by `rbc hook`. It is not a dashboard, not a `summary` command, not the harness state, not a trace of what the agents decided (that is `run-trace`).

Rationale: the story already cuts it this way; the smallest useful thing is a file others can query.

---

## 2. Target Audience

Decision (autonomous): one persona, Nicolas, a maintainer who measures his own work and interruptions and reads JSONL with `jq` or a script. No team use, no shared journal.

Rationale: the data is personal and stays on the machine, in the plugin data folder.

---

## 3. Core Problem

Problem: the journal lives outside the plugin (a global Node app, hooked by hand, stale names, unreliable), so it cannot be installed, enabled per project or trusted.

Options considered:
- Fix `action-audit`: keeps Node and the manual hooking, and the stale names are the smaller part of the problem.
- Move it into `rbc hook` in Go: one binary, hooks shipped with the plugin.

Decision (autonomous): move it into `rbc hook`, with no migration of the old journal.

Rationale: no data worth keeping (the story says so) and no new runtime.

---

## 4. Unique Value Proposition

Decision (autonomous): zero install beyond the plugin, one key in `rbc.yaml`, one journal for every project, filterable by `project`.

Rationale: the alternative (the global Node app) costs a manual install and breaks on renames.

---

## 5. Functional Scope

In:
- opt-in key in `rbc.yaml`, off by default
- three new events registered in `hooks/hooks.json`
- lines for six action kinds and three interruption kinds
- `rbc config check|show` knowing the key

Out:
- any `summary`, report or viewer
- migration or reading of `~/.claude/action-audit/`
- prompt text, commit messages, commands (run-trace owns the command fingerprint)
- the `.harness-*` files
- rotation, purge, upload

Decision (autonomous): scope as the story states it.

Rationale: nothing to add that the first measurement does not need.

---

## 6. Core Features

### Feature: Opt-in switch

Capability: `rbc hook` reads the project's `rbc.yaml` on every audited event and returns at once if the key is not enabled. No cache.

Acceptance Criteria: AC-AUDITJOURNAL-1, AC-AUDITJOURNAL-6 (from the story)
- Proposed to storyman: Given the audit enabled mid-session, When the next event arrives, Then it is logged.

Test Approach: Go unit tests on the decision function with a temp project (no file, `false`, `true`, invalid); an integration test that the folder does not exist after a disabled run.

---

### Feature: Journal writing

Capability: one JSON line per event appended to `<AAAA-MM>.jsonl` in `rbc-audit/`, created at the first line.

Acceptance Criteria: AC-AUDITJOURNAL-2, AC-AUDITJOURNAL-3, AC-AUDITJOURNAL-7
- Proposed to storyman: Given two concurrent sessions, When both append, Then every line is whole.
- Proposed to storyman: Given an unwritable data folder, When an event is logged, Then the hook exits 0 and the session goes on.

Test Approach: Go tests with a temp `CLAUDE_PLUGIN_DATA`; a parallel-append test on one file; month rollover with an injected clock.

---

### Feature: Action and interruption lines

Capability: map hook events to `call`, `message`, `write`, `relaunch`, `git`, `bulker`, `stop`, `question`, `permission`, with the current agent name.

Acceptance Criteria: AC-AUDITJOURNAL-3, AC-AUDITJOURNAL-4 (from the story, AC-4 contradicts the line list, see Gap-AUDITJOURNAL-1)

Test Approach: table-driven tests, one recorded hook payload per kind, expected line as golden file.

---

### Feature: Privacy filter

Capability: the line carries no prompt text, commit message or command; only fixed fields and a target such as a document path.

Acceptance Criteria: AC-AUDITJOURNAL-5
- Proposed to storyman: Given a prompt `lgtm` followed by text, When logged, Then the line holds the kind and no text.

Test Approach: feed payloads with marker strings and assert the marker appears nowhere in the written bytes.

---

### Feature: Config validation

Capability: `rbc config check` rejects an invalid value and names key and value; `rbc config show` prints the effective value and its source.

Acceptance Criteria: AC-AUDITJOURNAL-6

Test Approach: CLI tests on exit code and stdout, extending those of `project-config`.

---

## 7. Critical Edge Cases

Decision (autonomous): the list proposed to storyman in the AC challenge stands; the ones with a product consequence are concurrency on one monthly file, an unwritable or unset data folder, a prompt mixing a relaunch word and text, and the project of a session outside any `.git`.

Rationale: each can silently corrupt or lose the measurement, which is the only value of the feature.

---

## 8. Non-Functional Constraints

- Performance: the disabled path reads one small file and exits, per event of three registered for all projects. Order of magnitude: milliseconds.
- Reliability: a write failure is swallowed; the session is never degraded.
- Privacy: no prompt, commit message or command text; the file stays on the machine.
- Cost: none (no network, no dependency). Journal growth: about a line per action, a few thousand lines a month at the old journal's rate.

Decision (autonomous): no rotation or size cap; one file per month is the only bound.

Rationale: the old journal reached about seven thousand lines, small enough to leave alone.

---

## 9. External Dependencies

- Claude Code hook events and their payloads (UserPromptSubmit, PostToolUse, Notification, Stop).
- The `${CLAUDE_PLUGIN_DATA}` variable provided to hooks.
- Story `project-config` for the `rbc.yaml` reader and `rbc config`.
- Story `lgtm-ok` for the relaunch word list.

Decision (autonomous): the relaunch word list is one Go list shared with the code that `lgtm-ok` touches, not copied.

Rationale: the story requires one list.

---

## 10. Major Risks

- A hook payload field changes in Claude Code and a kind silently stops being logged: mitigated by golden payload tests.
- Registering three events for all projects adds a process spawn per tool call even when off: mitigated by `async` and an early exit; to measure after delivery.
- Interleaved writes from concurrent sessions: appends of one short line are kept whole.
- Adoption: off by default, so nobody sees it; acceptable, the user is the only audience.

Decision (autonomous): accept these, no extra mechanism.

Rationale: each has a cheap mitigation inside the story.

---

## 11. Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  user = external 'Nicolas (rbc.yaml)'
  go = module 'go (rbc)' {
    #modified
    description 'audit-journal'
  }
  claudeCode -> go 'CLI'
  user -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, which runs `rbc hook` on each registered event, and the user.

```
rbc hook   (existing)  +UserPromptSubmit | PostToolUse | Notification registered in hooks/hooks.json
           stdin: the hook payload   exit: 0 always for these events   stdout: none
           side effect: appends a line to ${CLAUDE_PLUGIN_DATA}/rbc-audit/<AAAA-MM>.jsonl when the audit key is on
rbc config check|show  (new in project-config)  knows the audit key
```

The dependency is one way: Claude Code calls `rbc`; `rbc` reads `rbc.yaml` and writes the journal, and calls nothing. The internal split (package `hook` in `go/internal/hook`, a new package for the journal) is designman's. Two registrations already exist for Stop in `hooks/hooks.json`.

Decision (autonomous): sketch as above, no new boundary beyond the CLI.

Rationale: the journal file is a format others read, drawn in the story's line list, not an API.

---

## Open Questions & Gaps

---

## Next Steps

- storyman update audit-journal with brainstorm: take the edge cases above, resolve Gap-AUDITJOURNAL-1 in AC-4, and split AC-7.
- designman: key name and type in `rbc.yaml`, file names, the shared relaunch word list with `lgtm-ok`, the package split.
- After delivery: measure the cost of the three new registrations when the audit is off.
