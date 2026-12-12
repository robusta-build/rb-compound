---
feature: run-trace
infix: RUNTRACE
---
# Brainstorm : la trace d'un run de `boss`

Participants: bsman (autonomous)
Source: [run-trace.story.md](run-trace.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-RUNTRACE-1: testable, business wording. Sufficient for a normal agent; a resumed agent is covered by AC-7. Keep.
- AC-RUNTRACE-2: testable. "Distinguable" for a refused or late report needs a visible discriminant on the line; the AC does not say which, designman decides. Keep.
- AC-RUNTRACE-3: testable. Mixes two moments (report required, turn end) in one Then; acceptable. Keep.
- AC-RUNTRACE-4: testable for 143 and the 180 s background switch. The third case (a process left behind after its agent ended) is the hardest to observe and has no stated detection moment. Keep, see Gap-RUNTRACE-1.
- AC-RUNTRACE-5: testable. Windows case is explicit. Keep.
- AC-RUNTRACE-6: testable, but "le harness crée l'identifiant au démarrage de `boss`" is a mechanism, not an outcome. Business form: all artifacts of one run share one id. Keep, see Gap-RUNTRACE-2.
- AC-RUNTRACE-7: a bundle of seven cases under one ID; each is testable but a failure does not say which. Proposal to storyman: split into one AC per case, or keep as a checklist of scenarios.

Business edge cases proposed to storyman:

- Given a run whose session is killed, When the journal is read, Then an agent start without end is read as "unknown end", never as still running.
- Given two `boss` runs in the same project at the same time, When both write `.harness-state.json`, Then each run keeps its own id and none overwrites the other.
- Given a `boss` session resumed the next day, When it continues, Then it keeps the id of the run it resumes, and a new `boss` gets a new id.
- Given a sub-agent launched by a sub-agent, When its start is journaled, Then its parent is the launching sub-agent, not the main session.
- Given a late report refused after its agent ended, When the decision line is written, Then it still carries the `agentId` of that agent, so the report can be matched.
- Given a test run started by an agent that is itself resumed, When the duration is computed, Then it covers the test run only, not the agent's lifetime.

---

## 1. Product Role

**Problème:** the audit journal tells what the user did, not what the harness did during a run.

**Décision (autonome):** run-trace is a diagnostic extension of the audit journal: it records what happened in a `boss` run. It is not a monitoring tool, not a dashboard, not a fix for the refusals it makes visible.

**Rationale:** the story states it fixes nothing; keeping the role to "give the means to see" keeps the scope small.

---

## 2. Target Audience

**Décision (autonome):** one persona, Nicolas, debugging an autonomous run afterwards, comfortable with `jq` on JSONL. No other human reads it.

**Rationale:** no viewer is built, the story says each exploits the JSONL with its own tools.

---

## 3. Core Problem

**Problème:** understanding why two stories blocked in a 178-agent run takes transcripts and scripts. Reports lack parent and origin, `.runs/` lacks the refusal reason, nothing says who was still running.

**Décision (autonome):** the problem is the missing link between agent, parent, decision and run, not the lack of raw data.

**Rationale:** the transcripts are complete; what is missing is an index with causes.

---

## 4. Unique Value Proposition

**Options considérées:**
- Read the transcripts with better scripts: no code in the plugin, but slow and fragile.
- Enrich `.harness-reports/`: but the story keeps them untouched and they cannot hold decisions.
- Extend the audit journal: one place, one activation key, one privacy rule.

**Décision (autonome):** extend the audit journal.

**Rationale:** a single timeline across agents, decisions and shell, joined by the run id.

---

## 5. Functional Scope

**Décision (autonome):** in: agent start/end, hook decisions, running agents, shell calls with hash, test runs with load, run id. Out: any fix of `SubagentStop` refusals, wait loops, a viewer, a summary command, log rotation, reading old journals.

**Rationale:** matches the story's "Ce que la trace couvre" and its explicit non-goals.

---

## 6. Core Features

### Feature: Agent lifecycle lines

**Capability:** a start line and an end line per agent, with parent and origin call; a resume adds a start line.

**Acceptance Criteria:** AC-RUNTRACE-1, AC-RUNTRACE-7 (resumed agent, no parent)
- Proposed to storyman: Given a killed session, When the journal is read, Then a start without end reads as unknown end.

**Test Approach:** Go unit tests on the hook with canned `SubagentStart` and `SubagentStop` payloads, including a resumed `agentId`; one replay test of a full start/end/resume sequence.

---

### Feature: Hook decision lines

**Capability:** each block or refusal of a guard writes event, guard name, reason, and a discriminant for a refused or late report.

**Acceptance Criteria:** AC-RUNTRACE-2
- Proposed to storyman: Given a late report refused after its agent ended, When the line is written, Then it carries that agent's `agentId`.

**Test Approach:** table test over every guard in `atw.go` and `report.go`: each refusal path yields one line with a non-empty reason.

---

### Feature: Running agents

**Capability:** at a required report or a turn end, the line lists active agents (id, type, status) and the agent type of background tasks, without command or description.

**Acceptance Criteria:** AC-RUNTRACE-3, AC-RUNTRACE-7 (no `background_tasks`)
- Proposed to storyman: Given a payload with an unknown field in `background_tasks`, When the line is written, Then only the four kept fields appear.

**Test Approach:** unit tests on payloads with and without `background_tasks`; a privacy assertion that no forbidden field leaks (secret-like strings in the input never reach the output).

---

### Feature: Shell lines

**Capability:** category, command SHA-256, duration, exit code (143 included), switch to background at 180 s, left-behind process.

**Acceptance Criteria:** AC-RUNTRACE-4
- Proposed to storyman: Given an identical command run twice, When both lines are written, Then they carry the same hash, which lets Nicolas count repeats.

**Test Approach:** unit tests for category and hash, a privacy test that the command text is absent; the left-behind process only by an integration test on Mac and Linux (see Gap-RUNTRACE-1).

---

### Feature: Test runs and load

**Capability:** a line for the `tests` category with duration, active agents count and load average (Mac, Linux; absent on Windows).

**Acceptance Criteria:** AC-RUNTRACE-5
- Proposed to storyman: Given the load cannot be read, When the line is written, Then the field is absent and the line is still written.

**Test Approach:** unit tests with an injected load reader per OS; the Windows case by a build-tag or an injected "unsupported" reader.

---

### Feature: Run id

**Capability:** one id created at the start of `boss`, carried by `.harness-state.json`, the written reports and the journal.

**Acceptance Criteria:** AC-RUNTRACE-6, AC-RUNTRACE-7 (outside `boss`, empty)
- Proposed to storyman: Given two `boss` runs at once in one project, When both run, Then each keeps its own id.

**Test Approach:** integration test: create the id, run two agents, check the same id in state, both reports and the journal, and the join by `agentId`.

---

## 7. Critical Edge Cases

**Décision (autonome):** the edge cases are the proposals listed in the Acceptance Criteria challenge: killed session, concurrent runs, resumed run, nested agents, late report, test duration under a resumed agent.

**Rationale:** they are business situations the AC miss; none is an input-validation error.

---

## 8. Non-Functional Constraints

**Décision (autonome):**
- Privacy: no prompt, commit message, command text or description; the SHA-256 is the only trace of a command.
- Safety: a write failure never changes a hook decision, and the hook stays fast; disabled audit costs one config read.
- Volume: a run of about 200 agents gives a few thousand lines, no rotation beyond the monthly file.
- Portability: Mac, Linux, Windows; load average is the only OS-dependent field.

**Rationale:** all constraints come from the story and `audit-journal`.

---

## 9. External Dependencies

**Décision (autonome):** Claude Code hook payloads (`SubagentStart`, `SubagentStop`, `Stop`, `PostToolUse`), including the undocumented-in-practice `background_tasks` field; the OS for load average; `audit-journal` (journal, key, privacy). No network.

**Rationale:** the payload shape is the main uncertainty, hence the empty-list rule of AC-7 and the four-field rule.

---

## 10. Major Risks

**Décision (autonome):**
- Payload drift: a Claude Code update changes `background_tasks`; the empty-list tolerance limits the damage.
- Journal noise: too many lines hide the signal; one `kind` per concern and the run id make filtering easy.
- Hash misread as safe: a short command is guessable from its SHA-256; acceptable for a local journal off by default.
- Left-behind process detection is costly and platform-dependent (Gap-RUNTRACE-1).

**Rationale:** none blocks the MVP; the first two are mitigated by design, the last needs an arbitration.

---

## 11. Boundaries

One module changes: the CLI API of `go` (`rbc`). No new module.

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  boss = external 'rbc:boss'
  go = module 'go (rbc)' {
    #modified
    description 'run-trace'
  }
  claudeCode -> go 'CLI'
  boss -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, which calls `rbc hook`, and `rbc:boss`, which asks the harness for a run id at start.

```
rbc hook         existing events SubagentStart, SubagentStop, Stop, PreToolUse,
                 PermissionDenied: now also write lines to rbc-audit/<AAAA-MM>.jsonl
                 PostToolUse (registered by audit-journal): shell and test lines
                 new kinds: agent (start|end), decision, running, shell, test
                 fields run and agentId filled
rbc run start    new, proposed: creates the run id, writes it into .harness-state.json, prints it
```

Existing code: the hook package (`go/internal/hook`: `event.go` already reads `background_tasks`; `atw.go` holds the guards table; `report.go` the report guards; `push.go` the `PermissionDenied` journal) and the harness package (`go/internal/harness/state.go`). Dependencies go one way: the hook package calls the journal writer of `audit-journal` and reads the harness state; nothing depends on `rbc`.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update run-trace with brainstorm`: take the AC-RUNTRACE-7 split proposal, the six edge cases, and resolve the entries above; amend `audit-journal` for Gap-RUNTRACE-3.
- `rbc:designman` on `run-trace`: names of kinds, fields, hooks, and the `rbc run start` command.
