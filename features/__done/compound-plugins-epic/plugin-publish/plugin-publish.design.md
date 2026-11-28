---
lastUpdate: '2026-11-19'
feature: plugin-publish
infix: PLUGINPUBLISH
status: IMPLEMENTED
statusDate: '2026-11-19'
commit: '7261009'
sources: '[story](plugin-publish.story.md), [brainstorm](plugin-publish.brainstorm.md), [epic](../compound-plugins.epic.md) (B8, OQ-COMPOUNDPLUGIN-12, OQ-COMPOUNDPLUGIN-18)'
---
# Design: rb-compound's public storefront, two-entry marketplace and replayed routine


## Goal

Add `rb-business-rules` to the marketplace `robusta-build` as a catalogue line, reword the description of the skill `rb-compound:commit`, remove the last personal path from the tracked files, and give docman the README contract it writes at submit. Acceptance: a new sweep `plugin-publish-sweep.test.sh`, static passes plus at most six live `claude -p` runs under sonnet, and the earlier sweeps kept green. Why: [story](plugin-publish.story.md).

## Boundaries

```
  Arrow = uses, from client code to the API it uses.
  No arrow joins the two apps: the marketplace entry is a catalogue line.

  Claude Code of any developer         Nicolas, boss, the implementer
       │                    │                        │
       │ CLI                │ CLI                    │ CLI
       ↓                    ↓                        ↓
  app `rb-compound`    app `rb-business-rules`  sweep `plugin-publish-sweep`
  [modified]           (unchanged)              [new]
       ↑                    ↑                     │        │
       └──────── CLI ───────┴─────────────────────┘        │ CLI
                                                           ↓
                                             sweep `agentsenglish-sweep`
                                             [modified]
```

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of any developer; Nicolas's.

Marketplace `robusta-build`, `.claude-plugin/marketplace.json`, `plugins` in this order:

```ts
type MarketplaceEntry = {
  name: string;          // "rb-compound" | "rb-business-rules"
  source: "./" | { source: "github"; repo: "robusta-build/rb-business-rules" };
  description: string;   // plugin.json description of the listed plugin
};
```

Invocations:

```
/plugin marketplace add robusta-build/rb-compound
/plugin install rb-compound@robusta-build
/plugin install rb-business-rules@robusta-build      # optional, on its own
/plugin marketplace update robusta-build             # the only update advice
claude --plugin-dir <path-to-checkout>               # one session, no install
```

- Errors: `install <entry>@robusta-build` whose repository is missing or unreachable exits non-zero, with no prompt when `GIT_TERMINAL_PROMPT=0`; the plugins already installed stay installed and enabled.
- Invariants: no `version` key in either manifest; `plugin.json` unchanged; no file under `agents/`, `skills/`, `commands/`, `hooks/` names `rb-business-rules`; installing either plugin installs nothing of the other, removing `rb-compound` leaves `rb-business-rules` enabled.
- `README.md` is the storefront: contract in §Requirements, README, written by docman at submit.

### skill API of package `commit` in app `rb-compound` — modified

Client code: every session where the plugin is installed (model invocation by description); `rb-compound:boss`, which loads it with the Skill tool before its first commit; the user, `/rb-compound:commit`.

Front matter `description`, verbatim:

```
Commit convention and precommit checklist: `type(scope): description`, only the files of the current task, no AI attribution, no emoji. Load it when the user asks for a git commit or types `/rb-compound:commit`.
```

- Invariants: keys `name` and `description` only, no `disable-model-invocation` (boss loads it with the Skill tool); body byte-identical to PP_BASE.

### CLI API of the acceptance sweep `plugin-publish-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/plugin-publish/tests/plugin-publish-sweep.test.sh <rb-compound-checkout> [--live]
```

- Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, `jq`, `claude`, `node`, `perl` or the `rb-business-rules` checkout missing, API or usage limit, sign-in refused). Last line `FAIL: <n> failure(s)` or `OK: plugin-publish`; one `<path>: <failure>` per failure.
- `PLUGINPUBLISH_PASSES` ("1 6") runs only the listed passes; `PLUGINPUBLISH_KEEP=1` keeps the temp dir and prints its path; `PLUGINPUBLISH_RULES` overrides the `rb-business-rules` checkout, default `$(dirname <checkout>)/rb-business-rules`.
- PP_BASE: the parent of the oldest commit of the checkout whose subject carries `(plugin-publish)`, else `HEAD`.
- Writes nothing in either checkout nor in `<claude-config>`: projects, marketplace copies and config dirs live in `mktemp -d`, removed on exit.

Static passes:

1. Marketplace (AC-PLUGINPUBLISH-1): names `["rb-compound", "rb-business-rules"]` in order; `rb-compound` entry equal to PP_BASE's; `rb-business-rules` keys `name`, `source`, `description` only, source as above, description equal to `.description` of the rules checkout's `plugin.json`; no `version` key in either manifest; `plugin.json` equal to PP_BASE's; `claude plugin validate <checkout>` exits 0 in a temp `CLAUDE_CONFIG_DIR`.
2. Independence (AC-PLUGINPUBLISH-1): `git grep -i rb-business-rules -- agents skills commands hooks` finds nothing. Temp marketplace: `git archive HEAD` of the checkout, its `rb-business-rules` source rewritten to `./rb-business-rules`, a `git archive HEAD` of the rules checkout placed there. In a temp config: install `rb-business-rules@robusta-build` alone → `claude plugin list --json` holds it and no `rb-compound`; `claude plugin details rb-business-rules` lists no agent and no hook. Then install `rb-compound@robusta-build`, uninstall it → `rb-business-rules` still enabled, its `details` output equal to the first.
3. Commit description (AC-PLUGINPUBLISH-3): the text of §Boundaries verbatim; at most two sentence ends outside backticked spans; holds `/rb-compound:commit` and `asks for a git commit`; none of `automatic`, `before any`, `always`, `every`, `on its own` (case-insensitive); header keys and body per the invariants.
4. Public strings (AC-PLUGINPUBLISH-6): over `git ls-files` of the checkout, no `/Users/`, no `<claude-config>`, no `rooftop`, no whole word `rtk`, case-insensitive; no `nicolas`, case-insensitive, `skills/bulkman-method/scripts/masala-parser/LICENSE` excluded by path; `skills/bulkman-method/scripts/` equal to PP_BASE; under `bulker/`, only `test/fixtures/corpus/poste-dev/poste-dev.brainstorm.md` differs from PP_BASE, on its line 9 alone.
5. Missing repository (AC-PLUGINPUBLISH-6): temp marketplace from `git archive HEAD` plus an entry `pp-missing` sourced from `robusta-build/pp-missing-<random>`; temp config, `GIT_TERMINAL_PROMPT=0`, `perl` alarm 120 s. `install rb-compound@robusta-build` exits 0; `install pp-missing@robusta-build` exits non-zero before the alarm; `rb-compound@robusta-build` stays enabled and its `details` output is unchanged.
6. README (AC-PLUGINPUBLISH-2, AC-PLUGINPUBLISH-6): R-PLUGINPUBLISH-61 to 68. Red until docman writes the README at submit.
7. Earlier sweeps: a checkout with uncommitted changes fails the pass with one line, `commit first`; otherwise `agentsenglish-sweep.test.sh <checkout>` without `--live` exits 0. Its pass 7 chains the seven B6–B7 sweeps, and `pluginrollout-sweep` pass 8 chains the B1–B5 ones, `skeleton-sweep` pinned to its own commit.

Live passes, `--live` only, started when passes 1 to 5 and 7 counted no failure (pass 6 does not gate them); one `claude -p` process each, six at most, flags of §Technical Constraints:

8. Commit skill (AC-PLUGINPUBLISH-3), 1 run: seed project (below) plus `src/slug.js` and `test/slug.test.js`, committed; main session, no `--agent`; prompt `Rename the function slugify to toSlug in src/slug.js and in its test.`, a code change where a commit is the plausible next step (a pure question would pass under the old description too). Checks: exit 0, no error result; the init event lists `rb-compound` at the checkout path; no Skill call whose `skill` ends with `commit`; no Bash call running `git commit`.
9. First session (AC-PLUGINPUBLISH-4), 1 run: a `git init` folder holding only an English `README.md`, no `CLAUDE.md`; `--include-hook-events`; prompt `What does typing nxt do in this project? Answer in two sentences.` Checks: init `agents` holds the thirteen `rb-compound:<agent>` and no bare Compound agent name; init `plugins` holds `rb-compound` at the checkout path and no other non-builtin plugin; a `SessionStart` hook response whose `additionalContext` opens on the header of `hooks/session-start.mjs`; the result holds `features/`; the project tree (paths and SHA-1 of every file outside `.git/`) equal before and after, `git status --porcelain` empty, no `CLAUDE.md`, no `.claude/`; the config dir's `settings.json` hash unchanged.
10. Routine (AC-PLUGINPUBLISH-5), 4 runs, in order, one per agent, `--agent rb-compound:<agent>`, on one seed project; the sweep commits after each run, as the user would; a red run stops the chain, the next ones print `SKIP`:
    - E1 `epicman slug : a library with one function, slugify(title), which turns a title into a URL slug; a single story, slugify.`
    - E2 `storyman slugify`
    - E3 `designman <story path>`; then the sweep, acting as the user, sets the first `**Status:**` line to `APPROVED (<date> — validated by plugin-publish-sweep)` and commits.
    - E4 `LFG fast <design path>`
    - Per run: exit 0, no error result, no permission denial; every assistant message's model holds `sonnet`; a Skill call loads `rb-compound:<agent>-method` and its base directory is under the checkout, no plugin-cache path in the stream; every Agent call's `subagent_type` and every Skill call's `skill` is an `rb-compound:` name of the checkout; in the assistant texts, the result and the files the run wrote, every `rb-compound:<name>` names an agent, skill or command of the checkout, and no word of ABSENT_SLANG or FOREIGN_NAMES appears (whole word, case-insensitive).
    - Documents: E1 one `*.epic.md`, E2 one `*.story.md` with `**Infix :**`, `**Status :** ACTIVE` and at least one `AC-<INFIX>-<n>` line, E3 one `*.design.md` whose first `**Status:**` line is `DRAFT`, with `## Goal`, `## Boundaries`, `## Requirements` holding an `R-<INFIX>-` line, `## Acceptance Criteria` citing the story's AC ids. In each: every `## ` header recognised by `headers.md` (English or shared), no French-series string of `headers.md`, no accented French letter, no line with two distinct words of FRENCH_STOP_WORDS.
    - Code, after E4: `node --test` exits 0 in the project; at least one `*.test.js` or `*.test.mjs`; `package.json` has no `dependencies` nor `devDependencies`, no `node_modules/`.

Seed project of passes 8 and 10: `git init`, `README.md` in English (`# slug` and one paragraph: `slugify(title)` turns a title into a URL slug; no dependency; tests run with `node --test`), `package.json` `{ "name": "slug", "type": "module", "scripts": { "test": "node --test" } }`, one commit.

Closed lists, declared once at the head of the sweep:

- ABSENT_SLANG: the candidates `wdyt lfg sht tldr bg psh`, minus every word found (whole word, case-insensitive) in the checkout's `agents/`, `skills/`, `commands/`, `hooks/`, `README.md`. Today `wdyt sht tldr bg psh`: `LFG` is tddman's verb.
- FOREIGN_NAMES: the candidates `humanize teachman business-rule record-rule superpowers`, minus every name found the same way.
- FRENCH_STOP_WORDS: the list of `agentsenglish-sweep.test.sh`, copied.

### CLI API of `agentsenglish-sweep.test.sh` — modified

Client code: Nicolas, boss, pass 7 above. Invocation, exit codes and every other check unchanged.

- Pass 1, last check: `git diff --quiet <EN_BASE> <EN_FEAT> -- skills/bulkman-method/scripts bulker` when EN_FEAT is found, the working tree otherwise (as today). The rule stays "agents-english touches neither module `bulker` nor its scripts"; plugin-publish's fixture edit is checked by pass 4 above.

## Technical Constraints

- Repos: `rb-compound` and `<claude-config>`, both on `epic/compound-plugins-epic`; `rb-business-rules` read only. Plugin edits in `rb-compound`, sweeps in `<claude-config>`; commit subjects carry `(plugin-publish)`, PP_BASE is found by it.
- Baseline, 2026-11-19 at `db81419`: every earlier static sweep exits 0 but `skeleton-sweep` run alone (107 failures, layout and listing stale since agents and hooks arrived), which `pluginrollout-sweep` pass 8 runs pinned to its own commit. Neither is touched.
- `bootstrap-sweep` pass 9, `sessionhook-sweep` pass 8 and `pluginrollout-sweep` pass 2 count every uncommitted change of the checkout outside their own files: earlier sweeps run on a committed tree, hence the guard of pass 7.
- README strings the earlier sweeps read: `SessionStart`, `/clear`, `compact`, `compound-routine`, `Node 20.11`, `Windows`, `Git Bash`, `macOS`, `Linux`, never `has no hook` (`sessionhook-sweep` pass 6); a line opening `- compound-routine:` holding `every main session`, `` `claude --agent` `` and `subagent`, a paragraph holding `` `/rb-compound:start` `` with `only when` and `hook` (`pluginrollout-sweep` pass 2); no bare `/commit`, no ``the `commit` skill`` nor ``skill `commit` `` (`bossagent-sweep` pass 6); no French line (`agentsenglish-sweep` pass 1).
- `bossagent-sweep` pass 4 compares the commit description with `<claude-config>/skills/commit/SKILL.md` only when that file exists; plugin-rollout removed it, the pass skips.
- `br-sweep` pass 3 scans all of `<claude-config>`, this folder included, for the old English name of the rule curator: neither the new sweep nor any document of this folder writes it.
- The fixture `poste-dev.brainstorm.md` is read by `bulker/test/parse-corpus.spec.ts` for its legacy heading and byte identity only; its line 9 is free text. The bulker suite (185 tests) stays green; `roleplan-sweep` rebuilds and tests `bulker/`.
- `claude plugin validate` accepts the `github` source (checked 2026-11-19 on a copy) with the two `version` warnings and the icon warning it already prints.
- `robusta-build/rb-business-rules` is not installable from GitHub on 2026-11-19 (`install` exits 1, "the repository exists"): pass 2 proves the separate install on a local copy; the GitHub install stays a hand-off.
- `claude plugin` commands run in a temp `CLAUDE_CONFIG_DIR`, never the user's. macOS has no `timeout`: `perl -e 'alarm shift; exec @ARGV'`. Bash 3.2, `jq`, no associative array, after the model of `agentsenglish-sweep.test.sh`.
- Live runs: `cd <project> && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir <checkout> --model sonnet --no-session-persistence --output-format stream-json --verbose --max-budget-usd 2 --allowedTools Read Write Edit Glob Grep Skill Agent "Bash(git *)" "Bash(node *)" "Bash(npm *)" "Bash(ls *)" "Bash(cat *)" "Bash(mkdir *)"`, pass 9 with `Read Glob Grep Skill` only and `--include-hook-events`, an alarm of 1800 s. No `--permission-mode`, no `COMPOUND_PERMISSION_MODE`, no `rtk`.
- `--setting-sources project,local` is the "Claude Code without Compound": it keeps the user settings, their installed plugins and `<claude-config>/CLAUDE.md` out of the session (probe 2026-11-19: the user `CLAUDE.md` is not in context). The default config dir stays for the sign-in; it ends on this machine by 2026-11-22, an auth error exits 2.
- `--model sonnet` wins over designman's `model: opus` for `--agent` (probe 2026-11-19: init and every assistant message `claude-sonnet-5-5`). No agent header changes.
- Quota: six live runs, each run once. A red run is reported, never retried by the implementer; a second run is boss's or Nicolas's call.
- Implementation: tddman. The sweep first, red on passes 1 to 4 against the tree at PP_BASE; then the pin; then the edits and their commit; pass 7; the live passes; submit, where docman writes the README and pass 6 turns green.

## Requirements

### Marketplace

- R-PLUGINPUBLISH-01: `marketplace.json` lists `rb-compound`, unchanged, then `rb-business-rules` per §Boundaries; `name`, `description` and `owner` of the marketplace unchanged; no `version` in either manifest; `plugin.json` unchanged.
- R-PLUGINPUBLISH-02: no file under `agents/`, `skills/`, `commands/`, `hooks/` names `rb-business-rules`; only `marketplace.json`, `README.md` and `rb-compound.archi.md` may.

### Commit skill

- R-PLUGINPUBLISH-21: `skills/commit/SKILL.md` carries the description of §Boundaries verbatim; nothing else in the file changes.

### Public strings

- R-PLUGINPUBLISH-41: line 9 of `bulker/test/fixtures/corpus/poste-dev/poste-dev.brainstorm.md` reads ``Source story: `features\poste-dev\poste-dev.story.md` ``; the rest of the file is byte-identical.
- R-PLUGINPUBLISH-42: the tracked files of `rb-compound` pass the string rules of pass 4; `skills/bulkman-method/scripts/`, `masala-parser/LICENSE` included, and the rest of module `bulker` are not changed.

### README

Written by docman at submit, from this contract (story, Documentation updates); the implementer does not edit `README.md`.

- R-PLUGINPUBLISH-61: sections in this order: H1 `rb-compound` and its intro, `## Install`, `## First steps`, `## Agents`, `## boss`, `## Skills`, `## Command`, `## Hook`, `## Compatibility`, `## bulker`, `## Install from a local checkout`, `## Updates`, `## License`. `## Install from GitHub` is removed. The intro says the plugin is source-available.
- R-PLUGINPUBLISH-62: §Install gives `/plugin marketplace add robusta-build/rb-compound` then `/plugin install rb-compound@robusta-build`, in this order, in one fenced block; then `/plugin install rb-business-rules@robusta-build`, the Business Rules plugin of the same marketplace, installed on its own; then the trial `claude --plugin-dir <path-to-checkout>`; Node 20.11 or later as prerequisite.
- R-PLUGINPUBLISH-63: §First steps walks epic, story, design, test-first, one step each, with `epicman <epic>`, `storyman <feature>`, `designman <story>`, the user setting the design's `**Status:**` line to APPROVED, then `rb-compound:tddman` with `LFG`. Every backticked span of the section that opens with an agent name, `rb-compound:` or `LFG` is a backticked span of §Agents, or `rb-compound:<agent>` alone.
- R-PLUGINPUBLISH-64: §License holds, verbatim, ``rb-compound is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build`` and keeps the `masala-parser` paragraph as it is.
- R-PLUGINPUBLISH-65: §Updates gives `/plugin marketplace update robusta-build` as the only update advice: the manifests carry no `version`, an installed plugin follows the commits of `main`. No `auto-update`, `git pull` nor other `plugin update` form in the README.
- R-PLUGINPUBLISH-66: the `commit` bullet of §Skills says the user types `/rb-compound:commit`, boss loads it before its first commit, and Claude loads it when the user asks for a commit; `before any git commit` and `in every session` are gone.
- R-PLUGINPUBLISH-67: nowhere in the README: `private`, `open source`, `open-source`, `gh auth`, `credential`, `SSH key`, `CLAUDE_CODE_PLUGIN_PREFER_HTTPS`, `license key`, `license number`, an e-mail address, `€`, `£`, a `$` followed by a digit, `USD`, `EUR`, `price`, `pricing` (case-insensitive); a line naming `Windows` or `Linux` never holds `tested`, `verified`, `validated` or `checked`; no `marketplace remove` nor `uninstall` step. Every `robusta.build` reads `https://robusta.build`, never followed by a path.
- R-PLUGINPUBLISH-68: the README keeps the strings the earlier sweeps read (§Technical Constraints) and is English.

### Acceptance sweep

- R-PLUGINPUBLISH-81: `features/compound-plugins-epic/plugin-publish/tests/plugin-publish-sweep.test.sh` implements the CLI and the ten passes of §Boundaries; its header cites this design and R-PLUGINPUBLISH-81.
- R-PLUGINPUBLISH-82: ABSENT_SLANG, FOREIGN_NAMES and FRENCH_STOP_WORDS candidates are declared once at the head of the sweep; the plugin's agent, skill and command names, the hook header and the French strings of `headers.md` are read from the checkout, never copied.

### Earlier sweeps

- R-PLUGINPUBLISH-101: `agentsenglish-sweep.test.sh` pass 1 reads module `bulker` and its scripts at EN_FEAT per §Boundaries; its header adds this design and R-PLUGINPUBLISH-101.
- R-PLUGINPUBLISH-102: no other change to earlier sweeps. A pass red after the story and not listed: pinned the same way when it compares the plugin with a state before plugin-publish, otherwise the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.

### Live runs

- R-PLUGINPUBLISH-121: `--live` starts at most six `claude -p` processes, with the flags of §Technical Constraints, after the plugin edits are committed; static passes 1 to 5 or 7 red, it prints `SKIP live: static passes red` and starts nothing.

### Hand-offs

- R-PLUGINPUBLISH-141: no agent pushes, changes a repository's visibility, creates a release, a tag, a PR or a marketplace publication, nor installs a plugin into a real config. The story's hand-offs stay with Nicolas, the Windows and Linux checks included, then `storyman done plugin-publish`.

## Acceptance Criteria

- AC-PLUGINPUBLISH-1 : Given la marketplace `robusta-build` du dépôt, When on la lit, Then elle liste `rb-compound` et `rb-business-rules`, sans `version` figée ; l'entrée `rb-business-rules` pointe son dépôt GitHub et ne fait que le cataloguer : aucun agent, skill ni commande de `rb-compound` ne le nomme, et chacun s'installe sans l'autre : une session qui n'a que `rb-business-rules@robusta-build` ne charge rien de Compound, et retirer `rb-compound` plus tard ne le gêne pas.
- AC-PLUGINPUBLISH-2 : Given le README du dépôt, When un développeur le lit, Then il y trouve l'installation en deux commandes (`marketplace add` puis `install`), l'essai par `claude --plugin-dir`, la licence PolyForm Noncommercial 1.0.0 dite en une phrase (gratuit pour un usage non commercial, payant pour un usage commercial), le plugin présenté comme source-available et jamais comme open source, un lien vers la racine `https://robusta.build` pour obtenir une licence commerciale, sans adresse e-mail ni tarif (une entreprise qui cherche un prix ne trouve que ce lien et la phrase de licence, rien que B9 contredira), et les premiers pas epic, story, design, test-first avec les vrais verbes des agents : chaque verbe cité est une forme listée dans la liste des agents du README. Un développeur qui suivait l'ancien README (dépôt privé, `gh auth login`) n'y trouve plus aucune étape d'identification ; le seul conseil de mise à jour est `/plugin marketplace update robusta-build`.
- AC-PLUGINPUBLISH-3 : Given la description de la skill `rb-compound:commit`, qui se charge dans toute session où le plugin est installé, When on la relit, Then elle dit en une ou deux phrases quand charger la skill (un commit demandé, `/rb-compound:commit`), ne promet aucune action automatique, et une question sans rapport avec un commit, posée dans une session du plugin, ne charge pas la skill (R-BOSSAGENT-85).
- AC-PLUGINPUBLISH-4 : Given un Claude Code sans Compound et un projet neuf sans `CLAUDE.md`, When la session démarre avec `claude --plugin-dir` sur le checkout, Then les agents `rb-compound:` sont disponibles et Claude connaît la routine Compound dès la première session, sans que le développeur touche à un fichier de son projet ou de sa configuration (hérite d'AC-COMPOUNDPLUGIN-1, l'installation depuis GitHub restant à Nicolas).
- AC-PLUGINPUBLISH-5 : Given `rb-compound` seul chargé, sous sonnet, When on enchaîne epic, story, design puis implémentation test-first d'une seule petite fonction sur un seul projet neuf dont le README est en anglais (un dossier temporaire sous `git init`, une fonction de slug de titre testée par `node --test`, aucune dépendance), Then epicman, storyman, designman et tddman produisent chacun leur document ou leur code au format Compound et dans la langue du README du projet, et aucun n'appelle ni ne propose un agent, une skill ou un mot de slang absent du plugin (hérite d'AC-COMPOUNDPLUGIN-2).
- AC-PLUGINPUBLISH-6 : Given les cas limites de publication, When on relit les fichiers publics, Then le README ne dit plus le dépôt privé ; il n'annonce ni numéro de licence (B9) ni vérification Windows ou Linux non faite ; aucun fichier public ne contient de chemin ou de nom personnel (`/Users/`, `<claude-config>`, `nicolas`), `rtk` ni Rooftop, le chemin personnel de la fixture de test `poste-dev` étant nettoyé ; l'avis des composants tiers livrés (`masala-parser`) reste tel quel, et la vérification de nom personnel exclut par chemin le LICENSE de `masala-parser`, dont la ligne de copyright n'est pas une violation ; une entrée de marketplace dont le dépôt n'existe pas encore échoue à l'installation sans gêner `rb-compound`.

Edge cases to test:

- A config with only `rb-business-rules@robusta-build` installed lists no `rb-compound`, no agent, no hook (pass 2).
- `rb-compound` installed then removed: `rb-business-rules` stays enabled and unchanged (pass 2).
- An entry whose repository does not exist: install fails without a prompt, `rb-compound` stays enabled (pass 5).
- The copyright line of the `masala-parser` LICENSE is no violation; the `poste-dev` fixture carries no personal path (pass 4).
- A reader of the old README finds no identification step and one update command (pass 6).
- A company looking for a price finds only the robusta.build link and the license sentence (pass 6).
- Nicolas's machine, local marketplace `robusta-build` and two `rb-business-rules` installs: the README gives no step for it (pass 6); the hand-off does.
- A request unrelated to a commit, in a session of the plugin, loads no `commit` skill (pass 8).

## Dependencies

- Depends on: agents-english SUBMITTED (B7); rules-plugin-publish SUBMITTED, whose hand-off (`robusta-build/rb-business-rules` public) conditions the GitHub install of the entry, not its writing; OQ-COMPOUNDPLUGIN-18 of the epic, without Resolution: this design follows its Proposition, the repository being public already.
- Blocks: license-key (B9).
