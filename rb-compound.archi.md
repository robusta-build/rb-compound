# Architecture: rb-compound

**Last updated:** 2026-11-29
**Kind:** app

## Children

- [go](go/go.archi.md)
- [hooks](hooks/hooks.archi.md)

## Overview

`rb-compound` is Compound, the documentation-first workflow of Robusta Build, as a Claude Code plugin. The repository is both the plugin `rb-compound` (`.claude-plugin/plugin.json`) and the marketplace `robusta-build` (`.claude-plugin/marketplace.json`), which lists two plugins: `rb-compound` (source `./`) and `rb-business-rules` (source github `robusta-build/rb-business-rules`, outside this repository). It ships thirteen agents, each a header loading its role skill: the planning agents epicman, storyman, bsman and bulkman, the design agent designman, the implementation agents tddman and codeman, the bug capture agent fixman, the closing agents docman, archiman and doneman, the worktree agent wkman, and boss, which runs the routine without human validation as the session agent. It also ships the interactive skill `brainstorm`, the routine skill `compound-routine`, eight shared skills, the skill `frontmatter`, the command `/rb-compound:start`, the `SessionStart` registration of package `hooks`, the optional `license_number` option, and the module `go`, the Go sources and the committed binaries of the executable `rb-compound`, called by the skill `frontmatter`, by the agent bulkman and by the `SessionStart` hook.

## Apps, modules, packages

- app `rb-compound` — the plugin and its marketplace, read in place from the checkout; the manifests carry no `version`; `plugin.json` declares one `userConfig` option, `license_number`; the marketplace entry `rb-business-rules` points to a github repository, its content is not part of this project
- package `agents` — `agents/{epicman,storyman,bsman,bulkman,designman,tddman,codeman,fixman,docman,archiman,doneman,wkman,boss}.md`, header only: `skills:` naming the role skill alone, `model: sonnet` and `effort: medium` (designman and boss: `opus`, `high`; docman: `haiku`, `low`), `tools` (absent for tddman and codeman, which inherit every tool; boss's ends with `Agent(...)` naming the ten agents it launches), and one line loading the role skill with the Skill tool
- package `epicman-method` — epicman's method, writes `<epic>.epic.md` from `assets/epic.template.md`; reads the Definition of Done in `storyman-method` §done
- package `storyman-method` — storyman's method, writes `<feature>.story.md` from `assets/story.template.md`; `submit` and `done` delegate to other agents
- package `bsman-method` — bsman's method, the autonomous brainstorm into `<feature>.brainstorm.md`
- package `bulkman-method` — bulkman's method; runs the subcommand `bulker` of module `go`
- package `designman-method` — designman's method, writes `<feature>.design.md` in DRAFT from `assets/design.template.md`; `references/bulk.md`, the bulk contract, read only when the epic has a bulk
- package `tddman-method` — tddman's method, implements an APPROVED design test-first, from its Boundaries
- package `codeman-method` — codeman's method, implements code first, tests only where they pay
- package `fixman-method` — fixman's method, captures a bug into `<owner>.fix.md`, or reopens an entry
- package `docman-method` — docman's method, rewrites the documentation named by a story's `## Documentation updates` plan; `check` reports drift and slop without writing
- package `archiman-method` — archiman's method, writes the `*.archi.md` files and the package headers, archi template inline; `check` reports drift without writing
- package `doneman-method` — doneman's method, checks a finished feature, moves it into `__done/` and rewrites the paths pointing into it, then its epic with the last story
- package `wkman-method` — wkman's method, opens, resumes or closes the worktree of `feat/<feature>` or `epic/<epic>` through herdr or git, then runs `features/__chore/setup.sh|ps1`
- package `boss-method` — boss's method, runs the routine on a named feature or epic up to submit, one commit per step, and pmf, which commits on the current branch and pushes it; `references/prepare.md`, read for `boss prepare` only, and `references/roadmap.md`, read for `boss roadmap` only, which keeps `roadmap.yaml`; `references/atw.md`, read in an ATW run right after the mode word, which wins over `SKILL.md` where both differ and holds the sub-agent contract; `references/stop-list.md`, the stop motives, and `references/decision-register.md`, the register line, both read in an ATW run; in an ATW run it keeps its state through the subcommand `harness` of module `go` (`allowed-tools` of `SKILL.md`), runs the delivery (`harness tidy run`, `harness tidy push`) and the review of the epic (Phase 7 bis, `rb-compound:reviewman`), and reads `references/fix-loop.md` of `fixman-method`
- package `brainstorm` — the interactive product brainstorm, launched by the user as `/rb-compound:brainstorm`
- package `compound-routine` — the Compound routine, `nxt`, pmf, the boss launch and commit exception, and the routine words, injected into the session by package `hooks`, its rules applied on an explicit Compound call only; `references/ubiquitous-language.md`, the Compound glossary, `references/progress.md`, the grammar of a design's `## Progress` block, and `references/headers.md`, the French and English series of document headers
- package `frontmatter` — `skills/frontmatter/SKILL.md`, no agent: runs `go/bin/rb-compound frontmatter migrate` and `check` on a directory of the Claude project; the schema is `compound-routine`, `references/frontmatter.md`
- package `start` — `commands/start.md`, the command `/rb-compound:start`
- package `hooks` — `hooks/hooks.json`, `hooks/hooks.json` alone, the `SessionStart` registration at startup, `/clear` and compaction, which runs `go/bin/rb-compound hook`; the logic, the body of `compound-routine` as session context and the free-version reminder, is in package `internal/hook` of module `go`
- package `boundaries` — notation of the APIs a document crosses, and its overview figure
- package `checker` — build, lint and tests before and after coding
- package `commit` — the commit convention `type(scope): description` and the precommit checklist, also typed as `/rb-compound:commit`
- package `code-comments` — rules for comments in code, write and review modes
- package `deslop` — rules against AI slop in technical writing, write and review modes
- package `open-question` — format of the `## Open Questions & Gaps` section
- package `relevant-oq` — sorts a doubt into `RLOQ`, `decide` or nothing before it is written
- package `schematic` — ASCII schematics in markdown, 80 columns, patterns in `references/patterns.md`
- module `go` (`go/`, [go.archi.md](go/go.archi.md)) — Go sources of the executable `rb-compound`, its build tooling and its binaries in `go/bin/`; subcommands `version`, `frontmatter`, `hook` and `bulker`

## Diagram

```
  Arrow = loads or reads, from client code to the skill it uses.

  package `agents` (epicman, storyman, bsman, bulkman,
  designman, tddman, codeman, fixman, docman, archiman,
  doneman, wkman, boss)
      │
      │ skill, rb-compound:<agent>-method
      ↓
  packages `epicman-method`, `storyman-method`,       package `brainstorm`
  `bsman-method`, `bulkman-method`,                         │
  `designman-method`, `tddman-method`,                      │
  `codeman-method`, `fixman-method`,                        │
  `docman-method`, `archiman-method`,                       │
  `doneman-method`, `wkman-method`, `boss-method`           │
      │                                                     │
      │ skill                                               │ skill
      ↓                                                     ↓
  packages `open-question`, `relevant-oq`, `boundaries`, `schematic`,
  `checker`, `code-comments`, `deslop`, `commit`

  package `start` ──skill──→ package `compound-routine`
  package `frontmatter` ──runs──→ module `go` (`go/bin/rb-compound`)
  package `frontmatter` ──reads──→ `compound-routine` `references/frontmatter.md`
  package `hooks` ──exec `hook`──→ module `go` (`go/bin/rb-compound`)
  module `go` `internal/hook` ──reads SKILL.md──→ package `compound-routine`
  package `bulkman-method` ──runs `bulker`──→ module `go` (`go/bin/rb-compound`)
```

- `compound-routine` loads no other package: it names the agents `rb-compound:<agent>` as routing.
- `designman-method`, `tddman-method`, `codeman-method`, `fixman-method` and `boss-method` read the `references/` files of `compound-routine` with Read, and never load it as a skill.
- `references/headers.md` is read by `storyman-method`, `epicman-method`, `bsman-method`, `brainstorm`, `designman-method` (`references/bulk.md`), `bulkman-method`, `fixman-method`, `docman-method`, `doneman-method` and `boss-method`.
- `storyman-method`, `bsman-method`, `designman-method` and `tddman-method` carry an `## ATW mode` section, applied only when line 1 of the prompt is `Mode: atw`, which boss passes to them; the final message then starts with `Status: <DONE|DONE_WITH_CONCERNS|NEEDS_CONTEXT|BLOCKED>`.
- `boss-method` loads `relevant-oq` and `commit`; agent `boss` launches storyman, bsman, designman, tddman, codeman, epicman, docman, archiman, fixman and reviewman with the Agent tool, and no other agent; fixman and reviewman only in an ATW run.
- `tddman-method`, `codeman-method` and `checker` name `/rb-compound:commit` to the user and never load it.
- `bulkman-method` runs `go/bin/rb-compound bulker`, with no Node and no install.
- `wkman-method` loads no shared skill; it runs `git`, and `herdr` when usable.
- `doneman-method` names `rb-compound:storyman-method` §done and never loads it.
- `hooks` holds no code; `hook` of module `go` reads `skills/compound-routine/SKILL.md`, the `SessionStart` stdin and the environment variables `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, `CLAUDE_CODE_ENTRYPOINT` and `CI`; nothing in the plugin depends on `hooks`.
- A failure of the reminder path changes neither the exit code, nor stderr, nor `hookSpecificOutput`.

## Boundaries

### agent API of app `rb-compound`

Client code: the user's session, or another Compound agent.

```
rb-compound:epicman <epic> | update <epic> : <event> | done <epic>
rb-compound:storyman <feature> | update <feature>
rb-compound:storyman update <epic> [Bn] [avec brainstorms]
rb-compound:storyman submit <feature> | done <feature>
rb-compound:bsman <feature>
rb-compound:bulkman <epic> | resolve <epic>
rb-compound:designman <story> | update <feature> : <event>
rb-compound:tddman LFG | LFG fast
rb-compound:codeman LFG | LFG fast
rb-compound:fixman [capture] <bug description | path | feature | epic>
rb-compound:fixman reopen <target> : <FIX-INFIX-n> : <why>
rb-compound:docman <story | feature> | check [feature | path]
rb-compound:archiman <path> | root | check [path]
rb-compound:doneman [<feature>]
rb-compound:wkman wk <name> | wk open <name> | wk close <name>
```

- Outputs: `<epic>.epic.md`, `<feature>.story.md`, `<feature>.brainstorm.md`, `<epic>.bulk.md` and the `Resolution:` lines copied back into their sources, `<feature>.design.md` in DRAFT, the code and tests of an APPROVED design, `<owner>.fix.md` and the `Fixed:` line of its entries, the documentation of a story's plan, `*.archi.md` and package headers, a feature or epic moved into `__done/` with the paths pointing into it rewritten, a linked worktree and its one-block report.
- `storyman update <epic>` launches `rb-compound:storyman` per story; `submit` launches `rb-compound:docman`, `rb-compound:archiman` and `rb-compound:epicman`, `done` launches `rb-compound:doneman`. An agent the session does not list stops the sequence at its step.
- tddman and codeman never write the design doc: their final report hands the `## Progress` counts to the main agent.
- A subagent without the Agent tool returns the launch lines to its caller.

### skill API of app `rb-compound`

Client code: the user, the session, and the agents and command of the plugin.

- `/rb-compound:brainstorm` — interactive, from a story's Acceptance Criteria to `<feature>.brainstorm.md`.
- `/rb-compound:frontmatter` — `migrate <target> [--dry-run] [--json]` and `check <target> [--json]` on a directory of the Claude project, through the executable of module `go`.
- `rb-compound:<agent>-method` — loaded only by its agent; its description routes a request to the agent, never applied inline. Its files are read as `${CLAUDE_SKILL_DIR}/<path>`, fallback `${CLAUDE_PLUGIN_ROOT}/skills/<agent>-method/<path>`.
- `rb-compound:compound-routine` — injected into the session context by the hook of package `hooks`; without the hook, loaded by its description. Its rules apply on an explicit Compound signal only (`nxt`, `boss`, `pmf on|off`, `wk`, the name of a Compound agent or of `/start`, a story, epic, brainstorm, design, fix or bulk document). `/rb-compound:start` loads it when the hook did not inject it.
  - `nxt` writes nothing and prints 1 to 3 options `<n>. <item> — <stage> — <single next action>`.
  - `boss <target>`, with or without the `rb-compound:` prefix, launches the agent `rb-compound:boss` in the background and reports its result.
  - Read paths: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/ubiquitous-language.md` and `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/progress.md`; a role skill reads them first at `${CLAUDE_SKILL_DIR}/../compound-routine/references/<file>`.
- `rb-compound:<skill>` for `boundaries`, `checker`, `code-comments`, `commit`, `deslop`, `open-question`, `relevant-oq`, `schematic`; agents and role skills name them in full, shared skills name each other by short name.

### CLI API of app `rb-compound`

Client code: a Claude Code user.

```
/plugin configure rb-compound@robusta-build
claude plugin configure rb-compound@robusta-build --values-stdin
/plugin marketplace add robusta-build/rb-compound
/plugin install rb-compound@robusta-build
/plugin install rb-business-rules@robusta-build
claude --plugin-dir <path-to-checkout>
/rb-compound:start
/rb-compound:commit
claude --agent rb-compound:boss "<request>"
```

- `userConfig.license_number` (`plugin.json`): optional, `sensitive`, no `required`, no `default`; a string `RBC-XXXXX-XXXXX-XXXXX-C`, case, spaces and dashes ignored. Claude Code stores it (Keychain, else its credentials file) and passes it to the hook as `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, from the next session; unset, the variable is absent. The plugin writes no file for it.
- `/rb-compound:start`, no argument: reads `README.md`, `ubiquitous-language.md` and `root.archi.md` at the root of the working directory, loads `rb-compound:compound-routine` once, only when the context does not hold the header line of package `hooks`, runs `nxt`. Stdout: the project's purpose in at most 3 lines, one line `<file>: absent` per missing file, then the `nxt` output. Writes nothing, creates no missing file.
- `/rb-compound:commit`: commits the files of the current task, `type(scope): description`, no AI attribution, no emoji; a build or test known broken stops it.
- `claude --agent rb-compound:boss "<request>"`: boss as the session agent; in any other session, `compound-routine` §boss launches `rb-compound:boss` as a background agent. Requests, in the launch message or later in the session:

```
boss [atw | all the way] <feature> | <epic> [batch <Bn>] [until <step>]
boss new story <name>
boss prepare <feature> | <epic> [batch <Bn>]
boss roadmap
pmf on | pmf off
boss | boss <epic>                                  in pmf only
```

- Outputs of boss: documents, signatures, design Status lines, `decisions-and-questions.md` lines and one commit per pipeline step, never pushed; `boss roadmap` edits `roadmap.yaml` and proposes its commit; in pmf, commits on the current branch, then that branch pushed, never forced, or `Not pushed: <reason> — local: <shas>`.
- boss launches only the ten agents of its `tools`, fixman and reviewman in an ATW run only; wkman, fixman outside an ATW run, doneman and bulkman are named as the user's commands. `rb-compound:storyman done` is never run nor proposed.
- Refusals of boss write nothing and switch no branch: `I need a feature name : story or epic`, `boss refused: <reason>`, `pmf: no epic left.`, `pmf: no unblocked epic — <epic> waits for <ids>`.

### CLI API of package `hooks`

Client code: Claude Code, on `SessionStart`; a session started with `claude --agent rb-compound:<agent>` gets it, a subagent does not.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook
```

- One handler, exec form (`args: ["hook"]`): no `node`, no shell. The behavior is that of the subcommand `hook` of module `go`, [go.archi.md](go/go.archi.md).
- Reads `skills/compound-routine/SKILL.md` under the plugin root (`CLAUDE_PLUGIN_ROOT`, else derived from the executable path), and the `SessionStart` input on stdin when it is not a TTY; only `source` is used, a read or parse failure reads as no source.
- Stdout, exit 0: one JSON line `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<header>\n<body>"}}`, or `{"systemMessage":"<text>","hookSpecificOutput":{…}}` when a reminder is drawn; `hookSpecificOutput` is the same in both. Header: `rb-compound:compound-routine is loaded below; do not load it again with the Skill tool.` Body: `SKILL.md` without its front matter, read as LF, every `${CLAUDE_PLUGIN_ROOT}` replaced by the plugin root.
- Exit 1, stdout empty, one stderr line `rb-compound hook: <reason>`: `SKILL.md` unreadable, front matter never closed, context above 10,000 characters. Never exit 2. The reminder path never changes the exit code and writes nothing to stderr.
- Reminder: only when `source` is `startup`, the session is interactive (`CLAUDE_CODE_ENTRYPOINT` not starting with `sdk-`, `CI` unset, `0` or `false`), the license number is absent or refused, and one draw in 40 succeeds. The check is, in order: prefix `RBC`, 19 characters, `0-9A-Z`, Luhn mod 36 check character; no expiry, no network, the number is in no output.
- Writes no file, starts no process, sets no variable.

### CLI API of subcommand `bulker`

Client code: package `bulkman-method`, through `go/bin/rb-compound`. The code is package `internal/bulker` of module `go`, [go.archi.md](go/go.archi.md).

```
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound bulker <target> [--json] [--dry-run]
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound bulker resolve <target> [--json] [--dry-run]
${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound bulker --help | --version
```

- `<target>`: an epic folder, an `<epic>.epic.md` or an `<epic>.bulk.md`, required, never inferred.
- Exit codes: 0 success, 1 usage, 2 target outside the Claude project, 3 preflight refusal (`resolve`, nothing written), 4 I/O failure during the write phase.
- Stdout: prose by default; with `--json`, one report, `version: 2`. Version 0.6.0.
- The infix of a document is read from its frontmatter key `infix`, then from its `**Infix :**` marker, then from its entry keys.

## Dependencies

- Depends on: github `robusta-build/rb-business-rules`, only as the source of the marketplace entry `rb-business-rules`; Claude Code (plugin loading, Skill and Agent tools, `SessionStart` hooks, `${CLAUDE_SKILL_DIR}`, `${CLAUDE_PLUGIN_ROOT}`); the executable `go/bin/rb-compound`, for the skill `frontmatter`, the agent bulkman and the `SessionStart` hook; no Node; `git`, for wkman and the commits of boss, and `herdr` when usable, with its config file, for wkman.
- Module `go` depends on: `go.yaml.in/yaml/v3` and `golang.org/x/text`.
- Used by: Claude Code sessions that install `rb-compound@robusta-build`.
