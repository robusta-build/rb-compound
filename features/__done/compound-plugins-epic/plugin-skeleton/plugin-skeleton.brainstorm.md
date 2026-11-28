---
lastUpdate: '2026-11-17'
infix: SKELETON
---
# Brainstorm : plugin-skeleton

**Participants :** bsman (autonomous)
**Source :** [plugin-skeleton.story.md](plugin-skeleton.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Facts read before deciding (Claude Code 2.1.322 on this machine, docs `plugins/host-marketplace` and `plugin-marketplaces` read on 2026-11-17):

- `marketplace.json` requires `name`, `owner` and `plugins`; an entry needs `name` and `source`, and its `name` must equal the `name` of `plugin.json`.
- Without `version` in `plugin.json` and in the marketplace entry, an installed machine tracks the commits.
- Background auto-update is off by default for a third-party marketplace. It is turned on per machine in `/plugin` > Marketplaces; otherwise an update arrives with `/plugin marketplace update robusta-build` or `claude plugin update rb-compound@robusta-build`.
- A private GitHub marketplace uses the machine's git credentials: `owner/repo` probes SSH first, then HTTPS. HTTPS works only with a stored credential (`gh auth login` then `gh auth setup-git`). `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1` skips the probe; `/plugin` inside a session does not fall back on its own.
- A marketplace added from a local path loads its plugin in place: an uncommitted edit is live at the next session.
- `claude plugin validate <path>`, `claude plugin details <name>` (component inventory and token cost) and `claude --plugin-dir <path>` (one session, no install) exist in the local CLI.
- A subagent receives the user's `CLAUDE.md` (seen in this run's own context): the deslop cut keeps the machine's slop list readable.
- Repo `robusta-build/rb-compound`: one commit `7dd3fba` (MIT `LICENSE`), remote on GitHub, clean tree.
- In the shared skills, the only outside-root reads are `deslop/SKILL.md:21` (`<claude-config>/CLAUDE.md`) and `open-question/SKILL.md:48` and `:65` (Rooftop paths); Rooftop is named at `open-question/SKILL.md:48`, `:54`, `:65`. This matches the inventory and the story's cuts.
- `skills/humanize/SKILL.Md` is tracked in git with an uppercase `M`; storyman loads it as `humanize` (`agents/storyman.md:246`), the folder name, while its header says `humanizer`.

---

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-SKELETON-1 : business language, testable in parts only. The run can install from the local checkout on macOS; the form written in the AC (`robusta-build/rb-compound` from GitHub) needs a push, and Windows and Linux are Nicolas's machines (OQ-SKELETON-4). "Commande" should read "fichier de `commands/`": every skill is also invocable as `/rb-compound:<skill>`.
- AC-SKELETON-2 : testable (file listing, JSON, license text diff, `gh repo view --json visibility`). Insufficient on one point: the marketplace entry must carry no `version` either, or the plugin is pinned again.
- AC-SKELETON-3 : testable by a grep; the AC should name its patterns so the check is repeatable: `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, and `rooftop` case-insensitive. "The global CLAUDE.md" in relevant-oq names instructions already loaded, not a path, and stays.
- AC-SKELETON-4 : testable by `diff -r` against `<claude-config>/skills/<skill>`; sufficient. The expected hunks are three in open-question and one in deslop, none elsewhere.
- AC-SKELETON-5 : testable; insufficient. The rename `SKILL.Md` → `SKILL.md`, carried by the Boundaries, is missing from the AC.
- AC-SKELETON-6 : three cases in one AC; to split. Its first clause, "produit le même document qu'avant", is not testable as written: two runs of an agent never write the same bytes. Its third clause has no action in its When: auto-update is off by default.

Business edge cases the AC miss, proposed to storyman:

- Proposed to storyman (rewrites AC-SKELETON-6, first clause): Given the plugin installed, When an agent of `<claude-config>` loads `open-question`, Then it loads `open-question` of `<claude-config>`, not `rb-compound:open-question`, and no file of `<claude-config>/agents/` or `<claude-config>/skills/` changed in this story, humanize apart.
- Proposed to storyman (rewrites AC-SKELETON-6, third clause): Given a machine with `rb-compound` installed and auto-update off, When a commit is pushed on `main` and Nicolas runs `/plugin marketplace update robusta-build`, Then the next session loads the new skill content, `plugin.json` still without `version`; with auto-update turned on in `/plugin`, no command is needed.
- Proposed to storyman: Given a machine with no GitHub SSH key in its agent and no stored HTTPS credential, When Nicolas runs `/plugin marketplace add robusta-build/rb-compound`, Then the add fails and the README names the remedy: `gh auth login` then `gh auth setup-git`, or `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1`.
- Proposed to storyman: Given the machine where the marketplace is added from the local checkout `~/code/robusta/rb-compound`, When Nicolas edits a skill without committing, Then the next session loads the edit; the README says so and points to `claude --plugin-dir` for trials.
- Proposed to storyman: Given a change to a shared skill decided after this story, When it is written, Then it lands in the plugin copy and in the `<claude-config>` copy, and the AC-SKELETON-4 diff still shows only the cuts (follows the Proposition of OQ-SKELETON-5).
- Proposed to storyman (completes AC-SKELETON-5): Given `<claude-config>` cloned on Linux, When storyman loads `humanize`, Then `git ls-files skills/humanize` shows `SKILL.md` and the skill loads.

---

## 1. Product Role

**Problème:** `rb-compound` must exist as an installable package before B4 moves agents into it.

**Décision (autonome):** A foundation plugin: a manifest, a marketplace, a license, a README and the seven shared skills. It is not yet RB Compound: no agent, no role skill, no bootstrap skill, no hook, and it replaces nothing in `<claude-config>`.

**Rationale:** B4 stories need a plugin that installs before they add anything to it.

---

## 2. Target Audience

**Problème:** Who installs it in B3.

**Décision (autonome):** Nicolas alone, on his macOS, Windows and Linux machines, with git access to the private repo. No outside developer until plugin-publish (OQ-COMPOUNDPLUGIN-18 in the epic, followed).

**Rationale:** The repo stays private and the plugin has no agent yet: nothing in it serves anyone else.

---

## 3. Core Problem

**Problème:** Compound only exists mixed into `<claude-config>`; nothing proves it can install as a plugin, under its name prefix, next to the copies Nicolas uses daily.

**Décision (autonome):** Prove the packaging path end to end on the smallest content that already stands alone: the shared skills, which need no agent to load.

**Rationale:** Packaging problems (manifest, marketplace at the repo root, private access, updates without version) surface on seven files as well as on seventy.

---

## 4. Unique Value Proposition

**Options considérées:**
- Start the plugin with one agent and its skills: shows a real `rb-compound:<agent>`, but mixes the packaging with B4's thin-agent work.
- Start with the shared skills only: every later story loads them.

**Décision (autonome):** Shared skills only, as the story says.

**Rationale:** They have no dependency on agents, and every B4 role skill loads them.

---

## 5. Functional Scope

**Décision (autonome):**

- In: `.claude-plugin/plugin.json` (`name: rb-compound`, `description`, `author: Robusta Build`, `license: PolyForm-Noncommercial-1.0.0`, no `version`); `.claude-plugin/marketplace.json` (`name: robusta-build`, `owner: Robusta Build`, one entry `rb-compound`, `source: "./"`, no `version`); `LICENSE` PolyForm Noncommercial 1.0.0 with its Required Notice for Robusta Build; `README.md`; the seven skills with the story's cuts; humanize's header and file name in `<claude-config>`; three terms in `<claude-config>/ubiquitous-language.md`.
- Out: agents, role skills, `bulker`, templates, the bootstrap skill, `/start`, hooks, `ubiquitous-language.md` in the plugin (bootstrap-skill), removal of the `<claude-config>` copies (plugin-rollout), any `license` field in the skills, publication.

**Rationale:** A `license` field in each skill would break AC-SKELETON-4's "only the cuts" diff, and the root `LICENSE` covers every file.

---

## 6. Core Features

### Feature: Plugin manifest and private marketplace

**Capability:** The repo root is both the plugin `rb-compound` and the marketplace `robusta-build`; a machine with git access adds it and installs from it.

**Acceptance Criteria:** AC-SKELETON-1, AC-SKELETON-2 (from the story)
- Proposed to storyman: the missing-credential case and the no-`version`-on-the-entry point (see Acceptance Criteria challenge).

**Test Approach:** `claude plugin validate` on the repo root; then, in a temporary `CLAUDE_CONFIG_DIR` on macOS, `claude plugin marketplace add <checkout>`, `claude plugin install rb-compound@robusta-build`, `claude plugin list` and `claude plugin details rb-compound`, which must show 7 skills and no agent, command or hook. The GitHub install on three machines: OQ-SKELETON-4.

---

### Feature: License switch

**Capability:** `LICENSE` holds PolyForm Noncommercial 1.0.0, Required Notice for Robusta Build; the MIT text is gone; `plugin.json` names the SPDX id.

**Acceptance Criteria:** AC-SKELETON-2

**Test Approach:** Diff of `LICENSE` against the official text from polyformproject.org, the Required Notice line apart; `gh repo view robusta-build/rb-compound --json visibility` reads `PRIVATE`.

---

### Feature: Shared skills, copied with their cuts

**Capability:** The seven skills under `skills/`, `schematic/references/patterns.md` included, as copies of `<claude-config>/skills/` minus the cuts: open-question loses its contract reference and its three Rooftop mentions, deslop loses the read of `<claude-config>/CLAUDE.md`.

**Acceptance Criteria:** AC-SKELETON-3, AC-SKELETON-4
- Proposed to storyman: the fix-in-both-copies case (OQ-SKELETON-5).

**Test Approach:** One acceptance script in the plugin repo: `diff -r` of each skill against its `<claude-config>` copy with the expected hunks listed, the grep of AC-SKELETON-3, and a header check that only standard fields remain.

---

### Feature: humanize brought to the standard

**Capability:** `<claude-config>/skills/humanize`: `name: humanize`, `version` under `metadata`, file renamed `SKILL.md`; it stays outside the plugin.

**Acceptance Criteria:** AC-SKELETON-5
- Proposed to storyman: the file name in git (see Acceptance Criteria challenge).

**Test Approach:** `git ls-files skills/humanize` and a header read in `<claude-config>`'s existing test style (`tests/*.test.sh`).

---

### Feature: Coexistence with `<claude-config>`

**Capability:** The plugin and the daily `<claude-config>` copies live side by side without one shadowing the other.

**Acceptance Criteria:** AC-SKELETON-6, to split in three
- Proposed to storyman: the two rewrites of its first and third clauses (see Acceptance Criteria challenge).

**Test Approach:** A `claude -p --plugin-dir <checkout>` session on Nicolas's real configuration, which installs nothing: it lists both `open-question` and `rb-compound:open-question`. `git diff --stat` on `<claude-config>/agents/` and `<claude-config>/skills/` shows humanize only.

---

## 7. Critical Edge Cases

**Décision (autonome):** The six cases of the Acceptance Criteria challenge. The two that matter most: an update reaches a machine only through a command or an auto-update Nicolas turns on, and a shared-skill fix during B4 to B6 has two copies to keep aligned.

**Rationale:** Both are where the "no version" and "frozen copy" decisions meet daily use.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Security: no secret in the repo; access to the private marketplace rests on the machine's git credentials, never on a token in a file of the plugin.
- No network call from any plugin file; the license text is fetched once, by hand, at writing time.
- Cost: while both copies coexist, the seven skill descriptions sit twice in the session's skill listing; `claude plugin details` gives the token cost, to note in the story.
- Portability: no symlink, no executable, no path outside the root, LF files; the folder can later be dropped as-is under `.claude/skills/rb-compound/` of a repo (epic decision of 2026-11-17).
- License compliance: only files written by Robusta enter; humanize stays out (epic decision on Gap-INVENTORY-1).

**Rationale:** The epic's rules already fix these; the plugin adds only the credential and the duplicate-listing points.

---

## 9. External Dependencies

**Décision (autonome):** Claude Code with plugin and marketplace support (2.1.322 here); GitHub, private repo `robusta-build/rb-compound`; git with SSH or a stored HTTPS credential on each machine; `gh` for the visibility check; the PolyForm Noncommercial 1.0.0 text.

Two install paths, both supported, documented in the README:

```
  GitHub path, every machine            Local path, the dev machine
  /plugin marketplace add               /plugin marketplace add
    robusta-build/rb-compound             ~/code/robusta/rb-compound
      │ git clone, SSH then HTTPS             │ no copy
      ↓                                       ↓
  plugin cache, at a commit             plugin loaded in place
      │ update: /plugin marketplace           │ update: next session,
      │ update, or auto-update on             │ uncommitted edits included
      ↓                                       ↓
  rb-compound:<skill>                   rb-compound:<skill>
```

**Rationale:** The GitHub path is the AC's; the local path is what the run can test and what Nicolas's dev machine may use, with its in-place behaviour stated.

---

## 10. Major Risks

**Décision (autonome):**

- The frozen `<claude-config>` copies drift from the plugin before plugin-rollout: OQ-SKELETON-5; AC-SKELETON-4's diff is the guard.
- The GitHub path is never exercised by the run (no push, macOS only): OQ-SKELETON-4.
- `/plugin` inside a session does not fall back from SSH to HTTPS: a machine without an SSH key fails unless the README's variable or `gh auth setup-git` is in place.
- A case-only rename of `SKILL.Md` on macOS's case-insensitive file system is easy to lose in git; the AC-SKELETON-5 completion checks `git ls-files`.
- A wrong license text or Required Notice is a legal defect, not a bug: diffed against the official text.
- Twins in the listing: a session may pick `rb-compound:open-question` when a `<claude-config>` agent says "load open-question"; low risk, the Skill tool takes the exact name, and the contents differ only by the cuts.

**Rationale:** Each risk has a check or an entry; none blocks the design.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code, Nicolas's machines   Compound agents of `<claude-config>`
            │ CLI                     │ CLI         │ CLI
            ↓                         ↓             ↓ storyman only
  app `rb-compound` [new]     shared skills of   skill `humanize`
                              `<claude-config>`        of `<claude-config>`
                              [unchanged,        [modified]
                               frozen]
```

The plugin's skills are copies taken at writing time: no arrow joins `rb-compound` to `<claude-config>` at run time.

### CLI API of app `rb-compound` — new

Client code: the Claude Code of Nicolas, Windows, macOS and Linux.

- Marketplace: `robusta-build`, `/plugin marketplace add robusta-build/rb-compound`; update by `/plugin marketplace update robusta-build`, or auto-update turned on per machine.
- Install: `/plugin install rb-compound@robusta-build`; trial without install: `claude --plugin-dir <checkout>`.
- Manifests: `.claude-plugin/plugin.json` (name, description, author, license), `.claude-plugin/marketplace.json` (name, owner, one entry `rb-compound` of source `./`); neither carries a version.
- Skills: `rb-compound:boundaries`, `rb-compound:checker`, `rb-compound:code-comments`, `rb-compound:deslop`, `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:schematic`; they name each other by short name (OQ-SKELETON-6).
- Reads: the working project's files (`CLAUDE.md`, `ubiquitous-language.md`, `roadmap.yaml`) and the instructions Claude Code already loaded; nothing else.

### CLI API of skill `humanize` of `<claude-config>` — modified

Client code: storyman of `<claude-config>`.

- Loaded as `humanize`; header `name`, `description`, `allowed-tools`, `metadata` (holding `version`).
- File `SKILL.md`.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update plugin-skeleton avec brainstorm`: split AC-SKELETON-6 in three with the two rewrites, complete AC-SKELETON-2 (no `version` on the marketplace entry) and AC-SKELETON-5 (file name in git), name the grep patterns of AC-SKELETON-3, add the business edge cases above, and fold the signed entries.
- `designman features/compound-plugins-epic/plugin-skeleton/plugin-skeleton.story.md`: the acceptance script, the README outline (both install paths, credentials, update, license) and the test plan of OQ-SKELETON-4.
- Measure with `claude plugin details rb-compound` the token cost of the seven skills once installed, and note it in the story.
