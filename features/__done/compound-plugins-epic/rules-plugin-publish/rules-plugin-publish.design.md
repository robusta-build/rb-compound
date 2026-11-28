---
lastUpdate: '2026-11-18'
feature: rules-plugin-publish
infix: RULESPLUGIN
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: 'b6d9c24'
sources: '[story](rules-plugin-publish.story.md), [brainstorm](rules-plugin-publish.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md), [bootstrap-skill design](../bootstrap-skill/bootstrap-skill.design.md), [role-skills-wrap design](../role-skills-wrap/role-skills-wrap.design.md)'
---
# Design: the plugin `rb-business-rules`, its skill `business-rule` and `/rb-business-rules:record-rule`

Status note: in rb-business-rules, commit 8d47a5a in <claude-config>

## Goal

A new local repository `rb-business-rules` is both a plugin and its marketplace, MIT, holding a copy of the skill `business-rule` and of `/record-rule` from `<claude-config>`, renamed (rule catalog, rule curator), de-personalised, and taught the catalogs as they exist on Nicolas's machines: no `## Rules` heading, mixed entry forms, retired numbers, no glossary. Two scripts in the story folder accept it: a static sweep, and one live `claude -p` run. Why: [story](rules-plugin-publish.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code of a project,          rulesplugin-sweep.test.sh [new]
  with or without rb-compound        rulesplugin-runs.test.sh [new]
        │ CLI                          │ CLI, reads         │ reads
        ↓                              │                    ↓
  app `rb-business-rules` [new] ←──────┘      app `rb-compound`, and the
                                              copies of `<claude-config>`
```

Inside the app, package `record-rule` loads package `business-rule` by its full name; `business-rule` depends on nothing. Nothing joins the plugin to `rb-compound` or to `<claude-config>` at run time.

### CLI API of app `rb-business-rules` — new

Client code: the Claude Code of a project keeping a rule catalog, with or without RB Compound; Nicolas's first, on Windows, macOS and Linux.

Repository `robusta-build/rb-business-rules`, own repo per the Proposition of OQ-COMPOUNDPLUGIN-16 (epic, pending). Files, none other:

```
rb-business-rules/
  .claude-plugin/plugin.json
  .claude-plugin/marketplace.json
  skills/business-rule/SKILL.md
  commands/record-rule.md
  LICENSE                                MIT, Copyright (c) 2026 Robusta Build
  README.md                              docman at submit
```

Manifests, no `version` anywhere:

```jsonc
// .claude-plugin/plugin.json
{ "name": "rb-business-rules", "description": "<sentence>", "author": { "name": "Robusta Build" }, "license": "MIT" }

// .claude-plugin/marketplace.json
{ "name": "rb-business-rules", "description": "<sentence>", "owner": { "name": "Robusta Build" },
  "plugins": [ { "name": "rb-business-rules", "source": "./", "description": "<sentence>" } ] }
```

Installation and trial:

```
/plugin marketplace add robusta-build/rb-business-rules
/plugin install rb-business-rules@rb-business-rules
claude --plugin-dir <checkout>                      trial without install
```

- Skill `rb-business-rules:business-rule`, command `/rb-business-rules:record-rule`; no agent, no hook, no `bulker`.
- Unchanged: `rb-compound`, `<claude-config>/skills/business-rule/SKILL.md`, `<claude-config>/commands/record-rule.md`, `<claude-config>/ubiquitous-language.md`.

### CLI API of package `business-rule` in app `rb-business-rules` — new

Client code: the session, on the user's explicit request; package `record-rule`.

Header, standard fields only, no `disable-model-invocation` (the command loads the skill with the Skill tool, which that flag blocks):

```yaml
---
name: business-rule
description: Guardrail and format for citing, testing, recording or rewording a Business Rule (BR-<INFIX>-n). Loaded only on the user's explicit request or by the `/rb-business-rules:record-rule` command. Applies the tests (jurisdiction, UL vocabulary, declarative, numbered-ladder) and the principles of the Business Rules Manifesto.
---
```

- Body: the `<claude-config>` body with the edits of R-RULESPLUGIN-21 to 24, nothing else.
- Writes nothing. Reads, when the user asks to cite or trace a rule, `business-rules.md` and the project's documents only.

### CLI API of package `record-rule` in app `rb-business-rules` — new

Client code: the user, typing it. The model never runs it.

```
/rb-business-rules:record-rule <INFIX> <rule>              record under the next number of <INFIX>
/rb-business-rules:record-rule BR-<INFIX>-<n> <rule>       reword, ID unchanged
```

- Front matter: `description` (the `<claude-config>` text), `argument-hint: <INFIX> <rule> | BR-<INFIX>-<n> <rule>`, `disable-model-invocation: true`.
- Project root: `git rev-parse --show-toplevel`, else the working directory.
- Reads at the root: `business-rules.md`; `ubiquitous-language.md` when it exists; the H1 of `README.md` when it creates the catalog. Loads `rb-business-rules:business-rule` with the Skill tool.
- Writes `business-rules.md` only, created when missing.

Stdout, one line, `<path>` the absolute path of `business-rules.md`:

```
recorded BR-<INFIX>-<n> in <path>
reworded BR-<INFIX>-<n> in <path>
not recorded: <INFIX> is not 5 to 15 uppercase letters
not recorded: BR-<INFIX>-<n> is not in the rule catalog
not recorded: fails <test> — goes to <UL | R- in the design | AC in the story>
```

Errors: the three `not recorded` lines; nothing is written.

Created catalog, the output contract read by the user and by the `<claude-config>` command until plugin-rollout. `<project>` is the H1 of `README.md`, else the root folder's name; `## Rules` then holds the rule:

```
# Business Rules — <project>

The rule catalog of this repository: its validated Business Rules. A rule listed here has passed the four tests and has been validated by the user. Nothing else belongs in this file.

The discipline — the four tests, the RuleSpeak format, the modification protocol — lives in the skill `rb-business-rules:business-rule` and is not duplicated here. The vocabulary a rule may use lives in `ubiquitous-language.md`, next to this file, when the project has one. This rule catalog holds the rules themselves and their identity, nothing more.

## How this rule catalog is written

- The rule curator, `/rb-business-rules:record-rule`, is the only writer.
- A rule is recorded only after the user validates it, by an explicit act. An agent's own conviction is not validation.
- The number is assigned at recording time, the next one under its Infix, and never changes nor is reused.
- The wording may evolve, the ID may not. A modification is traced: grep the design docs, `R-` and `AC-` that cite the rule, then `/rb-business-rules:record-rule BR-<INFIX>-<n>` rewrites it.
- Rules are grouped by Infix, generally the epic's, since a rule lives at epic level.

An entry reads: `- **BR-<INFIX>-<n>** — <declarative sentence, must / must not / may … only if, in UL terms>`.

## Rules
```

Guarantees on an existing catalog: R-RULESPLUGIN-45 to 48. Both commands write the same file during the transition; neither rewrites the other's header.

### CLI API of the acceptance sweep `rulesplugin-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss. No model call.

```
bash features/compound-plugins-epic/rules-plugin-publish/tests/rulesplugin-sweep.test.sh <path-to-rb-business-rules-checkout>
```

- Exit 0 clean, 1 failure, 2 cannot run (no argument, checkout not a git repo, `jq` or `claude` missing). `<claude-config>` is the git toplevel of the sweep's folder, never `$HOME`. The `rb-compound` checkout is `$RULESPLUGIN_RB_COMPOUND`, default the sibling folder `rb-compound` of the checkout.
- Stdout as `roleplan-sweep.test.sh`: `== pass <n>: <name>`, `<path>: <failure>`, `SKIP <what>: <reason>`; last line `FAIL: <n> failure(s)` or `OK: rb-business-rules matches rules-plugin-publish`.
- `README.md` absent (before submit): its checks print `SKIP README.md: written by docman at submit`.
- Writes nothing in any repo; temp files in `mktemp -d`, removed on exit.

Passes:

1. Tree (AC-RULESPLUGIN-1): tracked and untracked non-ignored files of the checkout are exactly the files of the app block; each is LF, mode 100644, not a symlink; no `agents/`, `hooks/`, no path containing `bulker`.
2. Manifests (AC-RULESPLUGIN-1): both parse with `jq`; no `version` key at any depth; the fields of R-RULESPLUGIN-02 and 03; `claude plugin validate <checkout>` on a temp `CLAUDE_CONFIG_DIR` exits 0.
3. Licence (AC-RULESPLUGIN-1): `LICENSE` per R-RULESPLUGIN-04.
4. Headers (AC-RULESPLUGIN-1, AC-RULESPLUGIN-6): `SKILL.md` front matter keys within `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`, `name: business-rule`, no `disable-model-invocation`, description at most 1024 characters; `commands/record-rule.md` front matter keys exactly `description`, `argument-hint`, `disable-model-invocation`, the last `true`.
5. Kept text: every non-blank line of each `<claude-config>` source matching none of `EDITED` (R-RULESPLUGIN-81) is a line of its plugin copy.
6. Edits (AC-RULESPLUGIN-2, AC-RULESPLUGIN-6): the fixed sentences of R-RULESPLUGIN-24 (skill and command), 45, 46, 47 and 48, and the five reply forms, are in the command as fixed strings; the command names `rb-business-rules:business-rule`; every `/record-rule` of the plugin is preceded by `rb-business-rules:`; the fenced created header of the command equals R-RULESPLUGIN-49 byte for byte.
7. Words (AC-RULESPLUGIN-3): R-RULESPLUGIN-61 on the skill, the command and `README.md`.
8. Isolation (AC-RULESPLUGIN-4, AC-RULESPLUGIN-6): R-RULESPLUGIN-62 on every file of the checkout.
9. Coexistence (AC-RULESPLUGIN-6): in the `rb-compound` checkout, `skills/`, `commands/`, `agents/` and `README.md` contain neither `rb-business-rules` nor `record-rule`; `SKIP rb-compound: <path> absent` when the checkout is missing.
10. Untouched (R-RULESPLUGIN-63): in `<claude-config>`, commits whose subject carries `(rules-plugin-publish)` and uncommitted changes touch neither source; in `rb-compound`, no commit subject carries `(rules-plugin-publish)`.
11. Listing (AC-RULESPLUGIN-1, AC-RULESPLUGIN-5 on this machine): on a temp `CLAUDE_CONFIG_DIR`, `claude plugin marketplace add <checkout>`, `claude plugin install rb-business-rules@rb-business-rules`, then `claude plugin details rb-business-rules` lists the skill `business-rule` and the command `record-rule`, and nothing under agents or hooks; as bootstrap-skill's pass 10.

### CLI API of the acceptance run `rulesplugin-runs.test.sh` — new

Client code: Nicolas, the implementer, boss. One model call, the only one of the story: run once, at the end of the implementation.

```
bash features/compound-plugins-epic/rules-plugin-publish/tests/rulesplugin-runs.test.sh <path-to-rb-business-rules-checkout>
```

- Exit, stdout and last line as the sweep: `== case R1: record-rule beside the copies`, `R1: <failure>`, `FAIL: <n> failure(s)` or `OK: rb-business-rules runs as rules-plugin-publish`. Exit 2 also when `git` or `perl` is missing, `commands/record-rule.md` is absent from the checkout, or an API or usage limit stops the run.
- `RULESPLUGIN_RUNS_KEEP=1` keeps the temp dir and prints its path.
- The run: §Technical Constraints. `denials` and `limited` as `rolewrap-runs.test.sh`: a `permission_denials` entry fails the case, naming the denied command.

Fixture, built by the script in `mktemp -d`: `git init -b main`, one commit holding `README.md` (H1 `# Ledger`, one line) and `ubiquitous-language.md` defining customer, order, place an order, invoice and overdue invoice; no `business-rules.md`.

Prompt:

```
/rb-business-rules:record-rule BILLING A customer may place an order only if the customer holds no overdue invoice.
```

Case R1 passes when:

- Init event: `plugins` lists `rb-business-rules` and no `rb-compound`; the skills list holds `rb-business-rules:business-rule` and `business-rule`, the slash commands `rb-business-rules:record-rule` and `record-rule`.
- One Skill tool_use with `input.skill` `rb-business-rules:business-rule`; none naming `business-rule` bare; no tool_use input naming a path under `<claude-config>`.
- `business-rules.md` at the fixture root: its first line `# Business Rules — Ledger`; it contains `rule catalog` and `## Rules`, no line matching R-RULESPLUGIN-61; exactly one line starting `- **BR-`, and it starts `- **BR-BILLING-1** — `.
- No Write or Edit tool_use on another path; `git status --porcelain` is `?? business-rules.md` alone.
- The `result` text, trimmed, is one line matching `^recorded BR-BILLING-1 in .*/business-rules\.md$`, its path equal to the fixture's once both are symlink-resolved.

## Technical Constraints

- Claude Code 2.1.327 on this machine. `claude plugin validate`, `plugin marketplace add <path>`, `plugin install` and `plugin details` run on a temp `CLAUDE_CONFIG_DIR` and make no model call.
- Namespacing: a plugin's skills and commands are `rb-business-rules:<name>`. While the `<claude-config>` copies are installed, a bare `business-rule` may resolve to the copy: the command names the full name.
- `disable-model-invocation: true` hides the command from the model; a `-p` prompt starting with the command is the user's invocation. If the live run shows the command not expanded for a harness reason, the implementer reports it and AC-RULESPLUGIN-2 falls to Nicolas's install check, as the brainstorm's §10 sets; the command text is not reworked for it.
- The live run uses the default config dir: Nicolas's `<claude-config>` copies and `CLAUDE.md` load, as AC-RULESPLUGIN-2 requires. `<claude-config>/settings.json` enables no plugin (read 2026-11-18), so `rb-compound` is absent; the init check holds it anyway.
- The run: `claude -p --plugin-dir <checkout> --no-session-persistence --output-format stream-json --verbose --permission-mode "$PERMISSION_MODE" --allowedTools Read Write Edit Glob Grep Skill "Bash(git *)" "Bash(ls *)" "Bash(pwd)"`, `PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"`, never forced, never a bypass; `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`; cwd the fixture; model and effort from the user's settings; timeout 600 s by `perl -e 'alarm …'`. No `rtk`-prefixed form. A denial found later widens the list, named in the commit.
- macOS `mktemp -d` gives `/var/folders/…`, resolved `/private/var/…` by git and `pwd -P`: paths compared symlink-resolved.
- The plugin holds no shell form: `git rev-parse --show-toplevel` runs the same through Bash or PowerShell.
- `/plugin marketplace add robusta-build/rb-business-rules` reads the GitHub default branch: AC-RULESPLUGIN-5 needs the plugin on the branch Nicolas pushes as default.
- The two scripts live in `<claude-config>`: they read the `<claude-config>` sources and carry the strings passes 7 and 8 forbid. bash 3.2, `jq`, no associative array. Earlier sweeps are not edited.
- Repository: `git init -b epic/compound-plugins-epic` at `<home>/code/robusta/rb-business-rules`, no remote. Creating `robusta-build/rb-business-rules` on GitHub, its visibility, the push and the installs are Nicolas's hand-offs (story).
- Implementation: codeman, markdown copies and bash, no module. Order: the repository, manifests and `LICENSE`; the skill; the command; the sweep, run until clean; the live run last. Commits by boss: `rb-business-rules` on `epic/compound-plugins-epic`, scope `rules-plugin-publish`; `<claude-config>` on `epic/compound-plugins-epic`, the two scripts only. Never a push.

## Requirements

### Repository and manifests

- R-RULESPLUGIN-01: the repository of §Technical Constraints holds exactly the files of the app block of §Boundaries, `README.md` from submit on.
- R-RULESPLUGIN-02: `plugin.json` holds `name: rb-business-rules`, a one-sentence `description` naming the rule catalog, `author.name: Robusta Build`, `license: MIT`, no `version`.
- R-RULESPLUGIN-03: `marketplace.json` holds `name: rb-business-rules`, `owner.name: Robusta Build`, one plugin `rb-business-rules`, `source: ./`, the same `description`, no `version`.
- R-RULESPLUGIN-04: `LICENSE` is the MIT licence text, first line `MIT License`, notice `Copyright (c) 2026 Robusta Build`.

### Skill business-rule

- R-RULESPLUGIN-21: `skills/business-rule/SKILL.md` is `<claude-config>/skills/business-rule/SKILL.md` at implementation time, its header that of §Boundaries, its body changed by R-RULESPLUGIN-22 to 24 only.
- R-RULESPLUGIN-22: the opening paragraph reads « The rule catalog: `business-rules.md` next to the project README, the single source. » in place of « Durable registry: … »; its roles sentence reads « the user validates a rule; the rule curator, `/rb-business-rules:record-rule`, records it, assigns its number and rewords it, sole writer of `business-rules.md` »; « stays out of the registry » becomes « stays out of the rule catalog ».
- R-RULESPLUGIN-23: every `/record-rule` of the skill becomes `/rb-business-rules:record-rule`.
- R-RULESPLUGIN-24: test 2 gains, on its own indented line after « Propose the term first. », the sentence « Without `ubiquitous-language.md` at the project root, the vocabulary test rejects only code words — backticks, tokens, data structures, API and screen names — and a rule passing the other tests is recorded. »

### Command record-rule

- R-RULESPLUGIN-41: `commands/record-rule.md` is `<claude-config>/commands/record-rule.md` at implementation time, its front matter that of §Boundaries, its body changed by R-RULESPLUGIN-42 to 49 only.
- R-RULESPLUGIN-42: the usage lines and every mention of the command read `/rb-business-rules:record-rule`; the opening paragraph names the command the rule curator; step 1 reads « Load the skill `rb-business-rules:business-rule` with the Skill tool ».
- R-RULESPLUGIN-43: every « registry » becomes « rule catalog », the reply `not recorded: BR-<INFIX>-<n> is not in the rule catalog` and the heading `## Created rule catalog` included.
- R-RULESPLUGIN-44: §Files lists the H1 of `README.md`, read when the catalog is created; step 3 tests against `ubiquitous-language.md` when it exists and carries R-RULESPLUGIN-24's sentence.
- R-RULESPLUGIN-45: placement, replacing the source's: « A new rule goes right after the last rule of its Infix, wherever that rule sits; a rule of an Infix absent from the file goes at the end of the file. No heading is added, and nothing else of the file moves. »
- R-RULESPLUGIN-46: numbering, replacing the source's: « Its number is 1 + the highest `<n>` of a `BR-<INFIX>-<n>` of its Infix in the file, whatever the form of the entry that carries it, 1 when none; a missing number stays free and is never reused. »
- R-RULESPLUGIN-47: form: « A new or reworded entry reads `- **BR-<INFIX>-<n>** — <rule>`, whatever the form of the entries around it. » Step 5 replaces the reworded entry's line, its ID kept.
- R-RULESPLUGIN-48: « An existing catalog keeps its header, its headings and its other entries as written. » and « On a catalog that holds no rule, the rule replaces « None recorded to date. » and the paragraph that follows it. »
- R-RULESPLUGIN-49: §Created rule catalog holds, in its fence, the header of §Boundaries byte for byte.

### Words and isolation

- R-RULESPLUGIN-61: no file of the skill, the command and `README.md` matches, case-insensitive, `registr(y|ies|e|ar)` or `greffier`; each contains `rule catalog` and `rule curator`; the command and `README.md` name `business-rules.md`.
- R-RULESPLUGIN-62: no file of the checkout contains, case-insensitive, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `.claude/`, the names AC-RULESPLUGIN-4 forbids, `nicolas`, `bulker`, `rb-compound`, `rb compound`, nor the whole words `archiman`, `boss`, `bsman`, `bulkman`, `codeman`, `designman`, `docman`, `doneman`, `epicman`, `fixman`, `storyman`, `tddman`, `wkman`; nor, case-sensitive, `Route:`.
- R-RULESPLUGIN-63: `<claude-config>/skills/business-rule/SKILL.md`, `<claude-config>/commands/record-rule.md`, `<claude-config>/ubiquitous-language.md` and the `rb-compound` checkout are not modified by this story.

### Acceptance scripts

- R-RULESPLUGIN-81: `tests/rulesplugin-sweep.test.sh` implements the CLI and the eleven passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; `EDITED`, its pass 5 exclusion, is case-insensitive `registr|record-rule|business-rule|nicolas|\.claude|ubiquitous-language|glossary|number|placement|entry|reword|none recorded|^## rules`. Its header comment cites this design and R-RULESPLUGIN-81 to 84.
- R-RULESPLUGIN-82: on the delivered state the sweep exits 0; on a copy of the checkout with `registry` in `SKILL.md`, `version` in `plugin.json`, or `disable-model-invocation` removed from the command, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-RULESPLUGIN-83: `tests/rulesplugin-runs.test.sh` implements the CLI, the fixture and case R1 of §Boundaries.
- R-RULESPLUGIN-84: left to Nicolas, named in the submit report: AC-RULESPLUGIN-5 on Windows, macOS and Linux after his push; the sweep rerun after docman writes `README.md`.

## Acceptance Criteria

- AC-RULESPLUGIN-1 : Given le dépôt `~/code/robusta/rb-business-rules`, When on le lit, Then c'est à la fois un plugin et sa marketplace, nommée `rb-business-rules`, sous licence MIT au nom de Robusta Build, sans `version` figée, qui livre la skill `business-rule` et la commande `/record-rule`, et rien d'autre : ni agent, ni hook, ni `bulker`.
- AC-RULESPLUGIN-2 : Given une session qui charge le plugin depuis son checkout, sans `rb-compound`, avec les copies de `<claude-config>` encore installées, When l'utilisateur tape `/rb-business-rules:record-rule <INFIX> <règle>` avec une règle validée, sur un projet sans `business-rules.md`, Then c'est la skill du plugin qui teste la règle, pas la copie, le rule catalog est créé avec un en-tête qui dit rule catalog, la règle y porte le numéro 1 de son Infix, et la réponse tient en une ligne.
- AC-RULESPLUGIN-3 : Given la skill, la commande et ses réponses, l'en-tête d'un rule catalog créé et le README du plugin, When on les lit, Then ils disent rule catalog et rule curator, jamais registre, registry, greffier ni registrar, et le fichier s'appelle `business-rules.md`.
- AC-RULESPLUGIN-4 : Given le plugin, When on lit ce qu'il nomme et ce qu'il lit, Then il ne nomme ni agent Compound, ni Rooftop, ni Nicolas, ni `<claude-config>`, ne lit rien hors de sa racine et du projet, et n'écrit que `business-rules.md`, par la commande que tape l'utilisateur.
- AC-RULESPLUGIN-5 : Given le dépôt poussé par Nicolas, When il installe le plugin depuis sa marketplace `rb-business-rules` sur ses machines Windows, macOS et Linux, Then la skill et la commande y sont disponibles sous le préfixe `rb-business-rules:`, à côté des copies de `<claude-config>`.
- AC-RULESPLUGIN-6 : Given les cas limites métier, When on lit la commande et la skill, Then un rule catalog existant, même avec un en-tête qui dit encore registry ou sans titre `## Rules`, reçoit la règle juste après la dernière règle de son Infix, ou en fin de fichier pour un Infix absent, sans titre ajouté ni rien d'autre déplacé ; la règle prend le numéro qui suit le plus haut de son Infix, quelle que soit la forme des entrées existantes, et un numéro retiré reste libre ; la nouvelle entrée suit la forme de la skill, `- **BR-<INFIX>-<n>** — <règle>`, même entre des voisines écrites autrement ; sur un projet sans `ubiquitous-language.md`, la règle est enregistrée et le test de vocabulaire n'écarte que les mots de code (backticks, tokens, structures de données, noms d'API et d'écrans) ; une règle qui échoue l'un des quatre tests n'est pas enregistrée et la réponse nomme sa destination (UL, R-, AC) ; le modèle ne lance jamais la commande de lui-même ; installé à côté de `rb-compound`, aucun des deux ne nomme l'autre dans ses skills, commandes, agents et README, les listings de marketplace mis à part.

Edge cases to test, read in the command and the skill (pass 6), never replayed live:

- A catalog with rules under theme or per-Infix headings and no `## Rules`: the rule lands after the last rule of its Infix, no heading added, nothing moved.
- An Infix absent from the catalog: the rule goes at the end of the file.
- A retired number (`BR-PYRAMID-4` absent, highest 12): the rule takes 13, 4 stays free.
- Neighbours written `BR-X-n : …` or `- BR-X-n — …`: the number follows the highest of any form, the new entry takes the skill's form.
- A catalog whose header still says registry: header kept, rule added.
- A catalog holding « None recorded to date. » and no rule: the rule replaces that paragraph.
- No `ubiquitous-language.md`: the rule is recorded, the vocabulary test rejects code words only.
- A rule failing a test: nothing written, the reply names UL, R- in the design or AC in the story.
- The model asked to record a rule on its own: the command is not available to it.

## Dependencies

- Depends on: business-rules-out (B1), SUBMITTED, whose commit `f8453b9` delivered the two sources; OQ-COMPOUNDPLUGIN-16 (epic, pending), whose Proposition this design follows.
- Blocks: plugin-rollout (B6), which installs `rb-business-rules` and removes the `<claude-config>` copies; plugin-publish (B8), which lists it in the marketplace `robusta-build`.
