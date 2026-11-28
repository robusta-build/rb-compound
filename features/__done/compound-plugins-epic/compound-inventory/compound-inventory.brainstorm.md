---
lastUpdate: '2026-11-17'
infix: INVENTORY
---
# Brainstorm: the inventory of `<claude-config>` before the plugin

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

**Participants :** bsman (autonomous)
**Source :** [compound-inventory.story.md](compound-inventory.story.md), epic [compound-plugins.epic.md](../compound-plugins.epic.md), branch `epic/compound-plugins-epic` at `988e380`

Entry keys start at 4: Gap-INVENTORY-1, OQ-INVENTORY-2 and OQ-INVENTORY-3 belonged to the story, are folded, and stay cited by `decisions-and-questions.md` (D85 to D87).

## Acceptance Criteria challenge

State read at `988e380` before the verdicts:

- No Compound agent carries `hooks`, `mcpServers`, `permissionMode`, `initialPrompt` or `skills` in its front matter. The only `disable-model-invocation: true` is `commands/record-rule.md`, part BR.
- `rooftop-roadmap`, the CLI of `code/rooftop/rooftop-parser` (installed by `cargo install`), is run by boss (`boss roadmap`), tddman and codeman. The three templates, epicman, `open-question` and `bulker` (`src/index.ts`) point to Rooftop's data contract.
- No Compound agent loads the `brainstorm` skill: bsman and storyman only name it, as the interactive alternative Nicolas runs himself.
- `bulker` is a Node CLI installed globally from `code/bulker` (`dist/cli.js`, one dependency `@masala/parser`, `license: MIT` in its `package.json`). No story of the epic says which one carries it into the plugin.
- `skills/humanize/SKILL.Md` (`name: humanizer`, `version: 2.1.1`, uppercase `.Md`) has no license file and no origin repository; it says it is based on a Wikipedia page. storyman loads it.
- Every hook of `settings.json` launches a script or CLI outside Compound: notification (`notify-*`, `counter-*`), `deny-read.sh`, `rtk hook claude`, `action-audit hook`, `herdr-agent-state.sh` (written and overwritten by herdr).
- wkman runs `herdr`, installed by Homebrew, outside `<claude-config>`.
- `commands/docs.md` launches docman, and no Compound file calls `/docs`.
- `skills/learner` (empty) and `skills/synced` (a sync bucket) exist on disk but not in git. `code/status-line` is empty and untracked.

Verdicts:

- AC-INVENTORY-1 — testable by a sweep against `git ls-tree 988e380`, business language. Its list of kinds (agent, skill, command, hook, template, CLI) misses what the story's Périmètre lu adds: `rules/`, `statusline.sh`, and the apps of `code/` that are not a CLI one would name (`tempo`, `trwg`, `toolman/menu.md`). Proposed wording: « chaque élément du périmètre lu ». The unit of an entry is not said: proposed below (Axis 5).
- AC-INVENTORY-2 — testable by grep plus reading. It covers paths and Rooftop mentions, not the CLIs a Compound file runs outside the plugin (E1), nor a personal section of `CLAUDE.md` read by a Compound skill (`deslop` reads the « AI Slop » list, E6).
- AC-INVENTORY-3 — testable only by reading: calls and loads are prose, a grep for `commit` hits the word as often as the skill. « sans exception » needs the line between loading and naming (E4). It misses the reverse calls, from a file out of Compound into a Compound agent (E2).
- AC-INVENTORY-4 — testable, sufficient. At `988e380` both lists read « aucun ». `/record-rule` is out of its scope (part BR, a command) and is worth one line for rules-plugin-publish.
- AC-INVENTORY-5 — testable, with a fixed oracle (three shared skills). The readings at `988e380` also make `checker`, `code-comments`, `deslop` and `schematic` shared.
- AC-INVENTORY-6 — testable, but five cases in one AC: proposed split into one AC per case, so a failed replay names its case. It assumes the origin and license of a third-party file are known (E3). Its hook case already holds: no hook of `settings.json` enters `rb-compound`, so session-hook starts from an empty list.

Business edge cases the AC miss, proposed to storyman:

- E1 — Given a Compound file that runs a CLI installed outside the plugin (`bulker`, `rooftop-roadmap`, `herdr`), When its entry is read, Then it names the CLI and how it gets installed today.
- E2 — Given a file ranged out of Compound that calls a Compound agent (`/docs` launches docman), When its entry is read, Then it names that call, so plugin-rollout knows what breaks when the `<claude-config>` copies leave.
- E3 — Given a file written outside Robusta whose origin or license cannot be established (humanize), When it is ranged, Then it stays out of every plugin, and the load by a Compound agent is recorded as a dependency to cut.
- E4 — Given a skill a Compound agent only names without loading it, When the closure is computed, Then the mention counts neither as a load nor toward « partagé ».
- E5 — Given a directory present on disk but absent from the described commit (`skills/learner`, `skills/synced`), When the inventory is written, Then it is not ranged and is named once as untracked.
- E6 — Given a Compound skill that reads a personal section of `CLAUDE.md`, When its entry is read, Then the read is recorded as a dependency to cut and the section stays out of every plugin.

---

## 1. Product Role

Context: B3 to B6 build `rb-compound` from what `<claude-config>` holds; each needs the same list.

**Décision (autonome):** The inventory is a reference document, written once at a named commit and read by the stories of B3 to B9. It moves no file, fixes no path, writes nothing into `~/code/robusta/rb-compound` (which holds only its `LICENSE`).

**Rationale:** the story delivers a document; any correction belongs to the story that moves the file.

---

## 2. Target Audience

- Nicolas, who arbitrates the ranging and reads it before each batch.
- The agents of the next stories (storyman, designman, tddman of plugin-skeleton, role-skills-*, session-hook, plugin-rollout), which start from it instead of searching the repo.
- boss, which runs B3 onwards in atw and reads it without a human in the loop.

**Décision (autonome):** Written for agents first: one entry per element, path first, so it can be read and checked by a script.

**Rationale:** the human reads the classes and the dependencies to cut; the agents read the entries.

---

## 3. Core Problem

`<claude-config>` mixes Compound, the BR part, Rooftop and Nicolas's personal configuration. Without a list, each story re-searches it, and a personal file, a Rooftop reference or a third-party text can slip into a public plugin.

**Décision (autonome):** The problem solved is a verified boundary between the three classes, plus what each Compound file must lose before entering the plugin.

**Rationale:** the epic's stories need the boundary; the losses are what makes it costly.

---

## 4. Unique Value Proposition

**Options considérées:**
- Each story greps what it needs — no upfront cost, but six searches that can disagree.
- One inventory at a named commit, checked by a sweep — one search, one arbitration.

**Décision (autonome):** One inventory, pinned to `988e380` (or the commit of its writing), with a sweep that proves completeness.

**Rationale:** the pinned commit lets a later story run `git diff <commit> -- <file>` instead of a new inventory.

---

## 5. Functional Scope

In: `agents/`, `skills/`, `commands/`, `hooks/` and the hooks of `settings.json`, `templates/`, `code/`, `rules/`, `statusline.sh`, as tracked by git at the described commit.

Out: the sections of `CLAUDE.md` (bootstrap-skill), the documents of `features/` and `business-rules.md` (named as outputs, ranged nowhere), `projects/`, the keys of `settings.json` other than `hooks` and `statusLine`, any file move or edit.

**Décision (autonome):** One entry per agent file, skill directory, command, hook script, template, rule, app of `code/` and `statusline.sh`. A skill's `scripts/` and `references/` go with its entry. A hook of `settings.json` is a line of the entry of the script or CLI it launches. Untracked directories are named once, not ranged (E5).

**Rationale:** the unit is what moves into the plugin as a block; a finer unit would split a skill across entries.

---

## 6. Core Features

The inventory lives in one file, `compound-inventory.inventory.md`, in the story folder, written in French like Nicolas's documents. Sections by class: Compound (shared, then per role), BR, out of Compound. Each entry opens with its path in backticks.

### Feature: Ranging

Capability: every element of the perimeter appears once, as Compound, BR or out of Compound, with a one-line reason; the closure starts from the thirteen agents, `bulker`, `/start` and the templates.

Acceptance Criteria: AC-INVENTORY-1, AC-INVENTORY-6 (from the story)
- Proposed to storyman: E2, E4, E5.

Test Approach: a sweep script, `tests/inventory-sweep.test.sh`, modelled on `business-rules-out/tests/br-sweep.test.sh`: every tracked path of the perimeter at the described commit appears exactly once; no path of the personal list (Décision du 2026-10-31) sits under a plugin class.

---

### Feature: What a Compound file must lose

Capability: for each Compound entry, the paths read outside the future plugin root, the mentions of Rooftop or rooftop-parser with their line, the CLIs run outside the plugin, the personal sections of `CLAUDE.md` it reads; « aucun » when there is none.

Acceptance Criteria: AC-INVENTORY-2 (from the story)
- Proposed to storyman: E1, E6.

Test Approach: the sweep greps `<claude-config>`, `<claude-config>`, `CLAUDE.md`, `templates/`, `rooftop` in each Compound path and fails on a hit absent from its entry.

---

### Feature: Calls and loads

Capability: for each Compound entry, the agents it calls and the skills and templates it loads; for each entry out of Compound, the Compound agents it calls.

Acceptance Criteria: AC-INVENTORY-3 (from the story)
- Proposed to storyman: E2, E4.

Test Approach: reading, file by file; the sweep only checks that every agent and skill name found in a Compound file is either listed in its entry or marked as a mention.

---

### Feature: Fields a plugin agent ignores

Capability: the Compound agents carrying `hooks`, `mcpServers`, `permissionMode` or `initialPrompt` and what depends on them, and the skills marked `disable-model-invocation: true`.

Acceptance Criteria: AC-INVENTORY-4 (from the story)

Test Approach: a grep of the front matter, in the sweep; expected « aucun » twice at `988e380`.

---

### Feature: Shared or attached

Capability: each Compound skill and template is shared (loaded by two Compound agents or more) or attached to the role skill of its only agent.

Acceptance Criteria: AC-INVENTORY-5 (from the story)

Test Approach: the sweep asserts open-question, relevant-oq and boundaries under « partagé ».

---

### Feature: Origin and license of third-party files

Capability: a file written outside Robusta carries its origin and license; it enters a plugin only when that license allows redistribution, with its notice.

Acceptance Criteria: AC-INVENTORY-6 (from the story)
- Proposed to storyman: E3.

Test Approach: reading; the sweep fails when an entry marked third-party has no origin line.

---

## 7. Critical Edge Cases

E1 to E6 above. Two of them meet a real file today:

- humanize: origin repository unknown, based on a Wikipedia page. Under the rule of D86 and E3 it stays out, and storyman's load is a dependency to cut.
- `/docs`: out of Compound by the closure, yet useless once docman leaves `<claude-config>` (E2).

**Décision (autonome):** The inventory applies the story's rules as written; where they contradict the epic, it raises a Gap (below) and follows its Proposition.

**Rationale:** a contradiction settled silently in the inventory would reach six stories.

---

## 8. Non-Functional Constraints

- Privacy: the inventory stays in the private `<claude-config>`; it names personal files without copying their content.
- Staleness: pinned to its commit; the sweep reads `git ls-tree <commit>`, not the working tree, so it stays green after later commits.
- Size: about ninety entries, one file, read in one pass by an agent.

**Décision (autonome):** No refresh mode: a story that finds its files changed since the commit reads the diff.

**Rationale:** a re-run inventory would be a second story; the diff is enough.

---

## 9. External Dependencies

- git, for the commit and the tracked paths.
- The Claude Code plugin rules as the epic records them (doc reread 2026-11-17).
- CLIs named but not installed by the inventory: `bulker` (Node), `rooftop-roadmap` (cargo), `herdr` and `rtk` (Homebrew), `action-audit` (Node).
- The origin of humanize, unknown.

**Décision (autonome):** The inventory reads only `<claude-config>`; it does not browse other repositories to find an origin.

**Rationale:** an origin not stated in the file is unknown, and E3 handles it.

---

## 10. Major Risks

- Load versus mention: a misread makes a skill shared or attached wrongly, and B4 moves it into the wrong role skill. Mitigated by E4.
- Rooftop reached by the closure through `rooftop-roadmap` and the data contract (Gap-INVENTORY-4).
- The `brainstorm` skill left out of Compound by a strict closure (Gap-INVENTORY-5).
- `bulker` carried by no story (Gap-INVENTORY-6).
- humanize leaves storyman's method in the plugin; its `SKILL.Md` casing would also fail on a case-sensitive file system.

**Décision (autonome):** Raise the three structural risks as Gaps; record the others in the inventory's entries.

**Rationale:** only the three Gaps change what the plugin delivers.

---

## 11. Boundaries

No API touched, as the story states: the inventory reads `<claude-config>` and writes one document. The figure shows the dependencies the inventory must surface, not code.

```
  Arrow = a Compound file depends on it today, at 988e380.
  "cut" = a dependency the plugin cannot keep.

  Compound part [13 agents, bulker, /start, templates, their closure]
      │                  │                   │
      │ cut              │ cut               │ cut
      ↓                  ↓                   ↓
  personal part     app `rooftop`       third-party files
  [CLAUDE.md        [rooftop-roadmap    [humanize: origin
   sections]         CLI, contract]      and license unknown]

  BR part [business-rule, /record-rule]: no arrow either way.
```

**Décision (autonome):** No boundary block; the figure is enough for a document story.

**Rationale:** the API of `rb-compound` belongs to plugin-skeleton and the epic.

---

## Open Questions & Gaps

## Next Steps

- `storyman update compound-inventory avec brainstorm`: E1 to E6, AC-INVENTORY-1 wording on the perimeter, AC-INVENTORY-6 split by case, the Gaps once decided.
- Gap-INVENTORY-4 and 6 touch the epic's plan: `epicman update compound-plugins-epic` once decided (boss-agent, role-skills-build, role-skills-plan).
- designman on the story: the inventory's format and the sweep `tests/inventory-sweep.test.sh`.
