---
lastUpdate: '2026-11-18'
epic: '[compound-plugins.epic.md](../compound-plugins.epic.md), batch B5'
infix: RULESPLUGIN
---
# Brainstorm : rules-plugin-publish

**Participants :** bsman (autonomous)
**Story :** [rules-plugin-publish.story.md](rules-plugin-publish.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Sources read: the story, the epic, `<claude-config>/skills/business-rule/SKILL.md`, `<claude-config>/commands/record-rule.md`, the manifests and README of `~/code/robusta/rb-compound`, the `business-rules.md` files of Nicolas's projects under `~/code`, and the live-run pattern of `role-skills-wrap/tests/rolewrap-runs.test.sh`.

Facts that shape the decisions:

- `~/code/robusta/rb-business-rules` does not exist yet.
- Nine `business-rules.md` exist on this machine (`<claude-config>`, `pok`, `mm`, `pyramids`, a client project, `ubuntu-system`, `ubuntu-system-vocal`, `ubuntu-system-herdr`, `nik/laram`). Only the one of `<claude-config>` has a `## Rules` heading. The others group rules under theme headings (`pok`), under `## Rules by infix` and one `###` per Infix (`mm`), or under one `##` per Infix (`pyramids`). Their entries read `BR-X-n : …`, `- **BR-X-n** : …` or `- BR-X-n — …`. Numbers have holes (`pyramids` has no 4 nor 11).
- The text to copy names the person and the machine in two places: the created catalog's header cites `<claude-config>/skills/business-rule/SKILL.md` and says "after Nicolas validates it". Step 1 of the command loads the skill by its bare name `business-rule`, which resolves to the `<claude-config>` copy while both are installed.
- `claude plugin validate <path>` exists (Claude Code 2.1.327): a free static check of both manifests.
- `rb-compound` names neither `business-rule` nor `/record-rule` in its skills, commands, agents or README; only `bulker` test fixtures and `bulker/src/index.ts` mention business rules.

---

## Acceptance Criteria challenge

- AC-RULESPLUGIN-1 — testable statically (`claude plugin validate`, file listing of the checkout). Sufficient. Business language acceptable for a packaging story.
- AC-RULESPLUGIN-2 — testable by one live `claude -p` run in a throwaway git repo, `--plugin-dir <checkout>`. Sufficient for the happy path. The run must show that the plugin's skill was loaded, not the `<claude-config>` copy: both are present on Nicolas's machine during the run.
- AC-RULESPLUGIN-3 — testable by a whole-word grep. The command's replies are part of "la commande": `is not in the registry` becomes `is not in the rule catalog`. The README check only passes once docman has written it, at `storyman submit`.
- AC-RULESPLUGIN-4 — testable by grep. Sufficient; the created catalog's header is where the two current leaks sit (the `<claude-config>` path and Nicolas's name).
- AC-RULESPLUGIN-5 — manual, a hand-off to Nicolas on three machines. Sufficient.
- AC-RULESPLUGIN-6 — four cases in one AC. "When on les rejoue" implies four live runs, against Nicolas's standing limit of one live run: the four cases are checked on the text of the command and the skill, and the AC should say "When on lit la commande". The first case assumes a `## Rules` heading that eight of the nine existing catalogs lack (OQ-RULESPLUGIN-4). "Aucun des deux ne nomme l'autre" will be false once plugin-publish lists `rb-business-rules` in the `robusta-build` marketplace: scope it to the skills, commands, agents and README of each plugin, marketplace listings excluded.

Business edge cases the AC miss, proposed to storyman:

- Given a rule catalog whose rules sit under theme or per-Infix headings with no `## Rules` heading, When the user records a rule under an Infix already present, Then the rule lands right after the last rule of that Infix, and no heading, line or ID of the file moves (placement per OQ-RULESPLUGIN-4).
- Given a rule catalog where a number of an Infix is missing (`BR-PYRAMID-4` retired, highest `BR-PYRAMID-12`), When the user records a rule under that Infix, Then it receives number 13 and number 4 stays unused.
- Given a rule catalog whose entries read `BR-X-n : …` without bold, When the user records a rule under X, Then its number follows the highest one in either form.
- Given the `<claude-config>` copies of the skill and the command installed beside the plugin, When the user types `/rb-business-rules:record-rule` on a project without catalog, Then the plugin's skill applies the tests and the created catalog's header says rule catalog.
- Given a project without `ubiquitous-language.md`, When the user records a rule written in plain business words, Then the outcome follows OQ-RULESPLUGIN-5.

---

## 1. Product Role

**Problème:** The Business Rules part left Compound in B1 (business-rules-out) but still lives only in `<claude-config>`, so no other machine nor project can install it.

**Décision (autonome):** `rb-business-rules` is a packaging of the existing skill and command, renamed: rule catalog, rule curator. It is not a new rule engine, not a Compound component, and adds no behaviour beyond the renaming and the fixes needed to run outside `<claude-config>`.

**Rationale:** The behaviour was validated in B1; the story's value is portability and the new names.

---

## 2. Target Audience

**Décision (autonome):** Nicolas first, on Windows, macOS and Linux, in projects with and without RB Compound. Then any Claude Code user keeping a rule catalog, once the repo is public.

**Rationale:** The story's client code is Nicolas's Claude Code; the MIT licence keeps the door open to others at no cost.

---

## 3. Core Problem

**Problème:** `/record-rule` is reachable only on the machine holding `<claude-config>`, and its words (registry) contradict the names decided for the BR part (OQ-RULESOUT-3).

**Décision (autonome):** Solve both in one delivery: a standalone plugin repo whose texts carry the new names.

**Rationale:** Renaming in `<claude-config>` too would be thrown away at plugin-rollout, which removes the copies.

---

## 4. Unique Value Proposition

**Décision (autonome):** A two-command install of a discipline that keeps a project's rules few, numbered once, and written in its UL, with a single writer that the model cannot launch on its own.

**Rationale:** The guardrail (four tests, user-typed command) is what a plain "write rules in a file" convention lacks.

---

## 5. Functional Scope

In:

- `.claude-plugin/plugin.json` and `marketplace.json`, both named `rb-business-rules`, source `./`, no `version`, author and owner Robusta Build, licence MIT.
- `LICENSE` MIT, "Copyright (c) 2026 Robusta Build".
- `skills/business-rule/SKILL.md`, standard fields only, renamed, naming its command `/rb-business-rules:record-rule`.
- `commands/record-rule.md`, renamed, loading `rb-business-rules:business-rule` by its full name, keeping `disable-model-invocation: true`.
- The created catalog header, with no path outside the plugin and "the user" instead of a person.
- `README.md`, by docman at submit.
- A local git repo, initialised, not pushed.

Out:

- Any `Route` value, read or written; `Route: curator` stays reserved for later.
- Detection of a duplicate or contradicting rule: the command does not do it today; adding it is a new feature.
- Migration of the existing catalogs: their headers, headings and entry forms stay as written.
- Changes to `<claude-config>` (plugin-rollout), to `rb-compound`, and the listing in the `robusta-build` marketplace (plugin-publish).
- GitHub repo, push, visibility, install: hand-offs.

**Décision (autonome):** Copy, rename, de-personalise; nothing else.

**Rationale:** Every extra behaviour would also have to land in the `<claude-config>` copy until plugin-rollout, which doubles the cost of each change.

---

## 6. Core Features

### Feature: Plugin and marketplace manifests

**Capability:** The repo is both the plugin and its marketplace, MIT, with no fixed version, modelled on `rb-compound`.

**Acceptance Criteria:** AC-RULESPLUGIN-1, AC-RULESPLUGIN-5 (from the story)

**Test Approach:** `claude plugin validate <checkout>` plus a static sweep listing the checkout's files: two manifests, `LICENSE`, one skill, one command, the README, nothing under `agents/` or `hooks/`, no `bulker`. AC-5 by Nicolas on his machines.

---

### Feature: Renamed skill `rb-business-rules:business-rule`

**Capability:** Cite, test, record or reword a BR, with the vocabulary rule catalog and rule curator, naming its command by its full name.

**Acceptance Criteria:** AC-RULESPLUGIN-3, AC-RULESPLUGIN-4 (from the story)

**Test Approach:** Static sweep: whole-word grep for the banned words and names, for `<claude-config>`, for `Route`, for any Compound agent name.

---

### Feature: Command `/rb-business-rules:record-rule`

**Capability:** Record a validated rule under the next number of its Infix, or reword a recorded one, in `business-rules.md` at the project root; one-line replies.

**Acceptance Criteria:** AC-RULESPLUGIN-2, AC-RULESPLUGIN-3, AC-RULESPLUGIN-4, AC-RULESPLUGIN-6 (from the story)
- Proposed to storyman: Given a catalog with no `## Rules` heading, When a rule is recorded under an Infix already present, Then it lands after the last rule of that Infix and nothing else of the file moves.
- Proposed to storyman: Given a catalog with a retired number in an Infix, When a rule is recorded under it, Then it takes 1 + the highest number and the hole stays.
- Proposed to storyman: Given the `<claude-config>` copies beside the plugin, When the user types the plugin's command, Then the plugin's skill is loaded and a created catalog says rule catalog.

**Test Approach:** One live run, the only one of the story: `claude -p "/rb-business-rules:record-rule <INFIX> <rule>" --plugin-dir <checkout>` in a throwaway git repo with no catalog, `--permission-mode "${COMPOUND_PERMISSION_MODE:-auto}"`, an allow-list of plain forms only. It checks the catalog created with number 1, its header, the one-line reply, and the Skill call on `rb-business-rules:business-rule` in the log. AC-6 and the edge cases above by a static read of the command's text: `disable-model-invocation: true`, the placement rule, the numbering rule, the refusal destinations.

---

### Feature: Coexistence with `rb-compound` and the `<claude-config>` copies

**Capability:** Installed beside `rb-compound` and the `<claude-config>` copies, each keeps its own names and none names the other.

**Acceptance Criteria:** AC-RULESPLUGIN-5, AC-RULESPLUGIN-6 (from the story)

**Test Approach:** Static grep both ways on skills, commands, agents and README; the live run above proves the plugin's command resolves to the plugin's skill while the copies are loaded.

---

## 7. Critical Edge Cases

**Décision (autonome):** The edge cases worth carrying into the story are those of real catalogs, read on this machine: no `## Rules` heading, three entry forms, retired numbers, a header that still says registry, and a project without UL glossary. They are listed in the AC challenge above.

**Rationale:** Eight of the nine existing catalogs would hit at least one of them on the first recording.

---

## 8. Non-Functional Constraints

- Security: the plugin reads only the project root (`git rev-parse --show-toplevel`, else the working directory) and its own skill; it writes `business-rules.md` only, on the command the user types.
- Portability: no path outside the plugin root, no shell form specific to one OS; the command lets the model run `git` through Bash or PowerShell.
- Cost: one live `claude -p` run for the whole acceptance; everything else static.
- Permissions: never forced, `${COMPOUND_PERMISSION_MODE:-auto}`; the live run's allow-list holds no `rtk` form.
- Licence: MIT, distinct from `rb-compound`'s PolyForm Noncommercial; the README never presents the two as one offer.

**Décision (autonome):** Static first, one live run.

**Rationale:** Nicolas's standing limit on quota, and the behaviour under test was already validated in B1.

---

## 9. External Dependencies

- Claude Code's plugin system: namespacing `rb-business-rules:`, `disable-model-invocation` on a plugin command, marketplace from a GitHub repo.
- GitHub org `robusta-build`: repo creation and push by Nicolas.
- git: project root resolution.

During the transition, until plugin-rollout, two paths write the same file:

```
  /record-rule                      /rb-business-rules:record-rule
  (<claude-config> copy, unchanged)       (plugin rb-business-rules [new])
        │ loads                            │ loads
        ↓                                  ↓
  skill business-rule               skill rb-business-rules:business-rule
  (created header: registry)        (created header: rule catalog)
        │ writes                           │ writes
        └─────────────────┬────────────────┘
                          ↓
            business-rules.md at the project root
```

**Décision (autonome):** Both paths stay valid; the plugin accepts a catalog created by either and never rewrites its header.

**Rationale:** No machine loses `/record-rule` before it has the plugin, as the story requires.

---

## 10. Major Risks

- Drift between the two copies: a fix lands in the plugin and is forgotten in `<claude-config>`. Mitigation: the story's rule, plugin first, then the copy; plugin-rollout ends it.
- Wrong skill loaded: a bare `business-rule` in the plugin's command picks the `<claude-config>` copy. Mitigation: full name in the command, checked by the live run's log.
- `claude -p` not expanding a plugin command marked `disable-model-invocation`: the live run would fail for a harness reason. The single live run is the proof; if it fails there, the AC is checked by Nicolas at install.
- Double install after plugin-publish: the plugin reachable from the `rb-business-rules` and the `robusta-build` marketplaces. For plugin-publish to settle; not this story's.
- Adoption outside Compound: refusal destinations name `R-` and `AC`, Compound document words. Accepted by the story's AC-6.

---

## 11. Boundaries

One block; no overview figure.

### CLI API of app `rb-business-rules` — new

Client code: the Claude Code session of a project keeping a rule catalog, with or without RB Compound.

```
/plugin marketplace add robusta-build/rb-business-rules
/plugin install rb-business-rules@rb-business-rules
claude --plugin-dir <checkout>              # trial without install

/rb-business-rules:record-rule <INFIX> <rule>
/rb-business-rules:record-rule BR-<INFIX>-<n> <rule>
```

- Skill: `rb-business-rules:business-rule`, loaded on the user's explicit request or by the command.
- Replies, one line each:
  - `recorded BR-<INFIX>-<n> in <path>`
  - `reworded BR-<INFIX>-<n> in <path>`
  - `not recorded: <INFIX> is not 5 to 15 uppercase letters`
  - `not recorded: BR-<INFIX>-<n> is not in the rule catalog`
  - `not recorded: fails <test> — goes to <UL | R- in the design | AC in the story>`
- Output: `business-rules.md` at the project root, the rule catalog.
- Files of the repo: `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `skills/business-rule/SKILL.md`, `commands/record-rule.md`, `LICENSE`, `README.md`.

Dependencies: the plugin depends on nothing. `rb-compound` and the `<claude-config>` copies neither depend on it nor are depended on; their APIs are unchanged.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update rules-plugin-publish avec brainstorm`: fold the edge cases above, reword AC-RULESPLUGIN-6 ("When on lit la commande", coexistence scoped to skills, commands, agents and README), fold OQ-RULESPLUGIN-6 and the answers to OQ-RULESPLUGIN-4 and OQ-RULESPLUGIN-5.
- `designman` on the story: the static sweep and the single live run under the story's `tests/`, as in the earlier B3 and B4 stories.
- Hand-offs to Nicolas, unchanged: create `robusta-build/rb-business-rules`, public, push; install on Windows, macOS and Linux and check AC-RULESPLUGIN-5; then `storyman done rules-plugin-publish`.
