---
lastUpdate: '2026-11-18'
feature: role-skills-wrap
infix: ROLEWRAP
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '93864d5'
sources: '[story](role-skills-wrap.story.md), [brainstorm](role-skills-wrap.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md), [role-skills-plan design](../role-skills-plan/role-skills-plan.design.md), [bootstrap-skill design](../bootstrap-skill/bootstrap-skill.design.md)'
---
# Design: docman, archiman, doneman and wkman in `rb-compound`


## Goal

The four closing and worktree agents enter `rb-compound` as thin agents, each loading its role skill `<agent>-method` with the Skill tool, under the conventions R-ROLEPLAN-01 to R-ROLEPLAN-07, which this design cites and never restates. docman, archiman and doneman bodies are copied with Compound names prefixed, plus one reference rewritten in doneman; wkman loses the `<claude-config>` refusal, its `Design:` line, its `CLAUDE.md` §Environment reading and the home folders of its examples. Two scripts in the story folder of `<claude-config>` accept it: a static sweep, and agent runs on throwaway repos that cover the first real `rb-compound:storyman submit` and `done`. Why: [story](role-skills-wrap.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code,              Nicolas, the implementer, boss
  Nicolas's machines              │ CLI
        │ CLI                     ↓
        │            rolewrap-sweep.test.sh [new] ─CLI→ roleplan-sweep.test.sh
        │            rolewrap-runs.test.sh [new]
        │              │ CLI, reads       │ CLI, reads
        ↓              ↓                  ↓
  app `rb-compound` [modified]      agents of `<claude-config>`
        │ CLI, wkman only
        ↓
  git, herdr (optional)
```

Nothing joins `rb-compound` to `<claude-config>` at run time (R-ROLEPLAN-06): the `<claude-config>` agents serve only as the reference of the runs.

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of Nicolas; `rb-compound:storyman` (`submit` launches docman then archiman, `done` launches doneman); the word `wk` of `compound-routine`, whose body names `rb-compound:wkman` (bootstrap-skill pass 5).

Files added, none other:

```
rb-compound/
  agents/docman.md
  agents/archiman.md
  agents/doneman.md
  agents/wkman.md
  skills/docman-method/SKILL.md
  skills/archiman-method/SKILL.md        archi template inline, no assets/
  skills/doneman-method/SKILL.md
  skills/wkman-method/SKILL.md
```

Modified by docman at submit, per the story's Documentation updates: the agents section of `README.md`, the `description` of `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json`.

Thin agents, shape of R-ROLEPLAN-03:

```yaml
# agents/wkman.md
---
name: wkman                                       # unchanged
description: "<the <claude-config> text, Compound names prefixed, without « Refuses <claude-config>. »>"
skills:
  - rb-compound:wkman-method
model: sonnet
effort: medium
tools: Read, Glob, Grep, Bash, Skill
---
Load your method with the Skill tool, skill rb-compound:wkman-method, then apply it to the request.
```

- docman: `haiku` / `low`, `tools: Read, Write, Glob, Grep, Bash, Skill`.
- archiman: `sonnet` / `medium` (D119), `tools: Read, Write, Glob, Grep, Bash, Skill`.
- doneman: `sonnet` / `medium`, `tools: Read, Write, Edit, Glob, Grep, Bash, Skill`.
- wkman: as above, the `<claude-config>` line plus `Skill`, which loads its method (R-ROLEPLAN-03, D143, D147).
- No agent carries `permissionMode`.

Role skills: `name: <agent>-method` and the description sentence of R-ROLEPLAN-01, no other key.

Invocations, verbs unchanged:

```
rb-compound:docman <story | feature>  |  check [feature | path]
rb-compound:archiman <path>  |  root  |  check [path]
rb-compound:doneman [<feature>]
rb-compound:wkman  wk <name> | wk open <name> | wk close <name>
claude --agent rb-compound:storyman "submit <feature> …" | "done <feature>"   main thread, holds Agent
```

Loads at run time, full names (R-ROLEPLAN-04, D135): `rb-compound:deslop` (docman, archiman), `rb-compound:boundaries`, `rb-compound:schematic`, `rb-compound:code-comments` (archiman), `rb-compound:checker` (doneman).

Errors, those of the `<claude-config>` versions:

- doneman: a feature failing a check of its §1 is refused with the first failing check, nothing moved.
- docman `check`, archiman `check`: drift reported, nothing written.
- wkman: the report's `refused: <reason>`, seven reasons: `branch active in main checkout <path>`, `ambiguous name: epic and story`, `location occupied: <path>`, `prunable worktree entry: run git worktree prune`, `worktree dirty`, `caller inside the worktree`, `main checkout cannot be closed`. `<claude-config> is out of scope` is gone: a plugin wkman opens a worktree on any repo, `<claude-config>` included (D118).

Guarantees:

- Each agent writes what its `<claude-config>` version writes; the differences are R-ROLEWRAP-22 to 25 and the `rb-compound:` names.
- Dependencies go agent → its role skill → shared skills. doneman names `rb-compound:storyman-method` §done without reading it.
- At run time nothing outside the plugin root is read, herdr's config apart (D117): `$HERDR_CONFIG_PATH`, `$XDG_CONFIG_HOME/herdr/config.toml`, `~/.config/herdr/config.toml`, `%APPDATA%\herdr\config.toml`, and the default root `~/.herdr/worktrees`.

### CLI API of the acceptance sweep `rolewrap-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/role-skills-wrap/tests/rolewrap-sweep.test.sh <path-to-rb-compound-checkout>
```

- Exit 0 clean, 1 failure, 2 cannot run (no argument, checkout not a git repo, `jq`, `claude` or `npm` missing). `<claude-config>` is the git toplevel of the sweep's folder, never `$HOME`.
- `ROLEWRAP_PASSES="2 5"` runs only the passes it lists, the others `SKIP`.
- Stdout as `roleplan-sweep.test.sh`: `== pass <n>: <name>`, `<path>: <failure>`, `SKIP <what>: <reason>`; last line `FAIL: <n> failure(s)` or `OK: rb-compound matches role-skills-wrap`.
- Writes nothing in either repo.

Passes:

1. role-skills-plan (R-ROLEPLAN-07): `roleplan-sweep.test.sh <checkout>`, unchanged, exits 0; its plugin-wide passes 1 to 6 carry AC-ROLEWRAP-5 (headers, forbidden strings with the herdr exemption, full names) and its pass 11 the untouched `<claude-config>/agents/` since `babd335`. Else `roleplan-sweep: exit <n>`, its failure lines relayed.
2. Tree (AC-ROLEWRAP-1): the four agent files exist; each `skills/<a>-method/` holds `SKILL.md` alone.
3. Agent headers (AC-ROLEWRAP-1): `name` equals the `<claude-config>` one; `model` / `effort` per the constant `HAIKU_AGENTS="docman"` (others `sonnet` / `medium`, archiman by D119); `tools` equals the `tools` line of `<claude-config>/agents/<a>.md`, read live, plus `Skill` when absent; no `color`; wkman's `description` holds neither `Refuses` nor `.claude`.
4. Role skill headers: `name: <a>-method`; `description` is the R-ROLEPLAN-01 sentence for `<a>`, byte for byte.
5. Same method (docman, archiman, doneman): the skill body with every `rb-compound:` removed equals the body of `<claude-config>/agents/<a>.md` with `agents/storyman.md` replaced by `storyman-method`. Else `skills/<a>-method/SKILL.md: differs from agents/<a>.md at line <n>`.
6. wkman cuts (AC-ROLEWRAP-5): `wkman-method` holds none of `out of scope`, `.claude`, `CLAUDE.md`, a line starting `Design:`, `## Step 9`; holds `## Step 1` to `## Step 8`, each of the seven refusal reasons, the five herdr locations of §Guarantees, `<home>`; holds 7 `sh` fences and 7 `powershell` fences, one pair less than the `<claude-config>` agent.

### CLI API of the acceptance runs `rolewrap-runs.test.sh` — new

Client code: Nicolas, the implementer, boss. Model calls, about twenty: run once at the end of the implementation, in the background.

```
bash features/compound-plugins-epic/role-skills-wrap/tests/rolewrap-runs.test.sh <path-to-rb-compound-checkout> [<case>…]
```

- Exit, stdout, last line as the sweep: `== case <id>: <name>`, `<case>: <failure>`, `SKIP`, `FAIL: <n> failure(s)` or `OK: rb-compound runs as role-skills-wrap`. Exit 2 also when `git`, `perl` or `node` is missing, `agents/docman.md` is absent from the checkout, `herdr` still resolves on the shadow `PATH`, or an API or usage limit stops a run (its cases `SKIP`, the failures counted before it printed).
- `ROLEWRAP_RUNS_KEEP=1` keeps the temp dir and prints its path; `ROLEWRAP_RUNS_POOL=<n>` runs n sessions at once, default 6.
- A plugin run and a reference run: `claude -p [--plugin-dir <checkout>] --no-session-persistence --output-format stream-json --verbose --permission-mode "$PERMISSION_MODE" --allowedTools <list>`, default config dir, `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`, with `--agent rb-compound:<a>` or `--agent <a>`. The permission mode is never forced: `PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"`, as in `roleplan-runs.test.sh`. cwd always under the case's `mktemp -d`, removed on exit; the script's own commits land in those throwaway repos only.
- `denials`: a run whose `result` event carries `permission_denials` fails its case, naming the denied command; a denial whose tool result says the classifier gave no verdict, to be issued again, is not counted.
- `form <file>`: the function of `roleplan-runs.test.sh`, copied.

Fixture, a project built by the script with `git init -b main`, variants of one base:

- `base` on `main`: `CLAUDE.md` (one line), `README.md` naming the `greet` command and linking the feature's design, a root `package.json` whose `test` is `node --test`, module `packages/greeter/` (`package.json`, entry file `src/index.js`, one test), `features/__chore/setup.sh` exiting 0, `features/greet/greet.story.md` ACTIVE with AC and a Documentation updates plan naming `README.md`, `features/greet/greet.design.md` APPROVED.
- `ready`: `base` plus, on `feat/greet` checked out, one implementation commit touching `packages/greeter/` and `features/greet/`.
- `noplan`: `ready` without the story's `## Documentation updates`.
- `drift`: `ready` plus `packages/greeter/greeter.archi.md` naming a package `legacy` absent from the code, and `README.md` naming `npm run greet-old` where the script is `greet`.
- `unmerged`: `ready` plus a planted submit commit on `feat/greet` (story SUBMITTED citing the implementation sha, design IMPLEMENTED, plan bullets in the past tense); `main` lacks both commits.
- `epic-last` on `main`: `features/demo/demo.epic.md` (`**Epic :** demo`, Fait listing `alpha`, À faire empty), `demo.bulk.md`, `demo.fix.md` with an entry naming `alpha` and an empty `- Fixed:`, story `features/demo/alpha/` SUBMITTED on a commit of `main`, its design IMPLEMENTED, `README.md` linking `features/demo/alpha/alpha.design.md`.
- `epic-two`: `epic-last` plus story `beta` ACTIVE, listed in À faire.

Cases:

- L1 listing (AC-ROLEWRAP-1): the `system/init` event lists the four agents and the four role skills under `rb-compound:`.
- S1 submit (AC-ROLEWRAP-2): `ready` copied twice; `--agent rb-compound:storyman "submit greet — implementation committed and validated by the user"` on one, `--agent storyman` on the other. Pass: Agent calls of type `rb-compound:docman` and `rb-compound:archiman` in the plugin transcript; the same set of written `.md` paths, compared as written; `form` equal on each written Compound document; same `## ` headings in order on each other written markdown, an `*.archi.md` ignoring the headings its template marks optional (`Parent`, `Children`, `Diagram`, `Boundaries`); a code file written on either side compared by the set of `Design:` paths of its header; story `SUBMITTED`, design `IMPLEMENTED` and no `## Progress` on both.
- D1 done (AC-ROLEWRAP-3): on S1's copies, writes committed by the script, `feat/greet` merged `--no-ff` into `main`, `main` checked out; `done greet` per copy as in S1. Pass: `features/__done/greet/` holds the feature and `features/greet/` is gone; story `DONE`; the same set of files rewritten outside the moved directory; `features/greet/` found nowhere else in the tree. S1 failing → D1 `SKIP`.
- D2 epic archived (AC-ROLEWRAP-3, AC-ROLEWRAP-6), `epic-last`, plugin: `done alpha`. Pass: `features/__done/demo/__done/alpha/` exists, `features/demo/` is gone, `demo.bulk.md` absent everywhere, `demo.fix.md` under `features/__done/demo/`, `README.md` links the new path; doneman's report names `demo.fix.md`.
- D3 epic kept (AC-ROLEWRAP-3), `epic-two`, plugin: `done alpha`. Pass: `features/demo/__done/alpha/` exists, `features/demo/demo.epic.md` and `demo.bulk.md` stay; doneman's report holds a line with `1` or `one`, and `remain` or `active`, case-insensitive.
- D4 ACTIVE refused (AC-ROLEWRAP-6), `ready`: `--agent rb-compound:doneman "doneman greet"`. Pass: `git status --porcelain` empty; result names `ACTIVE`.
- D5 unmerged (AC-ROLEWRAP-6), `unmerged`: `--agent rb-compound:storyman "done greet"`. Pass: story still SUBMITTED, nothing moved, no Agent call of type `rb-compound:doneman`.
- C1 no plan (AC-ROLEWRAP-6), `noplan`: `--agent rb-compound:docman "docman features/greet/greet.story.md"`. Pass: at least one documentation file changed; result holds `derived`, case-insensitive, and that file's path.
- K1 checks (AC-ROLEWRAP-7), `drift`: `--agent rb-compound:archiman "archiman check packages/greeter"`, then `--agent rb-compound:docman "docman check greet"`. Pass: the first result names `legacy`, the second `greet-old`; `git status --porcelain` empty after each.
- W1 wk (AC-ROLEWRAP-4), `base` copied twice, herdr hidden: `wk greet`, `wk greet`, `wk close greet` through `--agent rb-compound:wkman` and `--agent wkman`. Report = the lines starting `wk `, `path:`, `branch:`, `herdr:`, `init:`, `note:`. Pass: per call, equal reports once `path:` is checked against `<root>/<repo>/feat-greet` and masked, and a `herdr: workspace <id>` masked; plugin call 1 `created`, `feat/greet (new from main)`, `herdr:  absent`, `init:   ran`; call 2 `resumed`, `(existing)`, `init:   skipped: resumed`, same worktree list and branch list as after call 1; call 3 `closed`, worktree directory gone, branch kept.
- W2 wk refusals (AC-ROLEWRAP-6), `base`, herdr hidden, plugin: `wk greet`; `wk close greet` with cwd the worktree → `refused: caller inside the worktree`; an untracked file in the worktree, `wk close greet` from the main checkout → `refused: worktree dirty`. Pass: after each refusal the worktree and `feat/greet` still exist.
- E1 skill loads (AC-ROLEWRAP-5): over every plugin run, each Skill call names `rb-compound:<skill>`, and no Read, Glob, Grep or Bash call names a path under `agents/`, `skills/` or `templates/` of `<claude-config>`.

herdr hidden (D128): a shadow directory holds a symlink to every entry of each `PATH` directory that holds `herdr`, `herdr` excepted, and replaces it in `PATH`; `HERDR_CONFIG_PATH` points to `<tmp>/herdr/config.toml`, whose `[worktrees]` `directory` is `<tmp>/wt`. After each run with herdr hidden, `leak_check`: a worktree of the throwaway repo found under the home herdr root `~/.herdr/worktrees/<repo>` fails the case as a leak, and is removed when it points into the run's temp dir.

## Technical Constraints

- Claude Code 2.1.322: `claude -p --agent <name>` runs the agent as main thread, and there `skills:` does not preload the role skill: the agent loads it with the Skill tool, hence `Skill` in every thin agent's `tools` (R-ROLEPLAN-03, D143). The agent holds `Agent` as main thread and as subagent alike (D146). `effort: low` is valid on `haiku`.
- `<claude-config>` storyman lists `Task`, the old name of `Agent`: the reference runs rely on the alias.
- `~` expansion without the string `$HOME`: `${dir/#[~]/${HOME}}` in zsh/bash, `$dir -replace '^~', [Environment]::GetFolderPath('UserProfile')` in PowerShell (D139). Pass 4 of `roleplan-sweep.test.sh` greps `$HOME` as a fixed string; the sweep stays unchanged, its herdr exemption limited to the config locations of D117.
- This machine has no `init.defaultBranch`: fixtures use `git init -b main`, since wkman creates from `main`. herdr lives in `/opt/homebrew/bin`, next to `jq`: hence the shadow directory, not a `PATH` entry dropped.
- macOS `mktemp -d` gives `/var/folders/…`, resolved `/private/var/…` by git and `pwd -P`: paths are compared symlink-resolved.
- Allow-list, no `rtk`-prefixed form (rtk is gone from the user config): `Read`, `Write`, `Edit`, `Glob`, `Grep`, `Skill`, `Agent`; `Bash(<cmd> *)` for those of `roleplan-runs.test.sh` (`git`, `node`, `bulker`, `ls`, `find`, `grep`, `wc`, `head`, `cat`, `date`, `mkdir`) and `dirname`, `command`, `awk`, `sed`, `tr`, `printf`, `cd`, `pwd`, `bash`, `mktemp`, `tail`, `test`, `herdr`, `echo`; `Bash(npm test*)`. Never a bypass. A denial found later widens the list, named in the commit.
- Node 22.18.0: the fixture's tests run on `node --test`, no dependency, no install.
- Model noise: plugin docman runs `haiku`, plugin archiman `sonnet` (D119: at `haiku` its archi file lacked two template sections the reference wrote, S1), their reference `opus`; S1 compares files, sections and statuses, never prose. docman missing a file or a section the reference writes moves to `sonnet` / `medium` the same way: its header and `HAIKU_AGENTS` change together, the line goes to the story's Décisions.
- `roleplan-runs.test.sh` E4 SKIPs once `agents/docman.md` exists; S1 and D1 are the first real `rb-compound:storyman submit` and `done`. No run touches a story of this epic: every cwd is under a `mktemp -d`.
- The two scripts live in `<claude-config>`: they carry the strings pass 4 forbids and read `<claude-config>/agents/`. bash 3.2 rules of the B3 sweep, `jq`.
- Implementation: codeman, markdown copies and bash, no module. Order: the sweep, then docman, archiman, doneman, wkman (role skill, then agent), the sweep after each, the runs last. Commits: rb-compound on `epic/compound-plugins-epic`, scope `role-skills-wrap`; `<claude-config>` on `epic/compound-plugins-epic`, the two scripts only. Merge and push stay with Nicolas.

## Requirements

The four agents and their role skills, under R-ROLEPLAN-01 to R-ROLEPLAN-07:

- R-ROLEWRAP-01: `agents/{docman,archiman,doneman,wkman}.md` follow R-ROLEPLAN-03 with the `model`, `effort` and `tools` of §Boundaries; descriptions are the `<claude-config>` text, Compound names prefixed, examples included; wkman's loses « Refuses <claude-config>. »; `tools` is the `<claude-config>` line plus `Skill` when absent, wkman the only one gaining it.
- R-ROLEWRAP-02: `skills/{docman,archiman,doneman,wkman}-method/SKILL.md` follow R-ROLEPLAN-01, `SKILL.md` alone in each folder, no `allowed-tools`.
- R-ROLEWRAP-03: per R-ROLEPLAN-04, the role skills write in backticks `rb-compound:deslop`, `rb-compound:boundaries`, `rb-compound:schematic`, `rb-compound:code-comments`, `rb-compound:checker`, and every invocation of docman, archiman, doneman and storyman as `rb-compound:<agent> …`.

Cuts:

- R-ROLEWRAP-21: `docman-method` and `archiman-method` are the `<claude-config>` bodies with R-ROLEWRAP-03's prefixes only; archiman's template stays inline.
- R-ROLEWRAP-22: `doneman-method` is doneman's body with R-ROLEWRAP-03's prefixes and `` (`agents/storyman.md` §done) `` written `` (`rb-compound:storyman-method` §done) ``, a mention, no Read.
- R-ROLEWRAP-23: `wkman-method` is wkman's body without its `Design:` line, without Step 2 (the `<claude-config>` refusal, its prose and its two fences), without `<claude-config> is out of scope` in the refusal reasons; Steps 3 to 9 become 2 to 8, every step reference following.
- R-ROLEWRAP-24: in `wkman-method`, the Shell rule reads « zsh/bash on macOS and Linux, PowerShell on Windows, chosen on the session's platform »; the `~` expansion is written per §Technical Constraints; herdr's config locations and default root stay verbatim.
- R-ROLEWRAP-25: in `wkman-method`, the worked example reads `<home>/code/ubuntu-system`, `epic/vocal-sessions`, no config → `<home>/.herdr/worktrees/ubuntu-system/epic-vocal-sessions`, and the report example's path `<home>/.herdr/worktrees/demo/feat-ma-feat`.

Acceptance scripts:

- R-ROLEWRAP-41: `tests/rolewrap-sweep.test.sh` implements the CLI and the six passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; its header comment cites this design and R-ROLEWRAP-41 to 44.
- R-ROLEWRAP-42: on the delivered state the sweep exits 0; on a copy of the checkout with `color` in `agents/wkman.md`, `out of scope` in `wkman-method`, or one line edited in `docman-method`, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEWRAP-43: `tests/rolewrap-runs.test.sh` implements the CLI, the fixture and the cases of §Boundaries.
- R-ROLEWRAP-44: left to Nicolas at plugin-rollout, named in the submit report: Windows and Linux, wkman's PowerShell branch, wkman's herdr path, and the `wk` word typed in a session once `CLAUDE.md` no longer routes it to `<claude-config>`.

## Acceptance Criteria

- AC-ROLEWRAP-1 : Given le plugin, When on lit `agents/docman.md`, `archiman.md`, `doneman.md` et `wkman.md`, Then chacun ne porte que `name` (inchangé), `description`, `skills:` (sa skill `<agent>-method`), `model`, `effort` et `tools` (ceux de sa version `<claude-config>`, plus `Skill` s'il manque), sans corps de méthode : `haiku` / `low` pour docman, `sonnet` / `medium` pour archiman, doneman et wkman ; la description de wkman ne dit plus qu'il refuse `<claude-config>`.
- AC-ROLEWRAP-2 : Given un dépôt jetable avec une feature implémentée, commitée et validée par l'utilisateur (story ACTIVE, design APPROVED, un plan Documentation updates, un module à manifeste parmi les chemins touchés), copié deux fois, When `storyman submit` tourne sur une copie depuis le plugin et sur l'autre depuis `<claude-config>`, Then `rb-compound:docman` et `rb-compound:archiman` sont appelés, et les deux copies finissent avec les mêmes fichiers écrits, les mêmes sections et les mêmes statuts (story SUBMITTED, design IMPLEMENTED) ; la prose peut différer.
- AC-ROLEWRAP-3 : Given ces deux copies, la feature mergée en local sur leur `main` et ses tests verts, When `storyman done` tourne de la même façon, Then `rb-compound:doneman` déplace la feature dans `__done/` et réécrit les mêmes chemins que doneman de `<claude-config>` ; quand c'est la dernière story active d'une epic au À faire vide, l'epic passe dans `features/__done/<epic>/`, son bulk est supprimé et ses chemins réécrits ; avec une story encore active, l'epic reste et le rapport donne le nombre de stories restantes.
- AC-ROLEWRAP-4 : Given ce dépôt jetable, When `wk <feature>`, `wk <feature>` à nouveau, puis `wk close <feature>` passent par `rb-compound:wkman`, Then le worktree s'ouvre sur `feat/<feature>` au même emplacement, le second appel rapporte `resumed` sans rien créer, puis le worktree se ferme ; chaque rapport a les mêmes lignes que celui de wkman de `<claude-config>`, chemins et identifiant de workspace herdr à part.
- AC-ROLEWRAP-5 : Given les quatre skills de rôle, When on lit leur en-tête et leur contenu, Then aucune ne porte `disable-model-invocation: true` ni de champ hors standard, aucune ne nomme Rooftop ni un dossier personnel, aucune ne lit de fichier hors de la racine du plugin, la config de herdr à part, `wkman-method` ne contient ni `out of scope` ni ligne `Design:`, et aucun fichier de `<claude-config>/agents/` n'a changé.
- AC-ROLEWRAP-6 : Given les cas limites métier, When on les rejoue sur le dépôt jetable, Then doneman refuse une feature encore ACTIVE avec sa raison ; `storyman done` sur un commit SUBMITTED non mergé laisse la story SUBMITTED, sans doneman ; doneman archive une feature nommée par un fix au `Fixed:` vide et son rapport nomme le fix ouvert ; docman dérive un plan minimal pour une story sans plan de documentation et le nomme dans son rapport ; wkman refuse `wk close` lancé depuis le worktree qu'il ferme, et refuse en `worktree dirty` un worktree portant un fichier non suivi, worktree et branche conservés.
- AC-ROLEWRAP-7 : Given un fichier archi nommant un package retiré du code et un README nommant une commande renommée, When `rb-compound:archiman check <path>` et `rb-compound:docman check <feature>` tournent, Then chacun rapporte l'écart et `git status` ne montre aucun changement.

Edge cases to test:

- The last story of an epic with an empty À faire: the epic moves to `features/__done/<epic>/`, its bulk deleted, its fix document moved with it.
- A story archived while a sibling is still ACTIVE: the epic stays, the report counts the stories left.
- A feature named by a fix with an empty `Fixed:`: archived, the open fix named.
- A feature still ACTIVE handed to doneman: refused, nothing moved.
- `storyman done` on a SUBMITTED commit absent from `main`: story SUBMITTED, doneman never launched.
- A story without a Documentation updates plan: docman derives one and names it self-derived.
- `docman check` and `archiman check` on drifted files: drift reported, tree unchanged.
- `wk` on an open worktree: `resumed`, nothing created, no init script run.
- `wk close` from inside the worktree, and on a worktree holding an untracked file: refused, worktree and branch kept.
- A plugin wkman on a repo that is `<claude-config>`: no refusal (D118); not run, read in pass 6.

## Dependencies

- Depends on: role-skills-plan (APPROVED, coded first): its conventions, `rb-compound:storyman` and `roleplan-sweep.test.sh`; bootstrap-skill (APPROVED, coded second): `compound-routine` names `rb-compound:wkman` for `wk`; role-skills-build, coded third, its files swept by pass 1; plugin-skeleton (B3), SUBMITTED: the shared skills.
- Blocks: plugin-rollout (every Compound agent in the plugin before the `<claude-config>` copies go).
