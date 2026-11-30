---
lastUpdate: '2026-11-17'
infix: ROLEWRAP
---
# Brainstorm : role-skills-wrap

**Participants :** bsman (autonomous)
**Source :** [role-skills-wrap.story.md](role-skills-wrap.story.md), epic [compound-plugins.epic.md](../compound-plugins.epic.md), conventions [role-skills-plan.story.md](../role-skills-plan/role-skills-plan.story.md), branch `epic/compound-plugins-epic` at `babd335`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Entry keys start at 5: Gap-ROLEWRAP-1, OQ-ROLEWRAP-2, OQ-ROLEWRAP-3 and OQ-ROLEWRAP-4 belonged to the story and are folded (D117 to D119 of `decisions-and-questions.md`).

Facts read before deciding (Claude Code 2.1.322, docs `sub-agents` and `model-config` read on 2026-11-17):

- The `skills:` field preloads the full skill content at subagent start; `Skill` in `tools` is not needed for it. wkman keeps `tools: Read, Glob, Grep, Bash` and still gets `wkman-method`.
- `effort` is supported by Haiku 5.5 (`low` to `max`); a level the model does not support falls back to the highest supported one below it. `haiku` / `low` is a valid header.
- The four agents of `<claude-config>` are all `model: opus` with a `color:` field. The thin header drops `color` (AC-ROLEWRAP-1).
- Outside-root content per agent, from the agent files and the inventory: docman and archiman none; doneman cites `agents/storyman.md` §done (a mention, not a read: its check list is written in full); wkman cites `CLAUDE.md` §Environment, refuses `<claude-config>`, carries a `Design:` line to `features/worktree-epic/__done/worktree/worktree.design.md`, `$HOME` in its `~` expansion, and home paths in its worked examples (`~/code/ubuntu-system`) and report example (`/Users/me/.herdr/...`).
- wkman creates a new branch from `main`, hard-coded; this machine has no `init.defaultBranch`, so a bare `git init` gives `master`.
- herdr is installed on this machine (`/opt/homebrew/bin/herdr`).
- `rb-compound` at `d98a16a`: seven shared skills, no `agents/` folder yet.

---

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-ROLEWRAP-1 : testable by reading four headers; sufficient. wkman's `description` must also lose "Refuses <claude-config>", which the story says in Contexte but not in the AC.
- AC-ROLEWRAP-2 : testable by a diff of file lists, headers and status lines between the two copies, and by the agent calls seen in the `stream-json` output of `claude -p`. Two preconditions to write in the fixture: `storyman submit` refuses a feature not validated by the user, so the invocation states the validation; archiman needs at least one module with a build manifest among the touched paths. Part of a difference may come from the model (haiku against opus), not from the transformation: the story's fallback rule (OQ-ROLEWRAP-3, folded) handles it.
- AC-ROLEWRAP-3 : testable. Insufficient: the archiving of an epic (last story done, bulk deleted) and the open-fix rule are doneman behaviours no AC exercises. `storyman done` runs the checker on the touched code, so the fixture carries a test command that passes.
- AC-ROLEWRAP-4 : testable, with two corrections. "Chemins à part" must also set aside the herdr workspace id, which differs from run to run. The fixture repo is created with `git init -b main`, since wkman creates from `main`. Which path wkman takes (herdr or git) depends on Nicolas's herdr server: OQ-ROLEWRAP-5.
- AC-ROLEWRAP-5 : testable by grep and `git diff --stat agents/` in `<claude-config>`. Insufficient on two points: the AC-ROLEPLAN-4 sweep bans `$HOME`, `~/` and `/Users/`, which wkman uses beyond the herdr config paths named in the story (the `~` expansion, the worked examples, the report example); and the AC does not check that `wkman-method` no longer carries the reason `<claude-config> is out of scope`.
- AC-ROLEWRAP-6 : five cases in one AC; to split per agent, so a failure names its agent. Its last clause ("aucun `storyman done` ne tourne sur une story de cette epic") is a guard of the run, not a behaviour of the plugin: it belongs to Contexte. Its second clause tests `rb-compound:storyman` (role-skills-plan), which is right here since this story is the first to run a real `done`.

Business edge cases the AC miss, proposed to storyman:

- Proposed to storyman (completes AC-ROLEWRAP-3): Given an epic in the throwaway repo whose last active story is archived by `rb-compound:doneman` and whose À faire is empty, When doneman finishes, Then the epic moves to `features/__done/<epic>/`, its `<epic>.bulk.md` is deleted and the paths into it are rewritten; with a story still active, the epic stays and the report gives the number of stories left.
- Proposed to storyman: Given a feature named in a `*.fix.md` with an empty `Fixed:`, When `rb-compound:doneman` archives it, Then the archive goes on, the fix document moves with the feature or stays at the epic level, and the report names the open fix.
- Proposed to storyman: Given an archi file naming a package removed from the code and a README naming a renamed command, When `rb-compound:archiman check <path>` and `rb-compound:docman check <feature>` run, Then each reports the drift and `git status` shows no change.
- Proposed to storyman (completes AC-ROLEWRAP-4): Given `wk <feature>` already opened the worktree, When `wk <feature>` runs again, Then the report reads `resumed`, branch `(existing)`, `init: skipped: resumed`, and nothing is created.
- Proposed to storyman (completes AC-ROLEWRAP-6): Given the feature's worktree holds an untracked file, When `wk close <feature>` runs from the main checkout, Then it is refused as `worktree dirty`, and the worktree and its branch stay.
- Proposed to storyman (completes AC-ROLEWRAP-5): Given `wkman-method`, When it is searched for `out of scope`, Then nothing is found, and its examples name no home folder.

---

## 1. Product Role

**Problème:** `storyman submit`, `storyman done` and `wk` must run from the plugin; the four agents behind them are still only in `<claude-config>`.

**Décision (autonome):** The last role-skill story of B4: four agents enter the plugin, thin, each with its `<agent>-method` skill, behaviour unchanged except the cuts the story lists. It is not a rewrite of any procedure, not a change to `<claude-config>`, and not the bootstrap or the hook.

**Rationale:** Without docman, archiman and doneman, `rb-compound:storyman` (role-skills-plan) can neither submit nor close a feature.

---

## 2. Target Audience

**Problème:** Who runs these four agents.

**Décision (autonome):** Nicolas only, on macOS in the run, on Windows and Linux by hand at plugin-rollout. The callers are agents (`rb-compound:storyman`) and the slang `wk` of the bootstrap skill; nobody types `docman` or `doneman` in daily use.

**Rationale:** The plugin is built for Nicolas's machines until plugin-publish (B8).

---

## 3. Core Problem

**Problème:** The closing half of the routine (documentation, architecture files, archiving, worktrees) cannot run from the plugin.

**Décision (autonome):** Move the method of each agent into its role skill and keep the agent as a header. Cut what reads outside the plugin root: `CLAUDE.md` §Environment and the `<claude-config>` refusal in wkman, the `agents/storyman.md` reference in doneman.

**Rationale:** Same transformation as role-skills-plan and role-skills-build, so the thirteen agents share one shape.

---

## 4. Unique Value Proposition

**Problème:** Why move these four now rather than at plugin-rollout.

**Décision (autonome):** They complete the routine inside the plugin: after B4, a feature goes from story to `__done/` without touching an agent of `<claude-config>`. docman and archiman also become the first agents at `haiku` / `low`, the cheapest point of the epic's model grid.

**Rationale:** plugin-rollout removes the `<claude-config>` copies; every agent must exist in the plugin before.

---

## 5. Functional Scope

**Problème:** What enters, what stays out.

**Décision (autonome):** In: four thin agents, four role skills, the `README.md` agents section, an acceptance run on a throwaway repo. Out: any change to the procedures (wkman's `main` base, doneman's checks, docman's pruning), the `<claude-config>` agents, the shared skills (already delivered), Windows and Linux runs, the `wk` routing of the bootstrap skill (bootstrap-skill).

**Rationale:** A transformation that also changes behaviour could not be compared with its `<claude-config>` version.

**Options considérées:**
- Keep archiman's template inline in `archiman-method` — one file, as today.
- Move it to `archiman-method/assets/archi.template.md`, like the epic and story templates — OQ-ROLEWRAP-7.

---

## 6. Core Features

### Feature: docman, thin

**Capability:** `rb-compound:docman` at `haiku` / `low`, `tools` unchanged, `skills: docman-method`; the method loads `deslop` by short name. `docman <story | feature>` and `docman check` unchanged.

**Acceptance Criteria:** AC-ROLEWRAP-1, AC-ROLEWRAP-2, AC-ROLEWRAP-5, AC-ROLEWRAP-6 (story without a plan)
- Proposed to storyman: the `docman check` case of the edge case list above.

**Test Approach:** Header read; submit on two copies of the throwaway repo, file lists and status lines compared by script; a second fixture without `## Documentation updates`, report checked for the self-derived plan.

---

### Feature: archiman, thin

**Capability:** `rb-compound:archiman` at `haiku` / `low`, `skills: archiman-method`; the method loads `boundaries`, `schematic`, `deslop` and `code-comments` by short name, and keeps its archi template inline (OQ-ROLEWRAP-7). `archiman <path> | root` and `archiman check <path>` unchanged.

**Acceptance Criteria:** AC-ROLEWRAP-1, AC-ROLEWRAP-2, AC-ROLEWRAP-5
- Proposed to storyman: the `archiman check` case of the edge case list above.

**Test Approach:** Same submit run; the fixture has one module with a manifest and an entry file, so an archi file and a package header are written on both copies.

---

### Feature: doneman, thin

**Capability:** `rb-compound:doneman` at `sonnet` / `medium`, `skills: doneman-method`; the method loads `checker` by short name and names `storyman-method` where it named `agents/storyman.md` §done.

**Acceptance Criteria:** AC-ROLEWRAP-1, AC-ROLEWRAP-3, AC-ROLEWRAP-6 (ACTIVE refused, unmerged SUBMITTED)
- Proposed to storyman: the epic archiving and open-fix cases of the edge case list above.

**Test Approach:** After the submit, the feature merged locally into `main` of each copy; `storyman done` run from the plugin and from `<claude-config>`; `__done/` content and rewritten lines compared by script. The epic case needs a third fixture: an epic with one story and an empty À faire.

---

### Feature: wkman, thin and machine-free

**Capability:** `rb-compound:wkman` at `sonnet` / `medium`, `tools` unchanged (no `Skill`), `skills: wkman-method`. The shell follows the session's platform. No `<claude-config>` step, no refusal reason for it, no `Design:` line (OQ-ROLEWRAP-6). Kept: herdr's config paths, the `~` expansion that reads them, the default root. The worked examples and the report example use a neutral `<home>` instead of a real home folder.

**Acceptance Criteria:** AC-ROLEWRAP-1, AC-ROLEWRAP-4, AC-ROLEWRAP-5, AC-ROLEWRAP-6 (close from inside refused)
- Proposed to storyman: the resume and dirty-close cases, and the `out of scope` grep, of the edge case list above.

**Test Approach:** `rb-compound:wkman` named explicitly in the `claude -p` prompt (in a session, `wk` still routes to `<claude-config>`'s wkman through Nicolas's `CLAUDE.md`); open, resume, dirty close, close from inside, close; reports compared line by line, path and workspace id masked; herdr handled per OQ-ROLEWRAP-5.

---

### Feature: README agents section

**Capability:** The four agents listed with model, effort and role skill in the section role-skills-plan creates.

**Acceptance Criteria:** none in the story (documentation plan).

**Test Approach:** Read at submit by docman's own plan; the section lists thirteen agents once B4 is done.

---

## 7. Critical Edge Cases

**Problème:** Which domain situations the AC leave out.

**Décision (autonome):** The six cases of the Acceptance Criteria challenge, in priority order: epic archiving, check modes that write nothing, wk resume, wk dirty close, open fix at archive time, the absence of the `<claude-config>` refusal. All run on throwaway fixtures; none on this epic.

**Rationale:** The story's AC cover the main path of each agent; these are the branches a transformation breaks silently, since they run rarely.

---

## 8. Non-Functional Constraints

**Problème:** Cost, isolation, portability.

**Décision (autonome):**
- Cost: docman and archiman at `haiku` / `low`; one agent moves to `sonnet` / `medium` alone if it misses part of the plan (folded OQ-ROLEWRAP-3).
- Isolation: the run writes in the temporary folder only; the worktree location follows a temporary herdr config (OQ-ROLEWRAP-5).
- Portability: the PowerShell branches of wkman are copied as they are and checked by Nicolas at plugin-rollout.
- No file of `<claude-config>/agents/` changes; the plugin reads nothing outside its root except herdr's config.

**Rationale:** The epic's model grid and the story's acceptance frame, applied as written.

---

## 9. External Dependencies

**Problème:** What the four agents rely on outside the plugin.

**Décision (autonome):**
- git, for every agent (log, show, mv, worktree, merge-base).
- herdr, optional, for wkman only; its config file is read at run time.
- `bash` or `pwsh` to run a project's `features/__chore/setup.sh|ps1`.
- `rb-compound:storyman` (role-skills-plan) as caller of docman, archiman, doneman; the bootstrap skill (bootstrap-skill) for `wk`.
- The shared skills of plugin-skeleton, loaded by short name; which copy a short name resolves to on a machine that also has `<claude-config>` is AC-ROLEPLAN-7's check.

**Rationale:** Only herdr is a third-party tool; the rest is git or the plugin itself.

---

## 10. Major Risks

**Problème:** What could make the acceptance pass while the plugin is wrong, or fail for an unrelated cause.

**Décision (autonome):**
- Short-name collision: `checker` or `deslop` loaded from `<claude-config>` instead of the plugin would make the comparison meaningless. Mitigation: AC-ROLEPLAN-7 runs first in the batch.
- Model noise: haiku against opus produces different docs; the AC compares files, sections and statuses, not prose.
- herdr side effects on Nicolas's running server and a worktree under the home folder: OQ-ROLEWRAP-5.
- Fixture drift: `git init` without `-b main` breaks wkman's create; a fixture without a test command fails `storyman done` on the checker, not on doneman.
- After publication, wkman's hard-coded `main` base fails on a repo whose integration branch is `master` or `develop`. Out of scope here (behaviour unchanged), to note for plugin-publish.
- Two `wk` definitions once session-hook (B5) injects the bootstrap skill and before plugin-rollout lightens `CLAUDE.md`: one wkman refuses `<claude-config>`, the other does not. B5 and B6 own it.

**Rationale:** The first two would give a false green, the last three a false red or a later surprise.

---

## 11. Boundaries

The story touches one app; the agents call each other inside it, and wkman calls two CLIs outside it.

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code, Nicolas's machines
            │ CLI
            ↓
  app `rb-compound` [modified]
            │ CLI, agent wkman only
            ↓
  git, herdr (optional) [unchanged]
```

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of Nicolas, `rb-compound:storyman` (`submit` calls docman then archiman, `done` calls doneman), the `wk` slang of the bootstrap skill.

- Agents, new in the plugin: `rb-compound:docman`, `rb-compound:archiman`, `rb-compound:doneman`, `rb-compound:wkman`. Invocations unchanged: `docman <story | feature>`, `docman check [feature | path]`, `archiman <path>`, `archiman root`, `archiman check [path]`, `doneman [<feature>]`, `wk <name>`, `wk open <name>`, `wk close <name>`.
- Skills, new: `rb-compound:docman-method`, `archiman-method`, `doneman-method`, `wkman-method`, standard fields only, each preloaded by its agent.
- Shared skills used, unchanged: `deslop` (docman, archiman), `boundaries`, `schematic`, `code-comments` (archiman), `checker` (doneman).
- Output, unchanged: documentation files and `ubiquitous-language.md` terms, `*.archi.md` files and package headers, moves into `__done/` with rewritten paths, the six-line wkman report. Removed from wkman: the refusal reason `<claude-config> is out of scope`.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update role-skills-wrap avec brainstorm`: fold the AC verdicts and the six proposed edge cases, move the run guard of AC-ROLEWRAP-6 to Contexte, fold OQ-ROLEWRAP-6 and OQ-ROLEWRAP-7.
- Arbitrate OQ-ROLEWRAP-5 (in this run: boss atw).
- designman: write the fixtures (standalone feature with a module, a story without plan, an epic with one story and an empty À faire, a fix document), the comparison script and the masked fields; confirm the AC-ROLEPLAN-4 exemption covers wkman's herdr-location lines.
- Code after role-skills-plan, bootstrap-skill and role-skills-build, as fixed for B4.
