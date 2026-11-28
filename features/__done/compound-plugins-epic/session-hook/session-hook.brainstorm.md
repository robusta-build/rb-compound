---
infix: SESSIONHOOK
---
# Brainstorm: session-hook

Date: 2026-11-18
Participants: bsman (autonomous)
Source: [session-hook.story.md](session-hook.story.md), epic [compound-plugins.epic.md](../compound-plugins.epic.md), plugin `~/code/robusta/rb-compound` at `e1fb55a`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Claude Code contract checked on 2026-11-18 against code.claude.com/docs/en/hooks and the Claude Code changelog (local CLI 2.1.327):

- `SessionStart` matchers: `startup`, `resume` (`--resume`, `--continue`, `/resume`), `clear`, `compact` (auto or manual), `fork`. It never fires for a subagent (`SubagentStart` does), but it does fire for `claude --agent <name>`, with `agent_type` in its input.
- Only `type: "command"` and `type: "mcp_tool"` run on `SessionStart`; `mcp_tool` is skipped at launch.
- Output: JSON `hookSpecificOutput.additionalContext`, or plain stdout. Either one is capped at 10,000 characters. Above the cap, Claude Code saves the output to a file and puts its path and a 2,000-character preview in context, and Claude is not asked to read the file.
- Exec form (`args` present): `command` is resolved on `PATH` and spawned without a shell. On Windows, it must be a real executable (`.exe`), since `.cmd` and `.bat` cannot be spawned without a shell. Placeholders in `args` need no quoting.
- Shell form (no `args`): `sh -c` on macOS and Linux, Git Bash on Windows, and PowerShell on Windows when Git Bash is absent. In PowerShell, `${CLAUDE_PLUGIN_ROOT}` is rewritten to `${env:CLAUDE_PLUGIN_ROOT}`. The `shell` field (`bash` | `powershell`) is ignored in exec form.
- `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}` and `${CLAUDE_PROJECT_DIR}` are substituted in the hook configuration and exported to the hook's environment. They are not substituted in what the hook prints (bootstrap-skill design, checked 2026-11-17).
- A non-zero exit other than 2, or a program that fails to start, is a non-blocking error: the session starts. `SessionStart` delays Claude's first response until it finishes. The default timeout is 600 s.
- hooks.json has no field that restricts an entry to one OS.

## Acceptance Criteria challenge

Verdicts:

- AC-SESSIONHOOK-1: testable, with two checks. A direct run of the hook script (no quota) proves that the text is injected and the paths resolved. One isolated `claude -p` run proves the knowledge: an answer about `nxt` with no `Skill` call naming `compound-routine`, so the description cannot have loaded the skill. Sufficient.
- AC-SESSIONHOOK-2: testable for `compact` through `--input-format stream-json` with a `/compact` message. Whether `/clear` can be sent to `claude -p` has not been checked: the design checks it on the first live run and falls back to a manual check by Nicolas. Sufficient.
- AC-SESSIONHOOK-3: testable on macOS here, and on Windows and Linux through Nicolas. It leaves out the most common Windows case, Windows with Git Bash, which runs a different shell from Windows without it (proposal below). It also bundles a README check, which is fine.
- AC-SESSIONHOOK-4: testable but not deterministic. One run outside Compound is weak proof, accepted within Nicolas's quota limit. The run uses `sonnet`, the weakest model the plugin must support and the one most likely to apply injected rules too broadly.
- AC-SESSIONHOOK-5: testable statically (no `ANTHROPIC_API_KEY`, `CLAUDE_CODE_EFFORT_LEVEL` or `CLAUDE_ENV_FILE` in `hooks/`) and through the init event (`apiKeySource: "none"`). The wording is too broad: storyman and designman create project files by design. Proposed: "aucun fichier de configuration de l'utilisateur (`CLAUDE.md`, `settings.json`, `<claude-config>`) n'est créé ni modifié, et le hook n'écrit aucun fichier".
- AC-SESSIONHOOK-6: three cases in one AC. The subagent case holds by contract. The disabled-hooks case is the state bootstrap-skill already tested live (no hook, the skill loaded by its description on `nxt`), so it needs no new run. Only the resume case needs a live check: Claude Code docs do not say whether the context injected at startup survives `--resume`.

Missing business edge cases, proposed to storyman:

- Given Windows with Git Bash installed, When a session starts, is cleared or compacted, Then the skill is injected once, with the same text as on the other OSes.
- Given compound-routine at its 1000-word cap and the longest plugin root of the three OSes, When the hook injects it, Then the full text reaches the context, under the 10,000-character cap, and never as a file path with a preview.
- Given a session forked with `--fork-session`, When it starts, Then it behaves like a resumed session: the routine from its origin, no second injection.
- Given `claude --agent rb-compound:boss`, When the session starts, Then its context carries the skill like any main session (OQ-SESSIONHOOK-3).
- Given Superpowers installed beside `rb-compound`, When a session starts, Then both injections coexist: a request outside Compound applies neither rule set uninvited, and a Compound signal still runs the Compound routine.
- Given a machine without the hook's runtime (Gap-SESSIONHOOK-1), When a session starts, Then the session starts with one non-blocking hook notice, and `nxt` still loads the skill through its description.

---

## 1. Product Role

What it is: a single `SessionStart` hook in `rb-compound` that prints `compound-routine` into the context at startup, `/clear` and compaction. What it is not: a hook framework, a carrier for action-audit, notifications, herdr or rtk, a `SubagentStart` injector, an environment setter, or a writer of user files.

**Décision (autonome):** One hook, one event, one program, no other content in `hooks/hooks.json`.

**Rationale:** The inventory found no other Compound hook, and every extra hook listens to every session.

---

## 2. Target Audience

- Nicolas, on macOS (this session), Windows and Linux, with his `<claude-config>` (its own `CLAUDE.md` routine, a herdr `SessionStart` hook) still in place until plugin-rollout.
- Later, any developer who installs the public plugin and has no `CLAUDE.md` routine.
- Agents: main sessions, including `claude --agent rb-compound:<agent>`. Subagents get nothing from this hook.

**Décision (autonome):** Design for the developer with no `CLAUDE.md` routine. Nicolas's machine is the coexistence case.

**Rationale:** The plugin exists to work without Nicolas's `CLAUDE.md`, as AC-SESSIONHOOK-1 states.

---

## 3. Core Problem

**Problème:** A plugin cannot ship a `CLAUDE.md`. Without an injection, a session knows nothing of the routine or of `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm` and `pmf` until a Compound signal makes Claude load the skill through its description, and that load is not reliable on a bare `nxt`. Compaction and `/clear` also drop whatever the session had learned.

**Décision (autonome):** Inject the skill at `startup`, `clear` and `compact`. The skill's description stays the fallback.

**Rationale:** Injection makes the routine present from the first request. Description loading covers the cases where the hook cannot run.

---

## 4. Unique Value Proposition

Install the plugin and Compound works in every session, on three OSes, with no edit to the user's files. The same model as Superpowers, with one difference: the skill bounds itself to explicit Compound calls, so sessions outside Compound behave the same as before.

**Décision (autonome):** The value statement goes into the README hook section, in one sentence.

**Rationale:** The README is the only place a user reads about the hook.

---

## 5. Functional Scope

In:

- `hooks/hooks.json`: `SessionStart`, matcher `startup|clear|compact`, `type: "command"`, synchronous, short timeout.
- One script that reads `skills/compound-routine/SKILL.md`, substitutes `${CLAUDE_PLUGIN_ROOT}` and prints the JSON.
- README: the hook section and a compatibility section.

Out:

- `resume` and `fork` in the matcher (AC-SESSIONHOOK-6, see Risks).
- `SubagentStart`, `CLAUDE_ENV_FILE`, any exported variable, `async`.
- The hooks of `<claude-config>` (action-audit, notifications, `deny-read`, herdr, rtk).
- Any change to `compound-routine` itself, apart from what OQ-SESSIONHOOK-2 adds around it at injection time.

**Décision (autonome):** Scope as listed. `rb-compound.archi.md` ("It has no hook") is updated by archiman at submit, with no line added to the story's plan.

**Rationale:** The matcher and the exclusions come from the epic and the story. The archi file belongs to archiman.

---

## 6. Core Features

### Feature: Injection on the three triggers

**Capability:** At `startup`, `clear` and `compact`, the hook prints `{"hookSpecificOutput": {"hookEventName": "SessionStart", "additionalContext": …}}` with the body of `compound-routine`, its two reference paths resolved against the plugin root.

**Acceptance Criteria:** AC-SESSIONHOOK-1, AC-SESSIONHOOK-2 (from the story)
- Proposed to storyman: the 10,000-character edge case above.
- Proposed to storyman: the `claude --agent` edge case above.

**Test Approach:** A direct run of the script, with no quota cost: the output is valid JSON, `hookEventName` is `SessionStart`, the text equals the `SKILL.md` body with the root substituted, no `${CLAUDE_PLUGIN_ROOT}` is left, and the length stays under 10,000 characters, also with a long fake root that contains spaces and backslashes. Static check of `hooks.json`: event, matcher, type, timeout. Live, isolated as in bootstrap-skill (`--setting-sources project,local --plugin-dir`): one run each for `startup`, `clear` and `compact`.

---

### Feature: Three OSes, one hook file

**Capability:** The same `hooks/hooks.json` runs on macOS, Linux, Windows with Git Bash and Windows without it.

**Acceptance Criteria:** AC-SESSIONHOOK-3 (from the story)
- Proposed to storyman: the Windows with Git Bash edge case above.
- Proposed to storyman: the missing-runtime edge case above.

**Test Approach:** macOS covered by the passes above. On Windows (with and without Git Bash) and on Linux, Nicolas runs the script directly and does one interactive startup, as a hand-off.

The launchers on each OS, as checked against the docs (Gap-SESSIONHOOK-1):

```
SessionStart (startup | clear | compact)
├── run-hook.cmd, shell form
│   ├── macOS, Linux ─────────→ sh runs the bash part ───→ injected
│   ├── Windows + Git Bash ───→ cmd part finds bash ─────→ injected
│   └── Windows, no Git Bash ─→ PowerShell, no bash ─────→ nothing
└── exec form, command + args
    ├── command: sh ──────────→ no sh.exe on Windows ────→ fails there
    ├── command: powershell ──→ absent on macOS, Linux ──→ fails there
    └── command: node ────────→ node on PATH, 3 OSes ────→ injected
```

---

### Feature: Silent outside Compound

**Capability:** The injected text changes no answer to a request that does not call Compound.

**Acceptance Criteria:** AC-SESSIONHOOK-4 (from the story)
- Proposed to storyman: the Superpowers coexistence edge case above.

**Test Approach:** One isolated live run on `sonnet` (a translation): no `Skill` call, and the answer matches none of `story`, `nxt`, `Open Question`, `Gap-`, `OQ-`. Superpowers coexistence is a manual check by Nicolas.

---

### Feature: Hands off the user's machine

**Capability:** No file written, no variable exported, no API key, no change to effort.

**Acceptance Criteria:** AC-SESSIONHOOK-5, AC-SESSIONHOOK-6 (from the story)
- Proposed to storyman: the AC-SESSIONHOOK-5 rewording and the `--fork-session` edge case above.

**Test Approach:** A static sweep of `hooks/`: no `ANTHROPIC_API_KEY`, `CLAUDE_CODE_EFFORT_LEVEL` or `CLAUDE_ENV_FILE`, no write call in the script, no `rooftop`. After the live runs, git status of `<claude-config>` and of the fixture is unchanged. One live `--resume` run after a startup run checks that the routine is still known without a second injection.

---

## 7. Critical Edge Cases

The business edge cases are listed in the AC challenge. Two of them carry most of the risk:

- Truncation: past 10,000 characters, the routine silently turns into a 2,000-character preview. The skill's 1000-word cap leaves room: 6,995 characters today, plus two substituted roots of about 100 characters each. The margin is real but finite.
- Resume: the matcher leaves out `resume` because a resumed transcript should still carry its startup injection. If Claude Code does not replay it, AC-SESSIONHOOK-6 must change (add `resume` to the matcher). The first live resume run settles this.

**Décision (autonome):** Both cases go into the acceptance. The character cap is checked on every run of the script test, not only once.

**Rationale:** Both failures are silent: the session starts and looks fine.

---

## 8. Non-Functional Constraints

- Cost: about 7,000 characters, roughly 2,000 tokens, in every session, Compound or not. Prompt caching covers it after the first turn. This was accepted by the 2026-11-18 decision to inject everywhere.
- Latency: `SessionStart` delays the first response. One Node start and one file read take well under a second. The timeout is set to 10 s instead of the default 600 s, so a stuck hook cannot freeze a session.
- Encoding: the skill has non-ASCII lines (em dashes). Node writes UTF-8 and `JSON.stringify` handles escaping and Windows backslashes. Windows PowerShell 5.1 pipes in the OEM code page, which is a reason against a `.ps1` script.
- Security: the script reads one file inside the plugin root, with no network access, no write and no environment export.
- Isolation: the plugin modifies no user file, `<claude-config>` copies are untouched, and Rooftop is never named.

**Décision (autonome):** Timeout 10 s. The script reads one file and prints one JSON line.

**Rationale:** This is the smallest surface that still runs the same on three OSes.

---

## 9. External Dependencies

- Claude Code: the `SessionStart` contract above, plugin `hooks/hooks.json` and `${CLAUDE_PLUGIN_ROOT}` substitution in `args`.
- The hook's runtime: Node on `PATH` under the Proposition of Gap-SESSIONHOOK-1. That is the Node 20.11 or later that bulkman already requires (`rb-compound.archi.md`, Depends on).
- bootstrap-skill: `skills/compound-routine/SKILL.md` and its fixed reference paths (SUBMITTED).

**Décision (autonome):** No new dependency beyond the runtime that Gap-SESSIONHOOK-1 settles.

**Rationale:** Node is already a dependency of the plugin. Anything else would be a new one.

---

## 10. Major Risks

- Windows without Git Bash (Gap-SESSIONHOOK-1): no launcher works there with nothing installed. If Node is refused as a prerequisite, that case falls back to description loading.
- Resume not replaying the startup context: AC-SESSIONHOOK-6 then requires `resume` in the matcher. Checked by one live run.
- `/clear` not reachable from `claude -p`: AC-SESSIONHOOK-2's clear half becomes a manual check.
- Over-application by `sonnet`: the bounding paragraph carries all of AC-SESSIONHOOK-4. One run is weak proof. OQ-BOOTSTRAP-5 (Nicolas's hand-off) stays the broader check.
- Two routines on Nicolas's machine until plugin-rollout: his `CLAUDE.md` and the injected skill, with bare agent names resolving to `<claude-config>`. This is known and handed to B6.
- Silent truncation if the skill grows: guarded by the script test.

**Décision (autonome):** Accept these risks. Each one has a check or an owner.

**Rationale:** None of them blocks the design. Only the first needs Nicolas.

---

## 11. Boundaries

One new boundary. The hook depends on the skill package `compound-routine` (a file read at a fixed path) and on nothing else. Nothing in the plugin depends on the hook.

The launcher follows the Proposition of Gap-SESSIONHOOK-1.

### CLI API of package `hooks` in app `rb-compound` — new

Client code: Claude Code, on `SessionStart`.

- Registration: `hooks/hooks.json`, event `SessionStart`, matcher `startup|clear|compact`, `type: "command"`, exec form: `command` `node`, `args` the path of the session-start script under `${CLAUDE_PLUGIN_ROOT}/hooks/`, timeout 10 s.
- Input: the hook JSON on stdin, ignored. It reads `skills/compound-routine/SKILL.md` under the plugin root.
- Stdout, exit 0: `{"hookSpecificOutput": {"hookEventName": "SessionStart", "additionalContext": "<compound-routine body, root substituted>"}}`, under 10,000 characters.
- Exit codes: 0 on success, non-zero on an unreadable skill (a non-blocking notice). Never 2.
- It writes no file, exports no variable and does not name Rooftop.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update session-hook avec brainstorm`: fold the AC-SESSIONHOOK-5 rewording and the six proposed edge cases, and wait for Nicolas's Resolution of Gap-SESSIONHOOK-1 before writing the README compatibility line.
- designman: the session-start script, the static sweep, the script test with a long root, and the live passes (startup, clear, compact, one run outside Compound on `sonnet`, one resume), using `${COMPOUND_PERMISSION_MODE:-auto}`, no `rtk` forms, and the isolation from bootstrap-skill. Check `/clear` over `claude -p` and the resume replay on the first live run.
- Hand-off to Nicolas: Windows with and without Git Bash, Linux, Superpowers coexistence, and OQ-BOOTSTRAP-5.
