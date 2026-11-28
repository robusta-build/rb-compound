---
lastUpdate: '2026-11-18'
infix: PLUGINROLLOUT
---
# Brainstorm: plugin-rollout

**Participants:** bsman (autonomous)
**Source:** [plugin-rollout.story.md](plugin-rollout.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

The four entries of the story are decided by boss atw and not folded yet; this brainstorm follows their Propositions: removal in one commit after submit's closing commit (Gap-PLUGINROLLOUT-1), `<claude-config>` glossary reduced to its apps' terms with a pointer to the glossary of `compound-routine` (Gap-PLUGINROLLOUT-2), a sweep pass reading an absent `<claude-config>` copy prints SKIP (Gap-PLUGINROLLOUT-3), `code/bulker` leaves with the removal (OQ-PLUGINROLLOUT-4).

## Acceptance Criteria challenge

Verdict per AC:

- AC-PLUGINROLLOUT-1: testable, but its When needs live sessions on both sides, eight at least (four documents, plugin and `<claude-config>`), and the reference side must run before the removal commit. Those comparisons already exist: roleplan-runs P1, P2, P4 (epic, story, brainstorm) and rolebuild-runs D1 (design) compare header keys, status token, sections and entry verdicts side by side, green in B4. Since then, parity can only drift through a template, the open-question grammar or a method skill, which a static diff catches. Proposed rewording below; the live replay stays optional.
- AC-PLUGINROLLOUT-2: testable by listing. `bulk` has no skill in the plugin: its equivalent is `designman-method/references/bulk.md`, which the AC should name. It is silent on kept files that point to removed ones (`commands/docs.md` launches docman, `business-rules.md` points to `skills/business-rule/SKILL.md`): edge case 3.
- AC-PLUGINROLLOUT-3: testable by reading, sufficient for what the skill carries. It does not say what happens to the sections it does not name (Vocabulary, acronyms, the phone arbitration of `psh`, `@RTK.md`): OQ-PLUGINROLLOUT-7.
- AC-PLUGINROLLOUT-4: testable, sunny-day only. A session where the hook did not inject (no Node, hooks disabled) must still load the skill: edge case 1. The live start-with run of `bootstrap-sweep.test.sh` already runs hooks off and expects one Skill call.
- AC-PLUGINROLLOUT-5: testable. « le dernier » reads ambiguous over two repositories: the removal only exists in `<claude-config>`, and the plugin commits precede it. Proposed rewording below. The full revert also depends on where the `CLAUDE.md` slimming lands: OQ-PLUGINROLLOUT-6.
- AC-PLUGINROLLOUT-6: testable by static checks, a list of guards. It keeps action-audit in `<claude-config>` but not working: its hook ignores `rb-compound:<agent>`, so the hand-off « first measure of model and effort in the journal » would read nothing (Gap-PLUGINROLLOUT-5, edge case 4).

Rewordings proposed to storyman:

- AC-PLUGINROLLOUT-1: Given the plugin's templates, open-question grammar and method skills at the story's last plugin commit, and the `<claude-config>` copies at the commit before the removal, When their header lines, status values and entry fields are compared, Then they match; the side-by-side runs of B4 (epic, story, brainstorm, design) replay on demand before the removal.
- AC-PLUGINROLLOUT-5: Given the story delivered, When the history of both repositories is read, Then the removal is one commit, the last of `<claude-config>`, after the plugin commits and submit's closing commit; `git revert` undoes it whole; no `<claude-config>` agent was modified before it; the sweeps of B1 to B5 stay green at that commit.

Business edge cases proposed to storyman:

1. Given a session where the hook did not inject `compound-routine` (no Node on the PATH, hooks disabled), When Nicolas types `/rb-compound:start`, Then the command loads the skill once with the Skill tool, then runs `nxt`.
2. Given the removal commit reverted, When Nicolas opens a new session, Then the `<claude-config>` agents, skills, templates, `/start`, `/record-rule` and the routine of `CLAUDE.md` are back as before the story (OQ-PLUGINROLLOUT-6).
3. Given the removal commit, When the kept files of `<claude-config>` are searched for a removed path or a bare removed agent to launch, Then only `features/`, `__done/` and the decisions log name them; `/docs` launches `rb-compound:docman`, `business-rules.md` points to `rb-business-rules:business-rule`.
4. Given the plugin installed, When `rb-compound:storyman` is launched or bulkman runs its `bulker.mjs`, Then the action-audit journal writes the same line as for the `<claude-config>` storyman and `bulker` (Gap-PLUGINROLLOUT-5).

---

## 1. Product Role

**Problème:** Compound lives in two copies, `<claude-config>` and `rb-compound`, and `CLAUDE.md` contradicts the agents on two points (IMPLEMENTED, `bulkman resolve`) and on pmf (D190).

**Décision (autonome):** The story is a cutover, not a feature: it finishes three plugin leftovers, slims `CLAUDE.md`, reduces the glossary, then deletes the `<claude-config>` copies in one revertable commit. It is not the install (hand-off), not a port of anything back to `<claude-config>` agents, not the publication (B8).

**Rationale:** The value is the single copy; everything else in the story only makes the deletion safe.

---

## 2. Target Audience

**Décision (autonome):** One persona, Nicolas, on three machines; macOS is the only one the agents can touch. His other projects are indirect users: they lose the `<claude-config>` agents too and get Compound back only through the plugin install.

**Rationale:** The plugin is installed in no real config today; every session of Nicolas, Compound or not, reads the slimmed `CLAUDE.md`.

---

## 3. Core Problem

**Problème:** Two copies diverge (D164 already showed it on the glossary), every fix lands twice (OQ-SKELETON-5), and the session context mixes `CLAUDE.md`'s routine with the injected `compound-routine`, which disagree.

**Décision (autonome):** Solve divergence by deletion, not by sync: after the story, a Compound fix has one place, `rb-compound`.

**Rationale:** Sync tooling would keep the second copy alive for no reader.

---

## 4. Unique Value Proposition

**Décision (autonome):** One source per behaviour: the plugin for the routine and the agents, `CLAUDE.md` for the personal conversation habits, `<claude-config>/ubiquitous-language.md` for the terms of the `<claude-config>` apps.

**Rationale:** Each file then has one owner and one reason to change.

---

## 5. Functional Scope

**Décision (autonome):** In:

- plugin `rb-compound`: `/rb-compound:start` loads `compound-routine` only when the hook did not inject it; README bullet and `/start` paragraph corrected; the two plugin-glossary lines.
- `<claude-config>`: `CLAUDE.md` slimmed; glossary reduced; action-audit reads plugin agent names (Gap-PLUGINROLLOUT-5); sweep passes SKIP on absent copies; the removal commit with `code/bulker`, `/docs` retargeted, the dead `!templates/` line of `.gitignore` dropped.

Out: install, push, repository creation and visibility (OQ-COMPOUNDPLUGIN-18 stays unwritten), Windows and Linux runs, `npm uninstall -g @robusta/bulker`, deleting the untracked `RTK.md` or the `rtk` binary, `storyman done` of any story, `skills/humanize`.

**Rationale:** Every out item touches state outside the two repositories or belongs to Nicolas.

---

## 6. Core Features

### Feature: Plugin leftovers

**Capability:** `/rb-compound:start` skips step 2 when the context holds the hook's line `rb-compound:compound-routine is loaded below`; README and plugin glossary say what is in place.

**Acceptance Criteria:** AC-PLUGINROLLOUT-4
- Proposed to storyman: edge case 1 (no hook, one load).

**Test Approach:** Static: `commands/start.md` names the hook's line as its condition. The B5 sweeps that pin the old step 2 are adapted, as D171 allowed when the change requires it. Optional live: one `claude -p --plugin-dir` run hooks on, no Skill call naming `compound-routine` (the `no_routine_load` helper of `sessionhook-sweep.test.sh`); the hooks-off case is already the start-with run of `bootstrap-sweep.test.sh`.

---

### Feature: Slim `CLAUDE.md`

**Capability:** `CLAUDE.md` keeps the personal habits and loses what `compound-routine` carries; `@RTK.md` leaves with it, rtk being retired from the config.

**Acceptance Criteria:** AC-PLUGINROLLOUT-3 (OQ-PLUGINROLLOUT-6 and 7 for the commit and the unnamed sections)

**Test Approach:** Static sweep: absent strings (the seven words, §nxt behavior, §Epic Routine, §Story Routine, §PMF, the boss exception, `@RTK.md`), present strings (`wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`, the style, environment and memory headings), no line pairing IMPLEMENTED with another step than `storyman submit`.

---

### Feature: Reduced `<claude-config>` glossary

**Capability:** Keeps the terms of the `<claude-config>` apps (`action`, `interruption`, `launcher`, among others) and points to `compound-routine/references/ubiquitous-language.md`; docman's two corrections land first, in both copies.

**Acceptance Criteria:** AC-PLUGINROLLOUT-6 (glossary clause)

**Test Approach:** Static: the three action-audit terms present, the pointer present, no Compound section left. Pass 7 of `bootstrap-sweep.test.sh` compares the two glossaries and turns red on a reduced file: OQ-PLUGINROLLOUT-9.

---

### Feature: Parity before removal

**Capability:** Proves that the plugin writes the same document shape as the `<claude-config>` agents before those disappear.

**Acceptance Criteria:** AC-PLUGINROLLOUT-1 (rewording proposed above)

**Test Approach:** Static diff of header lines, status values and entry fields between the plugin's `assets/` templates, open-question skill and method skills, and the `<claude-config>` templates and skills, at the commit before the removal. Optional live: roleplan-runs P1 P2 P4 and rolebuild-runs D1, eight sessions, before the removal commit only.

---

### Feature: Action journal sees the plugin

**Capability:** The action-audit hook reads `rb-compound:<agent>` as the bare workflow agent and a `node` call of the plugin's `bulker.mjs` as a `bulker` run; the journal format stays `v: 2`.

**Acceptance Criteria:** none in the story
- Proposed to storyman: edge case 4.

**Test Approach:** action-audit unit tests (`hook.spec.ts`) with a plugin-prefixed `subagent_type` and a `node …/bulker.mjs resolve <epic>` Bash line.

---

### Feature: Sweeps after the removal

**Capability:** Each B1 to B5 pass that reads an absent `<claude-config>` copy prints SKIP; the rest runs; the full pass replays on its story's commit.

**Acceptance Criteria:** AC-PLUGINROLLOUT-5 (sweeps clause)

**Test Approach:** Run every static sweep of the epic on a throwaway copy of `<claude-config>` with the removal applied, before the real removal commit; again after it. Live runs not replayed.

---

### Feature: The removal commit

**Capability:** One commit, after submit's closing commit, deletes the thirteen agents, the seven shared skills, `brainstorm`, `bulk`, `commit`, `business-rule`, the three templates, `commands/start.md`, `commands/record-rule.md`, `code/bulker`, the Compound entries of the glossary; retargets `/docs` to `rb-compound:docman` (OQ-PLUGINROLLOUT-8); drops `!templates/` from `.gitignore`; leaves `skills/humanize` unstaged.

**Acceptance Criteria:** AC-PLUGINROLLOUT-2, AC-PLUGINROLLOUT-5, AC-PLUGINROLLOUT-6
- Proposed to storyman: edge cases 2 and 3.

**Test Approach:** Git checks: one commit touching the listed paths only (plus `CLAUDE.md` per OQ-PLUGINROLLOUT-6), `git revert --no-commit` on a throwaway clone restores the parent tree byte for byte; `git diff --cached` never lists `skills/humanize/SKILL.md`; a grep of kept files for removed paths (edge case 3); a grep of `rb-compound` for `permissionMode`, `rtk`, `Rooftop`, `Route:` and renamed agents.

---

## 7. Critical Edge Cases

**Décision (autonome):** The four edge cases of the AC challenge are the ones that matter. The others are covered by an AC or a decided entry: the story's own submit runs on the `<claude-config>` agents before the removal (Gap-PLUGINROLLOUT-1), `storyman done` replays sweeps after the merge (Gap-PLUGINROLLOUT-3), the uncommitted humanize change (AC-PLUGINROLLOUT-6).

**Rationale:** Each retained case is a situation Nicolas meets in a real session after the cutover.

Behaviour of a session without the plugin, after the removal: `nxt`, `wk`, `lgtm` read as ordinary words, no Compound agent answers, `/start` and `/record-rule` do not exist. The story accepts it; edge case 3 makes sure nothing in `<claude-config>` claims otherwise.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Reversibility: every deletion inside git, one revert away; nothing deleted outside a repository (`RTK.md`, the `rtk` binary and the global `bulker` link stay hand-offs).
- Cost: static checks are the acceptance; each live run is named optional and runs, if at all, before the removal commit.
- Safety of the running session: the removal is the last write; the session and its subagents already loaded the `<claude-config>` agents.
- Plugin rules kept: sonnet, Edit for writing agents, no `permissionMode`, no `rtk`, no Rooftop, no `Route` value, no renamed agent.

**Rationale:** Nicolas's daily tool is the system under change; the rollback path must not depend on the plugin.

---

## 9. External Dependencies

**Décision (autonome):** Claude Code's plugin loader (prefixed names, `--plugin-dir`), Node 20.11+ for the hook and `bulker.mjs`, git. Install path recommended for the hand-off: `claude plugin marketplace add ~/code/robusta/rb-compound`, then `claude plugin install rb-compound@robusta-build`, same for `rb-business-rules@rb-business-rules`; a local-path marketplace needs no push.

**Rationale:** The local path lets Nicolas install on macOS right after the removal, without waiting for the push or OQ-COMPOUNDPLUGIN-18.

---

## 10. Major Risks

**Décision (autonome):**

- Other machines: pulling the merged `<claude-config>` on Windows or Linux before `rb-compound` reaches them removes Compound there. Recommendation: merge the epic branch of `<claude-config>` only once `rb-compound` is reachable from those machines.
- A sweep red after the removal commit would need a commit after the « last » one. Mitigation: rehearse the removal on a throwaway copy and run every sweep before the real commit.
- A blind journal after the cutover (Gap-PLUGINROLLOUT-5).
- A main session between the `CLAUDE.md` slimming and the plugin install knows no routine (OQ-PLUGINROLLOUT-6).
- Stale prose outside the docs plan: `business-rules.md` line 5, the « Used by » line of `code/rooftop/rooftop-parser/rooftop-parser.archi.md`, the `/start` paragraph of the plugin README. Mitigation: storyman adds them to Documentation updates.
- Bare agent names left in other projects' prose resolve to `rb-compound:<agent>` by description; low.

**Rationale:** Most risks sit in the window between the removal and the install, which only Nicolas closes.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.

          Claude Code: Nicolas                 Claude Code hook events
         │ CLI                │ CLI                     │ CLI
         ↓                    ↓                         ↓
  Compound agents of   app `rb-compound`         app `action-audit`
  `<claude-config>`          [modified]                [modified]
  [modified: removed]         ↑
                              │ CLI
                     command `/docs` of `<claude-config>`
                     [modified]
```

Verified unchanged: `settings.json` (no Compound hook, no rtk hook), `statusline.sh`, `hooks/`, `roadmap.yaml` (module rooftop only).

### CLI API of the Compound agents of `<claude-config>` — modified

Client code: Nicolas's Claude Code.

- Removed: the block of the story, plus the Compound entries of `ubiquitous-language.md`.
- `CLAUDE.md`: loses the routine, the seven words, §nxt behavior, §PMF, the boss exception, `@RTK.md`; the rest per OQ-PLUGINROLLOUT-7.
- `.gitignore`: `!templates/` removed.

### CLI API of app `rb-compound` — modified

- `/rb-compound:start`: reads `README.md`, `ubiquitous-language.md`, `root.archi.md`; loads `compound-routine` only when the hook's line is absent from the context; runs `nxt`. Output unchanged.

### CLI API of command `/docs` of `<claude-config>` — modified

- `/docs [<feature>]`: launches `rb-compound:docman` instead of `docman`. Without the plugin installed, it names the missing agent.

### CLI API of app `action-audit` — modified

Client code: Claude Code's hooks, registered in `settings.json` (unchanged).

- `action-audit hook`: a `subagent_type` `rb-compound:<agent>` of a workflow agent gives the same `call` line as `<agent>`; a Bash line `node <path>/bulker.mjs [resolve] <target>` gives a `bulker` line. Journal `v: 2` unchanged, `summary` unchanged.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `storyman update plugin-rollout avec brainstorm`: fold the four boss atw entries of the story, take the two AC rewordings and the four edge cases, add to Documentation updates the `/start` paragraph of the plugin README, line 5 of `business-rules.md` and the « Used by » line of `rooftop-parser.archi.md`.
- Nicolas: arbitrate Gap-PLUGINROLLOUT-5, OQ-PLUGINROLLOUT-6 and 7 (or `boss atw`).
- `designman plugin-rollout`: commit order (plugin leftovers, action-audit, sweeps, parity, submit, removal), the rehearsal on a throwaway copy, the sweep of the story.
- Hand-offs after the removal commit: install both plugins from the local path, `npm uninstall -g @robusta/bulker`, delete `RTK.md` and the `rtk` binary if wanted, then push, visibility and the Windows and Linux runs.
