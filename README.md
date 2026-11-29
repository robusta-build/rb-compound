# rb-compound

Compound, the documentation-first workflow of Robusta Build, as a Claude Code plugin: its agents, its skills, the `/rb-compound:start` command and hooks on `SessionStart`, `Stop`, `SubagentStart`, `SubagentStop`, `PreToolUse` and `PermissionDenied`. The repository is both the plugin `rb-compound` and the marketplace `robusta-build`. The plugin is source-available, see License.

The plugin is written in English. Stories and epics follow the project language, French or English; designs are always English. `skills/compound-routine/references/headers.md` maps the two marker series.

## Install

```
/plugin marketplace add robusta-build/rb-compound
/plugin install rb-compound@robusta-build
```

The Business Rules plugin of the same marketplace installs on its own:

```
/plugin install rb-business-rules@robusta-build
```

One session without installing:

```
claude --plugin-dir <path-to-checkout>
```

## First steps

One step each:

- Epic: `epicman <epic>` writes `<epic>.epic.md`.
- Story: `storyman <feature>` writes `<feature>.story.md`.
- Design: `designman <story>` writes `<feature>.design.md` in DRAFT. Set its `status` key to `APPROVED` and add `statusDate`.
- Test-first: `rb-compound:tddman` implements the design; `LFG` starts it.

The features live in `features/` of the checkout: `features/<epic>/<feature>/`, and `features/<epic>/__done/<feature>/` once delivered.

## Agents

Fourteen agents, launched as `rb-compound:<agent>`, on `sonnet` with effort `medium` except designman, boss and reviewman, on `opus` with effort `high`, and docman, on `haiku` with effort `low`:

- epicman: writes and maintains `<epic>.epic.md`; `epicman <epic>`, `epicman update <epic> : <event>`, `epicman done <epic>`.
- storyman: writes and maintains `<feature>.story.md`; `storyman <feature>`, `storyman update <feature>`, `storyman update <epic> [Bn]`, `storyman submit <feature>`, `storyman done <feature>`.
- bsman: autonomous brainstorm of a story into `<feature>.brainstorm.md`.
- bulkman: runs `bulker`; `bulkman <epic>` gathers the epic's Open Questions & Gaps into `<epic>.bulk.md`, `bulkman resolve <epic>` copies the filled Resolutions back to their documents.
- designman: writes `<feature>.design.md` in DRAFT from the story and its brainstorm; `designman <story>`, `designman update <feature> : <event>`.
- tddman: implements a design test-first; `LFG`, or `LFG fast` without the test review pause.
- codeman: implements code first, tests only where they pay; `LFG`, or `LFG fast` without the review pause.
- fixman: captures a bug into `<owner>.fix.md`; `fixman <bug>`, `fixman reopen <target> : <FIX-INFIX-n> : <why>`.
- docman: rewrites the documentation named by a story's `## Documentation updates` plan, launched by `storyman submit`; `docman <story | feature>`, and `docman check [feature | path]`, which reports drift and slop without writing.
- archiman: sole writer of the `*.archi.md` files and of the package headers, launched by `storyman submit` after docman; `archiman <path>`, `archiman root`, `archiman check [path]`.
- doneman: checks a finished and tested feature, moves it into `__done/` and rewrites the paths pointing into it, then the epic with its last story; launched by `storyman done`, `doneman [<feature>]`.
- wkman: opens, resumes or closes the long worktree of a feature (`feat/<feature>`) or an epic (`epic/<epic>`), through herdr when herdr is usable, git otherwise; `wk <name>`, `wk open <name>`, `wk close <name>`.
- reviewman: independent review of an epic before its merge gate, in an atw run; hands its two verdicts, conformity and quality, to `harness verdict write`.
- boss: runs the pipeline on a story or an epic without human validation, see §boss.

An agent file holds only its header; its method is its role skill, loaded with the Skill tool.

## boss

`boss <target>`, `boss atw <target>` or `boss prepare <target>`, typed in any session with or without the `rb-compound:` prefix, launches the agent `rb-compound:boss` in the background; the session reports its result. boss can also be the main agent of its own session:

```
claude --agent rb-compound:boss "boss <target>"
```
 No `settings.json` of the plugin carries an `agent` key: boss is never the default agent of a session. In its session, boss launches only `rb-compound:` storyman, bsman, designman, tddman, codeman, epicman, docman, archiman, fixman and reviewman.

- `boss [atw | all the way] <target> [until <step>]`: runs a feature, a story path, an epic `[batch <Bn>]` or `new story <name>` through story, brainstorm, design, code, docs and submit, or up to `<step>`: story, brainstorm, design, code or submit. One commit per step on `feat/<story>` or `epic/<epic>`, never a push. rloq by default; `atw` decides the RLOQs itself, signed `lgtm (boss atw)` and logged in `decisions-and-questions.md` with its cost if wrong; its rules are in `skills/boss-method/references/atw.md`; a bug inside the epic's declared `Mode :` scope is corrected in a loop, counted by the harness in `.harness-state.json` (`budgets`: 5 rounds per bug, 3 relaunches, 15 minutes without progress, set by hand in that file; `harness attempt` counts a round), and an exhausted budget stops the run on motive 7. Its sub-agents end on one of four statuses (DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED); a motive of `references/stop-list.md` stops the run. A run never goes past SUBMITTED: `storyman done` is left to the user. Once every story of the epic is submitted, an atw run checks the epic's run reports, has the epic reviewed by reviewman, and reads the verdict with `harness check verdict` before the delivery goes on.
- `boss prepare <feature> | <epic> [batch <Bn>]`: the housekeeping before a run, on an existing target: folds the answers, signs the entries that need no human, applies the arbitrated fixes, commits. It writes no story, brainstorm or design, and approves no design: that stays with `boss <target>` and the user.
- `boss roadmap`: keeps `roadmap.yaml` from the build manifests Git tracks, edited in place. A module it cannot repair (invalid or duplicate id, unknown kind, no path, unknown key) is left as is and named in the report. No `roadmap.md` is read or generated; the commit is proposed, never run.

pmf:

- `pmf on` and `pmf off` are typed in boss's session, the launch message included: `claude --agent rb-compound:boss "pmf on"`. pmf lasts until `pmf off` or the end of the session; a `pmf on` typed in another session does not reach boss.
- `boss` alone takes the next unblocked epic: not done, on no `dependsOn` cycle, every epic it depends on done; among several, the epic whose file was committed last. `boss <epic>` runs that epic.
- boss launches only epicman and tddman, writes no story, brainstorm or design, and answers every pending RLOQ of the epic as atw does, signed `lgtm (boss atw)`; the batch filter of atw does not apply in pmf.
- pmf cumulates atw and sets the delivery: `harness write --preset pmf --epic <epic>` gives the commits on the current branch, no pull request, no tidy, a light review, and the local tag `pmf/<epic>/avant` on HEAD, the rollback of the epic. The merge gate is off with it.
- boss commits on the current branch and pushes it, never forced. It switches, creates and merges no branch, and never pulls or rebases. A refused push, no remote or a `wip` commit leaves the commits local, listed on a `Not pushed:` line of the report.

## Skills

- compound-routine: the Compound routine, `nxt`, pmf mode, the boss launch and its exception for commits, and the words `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`. The hook injects it into every main session, `claude --agent` included; a subagent does not receive it. Its rules apply on an explicit call to Compound only: `nxt`, `boss`, `pmf on|off`, `wk`, the name of a Compound agent or of `/start`, a story, epic, brainstorm, design, fix or bulk document. Its references:
  - `references/ubiquitous-language.md`: the Compound glossary.
  - `references/progress.md`: the grammar of a design's `## Progress` block, written by the main agent during implementation.
  - `references/headers.md`: the French and English marker series, and how the language of a project is read. The bold markers of the series are read in fallback, on a document without a block.
- Role skills: `rb-compound:<agent>-method`, the method of each agent; its templates sit under `assets/`, its scripts under `scripts/`, its references under `references/`. A request for an agent launches the agent, never its role skill inline.
- brainstorm: the interactive product brainstorm, launched by the user as `/rb-compound:brainstorm`. `rb-compound:bsman` is its autonomous variant.
- frontmatter: migrates the bold markers of the Compound documents into their YAML frontmatter and checks a project against the schema, `/rb-compound:frontmatter`. It runs the Go executable `rb-compound frontmatter migrate` and `check`.
- commit: the commit convention `type(scope): description` and the precommit checklist. The user types `/rb-compound:commit`, boss loads it before its first commit, and Claude loads it when the user asks for a commit.
- Shared skills, which name each other by short name:
  - boundaries: names the boundaries between apps, modules and packages, and shows each API as types, interfaces and client code.
  - checker: runs build, lint and tests before and after coding.
  - code-comments: rules for comments in code, write and review modes.
  - deslop: rules against AI slop in technical writing, English and French, write and review modes.
  - open-question: format of the `## Open Questions & Gaps` section.
  - relevant-oq: sorts a doubt into `RLOQ`, `decide` or nothing before it is written.
  - schematic: ASCII schematics in markdown, 80 columns.

Agents and role skills name every skill `rb-compound:<skill>`. An agent or a skill of the same name in the user's own folders is listed beside the plugin's and keeps the bare name.

## Command

`/rb-compound:start` reads `README.md`, `ubiquitous-language.md` and `root.archi.md` at the root of the project, loads `rb-compound:compound-routine` only when the hook did not inject it, then runs `nxt`. A missing file is named on one line and not created.

## Hook

`hooks/hooks.json` runs `go/bin/rb-compound hook` on these events:

- `SessionStart` at startup, `/clear` and compaction: prints the body of `compound-routine` into the context. Claude knows the routine and its words from the first request. A session started with `claude --agent rb-compound:<agent>` gets it, a subagent does not, and a resumed or forked session keeps the injection of its origin. At `startup` only, in an interactive session without a valid license number, the hook also shows the free-version reminder through `systemMessage`, see License.
- `SubagentStart`: a Compound sub-agent (the Boss excepted) gets the path of its run report in its context, and the harness records the start of the run.
- `Stop` (main session) and `SubagentStop` (the Boss, and Compound sub-agents): in an enforced ATW run, send the session back to work until a stop of the closed list of seven motives is written. A Compound sub-agent that ends without a status block is sent back once. A Compound sub-agent that ends without a valid run report is refused, and the harness writes its measured part.
- `PreToolUse` on `AskUserQuestion`: refused in an enforced ATW run until a valid stop is written. On `SubagentHandback`: a report without a status block, or a run report that is missing or malformed, is refused.
- `PreToolUse` on `Bash` and `PowerShell`: in an enforced run whose `presets` lacks `pmf`, refuses a push to develop, main or master, and any push whose target cannot be read as a literal branch name. The reason names the branch. Sub-agents are bound too.
- `PermissionDenied`: appends each refusal of the auto mode classifier to the refusal journal; the decision is unchanged.

Without a state file, or with a state that is not enforced, these events let through silently; a state file that cannot be read applies the push guard. The hook writes the ATW state file through its state store, the run reports in `.harness-reports/`, the refusal journal `.harness-denied.jsonl`, and no other file; it exports no variable and makes no network call.

The rules Nicolas copies into his settings are in `hooks/README.md`.

Run report: a Compound sub-agent writes `.harness-reports/<agent_id>.json` at the root of the worktree before it hands back. It holds its agent, story, status, files, commands, tests and rulings. The harness adds `measured`: the start at `SubagentStart`, the end at the accepted hand-back or at `SubagentStop`, and the seconds between them. Times are measured, never declared: the agent writes no time field, and a run whose start was not seen has no seconds. Refusals are counted per run against `budgets.hookRelaunches`; once spent, the harness writes a stub marked `missing` and lets the sub-agent end. The folder is excluded from git. The format is detailed in `go/internal/harness/README.md`.

## Forge settings

The Boss only checks these settings, Nicolas sets them by hand on the forge of the repository. `rb-compound harness check forge [github|gitlab]` exits 0 when all are in place, else prints one line per missing or unreadable setting.

GitHub:

- auto-merge enabled on the repository (`auto-merge`);
- classic branch protection on `develop`, not rulesets alone: a pull request required (`protected-branch`), a non-empty list of required status checks (`required-checks`), rules applied to administrators (`admins`).

GitLab 17.7 or later:

- `develop` protected, with push access set to No one, administrators included (`protected-branch`, `admins`);
- "Pipelines must succeed" set in the merge request settings (`pipelines-must-succeed`).

## Compatibility

The hook needs neither Node nor a shell: it is the Go executable itself, run in exec form. With hooks disabled, the session starts without the routine, and `compound-routine` loads by its description on a call to Compound.

The Go executable `rb-compound` is built for macOS Intel and ARM, Windows x64 and ARM, and Linux x64, into `go/bin/`, see `go/README.md`. The hook and the skill `frontmatter` call it.

## bulker

`bulker` is the subcommand `bulker` of the Go executable, see `go/internal/bulker/README.md`. `rb-compound:bulkman` runs it through the entry of the platform, never a `bulker` from the PATH, with nothing to install.

## Install from a local checkout

```
claude plugin marketplace add <path-to-checkout>
claude plugin install rb-compound@robusta-build
```

The plugin is read in place from the checkout: an edit, committed or not, is loaded at the next session.

## Updates

The manifests carry no `version`: an installed plugin follows the commits of `main`. `/plugin marketplace update robusta-build` fetches them. The new content loads at the next session.

## License

rb-compound is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build

The full text is in `LICENSE`.

The Go executables compile in `go.yaml.in/yaml/v3` v3.0.6, licensed under MIT and Apache 2.0; the module ships its `LICENSE` and `NOTICE`.

Set the license number in a session with `/plugin configure rb-compound@robusta-build` (masked input), or from a shell with `claude plugin configure rb-compound@robusta-build --values-stdin` and `{"license_number": "<number>"}` on stdin. A value applies from the next session.

- Claude Code keeps the number masked in its secure storage: the macOS Keychain, otherwise its credentials file. Never in `settings.json`, the project or `CLAUDE.md`.
- The `/plugin install` dialog shows the `license_number` field, optional: leave it empty for noncommercial use.
- Form: `RBC-XXXXX-XXXXX-XXXXX-C`. Case, spaces and dashes are ignored.
- A number never expires. The hook reads it locally, with no network and no server.
- Without a valid number, about one session in 40 shows a one-line reminder at startup, never in `claude -p` or CI. Nothing is blocked.