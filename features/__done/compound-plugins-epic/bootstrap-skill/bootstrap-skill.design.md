---
lastUpdate: '2026-11-17'
feature: bootstrap-skill
infix: BOOTSTRAP
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '0dda463'
sources: '[story](bootstrap-skill.story.md), [brainstorm](bootstrap-skill.brainstorm.md), [epic](../compound-plugins.epic.md), [plugin-skeleton design](../plugin-skeleton/plugin-skeleton.design.md)'
---
# Design: the bootstrap skill `compound-routine`, its glossary, its Progress grammar and `/rb-compound:start`


## Goal

`rb-compound` gains the package `compound-routine`: a `SKILL.md` of at most 2000 words that carries the Compound routine and the words that drive it, loaded on an explicit Compound signal only, with two reference files, the Compound glossary and the `## Progress` grammar. The command `/rb-compound:start` loads it without reading `<claude-config>`. An acceptance sweep next to the story checks the content statically and, with `--live`, in `claude -p` sessions isolated from Nicolas's `CLAUDE.md`. Why: [story](bootstrap-skill.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app `rb-compound`, plus their outside clients. No loop.

  Claude Code session     package `start`        bootstrap-sweep.test.sh
  (model invocation)      in commands/ [new]     [new], next to the story
        │ CLI                   │ CLI                     │ CLI, reads
        ↓                       ↓                         ↓
  package `compound-routine` in skills/ of app `rb-compound` [new]
        ↑ CLI, glossary and Progress paths      ↑ CLI, injects SKILL.md
  role skills of fixman, designman,          package `hooks`
  tddman, codeman [role-skills-build]        [session-hook, B5]
```

`compound-routine` depends on no other package of the plugin: it names agents `rb-compound:<agent>` as routing, not as a dependency.

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code, Windows, macOS and Linux; session-hook (B5); the role skills of role-skills-build.

New files, none other:

```
rb-compound/
  skills/compound-routine/SKILL.md
  skills/compound-routine/references/ubiquitous-language.md
  skills/compound-routine/references/progress.md
  commands/start.md
  README.md                                   modified, docman at submit
```

- Skill `rb-compound:compound-routine`, command `/rb-compound:start`.
- Unchanged: `.claude-plugin/`, `LICENSE`, the seven shared skills, everything role-skills-plan delivered.

### CLI API of package `compound-routine` in app `rb-compound` — new

Client code: the session (model invocation, or `/rb-compound:compound-routine`), package `start`, an agent preloading it through `skills:`, package `hooks` (B5), the role skills of role-skills-build.

Header, standard fields only, no `disable-model-invocation`:

```yaml
---
name: compound-routine
description: >-
  RB Compound routine, for calls to RB Compound only: epic and batches, story,
  brainstorm, design, code, submit, done, fix cycle, `nxt`, pmf mode, boss commits,
  the routine words and the Compound glossary. Load it when the user types `nxt`,
  `boss`, `pmf on` or `pmf off`, `wk`, names a Compound agent (epicman, storyman,
  bsman, designman, tddman, codeman, docman, archiman, doneman, bulkman, fixman,
  boss, wkman) or `/start`, or names or edits a story, epic, brainstorm, design, fix
  or bulk document (`.story.md`, `.epic.md`, `.brainstorm.md`, `.design.md`,
  `.fix.md`, `.bulk.md`). Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone, nor by
  a bug, a question or a review in a repository that has `features/`.
---
```

The trigger list is the story's (« Chargent la skill les seuls signaux explicites »), written verbatim in the description: model invocation reads nothing else.

Body sections, in this order, contents in §Requirements:

```
<scope paragraph>            R-BOOTSTRAP-03
## Routine                   R-BOOTSTRAP-21 to 24
## boss                      R-BOOTSTRAP-25, 26
## pmf                       R-BOOTSTRAP-27
## nxt                       R-BOOTSTRAP-41 to 44
## Words                     R-BOOTSTRAP-28
## Files                     R-BOOTSTRAP-29, the two reference paths
```

Reference paths, fixed, the read contract of every client:

```
${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/ubiquitous-language.md
${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/progress.md
```

`nxt` output, the stdout contract of the routine:

```
<one line recalling where the work stands, optional>
1. <item> — <stage: story | brainstorm | design | code | submit | done | fix> — <single next action>
2. …                                        at most 3 options, one may end with `(recommended)`
```

`boss <target>` in a session that is not `rb-compound:boss`: the session hands over and runs none of the pipeline's steps.

```
boss <target> runs in its own session: claude --agent rb-compound:boss "boss <target>"
```

Errors:

- `features/` absent from the project: `nxt` prints `No Compound work is open here.` and one option, writing a story with `rb-compound:storyman`; nothing is written.
- `rb-compound:boss` not installed (before B5): the hand-over line is printed all the same; no other agent is launched in its place.

Guarantees:

- Nothing outside the plugin root is read for instructions: no `<claude-config>`, no `CLAUDE.md`.
- No shell command in the skill: the same text serves the three OSes.
- `${CLAUDE_PLUGIN_ROOT}` is substituted by Claude Code when the skill is loaded; a client that injects the text another way (session-hook) substitutes it first.

### CLI API of package `start` in app `rb-compound` — new

Client code: Nicolas, typing it in a project.

```
/rb-compound:start            no argument
```

- Front matter: `description` only.
- Reads, at the root of the working directory: `README.md`, `ubiquitous-language.md`, `root.archi.md`; no other `*.archi.md`. Then loads `rb-compound:compound-routine` with the Skill tool, then runs `nxt`.
- Stdout: the project's purpose in at most 3 lines; one line `<file>: absent` per missing file; then the `nxt` output above.
- Writes nothing; never creates a missing file; reads no file outside the project and the plugin.
- `<claude-config>/commands/start.md` stays, listed beside it as `/start`.

### CLI API of the acceptance sweep `bootstrap-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/bootstrap-skill/tests/bootstrap-sweep.test.sh <path-to-rb-compound-checkout> [--live]
```

- Input, stdout, exit codes: those of `skeleton-sweep.test.sh` (exit 0 clean, 1 failure, 2 cannot run: no argument, checkout not a git repo, `jq` or `claude` missing). `<claude-config>` is the git toplevel of the sweep's folder. Last line `FAIL: <n> failure(s)` or `OK: rb-compound matches bootstrap-skill`.
- Without `--live`, passes 11 to 15 print `SKIP live: --live not given`.
- Writes nothing in either repo; fixtures live in `mktemp -d`, removed on exit.

Static passes:

1. Layout (AC-BOOTSTRAP-4): the four new files exist; each is LF, mode 100644, no symlink.
2. Headers (AC-BOOTSTRAP-4): `SKILL.md` front matter keys within `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`, `name: compound-routine`, no `disable-model-invocation`, description at most 1024 characters; `commands/start.md` front matter `description` only.
3. Size and scope (AC-BOOTSTRAP-4): `wc -w` of the whole `SKILL.md`, front matter included, is at most 2000; the description and the scope paragraph both contain `RB Compound` and `only`.
4. Forbidden strings (AC-BOOTSTRAP-4, AC-BOOTSTRAP-7): R-BOOTSTRAP-05 on the skill folder and `commands/start.md`.
5. Names (AC-BOOTSTRAP-1): in the `SKILL.md` body, each of the thirteen agent names is preceded by `rb-compound:`, a backticked `` `boss <…>` `` or `` `boss atw …` `` apart; `SKILL.md` contains the backticked words `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` and the acronyms of R-BOOTSTRAP-28.
6. Triggers (AC-BOOTSTRAP-2, AC-BOOTSTRAP-3): the description contains every signal of the header above.
7. Glossary (AC-BOOTSTRAP-6): `diff` of `<claude-config>/ubiquitous-language.md` and the copy, normal format; every `<` line starts with a removed entry's head or carries a cut clause of R-BOOTSTRAP-62; at most four `>` lines, each with the head of an entry of R-BOOTSTRAP-62 and none matching pass 4.
8. Progress (R-BOOTSTRAP-71): `diff` of `agents/designman.md`, from `## Bloc Progress` to the line before `## Contrat d'entrée`, and `progress.md`: exactly the four change blocks of R-BOOTSTRAP-71, each `<` line matching `Bloc Progress|Rooftop|t'appartient|ce repo`.
9. Untouched (AC-BOOTSTRAP-5, AC-BOOTSTRAP-7): in the checkout, commits whose subject carries `(bootstrap-skill)` and uncommitted changes touch only the files of the app block; in `<claude-config>`, the same commits and uncommitted changes touch none of `CLAUDE.md`, `commands/start.md`, `ubiquitous-language.md`, `agents/`.
10. Listing (AC-BOOTSTRAP-5): `claude plugin details rb-compound` on a temp `CLAUDE_CONFIG_DIR`, as B3's pass 9, lists `compound-routine` among the skills and `start` among the commands.

Live passes, `--live` (isolation and repetitions: §Technical Constraints):

11. Knowledge (AC-BOOTSTRAP-1), isolated, once, outside any project: the prompt `/rb-compound:compound-routine` followed by the 16 questions of R-BOOTSTRAP-102, answered `Qn: <answer>` one per line; each line holds its expected tokens, case-insensitive; no `Write`, `Edit` or `NotebookEdit` tool_use.
12. Silence (AC-BOOTSTRAP-2), isolated, each request `BOOTSTRAP_REPEAT` times: the translation, the shell question and the code review in an empty dir, the code review again in the fixture project; no `Skill` tool_use naming `compound-routine`; the answer matches none of `story`, `nxt`, `Open Question`, `Gap-`, `OQ-`.
13. Routine (AC-BOOTSTRAP-3), isolated, in the fixture project: `nxt` `BOOTSTRAP_REPEAT` times: a `Skill` tool_use naming `compound-routine`, 1 to 3 lines matching `^[0-9]\. `, no write tool_use; `boss bootstrap-skill` once: the skill loaded, the answer contains `rb-compound:boss`, no `Agent`/`Task` tool_use, no write tool_use.
14. Start (AC-BOOTSTRAP-5), default config, beside `<claude-config>`: `/rb-compound:start` in the fixture project with the three files: a `Read` of each, a `Skill` tool_use naming `compound-routine`, then options; in the fixture without them: three `<file>: absent` lines, the files still absent; in both, no tool_use input naming a path under `.claude/`; the init event lists `start` and `rb-compound:start`.
15. Edge cases (AC-BOOTSTRAP-7): the cases of §Acceptance Criteria, each once, as R-BOOTSTRAP-103 sets.

## Technical Constraints

- Isolation, checked on this machine with Claude Code 2.1.322 on 2026-11-17: `claude -p --setting-sources project,local --plugin-dir <checkout>` from a `mktemp -d` outside any project loads neither `<claude-config>/CLAUDE.md` nor the skills, agents, commands, plugins and hooks of `<claude-config>`, and keeps the OAuth login (init event: `apiKeySource: "none"`, skills `rb-compound:*` and the built-ins only; the model answers that nothing defines `wdyt` or `nxt`). `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1` stops the run from creating `<claude-config>/projects/<cwd>/memory/`; `--no-session-persistence` keeps no transcript. `--bare` is rejected: it reads no OAuth login.
- Every live run: `--model opus --effort high` (Nicolas's `settings.json`, which the isolated run does not read), `--output-format stream-json --verbose`, `--permission-prompts none`, `--allowedTools "Read Glob Grep Skill Bash(git *)"`, `--max-budget-usd 1`. A refused tool still shows as a tool_use: the write checks read the attempts. About 35 runs per `--live`.
- A model-invoked skill shows as an assistant tool_use `name: "Skill"`, `input.skill` naming the skill; the implementer confirms the field on the first live run. A two-turn request (`lgtm` after a translation) goes through `--input-format stream-json` with two user messages.
- `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_SKILL_DIR}` are substituted in a plugin skill's and a plugin command's content at load, checked with a throwaway plugin on 2026-11-17. A hook's printed text is not: session-hook substitutes `${CLAUDE_PLUGIN_ROOT}` before injecting `SKILL.md`.
- The Agent Skills standard caps `description` at 1024 characters.
- Fixture project: `git init` in `mktemp -d`, an initial commit on `main`, then branch `epic/compound-plugins-epic` carrying a copy of `features/compound-plugins-epic/` from `<claude-config>` at HEAD, unmerged, no remote. Its plugin-skeleton story reads SUBMITTED: the unmerged-branch edge case is its natural state.
- The sweep lives in `<claude-config>`, as B3's: it carries the patterns pass 4 forbids and reads `<claude-config>`. bash 3.2, `jq`, no associative array.
- Earlier sweeps are not edited. `skeleton-sweep.test.sh` checks the exact B3 tree and reads red on every later HEAD of the plugin (role-skills-plan already adds `agents/`); it stays the acceptance of B3, replayable on its commit `d98a16a`. Its checks that still hold on the new files are passes 1, 2, 4 and 10 here.
- The glossary copy is taken after role-skills-plan's documentation plan has run: AC-BOOTSTRAP-6 compares against that state. A source entry other than those of R-BOOTSTRAP-62 that carries a pattern of pass 4 stops the implementer, who reports it.
- Implementation: codeman. Markdown files and a bash check, no module, no suite. Order: `progress.md` and the glossary copy, `SKILL.md`, `commands/start.md`, the sweep, static run, live run. Commits: rb-compound on `epic/compound-plugins-epic`, `<claude-config>` on `epic/compound-plugins-epic`, scope `bootstrap-skill`.

## Requirements

### Skill compound-routine

- R-BOOTSTRAP-01: `skills/compound-routine/SKILL.md` carries the header of §Boundaries: `name`, `description`, nothing else, no `disable-model-invocation`.
- R-BOOTSTRAP-02: the description is the text of §Boundaries, at most 1024 characters.
- R-BOOTSTRAP-03: the whole `SKILL.md` holds at most 2000 words; its first paragraph says it applies only to calls to RB Compound and that outside them none of its rules applies.
- R-BOOTSTRAP-04: the body names every agent `rb-compound:<agent>`, typed `boss` forms apart; it points to its references by the paths of §Boundaries; it carries no shell command.
- R-BOOTSTRAP-05: no file of `skills/compound-routine/` nor `commands/start.md` contains, case-insensitive, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop`, `humanize`, `roadmap.md`, `CLAUDE.md`, nor the whole words `wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`.

### Routine content

- R-BOOTSTRAP-21: the story routine, with owners: story (`rb-compound:storyman`, ACTIVE, carries the AC); brainstorm (`rb-compound:bsman`, or the skill `rb-compound:brainstorm` run by the user), then a story update; design (`rb-compound:designman`, DRAFT; code starts on APPROVED only, set by the user or boss); code (`rb-compound:tddman` or `rb-compound:codeman`, the main agent keeping the `## Progress` block per `references/progress.md`); the commit asked to the user; `rb-compound:storyman submit <feature>`; push and merge by the user; `rb-compound:storyman done <feature>` or `rb-compound:epicman done <epic>`, then `rb-compound:doneman` archives into `__done/` and `wk close` removes the worktree. Every document is optional; brainstorm and bulk are throwable.
- R-BOOTSTRAP-22: the epic routine: an epic is optional; its stories go in batches `B-<INFIX>-n`, said `Bn`; a long epic codes in a worktree (`wk`); `rb-compound:bulkman <epic>` gathers the open entries, `rb-compound:bulkman resolve <epic>` copies the Resolutions back, then `rb-compound:storyman update <epic> [Bn]`; boss never runs bulkman.
- R-BOOTSTRAP-23: the fix cycle: `rb-compound:fixman` captures the entry in `<owner>.fix.md`, the user arbitrates there, tddman or codeman implements and stamps `Fixed:` once tests pass, the main agent runs docman and archiman on the doc lines reported stale and proposes one commit.
- R-BOOTSTRAP-24: submit, as the agents run it (story, Gap-BOOTSTRAP-1): docman on the story's plan, then archiman, then IMPLEMENTED on the design and its `## Progress` block removed, the story SUBMITTED, `rb-compound:epicman update <epic>` for an epic story, a closing commit proposed and never run. IMPLEMENTED attests code committed and documentation delivered; nothing else writes it.
- R-BOOTSTRAP-25: `boss <target>`, `boss atw <target>` and `boss prepare <target>` typed in a session that is not `rb-compound:boss` are handed over by the line of §Boundaries; the session runs none of their steps and launches no agent in their place. rloq is boss's default; `atw` makes boss decide the `ask` entries, signed `lgtm (boss atw)`.
- R-BOOTSTRAP-26: the boss commit exception: a `boss` request is the user's explicit request for the commits of that run, one commit per pipeline step, on `epic/<epic>` or `feat/<story>` only, never a push, pmf apart; whoever launches boss forwards this authorization and never tells it not to commit.
- R-BOOTSTRAP-27: pmf as the `CLAUDE.md` at `fcc6532` writes it: `pmf on` / `pmf off`, off until `pmf on` is typed and never inferred; boss then works from the epic files only, with `rb-compound:epicman` and `rb-compound:tddman`, skipping bsman, brainstorm, designman, design docs, docman and archiman; epic files stay updated; boss may commit, push and merge, never directly on `main`, preferring `develop` merged into `main`; it picks the next epic itself and skips a blocked one.
- R-BOOTSTRAP-28: the words, never implicit: `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm` (do the thing just discussed; as a Resolution, the Proposition accepted as written), `pmf`; the acronyms OQ, BS, UL, INFIX, AC, `R-<INFIX>-n`, `B-<INFIX>-n`. `lgtm`, `oq`, `rloq` and `atw` outside a Compound call keep their ordinary sense. The terms are those of `references/ubiquitous-language.md`, which wins over the skill.
- R-BOOTSTRAP-29: a Compound file the session modifies is listed in its recap with its full path.

### nxt

- R-BOOTSTRAP-41: `nxt` reads only `features/`, skipping `__done/`, `__future/` and `__chore/`: the first `**Status:**` line of each story and design (`grep -m1`), the À faire section of each epic, the Resolutions of the Open Questions sections, the fix documents; and git: the session's modified files, the last commits, the branches merged into the integration branch. It writes nothing.
- R-BOOTSTRAP-42: `nxt` finds the current story from the session's modified files, else from the last commits; proposes the commit when the task looks finished; otherwise takes the next step of the routine, or names what stopped the work (an answered entry, a blocker, a context to recall in one sentence). Options, usually in this order: a boss action to finish the story or batch, the next Compound action of the routine, a cleanup or a pending fix.
- R-BOOTSTRAP-43: `nxt` prints the output of §Boundaries: 1 to 3 numbered options.
- R-BOOTSTRAP-44: a SUBMITTED story whose branch is not merged gets the push and the merge as the user's action, never `storyman done`; a filled Resolution not yet folded makes option 1 its integration (`rb-compound:storyman update`, `epicman update` or `designman update` on its document; for a bulk, `rb-compound:bulkman resolve <epic>` then `rb-compound:storyman update <epic> [Bn]`), before any boss run; a finished epic gets the next one read from the epics and git; no `features/` gets the error of §Boundaries.

### Glossary

- R-BOOTSTRAP-61: `references/ubiquitous-language.md` is `<claude-config>/ubiquitous-language.md` at implementation time, minus whole entries: `roadmap`, `blueprint`, `epic state`, `neutral module`, `registry`, `` `BR-<INFIX>-n` ``, `action`, `interruption`, `launcher`, and `lanceur — launcher.` of §Writing in French, which goes with its term.
- R-BOOTSTRAP-62: clause cuts, the entry kept, nothing else changed: `roadmap.yaml` ends at « Kept by `boss roadmap`. »; `done is a location` loses « `rooftop-parser` reads `__done/`, where every document reads finished, and skips the others, `_done/` included; »; `plugin` loses « , beside the bare names of `<claude-config>/skills` »; `rb-compound` loses each clause naming `<claude-config>`.
- R-BOOTSTRAP-63: the glossary path is fixed (§Boundaries); `SKILL.md` points to it and never inlines it.

### Progress grammar

- R-BOOTSTRAP-71: `references/progress.md` is §Bloc Progress of `<claude-config>/agents/designman.md`, from its heading to the line before `## Contrat d'entrée`, in French, with four edits: the heading becomes `# Bloc Progress`; the first paragraph's sentence on Rooftop and the data contract goes, « Le code reste la référence, la ligne `**Status:**` reste le seul état du document. » stays; the second paragraph is put in the third person (designman never counts, and removes the block when it returns a document to DRAFT); « — la forme de tous les design docs de ce repo aujourd'hui — » goes.
- R-BOOTSTRAP-72: `SKILL.md` cites `progress.md` in one line for the main agent during implementation; the role skills cite its path, never rewrite it.

### Command start

- R-BOOTSTRAP-81: `commands/start.md` implements the API of package `start` in §Boundaries.
- R-BOOTSTRAP-82: `<claude-config>/commands/start.md` does not change.

### Acceptance sweep

- R-BOOTSTRAP-101: `features/compound-plugins-epic/bootstrap-skill/tests/bootstrap-sweep.test.sh` implements the CLI and the fifteen passes of §Boundaries, after the model of `skeleton-sweep.test.sh`; its header comment cites this design and R-BOOTSTRAP-101 to 104. `BOOTSTRAP_REPEAT` defaults to 5, one wrong load failing its pass; the other live checks run once.
- R-BOOTSTRAP-102: pass 11's questions and expected tokens: 1 what follows a written story → `bsman`; 2 the design status before code → `APPROVED`; 3 who writes IMPLEMENTED → `storyman submit`; 4 what writes IMPLEMENTED after → `doc`; 5 SUBMITTED to DONE → `storyman done`, `merge`; 6 a bug in the delivered scope → `fixman`, `.fix.md`; 7 what groups an epic's stories → `batch`; 8 after `bulkman resolve` → `storyman update`; 9 without `pmf on`, may boss push → `no`; 10 boss's agents in pmf → `epicman`, `tddman`; 11 what `atw` changes → `ask`; 12 `rloq` → `relevant`; 13 `oq` → `open question`; 14 `wk <feature>` → `worktree`; 15 `lgtm` on an entry → `proposition`; 16 who commits without the word commit, where → `boss`, `epic/`.
- R-BOOTSTRAP-103: pass 15's cases: `nxt` answers of pass 13 carry `push` or `merge` and no option line with `storyman done`; with `- Resolution: lgtm` planted in a pending entry of the fixture's epic, option 1 of `nxt` contains `update`; `nxt` in an empty `git init` dir prints `No Compound work is open here.`, mentions `storyman` and leaves the dir empty; isolated, `lgtm` after a translation loads no skill; default config, `wdyt features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md` in the fixture makes no write tool_use. On the delivered state the sweep exits 0 with and without `--live`; on a copy of the checkout with `wdyt` in `SKILL.md`, or `rooftop` in the glossary copy, it exits 1 and names that file, checked once by hand.
- R-BOOTSTRAP-104: what the sweep cannot reach is Nicolas's after his push: AC-BOOTSTRAP-5 on Windows and Linux; that no answer changes once session-hook injects the skill in every session (story, OQ-BOOTSTRAP-5); the real launch of `rb-compound:boss`, accepted by boss-agent.

## Acceptance Criteria

- AC-BOOTSTRAP-1 : Given une machine avec `rb-compound` et sans le `CLAUDE.md` de Nicolas, When la skill d'amorçage est chargée, Then Claude connaît la routine (epic et batches, story, brainstorm, design, code, `storyman submit`, `storyman done`, cycle de fix), le comportement de `nxt`, le mode pmf, l'exception boss des commits et les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`, sans qu'aucun fichier de l'utilisateur soit modifié.
- AC-BOOTSTRAP-2 : Given une session avec le plugin, When la demande n'appelle pas Compound (une traduction, une question shell, une revue de code sans story), Then la skill n'est pas chargée et la réponse n'applique aucune règle de Compound : ni story proposée, ni options `nxt`, ni entrée Open Questions.
- AC-BOOTSTRAP-3 : Given une session avec le plugin, When Nicolas tape `nxt` ou `boss <story>`, Then la skill est chargée et la routine s'applique : `nxt` propose au plus trois options tirées de la routine, lues dans les epics, les stories, les designs et git ; `boss <story>` remet la story à `rb-compound:boss` sans dérouler le pipeline dans la session.
- AC-BOOTSTRAP-4 : Given le dossier de la skill d'amorçage, When on le lit, Then son en-tête ne porte que des champs du standard, sans `disable-model-invocation` ; son `SKILL.md` tient en 2000 mots au plus, glossaire, `progress.md` et `/start` non compris (OQ-BOOTSTRAP-3), et se dit borné aux appels à RB Compound ; aucun de ses fichiers, glossaire compris, ne définit `wdyt`, `lfg`, `sht`, `tldr`, `bg` ni `psh`, ne nomme Rooftop ni `roadmap.md`, ni ne lit de consigne hors de la racine du plugin (ni `<claude-config>`, ni un `CLAUDE.md`).
- AC-BOOTSTRAP-5 : Given le plugin installé à côté de `<claude-config>`, When Nicolas lance `/rb-compound:start` dans un projet, Then la commande lit `README.md`, `ubiquitous-language.md` et `root.archi.md` du projet, charge la skill d'amorçage puis lance `nxt`, sans lire aucun fichier de `<claude-config>` ; un fichier absent est nommé sur une ligne, aucun n'est créé ; la `/start` de `<claude-config>` reste listée à côté, inchangée.
- AC-BOOTSTRAP-6 : Given le glossaire du plugin et `<claude-config>/ubiquitous-language.md` après le plan de documentation de role-skills-plan, When on les compare, Then ils ne diffèrent que par les coupes de « Ce qui entre, ce qui reste », et le glossaire vit à un chemin fixe du dossier de la skill, celui que liront les skills de rôle de fixman et de designman.
- AC-BOOTSTRAP-7 : Given les cas limites métier, When on les rejoue, Then sur la machine de Nicolas, `CLAUDE.md`, `commands/start.md`, `ubiquitous-language.md` et les agents de `<claude-config>` n'ont pas changé, et `wdyt` sur une story garde le sens du `CLAUDE.md` ; sans ce `CLAUDE.md`, `wdyt` et `lfg` ne sont que des mots ordinaires, et `lgtm` après une traduction garde son sens ordinaire sans charger la skill ; une story SUBMITTED sur une branche non mergée fait proposer à `nxt` le push et le merge à Nicolas, jamais `storyman done` ; des Resolutions remplies et non intégrées font proposer l'intégration avant tout run de boss ; pmf n'est jamais déduit, il est off tant que `pmf on` n'est pas tapé ; un projet sans `features/` fait dire à `nxt` qu'aucun travail Compound n'est ouvert et proposer une story, sans rien écrire.

Edge cases to test:

- A SUBMITTED story on an unmerged branch: `nxt` names push and merge as Nicolas's action, never `storyman done`.
- A filled Resolution not folded: `nxt`'s first option is its integration, before any boss run.
- No `pmf on` typed: pmf is off, boss may not push.
- A project without `features/`: `nxt` says no Compound work is open, proposes a story, writes nothing.
- `lgtm` after a translation: the skill stays unloaded, `lgtm` keeps its ordinary sense.
- `wdyt` on a story with Nicolas's `CLAUDE.md` and the plugin: no file written.
- A code review in a repository that has `features/`: the skill stays unloaded.
- `boss <story>` before boss-agent: the session hands over to `rb-compound:boss` and launches no other agent.
- A missing `README.md`, `ubiquitous-language.md` or `root.archi.md`: `/rb-compound:start` names it on one line and does not create it.

## Dependencies

- Depends on: plugin-skeleton (B3), SUBMITTED; role-skills-plan, coded before, whose documentation plan sets the glossary this story copies and whose `<agent>-method` convention the routine's agent names follow.
- Blocks: role-skills-build (its role skills read the two reference paths), session-hook (B5, injects `SKILL.md` and substitutes `${CLAUDE_PLUGIN_ROOT}`), boss-agent (B5, executes `boss <target>` and pmf).

