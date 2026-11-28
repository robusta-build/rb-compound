---
lastUpdate: '2026-11-01'
infix: ACTIONAUDIT
---
# Brainstorm : action-audit

**Participants :** bsman (autonomous)
**Source :** [action-audit.story.md](action-audit.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Already decided by Nicolas (epic, 2026-10-31), asserted here: the measure is a rerunnable script stored with Compound, not on toolman's menu (OQ-ACTIONAUDIT-1 of the story); epicman absorbs the paperwork through the future story batch-preparation, which needs a measure usable to prepare a batch (OQ-ACTIONAUDIT-2 of the story).

Verified in the sources (read-only, 2026-11-01):

- Two sessions of `<claude-config>` carry actions on 2026-10-31: `0458abfe` (the one the story describes: `designman update` ×2, `epicman update` ×7, `storyman update` ×8, 3 `boss` runs) and `1eb5c74b` (`storyman refine` ×4, one `epicman update`). `0458abfe` is still live: it runs on 2026-11-01 and launched the boss run that produced this brainstorm.
- In `0458abfe` the main agent wrote the Resolutions, the APPROVED status and the ROADMAP item with shell commands (`sed -i`, `cat >> ROADMAP.md`), not with the Edit tool. Only the Progress block went through Edit.
- An Edit at 07:36 on `ubiquitous-language.md` contains the word `Resolution:` and is a real definition change, not paperwork.
- The main agent used `SendMessage` to pass a precision to a running agent (41 calls across projects).
- `subagents/*.meta.json` carries `agentType`, `parentAgentId`, `spawnDepth`, `description`, never the verb: the verb is read from the prompt of the parent's Agent call.
- Transcript retention is the Claude Code default (no `cleanupPeriodDays` in `settings.json`): the oldest transcript is from 2026-10-03, last cleanup 2026-10-31. `history.jsonl` goes back to 2026-04-14.
- One worktree session is recorded under its own path: `<home>/.herdr/worktrees/mm/epic-swaap`.

## Acceptance Criteria challenge

Verdict per story AC:

- AC-ACTIONAUDIT-1: testable, business language. "Chaque action du workflow" reads as agent calls only; a direct write has no agent nor verb. Reword: every action appears, an agent call with agent and verb, a direct write with its kind (Resolution, Status line, Progress block, ROADMAP item).
- AC-ACTIONAUDIT-2: testable, sufficient. Missing the nested case under boss (proposal below).
- AC-ACTIONAUDIT-3: testable, but binary. It follows OQ-ACTIONAUDIT-3 below: rule-based classification needs a third verdict for what no rule settles.
- AC-ACTIONAUDIT-4: business language, but not reproducible as written. "La session du 2026-10-31" matches two sessions, one of them still growing, and its transcript disappears around 2026-11-30 (OQ-ACTIONAUDIT-5). Reword: "Given the period 2026-10-31 of project `<claude-config>`". It also only passes if shell writes are read (proposal below).
- AC-ACTIONAUDIT-5: testable once OQ-ACTIONAUDIT-4 sets what batch-preparation absorbs. "Combien `storyman update <epic> [Bn]` couvre déjà" is read from the UL: that mode runs one update per story carrying a filled Resolution, so it covers the paperwork `storyman update` on stories of an epic, never an epic or a design fold.
- AC-ACTIONAUDIT-6: right content, four scenarios under one Given. Split into four Given/When/Then so each can fail on its own.

Missing business edge cases, proposed to storyman:

- Given a Resolution, a Status line or a ROADMAP item written by the main agent through a shell command, When the period is measured, Then it is an action of the same kind as one written with the edit tool.
- Given an edit of a Compound file whose text only contains the word Resolution (a glossary definition), When the period is measured, Then it is not a paperwork action.
- Given a period whose session transcripts were deleted while its prompts remain in the history, When the period is measured, Then the report names those sessions as not measurable instead of counting zero actions.
- Given one user prompt naming two actions ("bulkman resolve, puis storyman default-locale-at-root"), When it is measured, Then both actions carry the launcher user.
- Given a workflow agent nested in a boss run (boss → `storyman submit` → docman), When it is measured, Then docman's launcher is storyman, the action is counted inside the boss run, and it is never paperwork.
- Given a workflow agent call refused by the permission prompt or interrupted before it ran, When it is measured, Then it is no action.
- Given a utility agent launched by the main agent (naming), When it is measured, Then it appears in no action and no total.
- Given a prompt naming an agent without a verb ("storyman : créer une nouvelle story"), When it is measured, Then the verb is the agent's default mode.

No Business Rule: the story measures Compound's own tooling, not the company's business policy.

---

## 1. Product Role

**Décision (autonome):** a read-only measuring instrument of the Compound routine: it counts the actions run, who launched them, and which are paperwork. It is not a workflow step, not an agent change, and not the input of epicman's batch preparation (OQ-ACTIONAUDIT-6).

**Rationale:** the story wants a baseline and a before/after comparison, not automation.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, operator of Compound across several repos (`<claude-config>`, mm, pyramids, ubuntu-system). Secondary reader: the author of the batch-preparation story, who reads the paperwork cases in the UL.

**Rationale:** the developer of `rb-compound` benefits indirectly, through a routine with less paperwork; he never runs the measure.

---

## 3. Core Problem

**Problème:** after each human answer, the main agent chains updates and writes that carry no idea. Nobody knows their weight, nor how much the existing `storyman update <epic> [Bn]` already covers.

**Décision (autonome):** measure first, absorb later: this story only counts, batch-preparation absorbs.

**Rationale:** without a number, the gain of batch-preparation cannot be shown.

---

## 4. Unique Value Proposition

**Options considérées:**
- Manual count on one session: done once on 2026-10-31, not rerunnable.
- Ask an agent to read the transcripts each time: costly in tokens, verdict varies between runs.
- Rerunnable script with fixed rules: same input, same verdict, comparable before and after.

**Décision (autonome):** the rerunnable script, as decided upstream.

**Rationale:** the before/after comparison is the whole value; it needs a stable verdict.

---

## 5. Functional Scope

In:
- Agent calls of the workflow agents, at any depth, with agent, verb, date, project, session, launcher.
- Direct writes of the main agent on a Compound file, through the edit tool or a shell command: Resolution, Status line, Progress block, ROADMAP item.
- `SendMessage` to a running workflow agent (OQ-ACTIONAUDIT-7).
- Paperwork verdict and its type case; totals of AC-ACTIONAUDIT-5.
- All projects found in the sources, filterable by project.

Out:
- Any change to an agent, the UL during the run, or a source file.
- Utility agents as steps (attached to their workflow parent, otherwise ignored).
- Commits, skills (`commit`, `roadmap`), slash commands: not actions.
- Cost in tokens or time per action.

**Décision (autonome):** the scope above.

**Rationale:** it is the story's definition of an action, plus the shell writes the reference session actually used.

---

## 6. Core Features

### Feature: action extraction

**Capability:** reads the prompts, the Agent and SendMessage calls, the subagent metadata and the main agent's writes, and lists one action per line with agent or write kind, verb, date, project, session.

**Acceptance Criteria:** AC-ACTIONAUDIT-1, AC-ACTIONAUDIT-6 (from the story)
- Proposed to storyman: Given a Resolution written through a shell command, When measured, Then it is an action like one written with the edit tool.
- Proposed to storyman: Given a refused or interrupted agent call, When measured, Then it is no action.
- Proposed to storyman: Given a prompt naming an agent without a verb, When measured, Then the verb is the agent's default mode.

**Test Approach:** unit tests on small synthetic transcripts built on the real shapes (one per case), never a copy of a real transcript.

---

### Feature: launcher attribution

**Capability:** gives each action one launcher: user, main agent, boss, or the workflow agent that chained it.

**Acceptance Criteria:** AC-ACTIONAUDIT-2, AC-ACTIONAUDIT-6 (from the story)
- Proposed to storyman: Given one prompt naming two actions, When measured, Then both carry the launcher user.
- Proposed to storyman: Given boss → `storyman submit` → docman, When measured, Then docman's launcher is storyman, counted inside the boss run.

**Test Approach:** unit tests on synthetic sessions with nested `parentAgentId` chains and with AskUserQuestion answers (OQ-ACTIONAUDIT-9).

---

### Feature: paperwork classification

**Capability:** tags each action launched by the user or the main agent as paperwork or not, with the type case that classifies it, and the batch-preparation label (OQ-ACTIONAUDIT-4).

**Acceptance Criteria:** AC-ACTIONAUDIT-3, AC-ACTIONAUDIT-4 (from the story)
- Proposed to storyman: Given an edit whose text only contains the word Resolution, When measured, Then it is not paperwork.

**Test Approach:** one unit test per type case and per non-paperwork reason; a manual replay on the period 2026-10-31 of `<claude-config>` while its transcripts exist, compared to the story's list.

---

### Feature: totals

**Capability:** paperwork count, its share of manual actions, how much batch-preparation would absorb, how much `storyman update <epic> [Bn]` already covers; sessions not measurable are named.

**Acceptance Criteria:** AC-ACTIONAUDIT-5 (from the story)
- Proposed to storyman: Given a period whose transcripts were deleted, When measured, Then the report names those sessions as not measurable.

**Test Approach:** unit test on the totals of a fixture whose expected counts are written by hand.

---

## 7. Critical Edge Cases

Covered by the proposals of the AC challenge. Two more sorted as decisions: a session crossing midnight (OQ-ACTIONAUDIT-10), a worktree session (OQ-ACTIONAUDIT-8).

**Décision (autonome):** the reference period is a day of one project, not a session, so a live session never moves the expected result of AC-ACTIONAUDIT-4.

**Rationale:** `0458abfe` keeps growing while this story runs.

---

## 8. Non-Functional Constraints

- Privacy: the transcripts hold private prompts of every project. The report carries no prompt text, only agent, verb, kind, launcher, project, verdict. Test fixtures are synthetic.
- Read-only: no source is opened for writing.
- Determinism: same sources, same report, sorted by date.
- Retention: transcripts older than about 30 days are gone (OQ-ACTIONAUDIT-5).
- Performance: about 600 MB of transcripts today across projects; a streaming single pass per run, filtered by period and project, no index.

**Décision (autonome):** the constraints above.

**Rationale:** `<claude-config>` is a git repo, and the report and fixtures are the only files that may reach it.

---

## 9. External Dependencies

- Claude Code's local files: `history.jsonl`, `projects/<project>/<session>.jsonl`, `subagents/agent-*.meta.json`. Undocumented formats, owned by Anthropic.
- boss's `decisions-and-questions.md` (Compound-owned).
- Runtime: the tool in place for Compound scripts is TypeScript on Node (`code/bulker/`); designman picks it in the design.

**Décision (autonome):** no third-party library beyond what bulker already uses.

**Rationale:** JSON lines need no parser beyond the standard library.

---

## 10. Major Risks

- Format drift: a Claude Code update changes the transcript shape and the measure silently counts zero. Mitigation: a session whose lines cannot be read is reported as not measurable, never as empty.
- Lost baseline: the reference transcripts vanish before batch-preparation ships (OQ-ACTIONAUDIT-5).
- Misclassification: a rule tags a real idea as paperwork, or the reverse (OQ-ACTIONAUDIT-3).
- Shell writes: the command text of a `sed` or a heredoc must be parsed to find the file and the written kind; an unusual command escapes the rules.

**Décision (autonome):** accept the last risk; an unrecognised shell write on a Compound file is listed as an action to review rather than dropped.

**Rationale:** the reference session shows a handful of shapes (`sed -i '<line>s/…/'`, `cat >>`), enough for rules.

---

## 11. Boundaries

The story crosses one boundary, new. It reads files, it exposes no library API, and no Compound agent depends on it (OQ-ACTIONAUDIT-6). Single block: no figure.

### CLI API of app `action-audit` — new

Client code: Nicolas, from a shell or a Claude Code session.

- Location: with Compound, beside `code/bulker/`; designman fixes the directory.
- Invocation: a period (start and end day), optionally a project path. Option names decided by the design.
- Exit codes, by role: success; bad arguments; no source readable for the period.
- Stdout: one Markdown report. A line per action (date, project, session, agent and verb or write kind, launcher, paperwork verdict and type case or reason, batch-preparation label), then the totals of AC-ACTIONAUDIT-5, then the sessions not measurable.
- Reads, never writes: the sources of §La mesure of the story.

Dependency direction: `action-audit` → Claude Code's local files and boss logs. Nothing depends on `action-audit`.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update action-audit avec brainstorm`: reword AC-1 (direct writes carry their kind), AC-4 (the period 2026-10-31 of `<claude-config>`), split AC-6 into four scenarios, add the proposed edge cases, add shell writes and `SendMessage` to §La mesure, fold the signed decisions.
- Arbitrate OQ-ACTIONAUDIT-3 to 6, directly or through `bulkman compound-plugins-epic`.
- `designman action-audit`: location beside `code/bulker/`, option names, exit codes, the rule table per type case.
- Documentation at submit: the glossary entries are English (`action`, `paperwork`, with `paperasse` under Writing in French), delivered by epicman as registrar of `ubiquitous-language.md`.
- Run the measure on 2026-10-31 before 2026-11-30, while the transcripts exist.
