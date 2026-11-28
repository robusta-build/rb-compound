---
lastUpdate: '2026-11-17'
feature: compound-inventory
infix: INVENTORY
status: IMPLEMENTED
statusDate: '2026-11-17'
commit: 'ba23d12'
sources: '[story](compound-inventory.story.md), [brainstorm](compound-inventory.brainstorm.md), [epic](../compound-plugins.epic.md)'
---
# Design: the inventory of `<claude-config>` before the plugin


## Goal

Two files in the story folder: `compound-inventory.inventory.md`, the inventory in French of `<claude-config>` at one named commit, and `tests/inventory-sweep.test.sh`, the acceptance sweep that checks its mechanical part against git at that commit. What only reading can prove (a call against a mention, a reason, a license) stays proven by reading. No other file of `<claude-config>` changes. Why: [story](compound-inventory.story.md).

The story's « agent Compound » is a workflow agent of the glossary: epicman, storyman, bsman, designman, tddman, codeman, docman, archiman, doneman, boss, bulkman, fixman, wkman.

## Boundaries

No API of an app, module or package changes ([story §Boundaries](compound-inventory.story.md#boundaries)). Two contracts are new: the format of the inventory, read by the agents of B3 to B9 and by the sweep, and the CLI of the sweep.

```
  Arrow = reads, from client code to what it reads.

  agents of B3 to B9, boss          Nicolas, the implementer, boss
            │                                  │ CLI
            │ reads                            ↓
            │                     inventory-sweep.test.sh [new]
            ↓                          │ reads       │ git ls-tree, git grep,
  compound-inventory.inventory.md ←────┘             │ git show <commit>
  [new]                                              ↓
                                       git repository `<claude-config>` at <commit>
```

### Format of the document `compound-inventory.inventory.md` — new

Client code: storyman, designman, tddman and codeman of plugin-skeleton and the following stories, boss; the sweep. Read as prose by agents, parsed by the sweep on the tokens below, which are fixed.

Skeleton, sections in this order, none other:

```markdown
# Inventaire de `<claude-config>` avant le plugin

**Date :** <YYYY-MM-DD>
**Commit :** <short sha>
**Story :** [compound-inventory](compound-inventory.story.md)

## Compound — partagé
## Compound — epicman            (one section per workflow agent, in the
## Compound — storyman            order of the epic: epicman … wkman)
…
## Compound — wkman
## Compound — sans agent         (omitted when empty)
## BR
## Hors Compound
## Non suivi
## Champs ignorés par un agent de plugin
## Conflits avec l'epic
```

Entry, under a ranged section (Compound, BR, Hors Compound):

```markdown
### `<path>`

- Raison : <one line>
- Appelle : `<agent>`, `<agent>` (à couper) | aucun
- Charge : `skills/<name>`, `templates/<file>` (à couper) | aucun
- Nomme : `<workflow agent>`, … | aucun
- Hors racine : `<path>`, `CLAUDE.md §<section>` (à couper) | aucun
- Rooftop : `<path>:<line>`, … | aucun
- CLI : `<cli>` (<how it is installed today>), … | aucun
- Hook : <Event> `<matcher>` → `<command>`
- Origine : <repository or URL> | inconnue
- Licence : <license> | inconnue
- Runtime : <runtime, dependencies, build>
```

- `<path>`: relative to `<claude-config>`, one element of the perimeter at the commit: the file for `agents/`, `commands/`, `hooks/`, `templates/`, `rules/` and `statusline.sh`; the first-level directory for `skills/<name>` and `code/<app>`. Or the command name of a CLI that a hook of `settings.json` launches and that has no file in the perimeter (`rtk`).
- Required lines: Raison and Appelle on every entry; Charge, Hors racine, Rooftop and CLI on every Compound entry; Nomme on every Compound entry outside `code/`. The others only when they apply.
- `(à couper)` follows a target that enters no plugin: a personal file, a third-party file left out, an element out of Compound, a personal section of `CLAUDE.md`.
- Hook: one line per hook of `settings.json`, matcher part omitted when the hook has none; `<command>` is `command` followed by its `args`, joined by spaces.
- `Non suivi`: one line `` - `<directory>` : <reason> `` per directory, no `###`.
- `Champs ignorés par un agent de plugin`: two lines, `` - Agents : `agents/<a>.md` `<field>` → <what depends on it>, … | aucun `` and `` - Skills `disable-model-invocation: true` : `skills/<name>`, … | aucun ``.
- `Conflits avec l'epic`: one bullet per clash between the ranging and a line of the epic.

### CLI API of the acceptance sweep `inventory-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/compound-inventory/tests/inventory-sweep.test.sh
```

- Input: `../compound-inventory.inventory.md`, next to the `tests/` folder; the commit read from its `**Commit :**` line. No argument.
- Exit 0: every pass clean. Exit 1: at least one failure. Exit 2: cannot run (no git repository, inventory missing, `jq` missing).
- Stdout: `== pass <n>: <name>` per pass, then one `<path>: <failure>` line per failure; last line `FAIL: <n> failure(s)` or `OK: inventory matches <commit>`.
- Engine: `git ls-tree -r --name-only <commit>`, `git grep <commit>`, `git show <commit>:<path>`, `jq` on `settings.json`; never the working tree.

Passes:

1. Header (AC-INVENTORY-1): `**Date :**` and `**Commit :**` present, the commit resolves. On failure, the other passes are skipped.
2. Completeness (AC-INVENTORY-1, AC-INVENTORY-6): each element of the perimeter at the commit is the heading of exactly one entry under a ranged section; no other heading, except a CLI named by a hook; no heading `business-rules.md`, `CLAUDE.md` or under `features/`.
3. Fixed ranging (AC-INVENTORY-1, AC-INVENTORY-5, AC-INVENTORY-6): the placements of R-INVENTORY-45.
4. Required lines (AC-INVENTORY-1 to 3, AC-INVENTORY-6): per R-INVENTORY-21 and R-INVENTORY-22; Origine and Licence present together; an entry with `inconnue` sits under `Hors Compound`.
5. Dependencies (AC-INVENTORY-2, AC-INVENTORY-3), Compound entries only:
   - Rooftop: the set of `<path>:<line>` from `git grep -n -i rooftop <commit> -- <path>` equals the set of the Rooftop line.
   - Personal root: a hit of `~/\.claude|\$HOME/\.claude` in the entry's files means a Hors racine line other than `aucun`.
   - Agent names, outside `code/`: each workflow agent name found by `git grep -w` in the entry's files, the entry's own agent excepted, sits in its Appelle or Nomme line. Skill names are checked by reading: `commit` or `boundaries` are common words.
6. Plugin fields (AC-INVENTORY-4): the two lines equal what the front matter of the thirteen agent files (`hooks`, `mcpServers`, `permissionMode`, `initialPrompt`) and of every `skills/*/SKILL.*` (`disable-model-invocation: true`) carry at the commit.
7. Hooks (AC-INVENTORY-6): each hook of `settings.json` at the commit is one Hook line, in the entry of what it launches: `hooks/<file>` when the command names `.claude/hooks/<file>`, else `code/<first word>` when that entry exists, else the entry `<first word>`.
8. Untracked (AC-INVENTORY-6): each directory of `Non suivi` is absent from the commit and has no entry.

## Technical Constraints

- `#!/usr/bin/env bash` resolves to `/bin/bash` 3.2 on macOS: no associative array, no `mapfile`, no `${x,,}`. Indexed arrays and `awk` only. Git Bash on Windows.
- Apple Git 2.39: `git grep -E` has no `\b`, word matches use `-w`. `git grep <commit>` prefixes each hit with `<commit>:`, stripped before comparing.
- `jq` is already in place (`hooks/deny-read.sh` uses it).
- At `3c7dae6`: `rules/` is ignored by `.gitignore` (`/*` without `!rules/`), `skills/synced/` too; `skills/learner/` and `code/status-line/` are empty. None is tracked, so the four go to `Non suivi`. `skills/humanize/SKILL.Md` has an uppercase extension: the sweep globs `SKILL.[Mm][Dd]`.
- `hooks/README.md` and `hooks/hooks.archi.md` are tracked elements of the perimeter: one entry each.
- The inventory is no Compound document type: rooftop-parser scans only epic, story, brainstorm and design files, `bulker` the same suffixes. It carries no `**Status:**` and no `## Open Questions & Gaps`, which nobody would collect; a doubt met while writing it goes to the implementer's report.
- The sweep reads the tree at the commit, so it stays green after later commits; it does not compare the disk with the commit, `Non suivi` is checked by reading.
- Implementation: codeman. A document and a bash check, no module, no suite. Order: the sweep, then the inventory, the sweep run last.

## Requirements

The document:

- R-INVENTORY-01: `features/compound-plugins-epic/compound-inventory/compound-inventory.inventory.md`, one file in French, follows the format of §Boundaries.
- R-INVENTORY-02: the described commit is the HEAD of `epic/compound-plugins-epic` when the writing starts (`3c7dae6` at this design); every fact is read at that commit, with `git show <commit>:<path>` and `git ls-tree`, never in the working tree. `**Date :**` is the day of the writing.
- R-INVENTORY-03: one entry per element of the perimeter at the commit, unit of §Boundaries, chatify, lovman and naming included, plus one per CLI a hook launches with no file in the perimeter (`rtk` at `3c7dae6`). No entry for `business-rules.md`, `features/`, a section of `CLAUDE.md` or a key of `settings.json`.
- R-INVENTORY-04: privacy: an entry names a personal file and its role, never copies its content nor the text of a personal section of `CLAUDE.md`.

Entry lines:

- R-INVENTORY-21: every entry carries Raison, one line, and Appelle. A BR or Hors Compound entry's Appelle names the workflow agents it calls (`commands/docs.md` → `docman`).
- R-INVENTORY-22: every Compound entry carries Charge, Hors racine, Rooftop and CLI, and Nomme outside `code/`; an empty one reads `aucun`.
- R-INVENTORY-23: Appelle lists every agent the file launches, workflow or utility; Charge every skill and template it reads or runs, a loaded skill's own loads included; a skill only named is absent from Charge. A target that enters no plugin carries `(à couper)`.
- R-INVENTORY-24: Nomme lists the workflow agents the file names without calling them, its own agent excepted, so that pass 5 proves no call was missed.
- R-INVENTORY-25: Hors racine lists each path read outside the future plugin root (`<claude-config>/…`, `<claude-config>/…`, the global `CLAUDE.md`, a template by its `<claude-config>` path) and each section of `CLAUDE.md` read, `CLAUDE.md §<section>`, a personal one followed by `(à couper)`.
- R-INVENTORY-26: Rooftop lists every line of the entry's files at the commit that names Rooftop, rooftop-parser or `rooftop-roadmap`, case-insensitive, as `<path>:<line>`.
- R-INVENTORY-27: CLI lists each CLI the file launches that is installed outside the plugin, with how it is installed today, read in `<claude-config>` (`bulker`: global npm install from `code/bulker`; `rooftop-roadmap`: `cargo install` from `code/rooftop/rooftop-parser`; `herdr`: Homebrew).
- R-INVENTORY-28: each hook of `settings.json` at the commit is one Hook line of the entry of the script or CLI it launches; the other keys of `settings.json` appear nowhere.
- R-INVENTORY-29: a file written outside Robusta carries Origine and Licence, read in `<claude-config>` only, `inconnue` otherwise. It sits in a plugin section only when its license allows redistribution, its notice named in Raison; `skills/humanize` (no license file, no origin repository) sits under `Hors Compound`, storyman's load marked `(à couper)`.
- R-INVENTORY-30: `code/bulker` carries Runtime (Node, `@masala/parser`, `dist/cli.js` built) and `Licence : MIT (package.json)`; its Raison names role-skills-plan, which carries it with bulkman.

Ranging:

- R-INVENTORY-41: Compound is the closure of the story's roots (§Rangement): the thirteen agent files, `code/bulker`, `commands/start.md`, the three templates, `skills/brainstorm`, and what they load or call, step by step. Loading is transitive: a skill read because a loaded skill says so is loaded by the agent that loaded the first.
- R-INVENTORY-42: a Compound element sits under `Compound — partagé` when two workflow agents or more load it, under `Compound — <agent>` when one does, under `Compound — sans agent` when none does and no rule of the story attaches it. Each agent file sits in its own section.
- R-INVENTORY-43: `Hors Compound` holds the rest: the personal files of the Décision du 2026-10-31 even when a workflow agent loads them, the action-audit app and its hooks, the Rooftop app, chatify, lovman and naming unless a load or a call is found, and every third-party file of R-INVENTORY-29 left out.
- R-INVENTORY-44: `BR` holds `skills/business-rule` and `commands/record-rule.md`.
- R-INVENTORY-45: fixed placements, checked by pass 3:
  - `Hors Compound`: `agents/toolman.md`, `code/toolman`, `agents/scriptman.md`, `skills/weekly-report`, `skills/rovo-skill`, `hooks/notify-start.sh`, `hooks/notify-stop.sh`, `hooks/notify-toast.ps1`, `hooks/counter-inc.sh`, `hooks/counter-dec.sh`, `code/action-audit`, `code/rooftop`, `skills/humanize`.
  - `BR`: `skills/business-rule`, `commands/record-rule.md`.
  - `Compound — <agent>`: `agents/<agent>.md`, for each of the thirteen; `Compound — bulkman`: `code/bulker`; `Compound — bsman`: `skills/brainstorm`.
  - `Compound — partagé`: `skills/open-question`, `skills/relevant-oq`, `skills/boundaries`.
  - Any Compound section: the three templates, `commands/start.md`.
- R-INVENTORY-46: `Non suivi` names each directory of the perimeter present on disk and absent from the commit, once, with its reason; at `3c7dae6`: `skills/learner`, `skills/synced`, `code/status-line`, `rules`.
- R-INVENTORY-47: `Champs ignorés par un agent de plugin` carries the two lines of §Boundaries; `aucun` twice at `3c7dae6`.
- R-INVENTORY-48: `Conflits avec l'epic` names the clash between the Rooftop app out of Compound and the boss-agent line « Les contrats livrés (boss-prepare, all-the-way, prepare-scope, `boss roadmap`) passent sans changement », with the entries that launch `rooftop-roadmap`; any other clash met while ranging gets its bullet.

Acceptance sweep:

- R-INVENTORY-61: `features/compound-plugins-epic/compound-inventory/tests/inventory-sweep.test.sh` implements the CLI of §Boundaries, passes 1 to 8, in bash 3.2, after the model of `business-rules-out/tests/br-sweep.test.sh`; its header comment cites this design and R-INVENTORY-61 to 62.
- R-INVENTORY-62: on the delivered inventory the sweep exits 0; on a copy with one entry removed, or `skills/humanize` moved under a Compound section, it exits 1 and names that path. Checked once by hand, the copy not committed.

## Acceptance Criteria

- AC-INVENTORY-1 : Given chaque élément du périmètre lu, chatify, lovman et naming compris, When l'inventaire est écrit, Then chacun y figure une seule fois, rangé Compound, BR ou hors Compound avec sa raison en une ligne, aucun fichier personnel ou hors Compound (Décision du 2026-10-31) n'est rangé dans un plugin, et l'inventaire porte la date et le commit de `<claude-config>` qu'il décrit. Hérite d'AC-COMPOUNDPLUGIN-5.
- AC-INVENTORY-2 : Given un fichier rangé Compound, When on lit son entrée, Then elle donne chaque chemin qu'il lit hors de la future racine du plugin (`<claude-config>/…`, `CLAUDE.md`, un gabarit), chaque section personnelle de `CLAUDE.md` qu'il lit, chaque mention de Rooftop ou de rooftop-parser avec sa ligne, et chaque CLI qu'il lance hors du plugin (`bulker`, `rooftop-roadmap`, `herdr`) avec la façon dont il s'installe aujourd'hui ; un fichier qui n'en a aucun le dit.
- AC-INVENTORY-3 : Given un fichier rangé Compound, When on lit son entrée, Then elle liste chaque agent qu'il appelle et chaque skill ou gabarit qu'il charge, sans exception, pour que les stories de rôle les écrivent au nom complet `rb-compound:<agent>` ; une skill seulement nommée n'y figure pas comme chargée, et l'entrée d'un fichier hors Compound nomme chaque agent Compound qu'il appelle (`/docs` lance docman).
- AC-INVENTORY-4 : Given les règles de Claude Code pour un plugin, When on lit l'inventaire, Then il nomme chaque agent Compound qui porte `hooks`, `mcpServers`, `permissionMode` ou `initialPrompt` et ce qui en dépend, et chaque skill marquée `disable-model-invocation: true` ; une liste vide s'écrit « aucun ».
- AC-INVENTORY-5 : Given une skill ou un gabarit Compound, When on lit son entrée, Then il est dit partagé ou rattaché à la skill de rôle de son seul agent ; open-question, relevant-oq et boundaries ressortent partagées, brainstorm rattachée à celle de bsman.
- AC-INVENTORY-6 : Given les cas limites métier, When on les rejoue, Then un fichier personnel qu'un agent Compound charge, ou une section personnelle de `CLAUDE.md` qu'une skill Compound lit, reste hors plugin et la lecture est relevée comme dépendance à couper ; un fichier écrit hors Robusta porte son origine et sa licence et n'entre dans un plugin que si cette licence permet la redistribution, et reste dehors quand l'une ou l'autre est inconnue (humanize) ; action-audit et ses hooks, qu'aucun agent n'appelle, sont rangés hors Compound ; un hook de `settings.json` est rangé avec le script ou le CLI qu'il lance ; un dossier présent sur le disque mais absent du commit décrit n'est pas rangé et est nommé une fois comme non suivi ; `business-rules.md` et les documents de `features/` ne sont rangés dans aucun plugin.

Edge cases to test:

- storyman loads humanize, origin and license unknown: humanize under `Hors Compound`, storyman's Charge marks it `(à couper)`.
- A Compound skill reads a personal section of `CLAUDE.md` (deslop and « AI Slop »): its Hors racine names the section, `(à couper)`.
- boss cites `code/toolman/nfl` as an example path: a mention, not a load; toolman is absent from boss's Appelle and Charge, and stays out of Compound.
- `/docs` launches docman: `commands/docs.md` out of Compound, its Appelle names `docman`.
- bsman and storyman only name the `brainstorm` skill: absent from their Charge; `skills/brainstorm` still Compound, under bsman.
- `action-audit hook` runs on four events: four Hook lines in `code/action-audit`, out of Compound.
- `rtk hook claude` launches a CLI with no file in the perimeter: entry `rtk`, out of Compound.
- wkman runs `herdr`: its CLI line names it with Homebrew; `hooks/herdr-agent-state.sh` and its SessionStart hook out of Compound.
- boss, tddman and codeman run `rooftop-roadmap`: CLI and Rooftop lines, and the clash in `Conflits avec l'epic`.
- `skills/learner`, `skills/synced`, `code/status-line`, `rules`: under `Non suivi`, no entry.

## Dependencies

- Depends on: business-rules-out (B1), SUBMITTED at `5e12622`.
- Blocks: plugin-skeleton (B3) and every following story of the epic.
