---
lastUpdate: '2026-11-03'
infix: AUDITCOVERAGE
---
# Brainstorm: audit-coverage

**Participants:** bsman (autonomous)
**Source:** [audit-coverage.story.md](audit-coverage.story.md), app `code/action-audit/`, origin feature in `../__done/action-audit/`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-AUDITCOVERAGE-1 — testable, business language. Insufficient: it does not say who the launcher of a commit is when Nicolas asked for it (OQ-AUDITCOVERAGE-3), nor which git variants are not the operation (`merge --abort`, `pull`, `--dry-run`).
- AC-AUDITCOVERAGE-2 — testable, but its moment contradicts AC-AUDITCOVERAGE-6: the line is written "when the wait begins", while the exclusion of an end of turn resumed by a background agent is known only when the wait ends (Gap-AUDITCOVERAGE-1).
- AC-AUDITCOVERAGE-3 — testable. The closed list is not in the AC: it reads the relaunch words of action-audit plus `rloq`, which includes conversational words (`ok`, `oui`, `yes`, `go`, `continue`) that open many ordinary prompts (OQ-AUDITCOVERAGE-2).
- AC-AUDITCOVERAGE-4 — "When il tourne" is not testable: replace by "When il réussit", like AC-AUDITCOVERAGE-1. A dry run and a failed run are not covered.
- AC-AUDITCOVERAGE-5 — testable, but one sentence carries three rules (split by launcher, feature inheritance, counts by type). The inheritance names only interruption, commit and `bulker`, while push, merge, MR/PR, worktree and relaunch words name no feature either (OQ-AUDITCOVERAGE-4). The `bulker` mode is recorded by AC-AUDITCOVERAGE-4 but shown nowhere.
- AC-AUDITCOVERAGE-6 — six cases in one AC: sound cases, to split into six Given/When/Then so each one is a test.

Missing business edge cases, proposed to storyman:

- Given `git merge --abort`, `git pull`, `git commit --dry-run` or `git push --dry-run`, When it runs, Then no git line is written.
- Given `git commit --amend`, When it succeeds, Then one `commit` line is written.
- Given a commit run in another repository than the session's (`git -C <dir>`, or a leading `cd`), When it succeeds, Then its line carries that repository as project.
- Given `commit` at the head of a prompt and the main agent then commits, When the turn ends, Then one relaunch line `commit` (launcher user) and one git line `commit` (launcher main agent) are written (OQ-AUDITCOVERAGE-3).
- Given Nicolas answers an AskUserQuestion with its `lgtm` option, When the answer is sent, Then one `question` interruption and one relaunch `lgtm`, launcher user, are written.
- Given a Notification that Claude is idle, which is not a permission request, When it fires, Then no interruption is written.
- Given Nicolas stops a running turn with Escape and types, When his prompt is sent, Then no interruption is written: he took over, the workflow was not waiting.
- Given a turn that ends while a background agent runs, When Nicolas writes before the agent finishes, Then one `stop` interruption is written.
- Given `bulker --dry-run`, `bulker --help`, `bulker --version`, or a `bulker` run that exits non-zero, When it runs, Then no `bulker` line is written.
- Given `bulker` run on a feature folder that stands alone, without an epic, When it succeeds, Then its line names that feature.
- Given a session where a feature was named yesterday, When Nicolas runs today's summary, Then today's interruptions of that session count for that feature (OQ-AUDITCOVERAGE-5).
- Given the summary of a period, When Nicolas reads it, Then he also sees the `bulker` runs counted by mode.

No Business Rule: the story changes no business policy of the company.

---

## 1. Product Role

Problem: action-audit counts calls, messages, writes and one-word relaunches, but none of the small steps boss prepare is meant to absorb: commits, worktrees, bulk runs, and above all the moments the workflow waits for Nicolas.

**Décision (autonome):** audit-coverage widens the journal of the existing app to these steps and adds a per-feature reading of the summary. It is not a verdict on paperwork, not a timer (no wait duration), not a git hook outside Claude Code.

**Rationale:** the story keeps the action-audit rules: a count without verdict, no stored text.

---

## 2. Target Audience

**Décision (autonome):** one persona, Nicolas, reading `action-audit summary` on his machines (Windows 11 and macOS), across every project where the hook is registered. Secondary reader: whoever designs the next boss prepare iteration, through the summary only.

**Rationale:** the journal is personal and local; no team reads it.

---

## 3. Core Problem

Problem: without a count of interruptions per feature, nothing tells which features cost Nicolas the most hand-backs, nor whether boss prepare reduced them.

**Décision (autonome):** the key measure is the interruption, counted per feature next to the actions launched by Nicolas and by the main agent. An interruption is not an action: it is counted apart and never enters the actions header.

**Rationale:** the story's UL plan adds `interruption` as its own counted term, separate from `action`.

---

## 4. Unique Value Proposition

Options considered:

- Read the session transcripts after the fact — rejected by action-audit, it reads no transcript after the fact.
- A git hook per repository — covers commits outside Claude Code, reported to another story.

**Décision (autonome):** extend the hook already registered; one journal, one summary.

**Rationale:** no new app, no new registration model, only two new hook events.

---

## 5. Functional Scope

In: git `commit`, `push`, `merge`, MR/PR creation (`gh pr create`, `glab mr create`), `git worktree add` and `remove`; interruptions `stop`, `question`, `permission`; a slang word at the head of a prompt; `bulker` gather and resolve; the per-feature summary.

Out, as the story states: branches, rebase, tags, slash commands, skills, commits and approvals made outside Claude Code.

**Décision (autonome):** worktrees created by wkman through herdr are not read: the wkman call already counts them. The existing summary header and sections stay; the new sections come after them.

**Rationale:** the story lists `git worktree add` only, and nothing in it removes an existing section.

---

## 6. Core Features

### Feature: git operations

Capability: one line per git operation of the closed set, with its operation and launcher, in any project, whoever runs it (main agent, boss, a workflow agent).

Acceptance Criteria: AC-AUDITCOVERAGE-1, AC-AUDITCOVERAGE-6 (from the story)
- Proposed to storyman: the git variants, `--amend`, `git -C` and `commit` head-word cases of the AC challenge.

Test Approach: Vitest on synthetic PostToolUse Bash events, one per operation and per variant; a chained `commit && push` command gives two lines.

---

### Feature: interruptions

Capability: one line per wait for Nicolas, typed `stop`, `question` or `permission`, with its launcher: the main agent for `stop`, the asking agent for `question`, the agent whose tool asked for `permission`, the main agent when the event does not name it.

Acceptance Criteria: AC-AUDITCOVERAGE-2, AC-AUDITCOVERAGE-6 (from the story)
- Proposed to storyman: idle notification, Escape, background agent still running, AskUserQuestion answered `lgtm`.

Test Approach: Vitest on synthetic sequences of events in one session: Stop then a human prompt, Stop then a background re-entry, Stop then nothing, SubagentStop, Notification of each type.

---

### Feature: head-word relaunches

Capability: a prompt opening with a word of the closed list, followed by text, gives one relaunch line with that word, launcher user, without the rest of the prompt.

Acceptance Criteria: AC-AUDITCOVERAGE-3, AC-AUDITCOVERAGE-6 (from the story)
- Proposed to storyman: an AskUserQuestion answer that is a slang word.

Test Approach: Vitest on UserPromptSubmit events: head word with punctuation, head word in capitals, word mid-sentence, conversational words per OQ-AUDITCOVERAGE-2.

---

### Feature: bulker runs

Capability: a successful `bulker` run started from a shell gives one line with its mode (`gather`, `resolve`) and its epic, or its feature when the folder stands alone.

Acceptance Criteria: AC-AUDITCOVERAGE-4 (from the story)
- Proposed to storyman: dry run, help, version, failed run, lone feature folder.

Test Approach: Vitest on PostToolUse Bash events with each target form `bulker` accepts (epic folder, `.epic.md`, `.bulk.md`, either separator).

---

### Feature: per-feature summary

Capability: per feature, the actions launched by Nicolas, by the main agent, and the interruptions; a "sans feature" section; then counts per git operation, per `bulker` mode and per interruption type. Exit codes unchanged.

Acceptance Criteria: AC-AUDITCOVERAGE-5 (from the story)
- Proposed to storyman: the session spanning two days, the `bulker` counts by mode.

Test Approach: Vitest on a synthetic journal mixing old lines (written by action-audit) and new lines; CLI test on the rendered Markdown and exit codes.

---

## 7. Critical Edge Cases

**Décision (autonome):** the business edge cases are listed in the AC challenge. Two rules carry most of them:

- An end of turn counts only once Nicolas answers it (Gap-AUDITCOVERAGE-1): a background re-entry, a closed session, a headless run never answered give no interruption.
- A shell command that fails writes no line, even when a first part of its chain succeeded (OQ-AUDITCOVERAGE-7).

**Rationale:** both follow from what the hook can observe without reading any text after the fact.

---

## 8. Non-Functional Constraints

**Décision (autonome):** the action-audit guarantees stay: no prompt, commit message or command text stored; async hook, nothing on stdout or stderr, exit 0; paths written with `/`. A Stop hook that writes on stdout could change the session's behaviour: the new events inherit the silence rule unchanged. The state kept between an end of turn and the next prompt holds a timestamp and closed-set words only.

**Rationale:** the Stop event can block a turn when its hook answers; silence keeps the hook harmless.

---

## 9. External Dependencies

- Claude Code hook events: Stop, Notification with matcher `permission_prompt`, UserPromptSubmit, PostToolUse (registered).
- CLIs recognised in shell commands: `git`, `gh`, `glab`, `bulker`.
- Hand-off: Nicolas adds the Stop and Notification groups in `<claude-config>/settings.json`, next to the existing `notify-stop.sh` Stop hook.

**Décision (autonome):** no new runtime dependency, Node built-ins only, as today.

**Rationale:** the app has none and needs none for this scope.

---

## 10. Major Risks

- Over-count: conversational head words swell the user relaunches (OQ-AUDITCOVERAGE-2).
- Silent loss: the Stop and Notification groups not registered, the journal shows no interruption and looks like "no wait". The README states the registration; the summary does not detect it.
- Misread commands: `git` hidden behind an alias, a script or `npm run release` gives no line. Accepted: the count is a trend, not an audit trail.
- Hook event fields that change between Claude Code versions: confined to package `hook`, the only code knowing them.

**Décision (autonome):** no mitigation beyond tests on synthetic events and the README hand-off.

**Rationale:** the journal gives no verdict; a known, stable under-count is acceptable.

---

## 11. Boundaries

No Compound agent changes. Only app `action-audit` changes; dependencies keep their direction, from `src/cli.ts` to packages `hook` and `summary`, both to package `journal`.

```
  Arrow = depends on, from client code to the API it uses.
  Nothing points into an app, no loop.

  Claude Code                          Nicolas
      │ CLI (hook, + Stop,                 │ CLI (summary)
      │ Notification)                      │
      ↓                                    ↓
  app `action-audit`, src/cli.ts [modified]
      │ library                            │ library
      ↓                                    ↓
  package `hook` [modified]           package `summary` [modified]
      │ library                            │ library
      └───────────────┐    ┌───────────────┘
                      ↓    ↓
               package `journal` [modified]
```

### CLI API of app `action-audit` — modified

Client code: Claude Code, through `action-audit hook`; Nicolas, through `action-audit summary`.

```
action-audit hook
action-audit summary [<from> [<to>]] [--project <path>]
```

- `hook`: also receives Stop and Notification `permission_prompt`; one line per action, several for one event (a chained shell command).
- Journal line: `kind` gains `git`, `interruption`, `bulker`; the line carries the feature it counts for (OQ-AUDITCOVERAGE-5).
- `summary`: existing header and sections, then one section per feature, "sans feature", git operations, `bulker` modes, interruption types; exit codes unchanged.

### library API of package `hook` — modified

Client code: `src/cli.ts`, through `src/hook/index.ts`.

```
interface Hook {
  parseEvent   // modified: also Stop and Notification
  handle       // modified: zero, one or several lines per event
}

interface SessionState {
  setNamed, takeNamed, rememberLaunch, launchOf   // unchanged
  holdEndOfTurn   // new: keeps the end of turn until the next prompt
  takeEndOfTurn   // new: the held end of turn, once
  rememberFeature // new: the last feature named in the session
  lastFeature     // new
}
```

### library API of package `journal` — modified

Client code: packages `hook` and `summary`, `src/cli.ts`.

```
type ActionKind   // modified: + git, interruption, bulker
type ActionLine   // modified: + feature
interface Journal { append, read }   // unchanged
```

### library API of package `summary` — modified

Client code: `src/cli.ts`.

```
type Summary   // modified: + per-feature rows, git, bulker, interruptions
interface Summarizer { summarize, render }   // unchanged names
```

---

## Open Questions & Gaps

## Next Steps

- `storyman update audit-coverage avec brainstorm`: take up the AC challenge (AC-AUDITCOVERAGE-4 wording, AC-AUDITCOVERAGE-6 split, the proposed edge cases) and fold the signed entries; drop the stale Dependencies line, FIX-COMPOUNDPLUGIN-2 is committed (`97d0688`).
- Nicolas arbitrates Gap-AUDITCOVERAGE-1 and OQ-AUDITCOVERAGE-2.
- `designman` on audit-coverage: the R- replacing R-ACTIONAUDIT-01, the held end of turn, the feature field of the line, the git and `bulker` command reading.
