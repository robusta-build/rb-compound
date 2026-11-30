---
lastUpdate: '2026-11-19'
infix: LICENSEKEY
---
# Brainstorm: license-key

**Participants:** bsman (autonomous)
**Source:** `features/compound-plugins-epic/license-key/license-key.story.md`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

The project is French (story dated `**Dernière mise à jour :**`): labels follow the French series, the text is English.

---

## Acceptance Criteria challenge

Verdicts per story AC.

- AC-LICENSEKEY-1: testable (before/after snapshot of the project, `CLAUDE.md` and user config), business language. Sufficient. The README half ("tells him how") is a sweep on the README, testable.
- AC-LICENSEKEY-2: testable only with a fixed draw: "never" over N sessions needs a draw that can be forced to always fire. Business language, sufficient.
- AC-LICENSEKEY-3: "environ une session sur 40" is not testable as written: a random draw has no pass/fail threshold. Needs a tolerance (a band over a large run) or a forced draw. The three message contents (free version, noncommercial, link) are testable by string.
- AC-LICENSEKEY-4: testable by running the hook with the network cut and by asserting no socket is opened. Sufficient.
- AC-LICENSEKEY-5: testable (hook exit code 0 with an unreadable license, routine body still injected). "Ralentie" has no threshold: the existing hook timeout of 10 seconds is the only bound.
- AC-LICENSEKEY-6: five cases in one AC; testable, but one failure hides the others. Business language is mixed with implementation ("n'affiche jamais en clair"). Sufficient for the cases listed; the cases below are missing.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a session that starts by `/clear` or by a compaction in a running session, When the hook fires, Then the draw is not replayed (one session, one draw).
- Proposed to storyman: Given a valid number, When the company renews or lets its commercial license lapse, Then the story says whether the plugin can notice it (a number without expiry never lapses).
- Proposed to storyman: Given a developer who works under a commercial license on a laptop and a CI machine, When the plugin starts in a non-interactive session (`claude -p`), Then the reminder is not injected into a pipeline output.
- Proposed to storyman: Given a developer who installed the plugin and never configures anything, When the plugin starts for the first time, Then no prompt blocks the install and the reminder is the only trace.
- Proposed to storyman: Given a plugin update that adds the configuration field, When an existing installation updates, Then the user is not forced to answer before using the plugin.
- Proposed to storyman: Given the reminder is injected, When the user does not see it (context only, no display), Then AC-LICENSEKEY-3 is not met: the story must say who shows the message, the user or the model (see OQ-LICENSEKEY-2).
- Proposed to storyman: Given a number valid in format but unknown to Robusta (a made-up one), When the plugin reads it, Then it is accepted: the story states that the check is a typo guard, not a proof (already in the context section, to move into an AC).

---

## 1. Product Role

**Problem:** The plugin is source-available under PolyForm Noncommercial; commercial users should pay and nothing enforces it.

**Decision (autonomous):** The license number is a courtesy switch: it turns off a reminder. It is not DRM, not an activation, not a feature gate.

**Rationale:** The epic and OQ-COMPOUNDPLUGIN-19 forbid servers; a public repo cannot hold a secret.

---

## 2. Target Audience

**Problem:** Two populations share one install: noncommercial users (free) and commercial users (paying).

**Decision (autonomous):** Target the commercial developer or team lead who pastes a number once. Noncommercial users see at most one reminder in 40 sessions and nothing else.

**Rationale:** The reminder must not degrade the free experience; the paying user wants it gone.

---

## 3. Core Problem

**Problem:** Commercial users have no way to say "I am licensed", and the plugin has no way to remind the others, without touching project files or a server.

**Decision (autonomous):** Solve exactly two things: a local place for the number, and an occasional reminder.

**Rationale:** Anything more (activation, expiry, seats) needs a server, which is out.

---

## 4. Unique Value Proposition

**Decision (autonomous):** For the paying user: one paste, no file in the repo, no account, works offline. For Robusta: a polite, rare reminder with no enforcement.

**Rationale:** Same promise as the epic: nothing blocks, nothing phones home.

---

## 5. Functional Scope

In: configuring the number inside the plugin; local format check; the occasional reminder; the README procedure.

Out: server validation, activation, seat counting, expiry, blocking any function, a command to generate or display the number, telemetry, an in-plugin purchase flow.

**Decision (autonomous):** Scope as above.

**Rationale:** Matches the story; each excluded item needs a server or a state.

---

## 6. Core Features

### Feature: Configure the number inside the plugin

**Capability:** The user gives the number to the plugin, which stores it outside every user and project file.

**Acceptance Criteria:** AC-LICENSEKEY-1 (testable as written)
- Proposed to storyman: Given a plugin update that adds the field, When an existing installation updates, Then nothing asks the user before the plugin works.

**Test Approach:** Snapshot of the project tree, `CLAUDE.md` and `<claude-config>/settings*.json` before and after; sweep of the README for the procedure.

---

### Feature: Read and check the number locally

**Capability:** The hook reads the number, normalises it (trim, case), checks its shape, and classes it valid, absent or refused.

**Acceptance Criteria:** AC-LICENSEKEY-2, AC-LICENSEKEY-4, AC-LICENSEKEY-6
- Proposed to storyman: Given a number valid in format but never issued by Robusta, When read, Then it is accepted (typo guard only).

**Test Approach:** Hook unit tests over a table of inputs (spaces, lowercase, wrong prefix, bad checksum, empty, unreadable); a test asserting that the module imports no network API.

---

### Feature: Occasional reminder

**Capability:** Without a valid number, one session in 40 shows the free-version message; with a refused number, the message says the number is refused and never echoes it.

**Acceptance Criteria:** AC-LICENSEKEY-3, AC-LICENSEKEY-5, AC-LICENSEKEY-6
- Proposed to storyman: Given a `/clear` or compaction in a running session, When the hook fires, Then no new draw.
- Proposed to storyman: Given a non-interactive run, When the hook fires, Then no reminder.

**Test Approach:** The draw takes an injectable random source: forced hit and forced miss for the content and the "never" cases; a large seeded run asserts the rate within a band for the "one in 40" case; exit code 0 asserted with an unreadable license and an unreadable config.

---

## 7. Critical Edge Cases

See the Acceptance Criteria challenge. The ones that change the design: draw on `startup` only, not `clear` or `compact` (the existing matcher is `startup|clear|compact`); display channel of the message; a number without expiry.

**Decision (autonomous):** Draw on `startup` only, read from the `source` field of the hook input; a missing `source` counts as a draw-free case.

**Rationale:** "One session in 40" means one draw per session; the two others are the same session.

---

## 8. Non-Functional Constraints

- Security: the number is never written to logs, stdout, the message or `additionalContext`. Stored where Claude Code stores sensitive plugin options, if available.
- Cost: no network, no dependency, no new process; the hook stays Node 20.11, standard library only.
- Performance: one extra file or environment read; the 10 s hook timeout is untouched.
- Compliance: no personal data collected; nothing is sent anywhere.
- Robustness: the license path is wrapped separately from the routine path. Today any `HookError` sets exit code 1; a license failure must never reach that branch.
- Sonnet: the reminder must not depend on the model relaying it (see OQ-LICENSEKEY-2).

**Decision (autonomous):** As listed.

**Rationale:** AC-LICENSEKEY-4 and -5 turn these into testable rules.

---

## 9. External Dependencies

Claude Code only: the plugin configuration mechanism (a `userConfig`-style field in `.claude-plugin/plugin.json`, exposed to the hook as an environment variable, with a sensitive option) and `${CLAUDE_PLUGIN_DATA}` as the fallback place. The exact names and their availability in the supported Claude Code versions are to be verified by designman with the current documentation; this brainstorm did not verify them.

**Decision (autonomous):** Prefer the plugin configuration mechanism; fall back to a file in the plugin data directory if the mechanism cannot be optional or cannot be set from the CLI.

**Rationale:** The first is the native, documented path and keeps the number out of any file the user manages; the second is the story's other allowed option.

**Options considered:**
- Plugin configuration field: native, can be sensitive; risk of a prompt at install time for everyone.
- File in the data directory: no prompt, but the user must create it by hand and find the directory.

---

## 10. Major Risks

- Product: a reminder shown only in the model context may never reach the user; a reminder that is too visible irritates noncommercial users.
- Technical: the configuration field may prompt every user at install or update; the existing `exit 1` branch may swallow a license failure; the public hook can be edited by anyone, which is accepted.
- Adoption: a number format that Robusta's issuing process cannot produce, or a typo guard that rejects real numbers, turns paying users into reminded users.
- Testing: a random draw hard-wired in the hook cannot be tested.

**Decision (autonomous):** Mitigate by an injectable draw, a license path isolated from the routine path, a lenient normalisation, and a README that states what a number looks like.

**Rationale:** Each risk maps to an AC.

---

## 11. Boundaries

Overview.

```
 Claude Code (client code)
        |
        | CLI: SessionStart hook
        v
 +-----------------------------+
 | app rb-compound [modified]  |
 |  package hooks   [modified] |
 +-----------------------------+
        |                 |
        | reads           | reads
        v                 v
 skills/compound-     plugin configuration
 routine/SKILL.md     (license number)
 (unchanged)           [new, outside user files]
```

Dependencies go one way: the hook reads the routine skill and the configuration; nothing depends on the hook.

### CLI API of package `hooks` in app `rb-compound` — modified

Client code: Claude Code, at `SessionStart`.

Existing: `hooks/hooks.json`, `hooks/session-start.mjs`, run as `node ${CLAUDE_PLUGIN_ROOT}/hooks/session-start.mjs`, stdout one JSON line, exit 0.

Sketch of what changes:

- Input (new): the hook reads the `source` field of the session input to draw only at `startup`.
- Stdout, exit 0: unchanged shape. Without a reminder: byte-identical to today. With a reminder: the text is added through the channel chosen by OQ-LICENSEKEY-2.
- Exit code: a license failure never produces a non-zero exit; the existing routine-failure branch is unchanged.
- Stderr: no number, ever.

Internal sketch, not an API: a `licenseState` (valid, absent, refused), a `readLicense`, a `checkFormat`, a `reminderText`, a `shouldRemind` with an injectable random source.

### Configuration API of plugin `rb-compound` — new

A single optional field "license number", set by the user in Claude Code's plugin configuration, read by the hook. No project file, no `CLAUDE.md`, no user settings file of the user's own.

### Documentation API: `README.md` — modified

Section `## License` extended: how to set the number, a statement that the check is local, the reminder, and that nothing is blocked. The README sweep of plugin-publish, which forbids `license key` and `license number`, is replaced by license-key's own sweep (verifiable from the plugin-publish tests, not an entry).

---

## Open Questions & Gaps

---

## Next Steps

- Run `rb-compound:storyman update license-key avec brainstorm`: fold the proposed edge cases into the AC (draw per session, non-interactive runs, display channel, typo-guard-only), make AC-LICENSEKEY-3 testable (tolerance or forced draw), and delete the folded entries here.
- Human arbitrates OQ-LICENSEKEY-2 to 5 before the design: they fix the display channel, the number format, expiry and the non-interactive case.
- Designman verifies the plugin configuration mechanism against the current Claude Code documentation (field names, optional and sensitive options, environment variable name, prompt at install or update) before writing requirements.
- Hand-off Nicolas: Windows and Linux checks of the hook, and every push or release.
