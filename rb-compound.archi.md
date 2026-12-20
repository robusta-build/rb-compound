# Architecture: rb-compound

**Last updated:** 2026-12-06
**Kind:** app

## Children

- [go](go/go.archi.md)
- [hooks](hooks/hooks.archi.md)

## Overview

`rbc` is Compound, the documentation-first workflow of Robusta Build, as a Claude Code plugin. The repository is both the plugin `rbc` (`.claude-plugin/plugin.json`) and the marketplace `robusta-build` (`.claude-plugin/marketplace.json`), which lists the single plugin `rbc` (source `./`). It ships fifteen agents, each carrying its method as body: the planning agents epicman, storyman, bsman and bulkman, the design agent designman, the implementation agents tddman and codebot, the quality gate agent checkbot, the bug capture agent fixman, the closing agents docman, archiman and donebot, the worktree agent wkbot, boss, which runs the routine without human validation as the session agent, and reviewbot, the independent reviewer of an epic in an ATW run. It also ships the interactive skill `brainstorm`, the routine skill `compound-routine`, eight shared skills, the skill `frontmatter`, the command `/rbc:start`, the hook registrations of package `hooks`, the optional `license_number` option, and the module `go`, the Go sources and the committed binaries of the executable `rbc`, called by the skill `frontmatter`, by the agents bulkman and boss and by the hooks.

## Apps, modules, packages

- app `rbc` — the plugin and its marketplace, read in place from the checkout; the manifests carry no `version`; `plugin.json` declares one `userConfig` option, `license_number`; the marketplace entry `rb-business-rules` points to a github repository, its content is not part of this project
- package `agents` — `agents/{epicman,storyman,bsman,bulkman,designman,tddman,codebot,checkbot,fixman,docman,archiman,donebot,wkbot,boss,reviewbot}.md`, one file per agent: its frontmatter (`name`, `description`, `model`, `effort`, `tools`; boss's `tools` ends with `Agent(...)` naming the agents it launches) and its method as body; boss also holds the ATW instructions, the stop list, the decision register and the replay procedure
- package `references` — `references/<agent>/`, the side files of an agent, read with Read through `${CLAUDE_PLUGIN_ROOT}/references/<agent>/<file>`: `boss` (`delivery.md`, tidy, pull request, review, merge gate and auto-merge of an ATW delivery, read only when `delivery.branch` is set), `designman` (`design.template.md`, `bulk.md`, the bulk contract, read only when the epic has a bulk), `epicman` (`epic.template.md`), `storyman` (`story.template.md`); no README, no agent, no skill
- package `brainstorm` — the interactive product brainstorm, launched by the user as `/rbc:brainstorm`
- package `compound-routine` — the Compound routine, pmf, the boss launch and commit exception, and the routine words, injected into the session by package `hooks`, its rules applied on an explicit Compound call only; `references/ubiquitous-language.md`, the Compound glossary, `references/progress.md`, the grammar of a design's `## Progress` block, `references/fix-loop.md`, the correction loop, and `references/headers.md`, the French and English series of document headers
- package `frontmatter` — `skills/frontmatter/SKILL.md`, no agent: runs `go/bin/rbc frontmatter migrate` and `check` on a directory of the Claude project; the schema is `compound-routine`, `references/frontmatter.md`
- package `start` — `commands/start.md`, the command `/rbc:start`
- package `hooks` — `hooks/hooks.json`, `hooks/hooks.json` alone, the registrations of `SessionStart` (startup, `/clear`, compaction), `Stop`, `SubagentStart`, `SubagentStop`, `PreToolUse` and `PermissionDenied`, which run `go/bin/rbc hook`; `hooks/permissions.template.json` and `hooks/README.md` document the permission model; the logic, the session context, the free-version reminder and the ATW guards, is in package `internal/hook` of module `go`, [hooks.archi.md](hooks/hooks.archi.md)
- package `boundaries` — notation of the APIs a document crosses, and its overview figure
- package `commit` — the commit convention `type(scope): description` and the precommit checklist, also typed as `/rbc:commit`
- package `code-comments` — rules for comments in code, write and review modes
- package `deslop` — rules against AI slop in technical writing, write and review modes
- package `open-question` — format of the `## Open Questions & Gaps` section
- package `relevant-oq` — sorts a doubt into `RLOQ`, `decide` or nothing before it is written
- package `schematic` — ASCII schematics in markdown, 80 columns, patterns in `references/patterns.md`
- module `go` (`go/`, [go.archi.md](go/go.archi.md)) — Go sources of the executable `rbc`, its build tooling and its binaries in `go/bin/`; subcommands `version`, `frontmatter`, `hook`, `bulker` and `harness`

## Diagram

```
  Arrow = loads or reads, from client code to the skill it uses.

  package `agents` (epicman, storyman, bsman, bulkman,
  designman, tddman, codebot, checkbot, fixman, docman,
  archiman, donebot, wkbot, boss, reviewbot)
      │                                │
      │ read                           │ skill
      ↓                                ↓
  package `references`            package `brainstorm`
      │ (boss, designman, epicman,     │
      │  storyman)                     │ skill
      ↓                                ↓
  packages `open-question`, `relevant-oq`, `boundaries`, `schematic`,
  `code-comments`, `deslop`, `commit`

  package `start` ──skill──→ package `compound-routine`
  package `frontmatter` ──runs──→ module `go` (`go/bin/rbc`)
  package `frontmatter` ──reads──→ `compound-routine` `references/frontmatter.md`
  package `hooks` ──exec `hook`──→ module `go` (`go/bin/rbc`)
  module `go` `internal/hook` ──reads SKILL.md, agents/boss.md──→ package `compound-routine`
  package `agents` (bulkman) ──runs `bulker`──→ module `go` (`go/bin/rbc`)
  package `agents` (boss, reviewbot) ──runs `harness`──→ module `go` (`go/bin/rbc`)
```

- `compound-routine` loads no other package: it names the agents `rbc:<agent>` as routing.
- `designman`, `tddman`, `codebot`, `fixman` and `boss` read the `references/` files of `compound-routine` with Read, and never load it as a skill; `fixman` and `boss` read `fix-loop.md` there.
- `references/headers.md` is read by `storyman`, `epicman`, `bsman`, `brainstorm`, `designman` (`references/designman/bulk.md`), `bulkman`, `fixman`, `docman`, `donebot` and `boss`.
- `storyman`, `bsman`, `designman` and `tddman` carry an `## ATW mode` section, applied only when line 1 of the prompt is `Mode: atw`, which boss passes to them; the final message then starts with `Status: <DONE|DONE_WITH_CONCERNS|NEEDS_CONTEXT|BLOCKED>`.
- `boss` loads `relevant-oq` and `commit`, and launches storyman, bsman, designman, tddman, codebot, checkbot, epicman, docman, archiman, fixman and reviewbot with the Agent tool, and no other agent; fixman and reviewbot only in an ATW run.
- `tddman`, `codebot` and `checkbot` name `/rbc:commit` to the user and never load it; `tddman` launches `checkbot` and `reviewbot` with the Agent tool, `codebot` ends its final message with the call `Launch: rbc:checkbot after <paths>`.
- `bulkman` runs `go/bin/rbc bulker`, with no Node and no install.
- `wkbot` loads no shared skill; it runs `git`, and `herdr` when usable.
- `donebot` names `rbc:storyman` §done and never loads it.
- `hooks` holds no code; `hook` of module `go` dispatches on the event and, on `SessionStart`, reads `skills/compound-routine/SKILL.md`, the `SessionStart` stdin and the environment variables `CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, `CLAUDE_CODE_ENTRYPOINT` and `CI`; nothing in the plugin depends on `hooks`.
- A failure of the reminder path changes neither the exit code, nor stderr, nor `hookSpecificOutput`.

## Boundaries

### agent API of app `rbc`

Client code: the user's session, or another Compound agent.

```
rbc:epicman <epic> | update <epic> : <event> | resolve <epic> | done <epic>
rbc:storyman <feature> | update <feature> | resolve <story | epic>
rbc:storyman submit <feature> | done <feature>
rbc:bsman <feature>
rbc:bulkman <epic> | resolve <epic>
rbc:designman <story> | update <feature> : <event>
rbc:tddman LFG | LFG fast
rbc:codebot LFG | LFG fast
rbc:checkbot before | after <paths>
rbc:fixman [capture] <bug description | path | feature | epic>
rbc:fixman reopen <target> : <FIX-INFIX-n> : <why>
rbc:docman <story | feature> | check [feature | path]
rbc:archiman <path> | root | check [path]
rbc:donebot [<feature>]
rbc:wkbot wk <name> | wk open <name> | wk close <name>
```

- Outputs: `<epic>.epic.md`, `<feature>.story.md`, `<feature>.brainstorm.md`, `<epic>.bulk.md` or `<epic>.bulk.yaml` and the `Answer:` lines copied back into their sources, `<feature>.design.md` in DRAFT, the code and tests of an APPROVED design, `<owner>.fix.md` and the `Fixed:` line of its entries, the documentation of a story's plan, `*.archi.md` and package headers, a feature or epic moved into `__done/` or `__cancelled/` with the paths pointing into it rewritten, a linked worktree and its one-block report.
- `storyman resolve <epic>` launches `rbc:storyman` per story; `submit` launches `rbc:docman`, `rbc:archiman` and `rbc:epicman`, `done` launches `rbc:donebot`. An agent the session does not list stops the sequence at its step.
- tddman and codebot never write the design doc: their final report hands the `## Progress` counts to the main agent.
- A subagent without the Agent tool returns the launch lines to its caller.

### skill API of app `rbc`

Client code: the user, the session, and the agents and command of the plugin.

- `/rbc:brainstorm` — interactive, from a story's Acceptance Criteria to `<feature>.brainstorm.md`.
- `/rbc:frontmatter` — `migrate <target> [--dry-run] [--json]` and `check <target> [--json]` on a directory of the Claude project, through the executable of module `go`.
- `rbc:compound-routine` — injected into the session context by the hook of package `hooks`; without the hook, loaded by its description. Its rules apply on an explicit Compound signal only (`boss`, `pmf on|off`, `wk`, the name of a Compound agent or of `/start`, a story, epic, brainstorm, design, fix or bulk document). `/rbc:start` loads it when the hook did not inject it.
  - `boss <target>`, with or without the `rbc:` prefix, launches the agent `rbc:boss` in the background and reports its result.
  - Read paths: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/ubiquitous-language.md` and `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/progress.md`.
- `rbc:<skill>` for `boundaries`, `code-comments`, `commit`, `deslop`, `open-question`, `relevant-oq`, `schematic`; agents name them in full, shared skills name each other by short name.

### CLI API of app `rbc`

Client code: a Claude Code user.

```
/plugin configure rbc@robusta-build
claude plugin configure rbc@robusta-build --values-stdin
/plugin marketplace add robusta-build/rb-compound
/plugin install rbc@robusta-build
claude --plugin-dir <path-to-checkout>
/rbc:start
/rbc:commit
claude --agent rbc:boss "<request>"
```

- `userConfig.license_number` (`plugin.json`): optional, `sensitive`, no `required`, no `default`; a string `RBC-XXXXX-XXXXX-XXXXX-C`, case, spaces and dashes ignored. Claude Code stores it (Keychain, else its credentials file) and passes it to the hook as `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, from the next session; unset, the variable is absent. The plugin writes no file for it.
- `/rbc:start`, no argument: reads `README.md` and `ubiquitous-language.md` at the root of the working directory, loads `rbc:compound-routine` once, only when the context does not hold the header line of package `hooks`; reads nothing in `features/`. Stdout: the project's purpose in at most 3 lines, one line `<file>: absent` per missing file. Writes nothing, creates no missing file.
- `/rbc:commit`: commits the files of the current task, `type(scope): description`, no AI attribution, no emoji; a build or test known broken stops it.
- `claude --agent rbc:boss "<request>"`: boss as the session agent; in any other session, `compound-routine` §boss launches `rbc:boss` as a background agent. Requests, in the launch message or later in the session:

```
boss [atw | all the way] <feature> | <epic> [until <step>]
boss new story <name>
pmf on | pmf off
boss | boss <epic>                                  in pmf only
```

- Outputs of boss: documents, signatures, design Status lines, `decisions-and-questions.md` lines and one commit per pipeline step, never pushed; in pmf, commits on the current branch, then that branch pushed, never forced, or `Not pushed: <reason> — local: <shas>`.
- boss launches only the eleven agents of its `tools`, fixman and reviewbot in an ATW run only; wkbot, fixman outside an ATW run, donebot and bulkman are named as the user's commands. `rbc:storyman done` is never run nor proposed.
- Refusals of boss write nothing and switch no branch: `I need a feature name : story or epic`, `boss refused: <reason>`, `pmf: no epic left.`, `pmf: no unblocked epic — <epic> waits for <ids>`.

### CLI API of package `hooks`

Client code: Claude Code. The `SessionStart` entry is described here; the other entries (ATW guards, run report guards, push guard, refusal journal) are in [hooks.archi.md](hooks/hooks.archi.md).

On `SessionStart`: a session started with `claude --agent rbc:<agent>` gets it, a subagent does not.

```
SessionStart, matcher startup|clear|compact, timeout 10 s
${CLAUDE_PLUGIN_ROOT}/go/bin/rbc hook
```

- One handler, exec form (`args: ["hook"]`): no `node`, no shell. The behavior is that of the subcommand `hook` of module `go`, [go.archi.md](go/go.archi.md).
- Reads `skills/compound-routine/SKILL.md` under the plugin root (`CLAUDE_PLUGIN_ROOT`, else derived from the executable path), and the `SessionStart` input on stdin when it is not a TTY; only `source` is used, a read or parse failure reads as no source.
- Stdout, exit 0: one JSON line `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<header>\n<body>"}}`, or `{"systemMessage":"<text>","hookSpecificOutput":{…}}` when a reminder is drawn; `hookSpecificOutput` is the same in both. Header: `rbc:compound-routine is loaded below; do not load it again with the Skill tool.` Body: `SKILL.md` without its front matter, read as LF, every `${CLAUDE_PLUGIN_ROOT}` replaced by the plugin root.
- Exit 1, stdout empty, one stderr line `rbc hook: <reason>`: `SKILL.md` unreadable, front matter never closed, context above 10,000 characters. Never exit 2. The reminder path never changes the exit code and writes nothing to stderr.
- Reminder: only when `source` is `startup`, the session is interactive (`CLAUDE_CODE_ENTRYPOINT` not starting with `sdk-`, `CI` unset, `0` or `false`), the license number is absent or refused, and one draw in 40 succeeds. The check is, in order: prefix `RBC`, 19 characters, `0-9A-Z`, Luhn mod 36 check character; no expiry, no network, the number is in no output.
- Writes no file, starts no process, sets no variable.

### CLI API of subcommand `bulker`

Client code: agents `bulkman` and `boss`, an external client, through `go/bin/rbc`. The code is package `internal/bulker` of module `go`, [go.archi.md](go/go.archi.md).

```
${CLAUDE_PLUGIN_ROOT}/go/bin/rbc bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]
${CLAUDE_PLUGIN_ROOT}/go/bin/rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
${CLAUDE_PLUGIN_ROOT}/go/bin/rbc bulker convert <bulk file> --to yaml|md [--json] [--dry-run]
${CLAUDE_PLUGIN_ROOT}/go/bin/rbc bulker --help | --version
```

- `<target>`: an epic folder, an `<epic>.epic.md`, an `<epic>.bulk.md` or an `<epic>.bulk.yaml`, required, never inferred. `<bulk file>`: an `<epic>.bulk.md` or an `<epic>.bulk.yaml` on disk.
- Forms: a gathering writes the forms it names, `--yaml` (`<epic>.bulk.yaml`), `--markdown` (`<epic>.bulk.md`) or both, and rewrites every form on disk; `--if-exists` alone names none and rewrites only the forms on disk. `convert` writes the other form of a bulk file. `--if-exists`, on a gathering or `resolve`: no form on disk, exit 0 and nothing written.
- Exit codes: 0 success, 1 usage, or a gathering or a conversion refused (nothing written), 2 target outside the Claude project, 3 preflight refusal (`resolve`, nothing written), 4 I/O failure during the write phase.
- Stdout: prose by default; with `--json`, one report, `version: 2`. Version 0.7.0.
- The infix of a document is read from its frontmatter key `infix`, then from its `**Infix :**` marker, then from its entry keys.

## Dependencies

- Depends on: Claude Code (plugin loading, Skill and Agent tools, `SessionStart` hooks, `${CLAUDE_PLUGIN_ROOT}`); the executable `go/bin/rbc`, for the skill `frontmatter`, the agents bulkman, boss and reviewbot and the hooks; no Node; `git`, for wkbot and the commits of boss, and `herdr` when usable, with its config file, for wkbot.
- Module `go` depends on: `go.yaml.in/yaml/v3` and `golang.org/x/text`.
- Used by: Claude Code sessions that install `rbc@robusta-build`.
