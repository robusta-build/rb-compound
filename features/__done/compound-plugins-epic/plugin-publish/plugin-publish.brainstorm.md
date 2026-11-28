---
lastUpdate: '2026-11-19'
infix: PLUGINPUBLISH
---
# Brainstorm: plugin-publish

**Participants:** bsman (autonomous)
**Source:** `features/compound-plugins-epic/plugin-publish/plugin-publish.story.md`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Code read: `<checkout>` (branch `epic/compound-plugins-epic`) and `<home>/code/robusta/rb-business-rules`. The plugin cache holds only `robusta-build/rb-compound`: no Superpowers copy is installed, so its README was not read.

State found:

- `.claude-plugin/marketplace.json` lists `rb-compound` alone (source `./`, no `version`); `plugin.json` carries `license: PolyForm-Noncommercial-1.0.0`, no `version`.
- `README.md` still says "The repository is private" and carries the `gh auth login` credential block (§Install from GitHub).
- `skills/commit/SKILL.md` description: "...Load it before any git commit." It loads in every session of the plugin and says nothing of the user's request.
- `rb-business-rules` has its own marketplace of the same name, MIT, no `version`; no file of `rb-compound` names it (`git grep` on agents, skills, commands, hooks: no hit).
- Personal strings in tracked files: `C:\Users\nicolas.zozol\.claude\...` in `bulker/test/fixtures/corpus/poste-dev/poste-dev.brainstorm.md`, and `Nicolas Zozol` in the copyright line of `skills/bulkman-method/scripts/masala-parser/LICENSE`. No `rtk`, no Rooftop, no `<claude-config>`.

---

## Acceptance Criteria challenge

- AC-PLUGINPUBLISH-1: testable (read the JSON), business language. Sufficient. The "sans version figée" clause is read on both manifests and on each marketplace entry.
- AC-PLUGINPUBLISH-2: testable clause by clause, but eight clauses in one AC. Verdict: keep, test per clause. "Les vrais verbes des agents" is made checkable: every verb quoted in the first steps is a form listed in the README's agent list.
- AC-PLUGINPUBLISH-3: the description part is testable (text). The negative part (an unrelated question does not load the skill) is model behaviour, sonnet-dependent: testable by one live run, not deterministic. Verdict: keep, one live run, a failure fixes the description wording.
- AC-PLUGINPUBLISH-4: testable in a temporary config directory, with the project folder compared before and after. "Claude connaît la routine" is read from the session start: the `SessionStart` hook output and a plain question that only the routine answers.
- AC-PLUGINPUBLISH-5: testable by transcript and files; the "absent from the plugin" clause needs a closed list of the plugin's agents and skills and a closed list of absent slang words (`wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`). Verdict: sufficient, costly (four live runs, sonnet, non-deterministic).
- AC-PLUGINPUBLISH-6: testable by `git grep`, but it mixes two things: publication hygiene (README and strings) and install behaviour of a catalogue entry whose repository is missing. Verdict: keep as one AC, two tests. Its string ban meets a conflict with the third-party notice, see Gap-PLUGINPUBLISH-1.

Business edge cases proposed to storyman:

- Proposed to storyman: Given Nicolas's machine, which already has the marketplace `robusta-build` added from the local checkout, When he runs `marketplace add robusta-build/rb-compound` from GitHub, Then the README gives no step for it and the hand-off to Nicolas says to remove the local marketplace first.
- Proposed to storyman: Given a developer who installs only `rb-business-rules@robusta-build`, When the session starts, Then no Compound agent, hook or message appears, and removing `rb-compound` later leaves it working (extends AC-PLUGINPUBLISH-1).
- Proposed to storyman: Given a developer who already has `rb-business-rules@rb-business-rules` installed, When he installs `rb-business-rules@robusta-build`, Then the README or the hand-off states which marketplace to keep, so the plugin is not loaded twice.
- Proposed to storyman: Given a company reading the README, When it looks for the price or a contact address, Then it finds only the link to robusta.build and the one-sentence license, nothing that a later license-key batch contradicts (extends AC-PLUGINPUBLISH-2 and 6).
- Proposed to storyman: Given the repository tracked files, When the personal-name check runs, Then the copyright line of the bundled third-party license is not a violation, and the `poste-dev` test fixture carries no personal path (completes AC-PLUGINPUBLISH-6, see Gap-PLUGINPUBLISH-1).
- Proposed to storyman: Given a developer who followed the old README (private repository, `gh auth login`), When he reads the new one, Then no credential step remains and an update by `/plugin marketplace update robusta-build` is the only advice left for him.

---

## 1. Product Role

**Problème:** The repository is public, its README still describes a private one, and the marketplace lists one plugin.

**Décision (autonome):** plugin-publish is the storefront story: marketplace, README, one skill description, a local replay. It adds no feature and no agent.

**Rationale:** The story says it delivers what is built and verified locally; license-key (B9) comes after.

---

## 2. Target Audience

**Problème:** Who reads the README.

**Décision (autonome):** A developer who knows Claude Code and its `/plugin` command, working on a non-commercial project, and a technical lead who must decide whether a paid license applies.

**Rationale:** Both appear in the story (install in two commands; "savoir quand une licence payante s'impose").

---

## 3. Core Problem

**Problème:** A stranger cannot install or judge the plugin from what the repository says today.

**Décision (autonome):** Fix four things: the false "private" sentence, the one-command-short install path, the license reading, the always-loading `commit` description.

**Rationale:** Each one is a public defect visible in the files read above.

---

## 4. Unique Value Proposition

**Problème:** What the README sells.

**Décision (autonome):** The documentation-first routine (epic, story, design, test-first) as one plugin, installed in two commands. The README is modelled on Superpowers' pattern (install, a short basic workflow, what is inside, updating, license) as known from outside this repo; its copy is not installed locally, so no wording is taken from it.

**Rationale:** The epic names Superpowers as the model; the structure carries the value, not its sentences.

**Options considérées:**
- Copy the Superpowers sections one by one: rejected, not readable here.

---

## 5. Functional Scope

In:

- `marketplace.json`: second entry `rb-business-rules`.
- `README.md` rewrite: install, trial by `--plugin-dir`, license, source-available, robusta.build, first steps; the "private" sentence and the `gh auth` block removed; the Compatibility, Updates and bulker sections kept.
- `skills/commit/SKILL.md`: description only.
- `rb-compound.archi.md`: the marketplace line.
- Public-string clean-up of the tracked files (fixture path).
- Local replay: static checks and live runs under sonnet.

Out:

- Push, visibility, release, tag, PR, marketplace publication (hand-offs to Nicolas).
- License number (B9), Windows and Linux checks, a `version` field, an icon.
- Any citation of `rb-business-rules` in an agent, a skill or a command.
- A port to `<claude-config>`.

**Décision (autonome):** Scope as above.

**Rationale:** It follows the story's hand-offs and the run constraints.

---

## 6. Core Features

### Feature: Marketplace with two entries

**Capability:** `robusta-build` lists `rb-compound` (source `./`) and `rb-business-rules` (its GitHub repository `robusta-build/rb-business-rules`), both without `version`. The `rb-business-rules` description is the one of its own `plugin.json`, copied.

**Acceptance Criteria:** AC-PLUGINPUBLISH-1 (verdict above)
- Proposed to storyman: Given a developer who installs only `rb-business-rules@robusta-build`, When the session starts, Then nothing of Compound loads.

**Test Approach:** script reading the two JSON files (names, no `version`, no mention of `rb-business-rules` outside `marketplace.json`, README and archi file); `claude plugin validate` in a temporary `CLAUDE_CONFIG_DIR`; local `marketplace add` of the checkout and `install rb-compound@robusta-build`.

---

### Feature: README storefront

**Capability:** Install in two commands, trial by `claude --plugin-dir`, license sentence, source-available wording, robusta.build link, first steps with the real verbs (`epicman <epic>`, `storyman <feature>`, `designman <story>`, `tddman` then `LFG`).

**Acceptance Criteria:** AC-PLUGINPUBLISH-2, AC-PLUGINPUBLISH-6
- Proposed to storyman: the two edge cases on the old private README and on price and contact.

**Test Approach:** script on `README.md`: both install commands present in order; `PolyForm Noncommercial 1.0.0` and `source-available` present; `open source` appears only in a negation; no `@`-address, no currency sign; every verb of the first steps is found in the agent list; no `private`/`privé`, no `license number`, no "Windows verified" claim. The forbidden-string check runs on all tracked files.

---

### Feature: `commit` description

**Capability:** The description says when to load the skill and nothing more.

Proposed text: "Commit convention and precommit checklist (`type(scope): description`, no AI attribution). Load it only when the user asks for a commit or types `/rb-compound:commit`. It runs no command by itself."

**Acceptance Criteria:** AC-PLUGINPUBLISH-3 (verdict above)

**Test Approach:** text check (one or two sentences, no "automatic", no "before any"); one live `claude -p` run under sonnet with the plugin and an unrelated question, the stream searched for a `commit` Skill call. `disable-model-invocation` is not used: boss loads the skill with the Skill tool.

---

### Feature: First-session replay

**Capability:** A fresh project, no `CLAUDE.md`, `claude --plugin-dir <checkout>`: agents `rb-compound:` listed, routine known.

**Acceptance Criteria:** AC-PLUGINPUBLISH-4, AC-PLUGINPUBLISH-5 (verdicts above)

**Test Approach:**
- AC-4: temporary `CLAUDE_CONFIG_DIR`, one `claude -p` run, project folder compared before and after.
- AC-5: one scratch project (English README, `git init`, no test dependency), one run per agent under sonnet: epicman, storyman, designman, tddman. Transcripts checked for the plugin's agent, skill and slang names only; the documents checked for the Compound format and the English README language.

---

## 7. Critical Edge Cases

Listed in the AC challenge section. The ones that need a test of their own: the missing repository of a catalogue entry (install fails, `rb-compound` unaffected), and the second `robusta-build` marketplace of Nicolas's machine.

**Décision (autonome):** The missing-repository case is tested locally with a temporary config directory and `GIT_TERMINAL_PROMPT=0`, so no credential prompt can hang the run; the entry points to a name that cannot exist.

**Rationale:** The real repository may exist when the test runs (hand-off), so the real entry cannot prove the failure.

---

## 8. Non-Functional Constraints

- Quota: one live run per agent for AC-5, one run for AC-3, one for AC-4: six live runs at most.
- The plugin works with sonnet; no permission mode is forced; no `rtk` form in any allow-list.
- No secret, e-mail address or price in public files.

**Décision (autonome):** Static checks first and free; live runs last, once each.

**Rationale:** A live run is the only costly step.

---

## 9. External Dependencies

- GitHub: `robusta-build/rb-compound` (public) and `robusta-build/rb-business-rules` (public or not: hand-off of rules-plugin-publish).
- robusta.build as a link target.
- Claude Code `/plugin` commands and the `claude plugin validate` command.
- Node 20.11+ for the hook, already documented.

**Décision (autonome):** No new dependency.

**Rationale:** The story adds text and one JSON entry.

---

## 10. Major Risks

- A live run under sonnet drifts (an agent proposes `lfg`): the fix goes into the method skill's text, never into the model or a permission mode.
- The `commit` description still loads on unrelated questions: reword and rerun the single run.
- `marketplace add` fails on Nicolas's machine because of the old local marketplace of the same name.
- The README promises what B9 or the postponed Windows and Linux checks do not yet deliver.
- OQ-COMPOUNDPLUGIN-18 in the epic is still pending: the story follows its Proposition (public with README and license); the repository is already public, so nothing in this brainstorm depends on its answer.

**Décision (autonome):** Accept these; each has a stated fix above.

**Rationale:** None is blocking.

---

## 11. Boundaries

Overview, apps zoom:

```
  developer's Claude Code
        │
        │ CLI: marketplace add, install, --plugin-dir
        ↓
  marketplace robusta-build  [modified]
  (in the repo of app rb-compound)
        │                     │
        │ source ./           │ source github repo, catalogue only
        ↓                     ↓
  app rb-compound         app rb-business-rules
  [modified]              (not changed)
```

No arrow goes from `rb-compound` to `rb-business-rules`: the entry is a catalogue line.

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of any developer; the one of Nicolas.

```
/plugin marketplace add robusta-build/rb-compound
/plugin install rb-compound@robusta-build
/plugin install rb-business-rules@robusta-build   # new entry
claude --plugin-dir <checkout>                    # trial
```

`marketplace.json`: `plugins` goes from one entry to two (`rb-compound`, `rb-business-rules`); no `version` anywhere.

### skill API of package `commit` in app `rb-compound` — modified

The front matter `description` only; `/rb-compound:commit` and the Skill tool call of boss keep working.

No new type, interface or package. The sketch is complete; nothing is undrawable.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `storyman update plugin-publish with brainstorm`: folds the answers and the proposed edge cases above; adds the clean-up of the `poste-dev` fixture path (`C:\Users\nicolas.zozol\...`), a verified defect that falls under AC-PLUGINPUBLISH-6.
- `designman plugin-publish`: README outline and wording, the exact `commit` description, the sweep passes, the temporary-config recipe for the live runs.
- Hand-off for Nicolas, before his GitHub install: remove the local marketplace `robusta-build` (and decide which of `rb-business-rules@rb-business-rules` or `@robusta-build` to keep), then the hand-offs already listed in the story.
