---
infix: BOOTSTRAP
---
# Brainstorm : bootstrap-skill

Date: 2026-11-17
Participants: bsman (autonomous)
Source: features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-BOOTSTRAP-1: testable and sufficient, in business language. "Claude connaît la routine" becomes observable once the design fixes a short question set asked in the isolated session (what follows a brainstorm, who writes IMPLEMENTED, what `pmf` allows boss, what `atw` changes).
- AC-BOOTSTRAP-2: the loading half is testable (a Skill call shows in the `claude -p` stream output); the answer half is checkable through its three negative markers. Model invocation is not deterministic: one run per request proves little, the design sets the repetitions. What counts as a call to Compound is not defined: OQ-BOOTSTRAP-8.
- AC-BOOTSTRAP-3: the `nxt` half is testable, "au plus trois options" included. The `boss <story>` half is not testable in this story's run: Gap-BOOTSTRAP-6.
- AC-BOOTSTRAP-4: testable by a sweep (header fields, word count, forbidden words). Wording to fix: "ni ne lit hors de la racine du plugin" contradicts the routine itself, which reads the project's documents and git. Proposed: "ni ne lit de consigne hors de la racine du plugin (ni `<claude-config>`, ni un `CLAUDE.md`)". The sweep of AC-ROLEPLAN-4 (`~/`, `rooftop`, `humanize`) applies to the glossary copy too.
- AC-BOOTSTRAP-5: testable from the Read calls of the session. Two gaps in the wording: the command must load the routine skill before running `nxt`, which it defines; the current `/start` line on missing files reads two ways (OQ-BOOTSTRAP-9).
- AC-BOOTSTRAP-6: testable by a diff. The reference is `<claude-config>/ubiquitous-language.md` after role-skills-plan's documentation plan (it rewrites `rb-compound` and adds `role skill`). Some cuts sit inside entries that stay (`roadmap.yaml`, `done is a location`): the clause goes, the entry stays. The glossary is read by designman-method too (OQ-ROLEBUILD-2): "celui que liront les skills de rôle de fixman et de designman".
- AC-BOOTSTRAP-7: four checks in one AC. The first three replay. The last one ("un terme ajouté après cette story est porté dans les deux copies") is a maintenance rule, not a replayable case: proposed to move it to the story's context, citing OQ-SKELETON-5. "n'est qu'un mot ordinaire" is observable as: no plugin file defines it, and the answer cites no Compound rule for it.

Missing business edge cases, proposed to storyman:

- Given a story SUBMITTED whose branch is not merged on the integration branch, When Nicolas types `nxt`, Then the options name the push and merge as Nicolas's action, never `storyman done`.
- Given Resolutions filled in a story or a bulk but not folded, When Nicolas types `nxt`, Then the first routine option is the integration (`storyman update`, or `bulkman resolve` then `storyman update <epic>` for a bulk), before any boss run.
- Given the last batch of an epic finished, When Nicolas types `nxt`, Then it proposes the next unblocked epic read from the epics and git, never from `roadmap.md` (Proposition of Gap-COMPOUNDPLUGIN-20 in compound-plugins.epic.md).
- Given no `pmf on` typed in the session, When boss runs, Then pmf is off: the mode is never inferred. Given `pmf on`, When Nicolas types `nxt`, Then the options name boss and epic files only.
- Given a project with no `features/` and no epic, When Nicolas runs `/rb-compound:start` or types `nxt`, Then the answer says no Compound work is open and proposes writing a story, writing nothing.
- Given `lgtm` typed after a translation, When Claude answers, Then the routine skill is not loaded and `lgtm` keeps its ordinary sense: do what was just discussed.
- Given Nicolas's `CLAUDE.md` and the plugin in the same session, When the two disagree (who writes IMPLEMENTED, what follows `bulkman resolve`), Then the agents run their own contract, as the skill states (Gap-BOOTSTRAP-1).

---

## 1. Product Role

**Problème:** The Compound routine lives in Nicolas's `CLAUDE.md`, which a plugin neither ships nor edits.

**Décision (autonome):** The skill is the routine's carrier inside `rb-compound`: how work moves from epic to `storyman done`, what `nxt` proposes, the pmf mode, the boss commit exception and the words that drive the routine. It is not a personal style guide, not the conversation slang (`wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`), not an agent, and not the injection mechanism (session-hook, B5).

**Rationale:** The epic split already fixes this line (OQ-COMPOUNDPLUGIN-12, decided atw by boss, D112).

---

## 2. Target Audience

**Décision (autonome):** Nicolas first, on macOS, Windows and Linux, in sessions that carry both his `CLAUDE.md` and the plugin until plugin-rollout; then, after plugin-publish, a developer with no `CLAUDE.md` of Compound at all, who learns the routine only from this skill.

**Rationale:** The second persona is the one AC-BOOTSTRAP-1 tests; the first is the one AC-BOOTSTRAP-7 protects.

---

## 3. Core Problem

**Problème:** A machine with the plugin and without Nicolas's `CLAUDE.md` gets agents that know their own method but no session that knows the routine binding them: `nxt` means nothing, `boss atw` means nothing.

**Décision (autonome):** Solve the content only: a short, self-bounded skill and the glossary it carries. Injection waits for session-hook.

**Rationale:** Splitting content from injection lets the content be checked in isolation through model invocation.

---

## 4. Unique Value Proposition

**Options considérées:**
- Ship a `CLAUDE.md` fragment for the user to paste: rejected, the epic forbids touching user files.
- One skill bounded to Compound calls: chosen.

**Décision (autonome):** One skill, loaded only on a Compound call, so a non-Compound session pays no context and receives no Compound rule.

**Rationale:** It is the only form that installs with the plugin and stays silent elsewhere.

---

## 5. Functional Scope

**Décision (autonome):** In: the sections listed in "Ce qui entre, ce qui reste", the glossary copy with its cuts, `/rb-compound:start`, the README update. Out: injection (B5), teaching pmf to boss (B5, Gap-BOOTSTRAP-2), lightening `CLAUDE.md` (plugin-rollout), any agent change, any file of `<claude-config>`.

**Rationale:** The story already draws this line; nothing found in the code moves it.

Where `CLAUDE.md` contradicts an agent, the skill follows the agent (Gap-BOOTSTRAP-1): IMPLEMENTED is written by `storyman submit`; after `bulkman resolve` comes `storyman update <epic> [Bn]` (the contract of bulkman), not `epicman update` as §Epic Routine says. Both go to plugin-rollout's hand-off list.

---

## 6. Core Features

### Feature: Routine skill `compound-routine`

**Capability:** States the routine (epic and batches, story, brainstorm, design, code, submit, done, fix cycle), the `nxt` behaviour, pmf, the boss commit exception, the routine words and acronyms, in 1000 words at most, and says in its first lines that it applies only to Compound calls. Agents are named `rb-compound:<agent>` (role-skills-plan convention).

**Acceptance Criteria:** AC-BOOTSTRAP-1, AC-BOOTSTRAP-3, AC-BOOTSTRAP-4 (from the story)
- Proposed to storyman: the `nxt` edge cases above (unmerged SUBMITTED, unfolded Resolutions, finished epic, pmf, empty project).

**Test Approach:** Static sweep of the skill folder (header fields, word count, forbidden words and paths); `claude -p --plugin-dir <checkout>` in a session isolated from Nicolas's `CLAUDE.md`, with a fixed question set and `nxt` on a throwaway copy of a real epic directory.

---

### Feature: Bounded loading

**Capability:** The skill's description triggers on an explicit Compound signal only (OQ-BOOTSTRAP-8), so non-Compound requests never load it.

**Acceptance Criteria:** AC-BOOTSTRAP-2, AC-BOOTSTRAP-7 (from the story)
- Proposed to storyman: the `lgtm` after a translation edge case above.

**Test Approach:** Same isolated `claude -p` session, three non-Compound requests and `nxt`, each repeated as the design sets; a request passes when no Skill call to `compound-routine` appears and the answer carries none of the three markers.

---

### Feature: Compound glossary as a skill reference

**Capability:** `skills/compound-routine/references/ubiquitous-language.md`, the `<claude-config>` glossary minus the story's cuts, read on demand by the routine and by the role skills of fixman and designman.

**Acceptance Criteria:** AC-BOOTSTRAP-6 (from the story)

**Test Approach:** Scripted diff against `<claude-config>/ubiquitous-language.md`, every differing line mapped to a listed cut; the forbidden-word sweep on the copy.

---

### Feature: `/rb-compound:start`

**Capability:** Reads the project's `README.md`, `ubiquitous-language.md` and `root.archi.md`, loads `compound-routine`, then runs `nxt`. Never reads `<claude-config>`.

**Acceptance Criteria:** AC-BOOTSTRAP-5 (from the story)
- Proposed to storyman: the empty-project edge case above.

**Test Approach:** `claude -p --plugin-dir` on a throwaway project, the Read calls listed from the stream output; `<claude-config>/commands/start.md` checked unchanged by git.

---

## 7. Critical Edge Cases

**Décision (autonome):** The seven cases proposed above, all routine situations: an unmerged SUBMITTED story, unfolded Resolutions, a finished epic, pmf state, an empty project, `lgtm` outside Compound, two contradicting sources in one session.

**Rationale:** The AC cover the sunny `nxt` and the non-Compound requests; these are the states `nxt` actually meets mid-epic.

---

## 8. Non-Functional Constraints

**Décision (autonome):** `SKILL.md` at most 1000 words (OQ-BOOTSTRAP-3), standard header fields only, no `disable-model-invocation`, no path outside the plugin root; cross-skill reads go through `${CLAUDE_PLUGIN_ROOT}`, which Claude Code substitutes in skill and command content. Same text on the three OSes: no shell command in the skill.

**Rationale:** Once session-hook injects it, the skill is paid in every session; the word cap is its cost bound.

---

## 9. External Dependencies

**Décision (autonome):** Claude Code's model invocation of skills (description-driven) and `--plugin-dir`; plugin-skeleton (shipped); role-skills-plan for the `<agent>-method` naming and the `rb-compound:` cross-references; role-skills-build and role-skills-wrap for the agents the routine names; boss-agent and session-hook (B5) after it.

**Rationale:** All are in the epic order; none is external to Nicolas's repos.

---

## 10. Major Risks

- Triggering: a description that loads on too much breaks AC-BOOTSTRAP-2, on too little breaks AC-BOOTSTRAP-3; a bare three-letter `nxt` is a weak signal for model invocation. Mitigation: the trigger list of OQ-BOOTSTRAP-8 written verbatim in the description.
- Isolation of the run: a temporary config directory may not carry the login; then AC-BOOTSTRAP-1 and 2 fall to a manual check, said in the submit report. The design chooses the isolation.
- Two sources in Nicolas's sessions until plugin-rollout: his `CLAUDE.md` still states the two points the skill corrects (Gap-BOOTSTRAP-1); the agents' contracts decide.
- Window inside B4: the routine names `rb-compound:designman`, `tddman`, `fixman` and the wrap agents before role-skills-build and role-skills-wrap ship them. Harmless while the plugin is only loaded by `--plugin-dir` on the epic branch.
- pmf is carried before any agent executes it (Gap-BOOTSTRAP-2), and it is the one mode that lets boss push and merge.

**Décision (autonome):** Accept the risks; the triggering one is handled by OQ-BOOTSTRAP-8, the others are noted for designman and plugin-rollout.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app `rb-compound`, one way, no loop (Gap-BOOTSTRAP-7).

  package `start`       package `hooks`        packages `fixman-method`,
  in commands/ [new]    [new: session-hook]    `designman-method`
                                               [new: role-skills-build]
       │                      │                         │
       │ CLI                  │ CLI                     │ CLI, glossary
       ↓                      ↓                         ↓
  package `compound-routine` in skills/ [new: bootstrap-skill]
```

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code, then any user of the plugin.

- Skill `rb-compound:compound-routine` — new: loaded on a Compound call, preloadable by an agent through `skills:`.
- Command `/rb-compound:start` — new.
- Unchanged: the manifests, the seven shared skills, the role skills of role-skills-plan.

### CLI API of package `compound-routine` in app `rb-compound` — new

Client code: the session (model invocation), package `start`, package `hooks` (B5, injects `SKILL.md`), the role skills of fixman and designman (glossary).

- `SKILL.md`: the routine, `nxt`, pmf, the boss commit exception, the routine words and acronyms.
- `references/ubiquitous-language.md`: the Compound glossary, read by path from `${CLAUDE_PLUGIN_ROOT}`.
- `references/progress.md`: the `## Progress` block grammar, if Gap-BOOTSTRAP-7 retains its Proposition.

### CLI API of package `start` in app `rb-compound` — new

Client code: Nicolas, typing it.

- Invocation: `/rb-compound:start`, no argument.
- Reads the project's `README.md`, `ubiquitous-language.md`, `root.archi.md`; loads `compound-routine`; runs `nxt`.
- Output: the project's purpose in a few lines, then the `nxt` options; missing files handled per OQ-BOOTSTRAP-9.

**Décision (autonome):** Every arrow points into `compound-routine`, which depends on no other package of the plugin; it names agents by `rb-compound:<agent>` as routing, not as a dependency.

**Rationale:** The routine is the root every role and the hook read; a reverse arrow would make it a loop.

---

## Open Questions & Gaps

## Next Steps

- `storyman update bootstrap-skill avec brainstorm`: fold the AC rewordings (AC-BOOTSTRAP-4, 5, 6, 7) and the seven edge cases above, and the answers to the four entries.
- designman: how the run isolates the session from Nicolas's `CLAUDE.md` while keeping the login, the question set of AC-BOOTSTRAP-1, the repetitions of AC-BOOTSTRAP-2, the description's trigger list.
- plugin-rollout hand-off list gains the second contradiction found here: §Epic Routine says `epicman update` after `bulkman resolve`, bulkman's contract says `storyman update <epic>`.
