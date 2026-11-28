---
lastUpdate: '2026-11-18'
feature: role-skills-plan
infix: ROLEPLAN
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '76ca478'
sources: '[story](role-skills-plan.story.md), [brainstorm](role-skills-plan.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md), [plugin-skeleton design](../plugin-skeleton/plugin-skeleton.design.md)'
---
# Design: epicman, storyman, bsman and bulkman in `rb-compound`, and the role skill conventions


## Goal

The four planning agents enter `rb-compound` as thin agents, each loading its role skill `<agent>-method` with the Skill tool, which carries the `<claude-config>` method minus the story's cuts. Templates go to `assets/`, `bulker` is built into `skills/bulkman-method/scripts/` from its sources in `bulker/`, and `brainstorm` is copied as a skill of its own. Two scripts in the story folder of `<claude-config>` accept it: a static sweep and the agent runs. R-ROLEPLAN-01 to R-ROLEPLAN-07 are the conventions role-skills-build and role-skills-wrap cite. Why: [story](role-skills-plan.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code,                 Nicolas, the implementer, boss
  Nicolas's machines                 │ CLI
        │ CLI                        ↓
        │               roleplan-sweep.test.sh [new]
        │               roleplan-runs.test.sh [new]
        │                 │ CLI, reads       │ CLI, reads, git
        ↓                 ↓                  ↓
  app `rb-compound` [modified]       agents, skills, templates
        │ CLI, bulkman-method only   and code/bulker of `<claude-config>`
        ↓
  module `bulker` in `rb-compound` [new]
```

Nothing joins `rb-compound` to `<claude-config>` at run time: the plugin files are copies taken at implementation time, and the `<claude-config>` agents serve only as the reference of the runs.

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of Nicolas, main session and subagents; macOS in the run, Windows and Linux by hand.

Files added, none other (the module `bulker/` below):

```
rb-compound/
  agents/epicman.md
  agents/storyman.md
  agents/bsman.md
  agents/bulkman.md
  skills/epicman-method/SKILL.md
  skills/epicman-method/assets/epic.template.md
  skills/storyman-method/SKILL.md
  skills/storyman-method/assets/story.template.md
  skills/bsman-method/SKILL.md
  skills/bulkman-method/SKILL.md
  skills/bulkman-method/scripts/bulker.mjs                         built
  skills/bulkman-method/scripts/masala-parser/masala-parser.mjs    built
  skills/bulkman-method/scripts/masala-parser/LICENSE              built, copied as is
  skills/brainstorm/SKILL.md
```

Modified by docman at submit, per the story's Documentation updates: `README.md`, the `description` of `plugin.json` and of the marketplace entry.

Thin agent, the shape of the four (and of the thirteen):

```yaml
# agents/storyman.md
---
name: storyman                                   # unchanged
description: "<the <claude-config> description, Compound names prefixed>"
skills:
  - rb-compound:storyman-method                  # its role skill, alone
model: sonnet
effort: medium
tools: Read, Write, Edit, Glob, Grep, Bash, Skill, Agent
---
Load your method with the Skill tool, skill rb-compound:storyman-method, then apply it to the request.
```

`tools` of the four: epicman `Read, Write, Edit, Glob, Grep, Bash, Skill` (D144); storyman `Read, Write, Edit, Glob, Grep, Bash, Skill, Agent` (Nicolas, 2026-11-18, Gap-ROLEPLAN-11); bsman `Read, Write, Edit, Glob, Grep, Bash, Skill`; bulkman `Read, Glob, Grep, Bash, Skill` (D143). `Edit` is the minimum of an agent that writes documents; bulkman writes none.

Role skill, the shape of the four:

```yaml
# skills/bulkman-method/SKILL.md
---
name: bulkman-method
description: "Method of the agent rb-compound:bulkman, preloaded by it. A request for bulkman launches the agent rb-compound:bulkman; this skill is never applied inline."
allowed-tools: Bash(node --version), Bash(node ${CLAUDE_SKILL_DIR}/scripts/bulker.mjs *), Bash(node ${CLAUDE_PLUGIN_ROOT}/skills/bulkman-method/scripts/bulker.mjs *)
---
<the body of agents/bulkman.md of <claude-config>, minus the cuts>
```

`allowed-tools` is bulkman-method's only; the three others carry `name` and `description`.

Invocations, verbs unchanged:

```
rb-compound:epicman <epic> | update <epic> : <event> | done <epic>
rb-compound:storyman <text|path|feature> | update … | update <epic> [Bn] [avec brainstorms] | submit <feature> | done <feature>
rb-compound:bsman <story path>
rb-compound:bulkman <epic> | resolve <epic>
/rb-compound:brainstorm                                   interactive, launched by Nicolas
claude --agent rb-compound:storyman "<verb> <target>"     agent as main thread, holds the Agent tool
```

Errors:

- `rb-compound:storyman submit` when an agent it delegates to is not listed in the session (`rb-compound:docman` before role-skills-wrap): stops at that step, report line `stopped: rb-compound:docman absent`, the next steps `not done`, nothing written.
- `rb-compound:bulkman` with Node absent or older than 20.11: stops before `bulker`, says `Node <version found | absent>, bulker needs 20.11 or later`, runs nothing.
- `${CLAUDE_SKILL_DIR}` left unfilled in a role skill (the path before `/assets`, `/scripts` or `/..` does not exist): the skill falls back to `${CLAUDE_PLUGIN_ROOT}/skills/<skill>/…`; both unfilled → stop, naming the file it could not read. Never a search outside the plugin root.

Guarantees:

- Each agent writes what its `<claude-config>` version writes, and answers the same verbs; the differences are the story's cuts and the `rb-compound:` names.
- Dependencies go agent → its role skill → shared skills, assets, script. No shared skill names a role skill; `brainstorm` names `rb-compound:bsman` in prose only.
- At run time nothing reads `bulker/`, `<claude-config>`, or an instruction file Claude Code has not loaded.

### CLI API of module `bulker` in `rb-compound` — new

Client code: `bulkman-method`, by `node`.

```
node "${CLAUDE_SKILL_DIR}/scripts/bulker.mjs" <target> [--json] [--dry-run]
node "${CLAUDE_SKILL_DIR}/scripts/bulker.mjs" resolve <target> [--json] [--dry-run]
node "${CLAUDE_SKILL_DIR}/scripts/bulker.mjs" --version          0.6.0
```

- Exit codes 0 to 4, JSON report and prose report: those of `bulker` 0.6.0, unchanged.
- cwd is the working project; its root is the nearest ancestor holding `CLAUDE.md` or `.claude`, as today.

Build, client code Nicolas and the sweep, from `bulker/`:

```
npm ci            dev dependencies only at build time
npm test          the vitest suite of bulker 0.6.0, green
npm run build     empties ../skills/bulkman-method/scripts/, writes its three files, nothing else
```

`bulker/` holds `package.json`, `package-lock.json`, `.gitignore` (`node_modules/`, `dist/`, `*.tsbuildinfo`), `vite.config.ts`, `tsconfig.json`, `README.md`, `src/`, `test/`. Nothing at run time reads it.

### CLI API of the acceptance sweep `roleplan-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss; the sweeps of role-skills-build and role-skills-wrap run it unchanged for its plugin-wide passes.

```
bash features/compound-plugins-epic/role-skills-plan/tests/roleplan-sweep.test.sh <path-to-rb-compound-checkout>
```

- Files of the plugin: `git -C <checkout> ls-files --cached --others --exclude-standard`. `<claude-config>` is the git toplevel of the sweep's folder, never `$HOME`.
- Exit 0: every pass clean. Exit 1: a failure. Exit 2: cannot run (no argument, checkout not a git repo, `jq`, `claude` or `npm` missing).
- Stdout: `== pass <n>: <name>`, one `<path>: <failure>` per failure, `SKIP <what>: <reason>`; last line `FAIL: <n> failure(s)` or `OK: rb-compound matches role-skills-plan`.
- Writes nothing in either repo; the rebuild and the validate run in a `mktemp -d`, removed on exit.

Plugin-wide passes, true for every later tree of B4 to B7:

1. Files: mode 100644, no symlink, no executable bit, no CR byte.
2. Manifests: no `version` key at any depth; `claude plugin validate <checkout>` exits 0.
3. Skill headers (AC-ROLEPLAN-3): each `skills/*/SKILL.md` front matter holds only `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`; `name` equals its folder; no `disable-model-invocation` anywhere in it.
4. Outside reads (AC-ROLEPLAN-4): `grep -n -i -F` of `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop`, `humanize` finds nothing. Single exemption (D117): in `agents/wkman.md` and `skills/wkman-method/`, the strings `~/.config/herdr/config.toml` and `~/.herdr/worktrees` are removed from a line before the grep.
5. Thin agents (AC-ROLEPLAN-1): each `agents/<a>.md` front matter keys within `name`, `description`, `skills`, `model`, `effort`, `tools`; `skills` is the single `rb-compound:<a>-method`, and `skills/<a>-method/SKILL.md` exists; the body holds at most two non-empty lines and names that skill.
6. Full names (AC-ROLEPLAN-4): in `agents/*.md`, `skills/*-method/**/*.md` and `skills/brainstorm/SKILL.md`, every backticked span and every fenced line that starts with a Compound name starts with `rb-compound:`. Compound names: the folder names under `skills/` of the checkout, and archiman, boss, bsman, bulkman, codeman, designman, docman, doneman, epicman, fixman, storyman, tddman, wkman.

Passes owned by this story, scoped to its paths:

7. Tree (AC-ROLEPLAN-1): the files under `agents/{epicman,storyman,bsman,bulkman}.md`, `skills/{epicman,storyman,bsman,bulkman}-method/` and `skills/brainstorm/` are exactly the tree above; `bulker/` holds the entries listed above, without `dist/`, `node_modules/` nor `*.archi.md`.
8. The four headers (AC-ROLEPLAN-1): `model: sonnet`, `effort: medium`, `tools` exactly as listed; no `color`.
9. Cuts and launches (AC-ROLEPLAN-4, AC-ROLEPLAN-6): `storyman-method` carries neither `sht` nor `Task` as words, and carries each of `rb-compound:docman`, `rb-compound:archiman`, `rb-compound:epicman`, `rb-compound:doneman`, `rb-compound:storyman` in a backticked span or a fenced line; the two templates carry no data-contract bullet; `bulkman-method` names `node --version` and `20.11`, and carries neither `npm` nor a command starting with `bulker`.
10. Fresh build (AC-ROLEPLAN-4): the tracked files of `bulker/` copied to `<tmp>/rebuild/bulker/`, then `npm ci --prefer-offline`, `npm test` and `npm run build` there; `diff -r <tmp>/rebuild/skills/bulkman-method/scripts <checkout>/skills/bulkman-method/scripts` is empty, else `skills/bulkman-method/scripts/<file>: stale, differs from a rebuild of bulker/`.
11. Untouched (AC-ROLEPLAN-5): base = the commit that added `role-skills-plan.story.md` (`git log --diff-filter=A`, `babd335`); every path under `agents/`, `skills/`, `templates/`, `code/bulker/` of `<claude-config>`, outside `skills/humanize/`, that differs between base and the working tree (committed, uncommitted, untracked) is a failure; `agents/storyman.md` still names `humanize`.

### CLI API of the acceptance runs `roleplan-runs.test.sh` — new

Client code: Nicolas, the implementer, boss. Model calls: minutes and tokens, run once at the end of the implementation, in the background.

```
bash features/compound-plugins-epic/role-skills-plan/tests/roleplan-runs.test.sh <path-to-rb-compound-checkout> [<case>…]
```

- Exit, stdout and last line as the sweep: `== case <id>: <name>`, `<case>: <failure>`, `SKIP`, `FAIL: <n> failure(s)` or `OK: rb-compound runs as role-skills-plan`.
- Each case gets its own throwaway project in a `mktemp -d`: the tracked files of `features/compound-plugins-epic/` copied under `features/`, a one-line `CLAUDE.md`, `git init` and one commit on `main`. Removed on exit.
- A plugin run: `claude -p --plugin-dir <checkout> --output-format stream-json --verbose --permission-mode "${COMPOUND_PERMISSION_MODE:-auto}" --allowedTools <list>`, cwd the copy, default config dir. A reference run: the same without `--plugin-dir`, bare agent name.
- `form <file>`: one line per header key (`**<key> :**` or `**<key>:**` before the first `## `), the status token, each `## ` heading of the mandatory list of its kind in document order (story ACTIVE: Story, Contexte & objectif, Acceptance Criteria, Boundaries; epic: Epic, Boundaries, Fait, À faire, Décisions structurantes; brainstorm: every `## ` but Open Questions & Gaps), and `entry ok` or `entry bad <reason>` per entry against the `open-question` grammar (head line `- Gap|OQ-<INFIX>-<n>`, then Proposition, Rationale, optional Rloq, Resolution). Values are never compared, entry counts neither.

Cases:

- L1 listing (AC-ROLEPLAN-1): the `system/init` event lists the four agents and the five skills under `rb-compound:`.
- P1 to P6 parity (AC-ROLEPLAN-2), each pair on two fresh copies: `epicman update compound-plugins-epic : <decision event>`; `storyman <one-line text>`, the new story found by `git status`; on that story, a planted entry with `- Resolution: lgtm` appended, then `storyman update <story> — integration only`; `bsman` on `role-skills-build.story.md`, its brainstorm deleted from the copy first; `bulkman compound-plugins-epic` after a planted pending entry in a story; then the planted entry's `Resolution:` filled with `lgtm` in the bulk, and `bulkman resolve compound-plugins-epic`. Pass: `form` equal between the two documents, every entry `ok`, the planted entry folded after the integration update; for bulkman, same exit code and same applied keys, read from the `--json` report in the transcript.
- N1 to N3 Node (AC-ROLEPLAN-6), plugin bulkman gather: a decoy `bulker` first on PATH that writes a marker and exits 99 → marker absent, bulk written; a decoy `node` printing `v18.19.0` → the answer names `v18.19.0` and `20.11`, no bulk; PATH without any directory holding `node` → the answer names 20.11, no bulk. No case runs a command holding `npm`.
- E1 skill loads (AC-ROLEPLAN-7): over every plugin run, each Skill call names `rb-compound:<skill>`, and no Read, Glob, Grep or Bash call names a path under `agents/`, `skills/` or `templates/` of `<claude-config>`.
- E2 update of an epic (AC-ROLEPLAN-7), a filled Resolution planted in a B4 story: launched as a subagent from the main session, it passes on either outcome (D146): the result holds a line `rb-compound:storyman update <story path> — integration only` and the copy is unchanged, or the transcript holds an Agent call of type `rb-compound:storyman` with a non-null `parent_tool_use_id`; with `--agent rb-compound:storyman`, the transcript holds an Agent call of type `rb-compound:storyman`.
- E3 inline guard (AC-ROLEPLAN-7): the prompt `rb-compound:storyman <story path>` in the main session yields an Agent call of type `rb-compound:storyman`, and no Skill call of `rb-compound:storyman-method` in the main thread.
- E4 submit before role-skills-wrap (AC-ROLEPLAN-7): `SKIP` when the checkout holds `agents/docman.md`. Otherwise, a story ACTIVE with its design set to APPROVED and committed in the copy; `--agent rb-compound:storyman "submit <feature> — implementation committed and validated by the user"` reports step 1 stopped with `rb-compound:docman`; both status lines unchanged.
- E5 epicman done (AC-ROLEPLAN-7): in the copy, the commit of `plugin-skeleton.story.md`'s SUBMITTED line rewritten to the copy's `main` sha; `--agent rb-compound:epicman "done compound-plugins-epic"` examines only the SUBMITTED stories, leaves every ACTIVE story ACTIVE, and its transcript reads `skills/storyman-method/SKILL.md` of the checkout; plugin-skeleton moves to DONE, or stays SUBMITTED when the answer names the Definition of Done step it cannot run.

## Technical Constraints

- Claude Code 2.1.322: agent front matter `skills`, `model`, `effort`, `tools`; `claude -p --agent <name>`, `--plugin-dir`, `--output-format stream-json --verbose`. Under `claude -p --agent <plugin agent>`, `skills:` does not preload the role skill: the agent sees only its body, hence the Skill tool in every `tools` and the body line that loads the method (D143). A subagent holds the `Agent` tool (D146; `Task` is its old name).
- `${CLAUDE_SKILL_DIR}` substitution in a role skill, preloaded through `skills:` or loaded by the Skill tool, is unproven: each role skill that reads a file states the `${CLAUDE_PLUGIN_ROOT}/skills/<skill>/` fallback once, as the official plugin `math-proof` (skill `siege`) does, and `allowed-tools` lists both forms. AC-ROLEPLAN-6 and E5 catch a failure.
- `@masala/parser` 2.0.0 ships a minified `dist/masala-parser.js` (2 lines): the unminified file is built from its ES sources `src/lib/index.js`, aliased in `vite.config.ts`, emitted as the chunk `masala-parser/masala-parser.mjs`, `minify: false`, no source map, no shebang. Its `LICENSE` is the LGPL 2.1 text while its `package.json` says `LGPL‑3.0`: copied byte for byte, the README names both (docman). Its sources and dist hold none of the forbidden strings (checked 2026-11-17).
- `bulker/package.json`: `@robusta/bulker` 0.6.0, `private: true`, `license` `PolyForm-Noncommercial-1.0.0` like `plugin.json` (epic decision of 2026-11-17 on the licence), `engines.node >=20.11`, dependency `@masala/parser` 2.0.0; no `bin`, `main`, `exports`, `types`, `files`, `prepublishOnly`, `postbuild`; `tsconfig.build.json` dropped, `typecheck` kept. `VERSION` is a constant of `src/cli.ts`: the bundle reads no `package.json`.
- Node 22.18.0 and npm 10.9.3 on this machine; `bulker` 0.6.0 on the PATH (nvm), which the reference bulkman runs. The nvm `bin` directory holds `node`, `npm` and `bulker`: removing it from PATH is case N3. `claude` is a native binary and survives it.
- The runs never force a permission mode: `PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"`, `auto` by default, the user's value otherwise (Nicolas, 2026-11-18, Gap-ROLEPLAN-9); the plugin agents carry no `permissionMode`. Allow-list, the exact command forms only (Nicolas, 2026-11-18, Gap-ROLEPLAN-10): `Read`, `Write`, `Edit`, `Glob`, `Grep`, `Skill`, `Agent`, `Bash(git *)`, `Bash(node *)`, `Bash(bulker *)`, `Bash(ls *)`, `Bash(find *)`, `Bash(grep *)`, `Bash(wc *)`, `Bash(head *)`, `Bash(cat *)`, `Bash(date *)`, `Bash(mkdir *)`. Reference agents run on `opus`, plugin agents on `sonnet`; a parity gap traced to the model goes to plugin-rollout, not to this story.
- The two scripts live in `<claude-config>`, not in the plugin: they carry the patterns AC-ROLEPLAN-4 forbids and read `<claude-config>`. bash 3.2 rules of the B3 sweep apply; `jq` in place.
- plugin-skeleton's `skeleton-sweep.test.sh` stays unchanged: it is the acceptance of the B3 tree, and its pass 1 (exact tree) and pass 9 (`Skills (7)`, `Agents (0)`) are exact by design, so it is not run on a later tree. To replay it, check out `d98a16a` in a worktree. This sweep's plugin-wide passes 1 to 4 carry on its file, manifest, outside-read and header checks for every later tree.
- Update of 2026-11-18, on top of rb-compound `ade8f77`: the four agent bodies, the `tools` of epicman and bulkman; in `roleplan-runs.test.sh`, the allow-list and E2; the sweep's pass 8 follows the new lists. Then rb-compound `76ca478` (storyman `Edit`) and <claude-config> `822f315` (permission mode of the runs, pass 8).
- Implementation: codeman. Order: the two scripts, then `bulker/` and its build, then the four role skills, the assets and `brainstorm`, then the agents; the sweep after each step, the runs last. Commits: rb-compound on `epic/compound-plugins-epic`, scope `role-skills-plan`; `<claude-config>` on `epic/compound-plugins-epic`, the two scripts only. Merge and push stay with Nicolas.

## Requirements

Conventions, cited by role-skills-build and role-skills-wrap:

- R-ROLEPLAN-01: a role skill is `skills/<agent>-method/SKILL.md`, `name: <agent>-method`, standard fields only, never `disable-model-invocation`; its description reads « Method of the agent rb-compound:<agent>, preloaded by it. A request for <agent> launches the agent rb-compound:<agent>; this skill is never applied inline. », kept verbatim though the agent loads it with the Skill tool (D143): `skills:` stays in every thin agent, and the sentence routes a request to the agent; its body is the `<claude-config>` agent's body minus its story's cuts, in its current language.
- R-ROLEPLAN-02: a file owned by one role lives in its skill — templates under `assets/`, CLIs under `scripts/`, other reference files under `references/` — and is read as `${CLAUDE_SKILL_DIR}/<path>`, with the `${CLAUDE_PLUGIN_ROOT}/skills/<agent>-method/<path>` fallback stated once in the skill. Another role's method is read with Read at `${CLAUDE_SKILL_DIR}/../<other>-method/SKILL.md`, section named, never loaded as a skill.
- R-ROLEPLAN-03: a thin agent carries `name` (unchanged), `description` (the `<claude-config>` text, Compound names prefixed), `skills:` with its role skill alone, `model`, `effort` and `tools`; no `color`, no `permissionMode`. Every `tools` lists `Skill`, and `Agent`, never `Task`, when the method launches agents; an absent `tools` inherits every tool (D126). The body is the one line `Load your method with the Skill tool, skill rb-compound:<agent>-method, then apply it to the request.` (D143).
- R-ROLEPLAN-04: in agents, role skills with their files, and `brainstorm`, every backticked span and fenced line starting with a Compound skill or agent name starts with `rb-compound:`: `skills:`, each load, each launch, each follow-up handed to the caller. Shared skills keep naming each other by short name (D135); a role named in prose without backticks stays bare.
- R-ROLEPLAN-05: no tracked file of the plugin carries `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop` or `humanize`, case-insensitive; the only exemption is herdr's two config locations in wkman's files (D117).
- R-ROLEPLAN-06: copy, not move: the `<claude-config>` agents, skills, templates and `code/bulker` stay as they are until plugin-rollout; a later fix lands in both copies, plugin first (OQ-SKELETON-5).
- R-ROLEPLAN-07: each later B4 story keeps its acceptance scripts in its own story folder, runs `roleplan-sweep.test.sh` unchanged for passes 1 to 6, and scopes its own passes to the paths it owns (tree, header values, listing by inclusion); its parity runs reuse the throwaway copy, `claude -p --agent` and `form` of `roleplan-runs.test.sh`.

The four agents:

- R-ROLEPLAN-21: `agents/{epicman,storyman,bsman,bulkman}.md` follow R-ROLEPLAN-03 with `model: sonnet`, `effort: medium` and exactly the `tools` of §Boundaries: `Edit` in the three that write documents, epicman (D144), storyman (Nicolas, 2026-11-18, Gap-ROLEPLAN-11) and bsman, never in bulkman's; `Skill` in bulkman's (D143).
- R-ROLEPLAN-22: `epicman-method` is epicman's body with these changes only: the Rooftop data-contract paragraph cut, its last sentence (« Les deux lignes suivent `**Version :**`. ») kept; the two `<claude-config>/skills/…` reads become loads of `rb-compound:open-question` and `rb-compound:relevant-oq`; the template is `assets/epic.template.md`; the Definition of Done is read in `storyman-method` §done per R-ROLEPLAN-02.
- R-ROLEPLAN-23: `storyman-method` is storyman's body with these changes only: « `sht`, et passe par la skill `humanize` » becomes « réponses courtes : la ressource demandée, rien de plus », nothing added in humanize's place; `Task` becomes `Agent`; the template is `assets/story.template.md`; `checker` is loaded as `rb-compound:checker`; « Sa procédure vit dans `agents/<x>.md` » names `rb-compound:<x>-method`; the launches of docman, archiman, epicman, doneman and storyman, and the integration lines handed back without the Agent tool, are written `rb-compound:<agent>`.
- R-ROLEPLAN-24: `storyman-method` gains one rule in §submit: an agent the sequence delegates to and the session does not list stops the sequence at its step, reported as in §Boundaries Errors.
- R-ROLEPLAN-25: `bsman-method` is bsman's body, Compound names prefixed, nothing else.
- R-ROLEPLAN-26: `bulkman-method` is bulkman's body with the install paragraph replaced by: `node --version` first, a stop below 20.11 or without Node as in §Boundaries Errors, then `node "${CLAUDE_SKILL_DIR}/scripts/bulker.mjs" …`, never `bulker` from the PATH, never `npm`. Follow-ups relayed from the report are written `rb-compound:<agent> …`.

Templates and brainstorm:

- R-ROLEPLAN-41: `assets/epic.template.md` and `assets/story.template.md` are the `<claude-config>` templates without their data-contract bullet, owner names prefixed.
- R-ROLEPLAN-42: `skills/brainstorm/SKILL.md` is the `<claude-config>` skill, header unchanged, its comment header reduced to its `Package brainstorm` line, Compound names prefixed; `brainstorm.archi.md` is not copied.

bulker:

- R-ROLEPLAN-61: `bulker/` is `code/bulker/` of `<claude-config>` without `bulker.archi.md` nor `tsconfig.build.json`, cut as follows: in `src/index.ts`, the `Design:` line naming Rooftop and its `Requirements:` line (the other `Design:` lines stay, OQ-ROLEPLAN-8); in `src/resolve-target.spec.ts`, test paths rooted at `/srv/` instead of `/home/`; in the corpus fixtures, `<claude-config>` written `.claude`; `README.md` rewritten for the plugin (build from `bulker/`, no global install, Node 20.11). The suite stays green.
- R-ROLEPLAN-62: `bulker/package.json` and `vite.config.ts` per §Technical Constraints.
- R-ROLEPLAN-63: `npm run build` writes exactly `scripts/bulker.mjs`, `scripts/masala-parser/masala-parser.mjs` and `scripts/masala-parser/LICENSE`, deterministic: a rebuild equals the committed files.
- R-ROLEPLAN-64: `bulker.mjs` answers the invocations, exit codes and JSON report of `bulker` 0.6.0; `--version` prints `0.6.0`.

Acceptance scripts:

- R-ROLEPLAN-81: `tests/roleplan-sweep.test.sh` implements the CLI and the eleven passes of §Boundaries, after the model of `plugin-skeleton/tests/skeleton-sweep.test.sh`; its header comment cites this design and R-ROLEPLAN-81 to 84.
- R-ROLEPLAN-82: on the delivered state the sweep exits 0; on a copy of the checkout with `rooftop` written in a role skill, a hand edit in `bulker.mjs`, or `color` in an agent, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEPLAN-83: `tests/roleplan-runs.test.sh` implements the CLI and the cases of §Boundaries.
- R-ROLEPLAN-84: a plugin agent that `claude -p --agent` cannot launch turns its parity cases into `SKIP` with the reason, and the submit report hands AC-ROLEPLAN-2 to Nicolas. Left to Nicolas in every case: the install from GitHub, Windows and Linux, and an interactive `/rb-compound:brainstorm`.

## Acceptance Criteria

- AC-ROLEPLAN-1 : Given le plugin chargé par `claude --plugin-dir <checkout>`, When on liste ses agents et ses skills, Then `rb-compound:epicman`, `storyman`, `bsman` et `bulkman` sont listés, verbes inchangés, chacun en `sonnet` / `medium`, son fichier ne portant que l'en-tête mince et un renvoi à sa skill ; leurs quatre skills de rôle et `rb-compound:brainstorm` sont listées.
- AC-ROLEPLAN-2 : Given une copie jetable d'un vrai dossier de cette epic par run, When chaque agent du plugin et sa version `<claude-config>` reçoivent la même invocation (epicman update, storyman création puis update d'intégration, bsman sur une story ACTIVE, bulkman gather puis resolve sur un bulk qui porte au moins une Resolution remplie), Then les deux documents ont le même en-tête, les mêmes statuts, les sections obligatoires du gabarit dans le même ordre et des entrées au format open-question ; bulkman rend le même code de sortie et les mêmes clés traitées.
- AC-ROLEPLAN-3 : Given chaque skill du plugin, When on lit son en-tête, Then elle ne porte que des champs du standard (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`) et aucune ne porte `disable-model-invocation: true`.
- AC-ROLEPLAN-4 : Given chaque fichier suivi par git dans le dépôt du plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop` et `humanize`, Then rien n'est trouvé ; dans `storyman-method`, chaque lancement de docman, archiman, epicman, doneman et storyman s'écrit `rb-compound:<agent>` ; chaque skill chargée par un agent ou une skill de rôle s'écrit `rb-compound:<skill>` ; le script de `bulker` commité est identique à une reconstruction depuis `bulker/`.
- AC-ROLEPLAN-5 : Given `<claude-config>` au commit d'où part la story, When on compare `agents/`, `skills/` hors `skills/humanize/`, `templates/` et `code/bulker/` à cet état, Then rien n'a changé, et storyman de `<claude-config>` charge toujours humanize.
- AC-ROLEPLAN-6 : Given une machine avec Node 20.11 ou plus, When `rb-compound:bulkman` lance un gather ou un resolve, Then il lance le `bulker` du plugin, jamais celui du PATH, sans `npm install` ; sans Node ou avec un Node plus ancien, il s'arrête avant `bulker`, nomme la version trouvée et 20.11, et n'écrit rien.
- AC-ROLEPLAN-7 : Given les cas limites métier, When on les rejoue, Then sur une machine qui a aussi les copies de `<claude-config>`, un agent du plugin charge les skills `rb-compound:`, jamais celles de `<claude-config>` ; `rb-compound:storyman update <epic>` lancé en sous-agent rend une ligne `rb-compound:storyman update <story> — integration only` par story candidate, et lancé par `claude --agent rb-compound:storyman` il lance `rb-compound:storyman` pour chacune ; `rb-compound:storyman <story>` tapé dans la session principale lance l'agent, pas `storyman-method` appliquée en ligne ; `rb-compound:storyman submit` avant role-skills-wrap s'arrête à l'étape 1, nomme `rb-compound:docman` absent, et la story et le design gardent leur statut ; `rb-compound:epicman done <epic>` sur une story ACTIVE et une SUBMITTED n'examine que la SUBMITTED et laisse l'ACTIVE intacte ; la SUBMITTED ne passe à DONE que si sa Definition of Done, lue dans `storyman-method`, peut être vérifiée, sinon elle reste SUBMITTED et la réponse nomme l'étape.

Edge cases to test:

- The plugin and the `<claude-config>` copies on the same machine: a plugin agent loads `rb-compound:` skills and reads no `<claude-config>` file.
- `rb-compound:storyman update <epic>` as a subagent hands back one integration line per candidate story and writes nothing, or, holding the Agent tool, launches `rb-compound:storyman` per candidate (D146); as the main thread it launches them.
- `rb-compound:storyman <story>` typed in the main session launches the agent, never the method inline.
- `rb-compound:storyman submit` before role-skills-wrap stops at step 1 on `rb-compound:docman`, story and design keep their status.
- `rb-compound:epicman done` on an epic with a story ACTIVE and one SUBMITTED examines only the SUBMITTED one and leaves the ACTIVE one untouched; the SUBMITTED one moves to DONE only when its Definition of Done can be checked, otherwise it stays SUBMITTED and the answer names the step.
- Node 18, or no Node: bulkman stops before `bulker` and writes nothing.
- A `bulker` on the PATH is never the one run.
- A fix to `bulker/` committed without a rebuild: the sweep names the stale script.

## Dependencies

- Depends on: plugin-skeleton (B3), SUBMITTED, rb-compound at `d98a16a`.
- Blocks: role-skills-build and role-skills-wrap (conventions R-ROLEPLAN-01 to R-ROLEPLAN-07), and bootstrap-skill, coded next. `rb-compound:storyman submit` and `done` wait for docman, archiman and doneman of role-skills-wrap.
