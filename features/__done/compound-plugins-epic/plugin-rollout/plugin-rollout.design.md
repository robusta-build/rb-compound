---
lastUpdate: '2026-11-18'
feature: plugin-rollout
infix: PLUGINROLLOUT
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '4ba3c6a'
sources: '[story](plugin-rollout.story.md), [brainstorm](plugin-rollout.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md) (D162, D164, D170, D190, D191, D194 to D202)'
---
# Design: Compound runs from the plugins, `<claude-config>` loses its copies

Status note: in rb-compound, commit d3c35da in <claude-config>

## Goal

Four commit groups, in this order: the plugin leftovers in `rb-compound`; in `<claude-config>`, the action-audit hook reading plugin agent names, the glossary corrections and the B1–B5 sweeps printing SKIP on an absent copy; `storyman submit` on the `<claude-config>` agents; then one revertable removal commit that deletes the Compound copies and slims `CLAUDE.md`. The removal is rehearsed on a throwaway clone, every sweep green there, before the real commit. Why: [story](plugin-rollout.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

      Claude Code: Nicolas                     Claude Code hook events
      │ CLI              │ CLI                          │ CLI
      ↓                  ↓                              ↓
  Compound agents    app `rb-compound`            app `action-audit`
  of `<claude-config>`     [modified]                   [modified]
  [modified:            ↑            ↑
   removed]             │ CLI        │ CLI, reads files
               command `/docs`   pluginrollout-sweep.test.sh [new]
               of `<claude-config>`    B1–B5 sweeps [modified]
               [modified]
```

The sweeps also read the git history of `<claude-config>` and the files of app `rb-business-rules`, unchanged by this story. Nothing depends on `action-audit` but Claude Code's hooks.

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code. Files the story changes, nothing else:

```
rb-compound/
  commands/start.md                                     modified, step 2 and header
  README.md                                             modified, compound-routine bullet and /start paragraph
  skills/compound-routine/references/ubiquitous-language.md   modified, two lines
  rb-compound.archi.md                                  archiman at submit, if it finds it stale
```

`/rb-compound:start`, no argument:

- Reads `README.md`, `ubiquitous-language.md`, `root.archi.md` at the project root, one Read call each, as today.
- Context holding the line `rb-compound:compound-routine is loaded below` (the `HEADER` of `hooks/session-start.mjs`, verbatim): no Skill call. Otherwise: one Skill call loading `rb-compound:compound-routine`.
- Then `nxt`. Printed output unchanged: purpose in at most 3 lines, `<file>: absent` per missing file, the `nxt` output.

### CLI API of app `action-audit` — modified

Client code: Claude Code's hooks, registered in `settings.json` (unchanged).

```
action-audit hook          stdin: one hook event; exit 0, silent; appends to <claude dir>/action-audit/<YYYY-MM>.jsonl
```

Event fields now read as a workflow agent, the line written with the bare name:

```
PostToolUse Agent   tool_input.subagent_type  "rb-compound:storyman"  → {"kind":"call","agent":"storyman",…}
any event           agent_type, and agentType of the agent meta files of the chain
                                              "rb-compound:bulkman"   → launcher "bulkman"; "rb-compound:boss" → launcher "boss", run = its agentId
PostToolUse Bash    tool_input.command  node "<root>/skills/bulkman-method/scripts/bulker.mjs" resolve features/e
                                              → {"kind":"bulker","agent":"resolve","target":"e",…}
```

Guarantees:

- `v: 2`, field set, `summary` and package `journal` unchanged; `WORKFLOW_AGENTS` stays the thirteen bare names and no line ever carries a prefixed one.
- A bare `storyman`, `bulker …` and every line logged today give the same line as before.
- `rb-compound:` only: `other:storyman` gives no line, nor `node <path>/other.mjs …`.

### library API of package `hook` in app `action-audit` — modified

Client code: `src/cli.ts`. Signatures unchanged, contract widened:

```ts
type HookEvent, HookEnv, JournalLine; // unchanged

interface Hook {
  parseEvent(stdin: string): HookEvent | null;
  /** an agent type `rb-compound:<workflow agent>` reads as `<workflow agent>`; `node …/bulker.mjs` reads as `bulker` */
  handle(event: HookEvent, env: HookEnv): JournalLine[];
}
```

### CLI API of the Compound agents of `<claude-config>` — modified

Client code: Nicolas's Claude Code. At the removal commit:

```
<claude-config>/
  agents/{archiman,boss,bsman,bulkman,codeman,designman,docman,doneman,
          epicman,fixman,storyman,tddman,wkman}.md        removed → rb-compound/agents/<same>.md
  skills/{boundaries,checker,code-comments,deslop,
          open-question,relevant-oq,schematic,
          brainstorm,commit}/                             removed → rb-compound/skills/<same>/
  skills/bulk/                                            removed → rb-compound/skills/designman-method/references/bulk.md
  skills/business-rule/                                   removed → rb-business-rules/skills/business-rule/
  templates/{epic,story,design}.template.md               removed → rb-compound/skills/<x>man-method/assets/<same>
  commands/start.md                                       removed → rb-compound/commands/start.md
  commands/record-rule.md                                 removed → rb-business-rules/commands/record-rule.md
  code/bulker/                                            removed → rb-compound/bulker/, skills/bulkman-method/scripts/bulker.mjs
  .gitignore                                              loses `!templates/`
  CLAUDE.md                                               slimmed (R-PLUGINROLLOUT-122)
  ubiquitous-language.md                                  reduced (R-PLUGINROLLOUT-123)
  business-rules.md                                       points to `rb-business-rules:business-rule`, `/rb-business-rules:record-rule`
  code/rooftop/rooftop-parser/rooftop-parser.archi.md     « Used by » without the removed agents, skill and templates, if still stale
```

Kept, unchanged by the removal: agents `explore`, `jira-collector`, `jiraman`, `lovman`, `naming`, `scriptman`, `solver`, `toolman`, `viral`; skills `chatify`, `context7-mcp`, `humanize`, `planner`, `reduction-ffmpeg`, `rovo-skill`, `teachman`, `weekly-report`; commands `christen`, `database`, `scout`; `code/` but `bulker`; `hooks/`, `rules/`, `statusline.sh`, `settings.json`, `roadmap.yaml`, `features/`.

Without the plugins installed, `nxt`, `wk`, `lgtm` are ordinary words and no Compound agent answers: accepted by the story.

### CLI API of command `/docs` of `<claude-config>` — modified

- `/docs [<feature>]`: launches `rb-compound:docman` with the feature context, as today with `docman`. Agent unavailable: one line saying the `rb-compound` plugin is not installed, nothing launched.

### CLI API of the acceptance sweep `pluginrollout-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/plugin-rollout/tests/pluginrollout-sweep.test.sh <rb-compound-checkout> <rb-business-rules-checkout> [--live]
```

- Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repo, `jq` or `claude` missing, API or usage limit). `<claude-config>` is the git toplevel of the sweep's folder, so the sweep run from a clone checks the clone. Last line `FAIL: <n> failure(s)` or `OK: plugin-rollout`.
- `PLUGINROLLOUT_PASSES` ("3 5") runs only the passes listed; `PLUGINROLLOUT_KEEP=1` keeps the temp dir. Without `--live`, passes 9 and 10 print `SKIP live: --live not given`.
- The removal commit is the commit of `<claude-config>` that deletes `agents/storyman.md` (`git log --diff-filter=D`). The story base is the commit adding the story in `<claude-config>` (423f618), `c37d0c4` in `rb-compound`. The closing commit is the one writing the story's `SUBMITTED` status.
- Writes nothing in the three repos; temp clones and fixtures live in `mktemp -d`, removed on exit.

Static passes:

1. Start (AC-PLUGINROLLOUT-4): `commands/start.md` holds the `HEADER` string read from `hooks/session-start.mjs`, step 2 conditions the Skill load on its absence and still names `rb-compound:compound-routine` and the Skill tool; against the plugin base, only step 2 and the header comment differ.
2. Plugin (AC-PLUGINROLLOUT-6): `README.md` holds the bullet and paragraph of R-PLUGINROLLOUT-02; the glossary reference's `submit` entry and French line equal the `<claude-config>` ones before the removal; story commits of the plugin touch only the four files of the app block; `agents/` holds the thirteen names, their front matter equal to the base; no `permissionMode`, no word `rtk`, no `rooftop` (case-insensitive), no `registrar`, no `- Route: <value>` line under `agents/`, `skills/`, `commands/`, `README.md`, `bulkman-method/scripts/` excluded.
3. Parity (AC-PLUGINROLLOUT-1): for each pair below, the sorted set of header keys (`**<Key>:**`, `**<Key> :**`), status tokens (DRAFT, APPROVED, IMPLEMENTED, ACTIVE, SUBMITTED, DONE, WIP, TODO) and entry field labels (`- Proposition:`, `- Rationale:`, `- Rloq:`, `- Resolution:`) is equal on both sides. `<claude-config>` side read with `git show <ref>:<path>`, `<ref>` the removal commit's parent, else `HEAD`; plugin side from the checkout.
   - `templates/{epic,story,design}.template.md` ↔ `skills/{epicman,storyman,designman}-method/assets/<same>`
   - `skills/{open-question,relevant-oq,brainstorm}/SKILL.md` ↔ `skills/<same>/SKILL.md`
   - `skills/bulk/SKILL.md` ↔ `skills/designman-method/references/bulk.md`
   - `agents/{epicman,storyman,bsman}.md` ↔ `skills/<agent>-method/SKILL.md`
   - `agents/designman.md` ↔ `skills/designman-method/SKILL.md` + `skills/compound-routine/references/progress.md`
4. Removal (AC-PLUGINROLLOUT-2): before the removal commit, `SKIP pass 4: no removal commit yet`. After: none of the removed paths of the block is in the tree; each has its equivalent in the checkouts; in kept files outside `features/`, no removed path, no `[Ll]aunch…` or `subagent_type` with a bare removed agent, no bare `/start` or `/record-rule`, test data excluded (`code/rooftop/**/tests/`, `code/rooftop/rooftop-parser/contract/fixtures/`, `code/action-audit/**/*.spec.ts`); `commands/docs.md` names `rb-compound:docman`, `business-rules.md` names `rb-business-rules:business-rule`.
5. `CLAUDE.md` (AC-PLUGINROLLOUT-3): no story commit before the removal commit touches it. After the removal: absent and present strings of R-PLUGINROLLOUT-122; no line holds `IMPLEMENTED` or the word `pmf`, and no line naming `bulkman resolve` names `epicman update`.
6. History (AC-PLUGINROLLOUT-5): the removal is one commit, after the closing commit, and no `(plugin-rollout)` commit of `<claude-config>` follows it; between the story base and the removal's parent, no commit touches the removed paths or `CLAUDE.md`; `git revert --no-commit` of the removal in a temp clone gives the parent's tree for those paths and `CLAUDE.md`; no story commit lists `skills/humanize/SKILL.md`. Before the removal: the untouched check only, the rest `SKIP`.
7. Kept (AC-PLUGINROLLOUT-6): the kept files of the block are in the tree; once reduced, `ubiquitous-language.md` holds its pointer to the glossary of `rb-compound:compound-routine` and exactly the ten entries of R-PLUGINROLLOUT-123, `action`, `interruption` and `launcher` among them.
8. B1–B5 sweeps (AC-PLUGINROLLOUT-5): `br-sweep`, `inventory-sweep`, `skeleton-sweep`, `roleplan-sweep`, `bootstrap-sweep`, `rolebuild-sweep`, `rolewrap-sweep`, `rulesplugin-sweep`, `sessionhook-sweep`, `bossagent-sweep`, without `--live`, each with its checkout argument: each exits 0.

Live passes, `--live` only, optional, never part of the acceptance (quota):

9. Start with the hook (AC-PLUGINROLLOUT-4): one `claude -p` with hooks on, `/rb-compound:start` in a temp project; no `Skill` tool_use naming `compound-routine` (`no_routine_load` of `sessionhook-sweep.test.sh`). The hooks-off case is the start-with run of `bootstrap-sweep.test.sh`.
10. Side by side (AC-PLUGINROLLOUT-1): calls `roleplan-runs.test.sh <checkout> P1 P2 P4` and `rolebuild-runs.test.sh <checkout> D1`, eight sessions, and requires both to exit 0; after the removal, `SKIP side by side: <claude-config> agents removed`.

### CLI API of the B1–B5 sweeps — modified

Client code: Nicolas, boss, pass 8 above. Invocation, exit codes and every other pass unchanged.

- A pass reading a `<claude-config>` copy that is absent from the working tree prints `SKIP pass <n>: <path> absent from <claude-config>` and counts no failure; present, it runs as today (D197). Passes reading `git show <base>:<path>` or the plugin checkout are not touched.
- Passes concerned, found by reading the scripts; the rehearsal confirms the list:
  - `bootstrap-sweep` pass 7 (glossary diff): SKIP once `<claude-config>/ubiquitous-language.md` holds no `- submit — ` entry (D199, OQ-PLUGINROLLOUT-9 of the brainstorm); pass 8 (`agents/designman.md`).
  - `bossagent-sweep` pass 4 (`skills/commit/SKILL.md`), pass 9 (`cmp` against `<claude-config>`), pass 11 (untouched `agents/boss.md`, `skills/commit`).
  - `rolebuild-sweep` pass 6 and `roleplan-sweep` pass 11 (untouched paths, `agents/storyman.md` naming humanize).
  - `rolewrap-sweep` passes 3 and 5 (`agents/<a>.md`).
  - `rulesplugin-sweep` passes 4 and 5 (`skills/business-rule/SKILL.md`, `commands/record-rule.md`).
  - `skeleton-sweep` pass 5 (copies of the shared skills).
  - Not concerned: `br-sweep` (greps, an absent pathspec gives no hit), `inventory-sweep` (reads its pinned commit), `sessionhook-sweep`.

## Technical Constraints

- Repos `<claude-config>`, `rb-compound`, `rb-business-rules`, all on `epic/compound-plugins-epic`. `rb-business-rules` is read, never written.
- Commit order, nothing interleaved:
  1. `rb-compound`: `feat(plugin-rollout)`, R-PLUGINROLLOUT-01 to 04. The `<claude-config>` glossary lines of R-PLUGINROLLOUT-41 are written first, uncommitted, then copied into the plugin.
  2. `<claude-config>`: `feat(plugin-rollout)` for action-audit, `test(plugin-rollout)` for the sweeps, the glossary lines in either; one commit or several. No file of the removal block changes here.
  3. `storyman submit plugin-rollout` on the `<claude-config>` agents, its closing commit (and a `docs(plugin-rollout)` commit in `rb-compound` if archiman changes its archi file).
  4. `<claude-config>`: the removal commit, last of the story.
- The implementer runs twice: phase 1 covers groups 1 and 2 and rehearsal 1, then submit; phase 2 covers rehearsal 2 and the removal tree. Commits are made by whoever the routine allows (boss in a boss run, else Nicolas's `commit`).
- Rehearsal: `git clone --branch epic/compound-plugins-epic <claude-config> <scratchpad>/rehearsal-claude`, never a worktree, so nothing lands in `<claude-config>/.git`. The clone carries committed state only: it holds neither the uncommitted `skills/humanize/SKILL.md` change nor `node_modules`.
- Staging by explicit path only: `git rm -r <paths>`, `git add <file>`; never `git add -A`, `git add .`, `git commit -a`. `skills/humanize/SKILL.md` is modified and uncommitted today and stays so.
- Sweeps run after the commit they check: `bootstrap-sweep` pass 9 fails on an uncommitted change of `CLAUDE.md`, `commands/start.md`, `ubiquitous-language.md` or `agents/*`, `sessionhook-sweep` pass 8 on one of `CLAUDE.md`, `settings.json`, `hooks/`.
- `bootstrap-sweep` pass 7 diffs the two glossaries and allows only listed lines: the `<claude-config>` `rb-compound` entry must equal the plugin's, byte for byte (R-PLUGINROLLOUT-41), or the pass turns red at submit.
- `bootstrap-sweep` pass 4 forbids, in `commands/start.md`, `~/`, `$HOME`, `/Users/`, `/home/`, `rooftop`, `humanize`, `roadmap.md`, `CLAUDE.md` and the words `wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`. The header string carries none.
- action-audit: TypeScript, Node 20.11+, vitest 2; `npm run typecheck`, `npm test`. `dist/` is untracked and the global `action-audit` is an npm link to the directory: `npm run build` after the specs pass, so the live hook runs the change; no reinstall.
- Shell `node` arguments reach `bulkerRunOf` already split and unquoted by `shell.ts`; a leading `rtk` is already dropped there (unchanged, nothing added). `${CLAUDE_SKILL_DIR}` is substituted before the agent writes the command, so the path is absolute; Windows paths use `\`.
- Sweeps: bash 3.2, `jq`, no associative array, after the model of `sessionhook-sweep.test.sh`. Live flags, as earlier sweeps: temp dir outside any project, `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir <checkout>`, `--model sonnet`, `--permission-mode "${COMPOUND_PERMISSION_MODE:-auto}"`, `--max-budget-usd 1`, no `rtk` form. `claude plugin` commands only under a temp `CLAUDE_CONFIG_DIR`.
- The parity extraction of pass 3 gives equal sets on every pair today (checked 2026-11-18).
- The session that writes the removal commit loaded the `<claude-config>` agents at start and keeps them; it launches no agent after the removal.
- Implementation: tddman. The acceptance is the new sweep and the vitest specs, both written before the edits: pass 1, 2 and the AC-PLUGINROLLOUT-7 specs red first.

## Requirements

### Plugin leftovers

- R-PLUGINROLLOUT-01: `commands/start.md` step 2 loads `rb-compound:compound-routine` with the Skill tool only when the context does not hold the line `rb-compound:compound-routine is loaded below`; steps 1 and 3 and the printed output are unchanged; its header comment adds `Design: plugin-rollout` and `Requirements: R-PLUGINROLLOUT-01` (D162 form).
- R-PLUGINROLLOUT-02: the `rb-compound` README's `compound-routine` bullet says the hook injects the skill into every main session, `claude --agent` included, and that a subagent does not receive it; its `/rb-compound:start` paragraph says the command loads the skill only when the hook did not inject it.
- R-PLUGINROLLOUT-03: the plugin glossary's `submit` entry says push and merge request stay human except in pmf, where boss pushes the current branch (D190); the line « four agent definitions are French » names what is French in place (the role skills of epicman, storyman and designman, the story template). Both lines equal R-PLUGINROLLOUT-41's.
- R-PLUGINROLLOUT-04: the story changes no other plugin file than those of the app block; it adds no `permissionMode`, no `rtk`, no mention of Rooftop, no `Route` value, no `registrar`; it renames, adds and removes no agent and leaves every agent front matter as is.

### Action journal

- R-PLUGINROLLOUT-21: package `hook` maps an agent type to a workflow agent in one place: `<agent>` or `rb-compound:<agent>`, `<agent>` one of the thirteen, gives `<agent>`; any other value gives none. The three readings use it: `subagent_type` of an Agent call, `agent_type` of the event, `agentType` of an agent's meta.
- R-PLUGINROLLOUT-22: journal lines keep bare names in `agent` and `launcher`; package `journal`, `WORKFLOW_AGENTS`, `v: 2` and `summary` are unchanged.
- R-PLUGINROLLOUT-23: a call prompt opening with `rb-compound:<agent>` reads the same verb and target as one opening with `<agent>`.
- R-PLUGINROLLOUT-24: a Bash command whose command word is `node` and whose first non-option argument has the basename `bulker.mjs`, `/` or `\` separated, reads as `bulker` with the arguments that follow: same mode, target, feature, launcher and no-run exclusions. Another `node` script gives no line.
- R-PLUGINROLLOUT-25: `src/hook/hook.spec.ts` covers R-PLUGINROLLOUT-21 to 24, red before the code; the package header of `src/hook/index.ts` adds this design and R-PLUGINROLLOUT-21 to 24; typecheck and tests green, then `npm run build`.

### `<claude-config>` before the removal

- R-PLUGINROLLOUT-41: `<claude-config>/ubiquitous-language.md`: the `submit` entry and the French line take the text of R-PLUGINROLLOUT-03, written there first; the `rb-compound` entry takes the plugin's entry verbatim.
- R-PLUGINROLLOUT-42: from the story base to the removal's parent, no commit touches the paths removed by the removal commit, nor `CLAUDE.md`; nothing is ported back into the `<claude-config>` agents.

### B1–B5 sweeps

- R-PLUGINROLLOUT-61: each pass listed in §Boundaries prints `SKIP pass <n>: <path> absent from <claude-config>` and counts no failure when the `<claude-config>` copy it reads is absent from the working tree, and runs unchanged when present.
- R-PLUGINROLLOUT-62: `bootstrap-sweep` pass 7 prints SKIP when `<claude-config>/ubiquitous-language.md` holds no `- submit — ` entry.
- R-PLUGINROLLOUT-63: no other change to the B1–B5 sweeps; a pass the rehearsal finds red gets the same guard only if it reads an absent `<claude-config>` copy, otherwise the implementer stops and reports it. Each changed sweep's header adds this design and R-PLUGINROLLOUT-61 to 63.

### Acceptance sweep

- R-PLUGINROLLOUT-81: `features/compound-plugins-epic/plugin-rollout/tests/pluginrollout-sweep.test.sh` implements the CLI and the ten passes of §Boundaries; its header cites this design and R-PLUGINROLLOUT-81 to 83.
- R-PLUGINROLLOUT-82: before the removal commit exists, the removal checks print SKIP and the sweep exits 0 on a green tree; pass 3 reads `<claude-config>` at `HEAD`, then at the removal's parent.
- R-PLUGINROLLOUT-83: `--live` starts one `claude -p` process for pass 9 and the eight sessions of the run scripts for pass 10, none for pass 10 after the removal; no live run is required for the acceptance.

### Rehearsal

- R-PLUGINROLLOUT-101: rehearsal 1, after group 2 is committed and before submit: in a fresh clone, the removal of R-PLUGINROLLOUT-121 to 126 is applied and committed inside the clone, then every static sweep and the new one run there against the real checkouts and exit 0. A fix lands in a commit of group 2 before submit.
- R-PLUGINROLLOUT-102: rehearsal 2, after the closing commit: same steps on a fresh clone of `HEAD`. Green, the real removal commit is made in `<claude-config>` and its tree equals the rehearsed one (`git diff --quiet <rehearsal> HEAD` after a fetch from the clone); the sweeps then run again on the real `HEAD`. A sweep fix found here lands in its own commit before the removal, never after.
- R-PLUGINROLLOUT-103: the rehearsal writes nothing in `<claude-config>` but the fetched objects; its clone is deleted afterwards.

### Submit

- R-PLUGINROLLOUT-111: `storyman submit plugin-rollout` runs after groups 1 and 2, on the `<claude-config>` agents. docman finds R-PLUGINROLLOUT-02, 03 and 41 already done and writes the `<claude-config>` README, the action-audit README `call` and `bulker` entries, `business-rules.md` line 5 and the rooftop-parser « Used by » line as the state after the removal; its closing commit precedes the removal commit.

### Removal commit

- R-PLUGINROLLOUT-121: one commit of `<claude-config>` deletes, with `git rm -r`, exactly the paths of the Compound agents block, and drops `!templates/` from `.gitignore`.
- R-PLUGINROLLOUT-122: `CLAUDE.md` loses the `RB Compound` comment and section, the Terms entries `lgtm`, `nxt`, `oq`, `rloq`, `atw`, `wk`, `pmf`, the Glossary lines OQ, BS, INFIX, AC, `R-<INFIX>-n`, `B-<INFIX>-n`, the body of §nxt behavior, §Epic Routine, §Story Routine, §PMF with its two comments, the boss exception and every mention of boss in §Git Commits. It keeps everything else; `sht behaviour` and `psh behavior` move under §Slang Reference, `French adaptation` and `AI Slop` under §Redaction style, text unchanged. `@RTK.md` is already absent (6f67cc9) and stays so.
- R-PLUGINROLLOUT-123: `ubiquitous-language.md` keeps a header naming the `<claude-config>` apps, one line pointing to the glossary of `rb-compound:compound-routine` (`references/ubiquitous-language.md`), and only the ten entries the plugin's copy cut, under their sections, text unchanged: `action`, `interruption` (Acting on files and code), `registry`, `roadmap` (Documents), `BR-<INFIX>-n` (Identifiers), `blueprint`, `epic state`, `neutral module` (States and locations), `launcher` (Actors), `lanceur` (Writing in French). Every other entry leaves, `roadmap.yaml`, `done is a location`, `plugin` and `rb-compound` included: the shared terms live in `compound-routine` alone (D164). `/record-rule` in the kept entries becomes `/rb-business-rules:record-rule`.
- R-PLUGINROLLOUT-124: `commands/docs.md` follows the `/docs` block; `business-rules.md` points to `rb-business-rules:business-rule` and `/rb-business-rules:record-rule`; the rooftop-parser « Used by » line drops the removed agents, skill and templates, when submit left them.
- R-PLUGINROLLOUT-125: after the commit, no kept file outside `features/` and the test data of pass 4 names a removed path, launches a removed agent by its bare name, or names `/start` or `/record-rule` bare.
- R-PLUGINROLLOUT-126: no commit of the story stages `skills/humanize/SKILL.md`; its uncommitted change is still there after the removal.
- R-PLUGINROLLOUT-127: `git revert` of the removal commit restores its paths and `CLAUDE.md` byte for byte as at its parent.

### Hand-offs

- R-PLUGINROLLOUT-141: no agent installs a plugin into a real config, pushes, creates a GitHub repository, changes a visibility, runs `npm uninstall -g`, deletes `RTK.md` or the `rtk` binary, merges, or proposes or runs `storyman done` or `epicman done` before the merge. The last report lists the story's hand-offs, the install of both plugins first.

## Acceptance Criteria

- AC-PLUGINROLLOUT-1 : Given les gabarits, la grammaire des entrées Open Questions et les skills de méthode du plugin à son dernier commit de la story, et les copies de `<claude-config>` au commit d'avant le retrait, When on compare leurs lignes d'en-tête, leurs valeurs de statut et leurs champs d'entrée, Then ils concordent ; les runs côte à côte de B4 (epic, story, brainstorm, design) se rejouent à la demande, avant le retrait seulement.
- AC-PLUGINROLLOUT-2 : Given le commit de retrait, When on liste `agents/`, `skills/`, `templates/`, `commands/` et `code/` de `<claude-config>`, Then il ne reste ni les treize agents Compound, ni les sept skills partagées, ni `brainstorm`, `bulk`, `commit`, ni les trois gabarits, ni `commands/start.md`, ni `business-rule` et `commands/record-rule.md`, ni `code/bulker`, et chacun a son équivalent dans `rb-compound` ou `rb-business-rules` (pour `bulk` : `designman-method/references/bulk.md`) ; hors `features/`, aucun fichier gardé ne nomme un chemin retiré ni ne lance un agent retiré par son nom nu : `/docs` lance `rb-compound:docman`, `business-rules.md` renvoie à `rb-business-rules:business-rule`.
- AC-PLUGINROLLOUT-3 : Given `<claude-config>/CLAUDE.md` au commit de retrait, When on le lit à côté de `compound-routine`, Then il a perdu ce que la skill porte (l'intro RB Compound, les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`, §nxt behavior, §Epic Routine, §Story Routine, §PMF, l'exception boss des commits, les sigles OQ, BS, INFIX, AC, `R-`, `B-`) et l'import `@RTK.md`, et il garde le reste : `wdyt`, `lfg`, `sht`, `tldr`, `bg`, toute la section `psh`, Vocabulary, UT, IT, PM, BR, UL, le style, l'environnement, la mémoire, Long Task Summary, French adaptation, AI Slop et la règle générale des commits ; aucune ligne restante ne fait écrire IMPLEMENTED ailleurs qu'au `storyman submit`, ne suit `bulkman resolve` d'autre chose que `storyman update <epic> [Bn]`, ni ne fait fusionner ou changer de branche pmf (D190) ; `CLAUDE.md` ne change pas avant ce commit.
- AC-PLUGINROLLOUT-4 : Given une session où le hook a injecté `compound-routine`, When Nicolas tape `/rb-compound:start`, Then la commande lit le README, le glossaire et `root.archi.md` du projet puis lance `nxt` sans charger la skill une seconde fois ; sans injection (pas de Node, hooks coupés), elle la charge une fois par l'outil Skill.
- AC-PLUGINROLLOUT-5 : Given la story livrée, When on relit l'historique des deux dépôts, Then le retrait est un seul commit, le dernier de `<claude-config>`, posé après les commits du plugin et le commit de clôture du submit ; son `git revert` rend agents, skills, gabarits, `/start`, `/record-rule` et la routine de `CLAUDE.md` tels qu'avant la story ; aucun agent de `<claude-config>` n'a été modifié avant ; à ce commit, les sweeps de B1 à B5 restent verts, chaque passe qui lit une copie retirée de `<claude-config>`, ou son glossaire réduit, affichant SKIP.
- AC-PLUGINROLLOUT-6 : Given les cas limites, When on les rejoue, Then ce qui est hors Compound reste dans `<claude-config>` (naming, explore, toolman, scriptman, rovo-skill, weekly-report, action-audit et ses hooks, `statusline.sh`, `settings.json`, `business-rules.md`, `features/`) ; `skills/humanize` reste et sa modification non commitée n'est jamais indexée ; le glossaire de `<claude-config>` garde les termes de ses apps, dont `action`, `interruption` et `launcher`, et renvoie au glossaire de `compound-routine` ; le plugin ne gagne ni `permissionMode`, ni `rtk`, ni mention de Rooftop, ni valeur de `Route`, aucun agent n'est renommé et rien n'est reporté dans les agents de `<claude-config>` ; aucune sortie ne propose `storyman done` avant le merge.
- AC-PLUGINROLLOUT-7 : Given le plugin installé, When `rb-compound:storyman` est lancé ou que bulkman exécute le `bulker.mjs` du plugin, Then le journal action-audit écrit la même ligne que pour le `storyman` et le `bulker` de `<claude-config>`, au format `v: 2`.

Edge cases to test:

- `claude --agent rb-compound:boss` launches `rb-compound:storyman`: the `call` line names `storyman`, launcher `boss`, run the boss agentId.
- The plugin's bulkman runs `node "<root>/skills/bulkman-method/scripts/bulker.mjs" resolve features/e`: one `bulker` line, mode `resolve`, target `e`, launcher `bulkman`; the same from a Windows path with `\`.
- `other:storyman`, or `node tools/other.mjs features/e`: no line. A bare `storyman` on a machine without the plugin: the line of today.
- `/rb-compound:start` in a session with hooks off: one Skill load, then `nxt`.
- A B1–B5 pass reading a removed copy, run after the removal: SKIP, the sweep exits 0.
- The removal reverted: the removed paths and the routine of `CLAUDE.md` back byte for byte, `skills/humanize/SKILL.md` still uncommitted.

## Dependencies

- Depends on: B5 done (rules-plugin-publish, session-hook, boss-agent SUBMITTED 2026-11-18), lifted.
- Blocks: B7 agents-english.
