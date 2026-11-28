---
lastUpdate: '2026-11-17'
feature: plugin-skeleton
infix: SKELETON
status: IMPLEMENTED
statusDate: '2026-11-17'
commit: 'ad20ef1'
sources: '[story](plugin-skeleton.story.md), [brainstorm](plugin-skeleton.brainstorm.md), [epic](../compound-plugins.epic.md), [inventory](../compound-inventory/compound-inventory.inventory.md)'
---
# Design: the `rb-compound` plugin skeleton and its shared skills


## Goal

The repo `~/code/robusta/rb-compound` becomes the plugin `rb-compound` and the marketplace `robusta-build`: two manifests, the PolyForm Noncommercial `LICENSE`, and the seven shared skills copied from `<claude-config>` minus the story's cuts. In `<claude-config>`, humanize gets a standard header and a `SKILL.md` file name, and an acceptance sweep next to the story checks both repos. The `README.md` and the glossary entries are docman's, per the story's Documentation updates. Why: [story](plugin-skeleton.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code,           Compound agents of `<claude-config>`
  Nicolas's machines       │ CLI              │ CLI, storyman only
        │ CLI              ↓                  ↓
        ↓             shared skills of    skill `humanize`
  app `rb-compound`   `<claude-config>`         of `<claude-config>`
  [new]                                   [modified]
        ↑                  ↑                  ↑
        │ CLI, reads       │ reads            │ reads, git
        │                  │                  │
  skeleton-sweep.test.sh [new], story folder of `<claude-config>`
        ↑ CLI
  Nicolas, the implementer, boss
```

The plugin's skills are copies taken at implementation time: nothing joins `rb-compound` to `<claude-config>` at run time.

### CLI API of app `rb-compound` — new

Client code: the Claude Code of Nicolas, Windows, macOS and Linux.

Repo root = plugin root = marketplace root. Files, none other:

```
rb-compound/
  .claude-plugin/plugin.json
  .claude-plugin/marketplace.json
  LICENSE
  README.md                              docman, at submit
  skills/boundaries/SKILL.md
  skills/checker/SKILL.md
  skills/code-comments/SKILL.md
  skills/deslop/SKILL.md
  skills/open-question/SKILL.md
  skills/relevant-oq/SKILL.md
  skills/schematic/SKILL.md
  skills/schematic/references/patterns.md
```

Manifests:

```jsonc
// .claude-plugin/plugin.json
{
  "name": "rb-compound",
  "description": "<one sentence: Compound shared skills, agents to come>",
  "author": { "name": "Robusta Build" },
  "license": "PolyForm-Noncommercial-1.0.0"
}

// .claude-plugin/marketplace.json
{
  "name": "robusta-build",
  "description": "<one sentence: Robusta Build plugins>",
  "owner": { "name": "Robusta Build" },
  "plugins": [
    { "name": "rb-compound", "source": "./", "description": "<same as plugin.json>" }
  ]
}
```

Invocations, as in the story:

```
/plugin marketplace add robusta-build/rb-compound      GitHub, every machine
/plugin install rb-compound@robusta-build
/plugin marketplace update robusta-build                or auto-update in /plugin > Marketplaces
claude plugin marketplace add <path-to-checkout>        local path, loaded in place
claude --plugin-dir <path-to-checkout>                  one session, no install
```

Skills: `rb-compound:boundaries`, `rb-compound:checker`, `rb-compound:code-comments`, `rb-compound:deslop`, `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:schematic`. They name each other by short name.

Errors:

- `marketplace add robusta-build/rb-compound` fails on a machine with no GitHub SSH key and no stored HTTPS credential; `/plugin` in a session does not fall back from SSH to HTTPS. Remedy in the README.

Guarantees:

- No `version` key in either manifest: a machine tracks the commits of `main`.
- No plugin file reads outside the working project and the instructions Claude Code already loaded; none names Rooftop.
- Each skill equals its `<claude-config>/skills/<skill>` copy minus the cuts of R-SKELETON-42 and R-SKELETON-43.

### CLI API of skill `humanize` of `<claude-config>` — modified

Client code: storyman of `<claude-config>`, by name `humanize`.

```yaml
# skills/humanize/SKILL.md (was SKILL.Md)
---
name: humanize            # was humanizer
description: |            # unchanged
  …
allowed-tools:            # unchanged
  - …
metadata:
  version: "2.1.1"        # was a top-level key
---
```

Body unchanged. The skill stays outside the plugin.

### CLI API of the acceptance sweep `skeleton-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/plugin-skeleton/tests/skeleton-sweep.test.sh <path-to-rb-compound-checkout>
```

- Input: the checkout path, required. `<claude-config>` is the git toplevel of the sweep's own folder, never `$HOME`. Files of the plugin: `git -C <checkout> ls-files --cached --others --exclude-standard`.
- Exit 0: every pass clean. Exit 1: at least one failure. Exit 2: cannot run (no argument, checkout not a git repo, `jq` or `claude` missing).
- Stdout: `== pass <n>: <name>` per pass, one `<path>: <failure>` per failure, `SKIP <what>: <reason>` for a check that cannot run here; last line `FAIL: <n> failure(s)` or `OK: rb-compound matches plugin-skeleton`.
- Writes nothing in either repo; the install pass uses a `mktemp -d` config dir, removed on exit.

Passes:

1. Layout (AC-SKELETON-1, AC-SKELETON-2): the files of the plugin are the tree above, `README.md` optional until docman writes it; no `agents/`, `hooks/`, `commands/`; no symlink, no executable bit, no CR byte.
2. Manifests (AC-SKELETON-1, AC-SKELETON-2): with `jq`, the fields of the two manifests above, `plugin.json` keys within `name`, `description`, `author`, `license`; no `version` key at any depth; `claude plugin validate <checkout>` exits 0.
3. License (AC-SKELETON-2): line 1 `Required Notice: Copyright 2026 Robusta Build`, a line `# PolyForm Noncommercial License 1.0.0`, no `MIT License` nor `Permission is hereby granted`. The repo's visibility is not read: R-SKELETON-103.
4. Outside reads (AC-SKELETON-3): `grep -n -i -F` of `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop` on the files of the plugin finds nothing.
5. Copies (AC-SKELETON-4, AC-SKELETON-7): per skill, same file set as `<claude-config>/skills/<skill>`; `diff` in normal format gives 3 change blocks for open-question, 1 for deslop, 0 for the others; each removed line matches `rooftop` or `<claude-config>`, case-insensitive. Line numbers are never compared, so a fix landed in both copies keeps the pass green.
6. Headers (AC-SKELETON-4): each plugin `SKILL.md` front matter holds only `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`; `name` equals the folder name.
7. humanize (AC-SKELETON-5): `git ls-files skills/humanize` prints `skills/humanize/SKILL.md` alone; its front matter passes pass 6's rule with `name: humanize` and `metadata` holding `version`; no `skills/humanize` in the plugin.
8. Untouched (AC-SKELETON-6): under `agents/` and `skills/` of `<claude-config>`, the commits whose subject carries the scope `(plugin-skeleton)` and the uncommitted changes touch `skills/humanize/` only.
9. Install (AC-SKELETON-1 local part, AC-SKELETON-7): with `CLAUDE_CONFIG_DIR` set to the temp dir, `claude plugin marketplace add <checkout>` then `claude plugin install rb-compound@robusta-build` exit 0; `claude plugin list --json` gives `readFromFolder` equal to the checkout; `claude plugin details rb-compound` reads `Skills (7)` with the seven names, `Agents (0)`, `Hooks (0)`.
10. README (AC-SKELETON-7): `SKIP` while `README.md` is absent; otherwise it contains `/plugin marketplace add robusta-build/rb-compound`, `/plugin install rb-compound@robusta-build`, `/plugin marketplace update robusta-build`, `gh auth login`, `gh auth setup-git`, `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1`, `--plugin-dir` and `PolyForm Noncommercial`.

## Technical Constraints

- The sweep lives in `<claude-config>`, not in the plugin: it carries the patterns AC-SKELETON-3 forbids in a plugin file, and it reads `<claude-config>`.
- `#!/usr/bin/env bash` is bash 3.2 on macOS: no associative array, no `mapfile`, no `${x,,}`. `jq` is in place (Homebrew).
- Claude Code 2.1.322, checked on this machine: `claude plugin marketplace add`, `install`, `list --json` and `details` run in an empty `CLAUDE_CONFIG_DIR` without login; `list --json` gives `version: "unknown"` and `readFromFolder` for a local marketplace; `details` prints `Skills (n)  <names>`, `Agents (n)`, `Hooks (n)`.
- `claude plugin validate --strict` fails on the missing `version`, which AC-SKELETON-2 requires: the gate is the non-strict exit code. The marketplace top-level `description` clears the only other warning.
- `<claude-config>` has `core.ignorecase=true`: the case-only rename goes through an intermediate name (`git mv SKILL.Md SKILL.tmp`, then `git mv SKILL.tmp SKILL.md`), checked by `git ls-files`.
- `.idea/` in the checkout is ignored by Nicolas's global gitignore: the plugin carries no `.gitignore`.
- The repo `robusta-build/rb-compound` reads `PUBLIC` today (`gh repo view`, 2026-11-17). Nicolas switches it to private before his push; the implementer never changes the visibility.
- Implementation: codeman. Two repos of files and a bash check, no module, no suite. Order: the sweep, then rb-compound, then humanize, the sweep run last. Commits: rb-compound on its branch `epic/compound-plugins-epic` from `main` at `7dd3fba`; `<claude-config>` on `epic/compound-plugins-epic`, scope `plugin-skeleton`. Merge to `main` of rb-compound and push stay with Nicolas.

## Requirements

Plugin and marketplace:

- R-SKELETON-01: the files of rb-compound are exactly the tree of §Boundaries; every file is LF, mode 100644, no symlink.
- R-SKELETON-02: `plugin.json` and `marketplace.json` carry the fields of §Boundaries and no `version` key, in the manifest nor in the entry.
- R-SKELETON-03: `claude plugin validate <checkout>` exits 0, its only warnings the missing `version`.

License:

- R-SKELETON-21: `LICENSE` is the line `Required Notice: Copyright 2026 Robusta Build`, a blank line, then the official PolyForm Noncommercial 1.0.0 text, fetched once by hand from polyformproject.org (markdown in `polyformproject/polyform-licenses`), unchanged. The implementer diffs it once against the downloaded file and reports the result. The MIT text is gone.

Shared skills:

- R-SKELETON-41: the seven skills of §Boundaries, `schematic/references/patterns.md` included, are byte copies of `<claude-config>/skills/<skill>` at implementation time, the cuts of R-SKELETON-42 and R-SKELETON-43 apart. No header change, no `license` field, no prefix in the cross-references.
- R-SKELETON-42: in `open-question/SKILL.md`, three lines change, nothing else:
  - the paragraph « The exact grammar parsed by `bulker` and Rooftop … » becomes « The grammar of an entry is the one this skill states: head line, field lines, `Resolution:` states. Authors need nothing beyond the rules above. »;
  - in the `- Rloq:` rule, « (the human in the document, Rooftop, `bulker resolve`) » becomes « (the human in the document, a tool that writes the `Resolution:` line, `bulker resolve`) »;
  - the Lifecycle paragraph « The human answers in the document, from Rooftop (…) » becomes « The human answers in the document, in the epic's bulk, or from a tool that writes the `Resolution:` line. Such a tool writes `lgtm` or the free text into the entry's empty `Resolution:` line, unsigned, like an answer typed in an editor; `bulker resolve` copies a bulk answer verbatim into that same line. The owning agent folds the answer on its next run. A Resolution already filled in the document wins over the bulk. »
- R-SKELETON-43: in `deslop/SKILL.md`, layer 2 becomes « 2. The machine's slop list: the same heading in the user's own instructions, already loaded by Claude Code. », nothing else.

humanize:

- R-SKELETON-61: `<claude-config>/skills/humanize/SKILL.md` carries the header of §Boundaries, body unchanged; git tracks `SKILL.md` and no longer `SKILL.Md`.
- R-SKELETON-62: no other file of `<claude-config>/agents/` or `<claude-config>/skills/` changes in this story; humanize enters no plugin.

README, written by docman at submit:

- R-SKELETON-81: `README.md` of rb-compound, in English, at least 40 words: what the plugin delivers today (the seven skills, no agent yet); the GitHub install in two commands; private access through the machine's git credentials, with the remedy `gh auth login` then `gh auth setup-git`, or `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1`; the local path, loaded in place, uncommitted edits live at the next session, and `claude --plugin-dir` for trials; updates without `version`, by `/plugin marketplace update robusta-build` or auto-update; the license, PolyForm Noncommercial 1.0.0, source-available, free for noncommercial use, paid for commercial use. Paths are written `<path-to-checkout>`: the README passes pass 4.

Acceptance sweep:

- R-SKELETON-101: `features/compound-plugins-epic/plugin-skeleton/tests/skeleton-sweep.test.sh` implements the CLI and the ten passes of §Boundaries, after the model of `compound-inventory/tests/inventory-sweep.test.sh`; its header comment cites this design and R-SKELETON-101 to 103.
- R-SKELETON-102: on the delivered state, the sweep exits 0, pass 10 excepted while it `SKIP`s; on a copy of the checkout with a `version` added to `plugin.json`, or `rooftop` written in a skill, it exits 1 and names that file. Checked once by hand, the copy not committed. It runs again after docman writes the README.
- R-SKELETON-103: what the sweep cannot reach is checked by hand by Nicolas after his push to `main`, before `storyman done`: `gh repo view robusta-build/rb-compound --json visibility` reads `PRIVATE`; AC-SKELETON-1 on Windows, macOS and Linux; storyman loading humanize on Linux; both `open-question` and `rb-compound:open-question` listed in a `claude --plugin-dir <path-to-checkout>` session; the missing-credential failure of AC-SKELETON-7.

## Acceptance Criteria

- AC-SKELETON-1 : Given une machine de Nicolas sous Windows, macOS ou Linux, avec un accès git au dépôt privé, When il lance `/plugin marketplace add robusta-build/rb-compound` puis `/plugin install rb-compound@robusta-build`, Then l'installation réussit et les sept skills partagées sont listées sous `rb-compound:<skill>`, sans agent, hook ni fichier `commands/` ; et après un commit poussé sur `main`, `/plugin marketplace update robusta-build` (ou l'auto-update activé dans `/plugin`) fait charger le nouveau contenu à la session suivante, sans `version`.
- AC-SKELETON-2 : Given le dépôt `rb-compound`, When on lit sa racine, Then `.claude-plugin/` ne porte que `plugin.json` (`name: rb-compound`, aucune `version`) et `marketplace.json` (marketplace `robusta-build`, une entrée `rb-compound` de source `./`, sans `version`), et `LICENSE` est le texte de PolyForm Noncommercial 1.0.0 au nom de Robusta Build, le MIT retiré ; le dépôt reste privé.
- AC-SKELETON-3 : Given chaque fichier du plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/` et `rooftop`, Then rien n'est trouvé : aucun fichier ne lit hors du projet de travail ni des consignes déjà chargées par Claude Code, et aucun ne copie le contrat de Rooftop.
- AC-SKELETON-4 : Given une skill partagée dans le plugin et sa copie dans `<claude-config>`, When on les compare, Then elles ne diffèrent que par les coupes de « Ce que chaque skill perd en entrant », et chaque skill du plugin ne porte que des champs du standard (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`).
- AC-SKELETON-5 : Given `<claude-config>/skills/humanize`, When on lit son en-tête et `git ls-files skills/humanize`, Then l'en-tête ne porte que des champs du standard, son `name` est celui de son dossier, git suit `SKILL.md` (et plus `SKILL.Md`), storyman la charge sous Linux, et elle n'est pas dans le plugin.
- AC-SKELETON-6 : Given le plugin installé sur une machine qui a aussi `<claude-config>`, When un agent de `<claude-config>` charge `open-question`, Then il charge la copie de `<claude-config>`, pas `rb-compound:open-question` ; les deux sont listées côte à côte, sans collision ; et aucun fichier de `<claude-config>/agents/` ni de `<claude-config>/skills/` n'a changé dans cette story, humanize à part.
- AC-SKELETON-7 : Given les cas limites métier, When on les rejoue, Then une machine sans clé SSH GitHub ni credential HTTPS enregistré échoue au `marketplace add`, et le README donne le remède (`gh auth login` puis `gh auth setup-git`, ou `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1`) ; sur la machine où la marketplace vient du checkout local, une skill modifiée sans commit est chargée à la session suivante, ce que le README dit ; un correctif d'une skill partagée écrit après cette story est porté dans les deux copies, et le diff d'AC-SKELETON-4 ne montre toujours que les coupes.

Edge cases to test:

- No GitHub SSH key and no stored HTTPS credential: `marketplace add` fails, the README names the remedy.
- Marketplace added from the local checkout: the plugin is read from the checkout (`readFromFolder`), so an uncommitted skill edit is live at the next session.
- A shared-skill fix written after this story, in both copies: the copy diff still shows only the cuts.
- An agent of `<claude-config>` loads `open-question`: it reads `<claude-config>/skills/open-question/SKILL.md`, unchanged, never the plugin copy.
- `<claude-config>` cloned on Linux: git tracks `skills/humanize/SKILL.md`, storyman loads it.
- A commit pushed on `main` without `version`: the next session after `/plugin marketplace update robusta-build` loads it.

## Dependencies

- Depends on: compound-inventory (B2), SUBMITTED at `ba23d12`.
- Blocks: batch B4 (role-skills-plan, role-skills-build, role-skills-wrap, bootstrap-skill).
