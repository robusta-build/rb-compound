---
lastUpdate: '2026-11-17'
infix: ROLEPLAN
---
# Brainstorm : role-skills-plan

**Participants :** bsman (autonomous)
**Source :** [role-skills-plan.story.md](role-skills-plan.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Facts read before deciding (Claude Code 2.1.322, docs `sub-agents` and `skills` read on 2026-11-17):

- The plugin repo is the plugin: `marketplace.json` has `source: "./"`, so `bulker/` at the repo root, its tests and its fixtures ship with every install. `git ls-files` holds 12 files today; `.idea/` exists in the checkout, untracked, and the repo has no `.gitignore`.
- A skill of the user's own folder keeps the bare name beside the plugin's prefixed copy (plugin README, AC-SKELETON-6). A bare `open-question` therefore names the `<claude-config>` copy as long as both exist.
- A subagent receives no `Agent` (formerly `Task`) tool: `agents/storyman.md:69` already returns the list of `storyman update` lines to the caller in that case. The same holds for `submit` (docman, archiman, epicman) and `done` (doneman).
- `skills:` preloads the full skill; `disable-model-invocation: true` blocks the preload. A preloaded skill does not need `Skill` in `tools`; `Skill` is needed for the skills loaded at run time.
- `${CLAUDE_SKILL_DIR}` is substituted in a skill's content and in its `allowed-tools`; `allowed-tools: Bash(node ${CLAUDE_SKILL_DIR}/scripts/... *)` runs the script without a permission prompt.
- `storyman.md:246` carries both cuts of the story: `sht` and `passe par la skill humanize`.
- `code/bulker` 0.6.0: `engines.node >=20.11`, one runtime dependency `@masala/parser` 2.0.0, external to the vite build today. Its `package.json` says `LGPL‑3.0`, its `LICENSE` file is the LGPL 2.1 text, author Didier Plaindoux.
- Forbidden strings in `code/bulker` (sources, tests, README, archi file): `~/` on 22 lines in 8 files (corpus fixtures and README), `$HOME` once (README), `/home/` on 21 lines of `src/resolve-target.spec.ts` (test paths such as `/home/nz/.claude/...`), `rooftop` once (`src/index.ts:12`, a `Design:` line). Its other `Design:` lines name documents of the `<claude-config>` repo.
- `<claude-config>/skills/humanize/SKILL.md` is modified in the working tree (rewritten by the main session, out of scope, D110).

---

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-ROLEPLAN-1 : testable through the `system/init` event of `claude -p --output-format stream-json --verbose`, which lists agents and skills with their prefix; the thin header is a header read. Sufficient.
- AC-ROLEPLAN-2 : testable and the core of the story, but each agent run needs its own fresh copy: `bulkman resolve` mutates the documents that the `<claude-config>` run then reads. The bulkman pair also needs a bulk carrying at least one filled Resolution, or `resolve` has nothing to copy. Proposed wording below.
- AC-ROLEPLAN-3 : testable, sufficient.
- AC-ROLEPLAN-4 : testable once its scope is named. "Every file of the plugin" includes a checkout's untracked `.idea/` and `bulker/node_modules/`, which the sweep cannot clean: the scope is the files git tracks. Inside that scope, the bulker test data must be rewritten too (`/home/` in `resolve-target.spec.ts`, `~/` in the corpus fixtures), not only the fixtures the story names. The second clause ("every call to another agent") has no mechanical test as written: it should name the call sites.
- AC-ROLEPLAN-5 : contradicts the run as it stands: `skills/humanize/SKILL.md` is being rewritten in `<claude-config>`, so "nothing changed in `skills/`" fails for a reason outside the story. It also needs a reference state: the commit the story starts from.
- AC-ROLEPLAN-6 : testable (a decoy `bulker` on the PATH, a PATH without `node`). Misses Node older than 20.11.
- AC-ROLEPLAN-7, first clause : contradicts the convention "shared skills load by their short name": a short name reaches the `<claude-config>` copy while both exist (Gap-ROLEPLAN-6).
- AC-ROLEPLAN-7, second clause : not reachable as written. `rb-compound:storyman`, launched as a subagent by the main session, has no `Agent` tool and cannot launch anything; it returns the list of updates for its caller, as the `<claude-config>` agent does. Only `claude --agent rb-compound:storyman` launches the updates itself.
- AC-ROLEPLAN-7, third clause : ambiguous while `<claude-config>` keeps its own `storyman`: a bare `storyman <story>` may launch either. The test that matters is the full name.

Proposed to storyman (rewrites):

- AC-ROLEPLAN-2: Given one throwaway copy of a real folder of this epic per run, When each agent of the plugin and its `<claude-config>` version receive the same invocation, Then (unchanged) ; for bulkman, the copy's bulk carries at least one filled Resolution before `resolve`.
- AC-ROLEPLAN-4: Given each file git tracks in the plugin repo, When (unchanged), Then nothing is found ; in `storyman-method`, every launch of docman, archiman, epicman, doneman and storyman is written `rb-compound:<agent>`.
- AC-ROLEPLAN-5: Given `<claude-config>` at the commit the story starts from, When `agents/`, `skills/` except `skills/humanize/`, `templates/` and `code/bulker/` are compared with it, Then nothing changed, and storyman of `<claude-config>` still loads humanize.
- AC-ROLEPLAN-7, second clause: Given `rb-compound:storyman update <epic>` launched as a subagent, Then its output lists one `rb-compound:storyman update <story> — integration only` line per candidate story ; launched by `claude --agent rb-compound:storyman`, it launches `rb-compound:storyman` for each.
- AC-ROLEPLAN-7, third clause: Given the plugin loaded beside `<claude-config>`, When Nicolas types `rb-compound:storyman <story>` in the main session, Then the agent is launched, not `storyman-method` applied inline.

Missing business edge cases, proposed to storyman:

- Given role-skills-plan delivered and role-skills-wrap not yet, When `rb-compound:storyman submit <feature>` runs, Then it stops at step 1, names `rb-compound:docman` as missing, and the story and the design keep their status.
- Given Node 18 on the PATH, When `rb-compound:bulkman` runs a gather, Then it stops before `bulker`, names the version found and 20.11, and writes nothing.
- Given a fix to the `bulker` sources in `bulker/`, When it is committed without rebuilding the script under `skills/bulkman-method/scripts/`, Then the plugin sweep fails and names the stale script.
- Given an epic with a story ACTIVE and a story SUBMITTED, When `rb-compound:epicman done <epic>` runs, Then it applies the Definition of Done read in `storyman-method` and moves only the SUBMITTED story to DONE, as epicman of `<claude-config>` does.

---

## 1. Product Role

**Décision (autonome):** The planning half of Compound inside `rb-compound`: four thin agents, four role skills, `brainstorm` and the bundled `bulker`, behaving as their `<claude-config>` versions. It is not a rewrite of their method, not a removal from `<claude-config>` (plugin-rollout), not a translation (agents-english).

**Rationale:** The story is a move with three cuts (humanize, `sht`, Rooftop); any other change to the method would break the AC-ROLEPLAN-2 comparison.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, on macOS in the run and on Windows and Linux by hand; then the implementers of role-skills-build and role-skills-wrap, who copy the conventions fixed here. Later, the public of plugin-publish, who will meet the conventions without having seen `<claude-config>`.

**Rationale:** The conventions outlive this story; they are written for the next two stories first.

---

## 3. Core Problem

**Problème:** The four agents read their templates, skills and `bulker` from `<claude-config>` by absolute path, and storyman depends on `CLAUDE.md` (`sht`) and on humanize. Nothing of that exists on a machine that only installs the plugin.

**Décision (autonome):** Every read becomes a load by name or a path relative to the skill (`${CLAUDE_SKILL_DIR}`); every outside dependency is cut or carried inside the plugin.

**Rationale:** "Nothing read outside its root" is the epic's rule, and it is what makes the plugin installable.

---

## 4. Unique Value Proposition

**Décision (autonome):** Same documents as today, from a package that installs in two commands and cannot collide with another pipeline's agents. The method lives in standard skills, which a later engine can read without Claude Code's agent format.

**Rationale:** Parity is the value here; the gain is portability, not new behaviour.

---

## 5. Functional Scope

**Décision (autonome):**

- In: `agents/{epicman,storyman,bsman,bulkman}.md` thin; `skills/{epicman,storyman,bsman,bulkman}-method/`; `skills/brainstorm/`; `assets/epic.template.md` and `assets/story.template.md`; `bulker/` sources and tests at the repo root; the built script under `skills/bulkman-method/scripts/`; a `.gitignore` for `bulker/node_modules/` and `bulker/dist/`; the plugin README; the `rb-compound` and `role skill` terms of the glossary.
- Out: the `*.archi.md` files of `skills/brainstorm` and `code/bulker` (archiman writes the plugin's own at submit); any change to `<claude-config>`; `rooftop-roadmap`; humanize; the bootstrap skill `compound-routine` (bootstrap-skill, coded next).

**Rationale:** The archi files describe `<claude-config>` paths and are archiman's to write; copying them would import the paths the sweep forbids.

---

## 6. Core Features

### Feature: Thin agents

**Capability:** Each agent file holds `name`, `description` (with its `<example>`), `skills:` naming its role skill, `model: sonnet`, `effort: medium`, `tools`, and a body of one sentence sending to the skill. `tools`: epicman `Read, Write, Glob, Grep, Bash, Skill`; storyman the same plus `Agent`; bsman `Read, Write, Edit, Glob, Grep, Bash, Skill`; bulkman `Read, Glob, Grep, Bash`.

**Acceptance Criteria:** AC-ROLEPLAN-1, AC-ROLEPLAN-7 (third clause, rewrite above)

**Test Approach:** Header read in the plugin sweep; `system/init` event of a `claude -p --plugin-dir` session for the listing.

**Décision (autonome):** `Agent`, not `Task`, in storyman's `tools`: `Task` is the old name of the same tool. bsman gets an explicit list, while its `<claude-config>` version inherits every tool, so that the thin header stays readable.

---

### Feature: Role skills

**Capability:** `skills/<agent>-method/SKILL.md` carries the body of the agent, with only the cuts of the story. The description says it is the method of the agent, preloaded by it, and that a session asking for the agent launches `rb-compound:<agent>` instead of applying the skill.

**Acceptance Criteria:** AC-ROLEPLAN-3, AC-ROLEPLAN-4, AC-ROLEPLAN-7

**Test Approach:** Header read and grep in the sweep; the inline-application case in a `claude -p` session whose transcript must show an `Agent` call to `rb-compound:storyman`.

**Décision (autonome):** storyman-method replaces `sht` by the sentence it stands for (short answers, the asked resource only), and the humanize cut leaves nothing in its place: no `deslop` is added, the story names no substitute.

---

### Feature: Templates as assets

**Capability:** `epic.template.md` and `story.template.md` move to `assets/` of their owner's skill, without their data-contract line; the format lives in the template itself (Gap-COMPOUNDPLUGIN-7 decision).

**Acceptance Criteria:** AC-ROLEPLAN-2, AC-ROLEPLAN-4

**Test Approach:** The AC-ROLEPLAN-2 comparison of section order; grep of the sweep.

---

### Feature: `brainstorm` as its own skill

**Capability:** `rb-compound:brainstorm`, interactive, launched by Nicolas, its comment header reduced to the designs that exist without Rooftop.

**Acceptance Criteria:** AC-ROLEPLAN-1, AC-ROLEPLAN-4

**Test Approach:** Listing in `system/init`; grep. Its interactive run is not in the run (no human): a header read only.

---

### Feature: `bulker` bundled in bulkman's skill

**Capability:** `bulker/` holds sources and tests; its build writes the script under `skills/bulkman-method/scripts/`, `node` runs it through `${CLAUDE_SKILL_DIR}`, allowed by the skill's `allowed-tools`. bulkman-method checks `node --version` first and stops below 20.11.

**Acceptance Criteria:** AC-ROLEPLAN-2, AC-ROLEPLAN-4, AC-ROLEPLAN-6

**Test Approach:** `bulker`'s own vitest suite in `bulker/`; a decoy `bulker` on the PATH that exits 99; a PATH without `node`; a rebuild compared with the committed script, in the sweep.

**Décision (autonome):** The built file is `scripts/bulker.mjs`, unminified, with its source map left out; `@masala/parser` sits in its own file beside it, with its license (Gap-ROLEPLAN-7).

---

### Feature: Plugin sweep

**Capability:** One script of the plugin repo, on the files git tracks, checking the forbidden strings, the standard header fields, the prefixed agent calls and the freshness of the built script.

**Acceptance Criteria:** AC-ROLEPLAN-3, AC-ROLEPLAN-4

**Test Approach:** The script exits 0 on the delivered tree and 1 on a planted copy, as plugin-skeleton's sweep does.

---

## 7. Critical Edge Cases

**Décision (autonome):** The cases of the Acceptance Criteria challenge. The two that weigh most: a short skill name loading the `<claude-config>` copy while both exist, and `storyman submit` from the plugin before docman, archiman and doneman enter it with role-skills-wrap.

**Rationale:** Both meet Nicolas on his own machine during B4 to B6, where both copies coexist.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Portability: the script runs by `node <path>`, never by a shebang or a shim, so Windows needs nothing more than Node; no symlink.
- No install step, no network at run time.
- Cost: four method skills preload into their own agents only; the main session sees their descriptions, plus a second `brainstorm` while `<claude-config>` keeps its own.
- License: a third-party file enters only with its notice (epic decision on Gap-INVENTORY-1); `@masala/parser` is the first case (Gap-ROLEPLAN-7).
- Model and effort as the epic sets them, never `fable`; no `CLAUDE_CODE_EFFORT_LEVEL` exported.

**Rationale:** The epic fixes all of these; the story only meets them for the first time with code.

---

## 9. External Dependencies

**Décision (autonome):** Claude Code (agent and skill loading, `${CLAUDE_SKILL_DIR}`), Node 20.11 or later on each machine, `@masala/parser` 2.0.0 inside the built script. No dependency on `<claude-config>` at run time; `<claude-config>` agents serve only as the AC-ROLEPLAN-2 reference.

**Rationale:** Node is already a prerequisite of `bulker` today; the plugin only states it in its README.

---

## 10. Major Risks

**Décision (autonome):**

- `${CLAUDE_SKILL_DIR}` may not be substituted in a skill preloaded through `skills:` rather than loaded by the `Skill` tool. AC-ROLEPLAN-6 catches it; the fallback is `${CLAUDE_PLUGIN_ROOT}/skills/bulkman-method/scripts/bulker.mjs`.
- The main session may apply a method skill inline, since a preloadable skill stays model-invoked. The description sentence of each role skill is the guard, AC-ROLEPLAN-7 the test.
- Drift between the two copies of each method and of `bulker` until plugin-rollout: a fix goes to both, plugin first (OQ-SKELETON-5).
- The parity of AC-ROLEPLAN-2 compares a `sonnet` plugin agent with an `opus` `<claude-config>` one: a section dropped by the smaller model reads as a defect of the move. The comparison is on form, and a gap traced to the model goes to plugin-rollout's measure, not to this story.
- humanize, being rewritten under Robusta's license in `<claude-config>`, may later enter the plugin; the `humanize` pattern of the sweep would then move with it.

**Rationale:** Each risk has a test or a named owner.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Nothing points into an app, no loop.

  Claude Code, Nicolas's machines
            │ CLI
            ↓
  app `rb-compound` [modified]
            │ CLI, bulkman-method only
            ↓
  module `bulker` in `rb-compound` [new]
```

### CLI API of app `rb-compound` — modified

Client code: Claude Code, main session and subagents.

- Agents, new: `rb-compound:epicman`, `rb-compound:storyman`, `rb-compound:bsman`, `rb-compound:bulkman`; verbs and outputs of their `<claude-config>` version. storyman launches `rb-compound:docman`, `rb-compound:archiman`, `rb-compound:epicman`, `rb-compound:doneman`, `rb-compound:storyman`.
- Skills, new: `rb-compound:epicman-method`, `rb-compound:storyman-method`, `rb-compound:bsman-method`, `rb-compound:bulkman-method`, each preloaded by its agent; `rb-compound:brainstorm`, launched by Nicolas.
- Assets, new: `skills/epicman-method/assets/epic.template.md`, `skills/storyman-method/assets/story.template.md`, read by their own skill only.
- Cross-role read: epicman-method reads the Definition of Done in `storyman-method`; nothing reads epicman-method.
- Shared skills, unchanged (plugin-skeleton): loaded by the role skills at run time by their full name, `rb-compound:<skill>` (Gap-ROLEPLAN-6).

Direction: agent → its role skill → shared skills, assets, script. No shared skill names a role skill.

### CLI API of module `bulker` in `rb-compound` — new

Client code: `bulkman-method`.

- Invocation unchanged: `node ${CLAUDE_SKILL_DIR}/scripts/bulker.mjs <target> [--json] [--dry-run]` and `... resolve <target> [--json] [--dry-run]`.
- Exit codes 0 to 4 and JSON report of `bulker` 0.6.0.
- Built from `bulker/` (sources, tests) at the repo root into `skills/bulkman-method/scripts/`: a build-time link, not a run-time one; nothing at run time reads `bulker/`.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update role-skills-plan avec brainstorm`: fold the AC rewrites, the four edge cases, and the entries once answered.
- Add to the story's Documentation updates: the `description` of `plugin.json` and of the marketplace entry, which still say "agents to come".
- designman on role-skills-plan, then role-skills-build and role-skills-wrap designs, which follow Gap-ROLEPLAN-6's Proposition.
