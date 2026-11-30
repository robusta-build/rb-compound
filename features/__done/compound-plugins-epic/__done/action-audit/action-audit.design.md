---
lastUpdate: '2026-11-01'
feature: action-audit
infix: ACTIONAUDIT
status: IMPLEMENTED
statusDate: '2026-11-01'
commit: '2db7d55'
sources: '[story](action-audit.story.md), [brainstorm](action-audit.brainstorm.md), [epic](../../compound-plugins.epic.md)'
---
# Design: action-audit, the continuous action journal


## Goal

A new app `code/action-audit/`, beside `code/bulker/`, with two commands: `hook`, called by Claude Code on every relevant event, appends at most one JSONL line per action to a journal under `<claude-config>/action-audit/`; `summary` counts the lines of a period. No transcript is read after the fact, no prompt text is stored, no paperwork verdict is computed. The why lives in the [story](action-audit.story.md).

## Boundaries

No Compound agent, skill, CLAUDE.md or existing app changes. Nothing depends on `action-audit`: neither epicman nor boss runs it. It imports nothing from `code/bulker/`: nothing depends on an app. `<claude-config>/settings.json` is never written by an agent: the registration below is a hand-off for Nicolas.

Packages of app `action-audit`:

```
  Claude Code                       Nicolas, shell or session
      │ CLI (hook, stdin)               │ CLI (summary)
      ↓                                 ↓
  hooks/action-audit.sh [new] ──→ src/cli.ts [new]
                                   │ library      │ library
                                   ↓              ↓
                     package `hook` [new]    package `summary` [new]
                     (event → line)          (lines → counts → Markdown)
                                   │ library      │ library
                                   ↓              ↓
                              package `journal` [new]
                              (line format, monthly files)
```

### CLI API of app `action-audit` — new

Client code: Claude Code through `hooks/action-audit.sh`; Nicolas from a shell or a session.

```
action-audit hook
action-audit summary [<from> [<to>]] [--project <path>]
action-audit --help | --version
```

- `hook`: reads one hook event (JSON) on stdin. Writes nothing on stdout or stderr, always exits 0.
- `summary`: `<from>`, `<to>` are local days `YYYY-MM-DD`, inclusive; `<from>` defaults to today, `<to>` to `<from>`. `--project <path>` keeps one project, `~` expanded, a relative path resolved against the cwd, compared exactly.
- Claude directory: `$CLAUDE_CONFIG_DIR`, else `<claude-config>`. No option.
- Exit codes of `summary`:
  - 0 — success, at least one line in the period.
  - 1 — bad arguments: malformed day, `<from>` after `<to>`, unknown option or command, a third positional, `--project` without a value. Usage on stderr.
  - 2 — no line in the period (after `--project`). stderr: `No line in the journal from <from> to <to>[ for <project>].`, stdout empty.

Journal, `<claude dir>/action-audit/<YYYY-MM>.jsonl`, one object per line, fields in this order:

```json
{"v":1,"at":"2026-11-01T09:12:03.120+01:00","project":"<claude-config>","session":"0458abfe-756c-49a9-b8d4-53143c649af9","kind":"call","agent":"storyman","verb":"update","target":"action-audit","launcher":"user","run":null,"agentId":"a7c34f1c1992d04af"}
```

- `kind`: `call` (an Agent call), `message` (a SendMessage), `write` (a direct write), `relaunch` (a one-word turn).
- `agent`: the workflow agent; for `write` the write kind (`resolution`, `status-line`, `progress-block`, `roadmap-item`, `unknown`); for `relaunch` the word.
- `verb`: a verb of the agent's table; for `write` `edit` or `shell`; `null` for `relaunch`.
- `target`: a path or a feature slug matched by the target pattern, else `null`.
- `launcher`: `user`, `main agent`, `boss`, or the workflow agent that chained the action.
- `run`: the agentId of the boss run the action belongs to, else `null`. `agentId`: the launched or messaged agent, `null` for `write` and `relaunch`.

Stdout of `summary`, `<…>` being placeholders, a section omitted when empty, rows sorted by count descending then name:

```md
# Action audit — 2026-11-01 to 2026-11-03

Project: all
Actions: 42 — user 12, main agent 18, boss 8, workflow agents 4 · user or main agent: 30 (71 %) · in a boss run: 11

## Agent calls and messages

- storyman update: 9 — user 2, main agent 6, storyman 1
- tddman create (message): 3 — main agent 3

## Direct writes

- resolution: 5 — edit 1, shell 4

## Relaunch words

- lgtm: 4

Skipped lines: <n>
```

Client code, `<claude-config>/settings.json` — hand-off, Nicolas merges it. Append one group to the existing `UserPromptSubmit` array and add the `PostToolUse` key (absent today); every other hook stays as is:

```json
"UserPromptSubmit": [
  { "hooks": [ { "type": "command", "command": "bash <claude-config>/hooks/notify-start.sh 2>/dev/null || true", "timeout": 10 } ] },
  { "hooks": [ { "type": "command", "command": "bash <claude-config>/hooks/action-audit.sh 2>/dev/null || true", "timeout": 10, "async": true } ] }
],
"PostToolUse": [
  {
    "matcher": "Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash",
    "hooks": [ { "type": "command", "command": "bash <claude-config>/hooks/action-audit.sh 2>/dev/null || true", "timeout": 10, "async": true } ]
  }
]
```

Hook script, `hooks/action-audit.sh` (new, in git, written by the implementation):

```bash
#!/bin/bash
# UserPromptSubmit / PostToolUse hook: appends one action line to the action-audit journal.
exec node "$(dirname "$0")/../code/action-audit/dist/cli.js" hook
```

### library API of package `journal` in app `action-audit` — new

Client code: `src/cli.ts`, packages `hook` and `summary` (types), the Vitest suites, through `src/journal/index.ts`.

Types:

```ts
type WorkflowAgent = 'epicman' | 'storyman' | 'bsman' | 'designman' | 'tddman' | 'codeman' | 'docman'
  | 'archiman' | 'doneman' | 'bulkman' | 'fixman' | 'boss' | 'wkman'
type Launcher = 'user' | 'main agent' | 'boss' | WorkflowAgent

type ActionLine = {
  at: string;          // local ISO instant with offset; its first 10 characters are its day
  project: string;
  session: string;
  kind: 'call' | 'message' | 'write' | 'relaunch';
  launcher: Launcher;
  // … v, agent, verb, target, run, agentId — order and values in §CLI API
}

type Period = { from: string; to: string }   // local days, inclusive
type ReadResult = { lines: ActionLine[]; skipped: number }
```

Interfaces:

```ts
interface Journal {
  /** One write in append mode; a line of 4096 bytes or more is not written. Throws on I/O, the hook catches. */
  append(line: ActionLine): void
  /** Lines whose day falls in the period, in file order; a missing month file reads empty, a malformed line counts in skipped. */
  read(period: Period): Promise<ReadResult>
}
```

The entry also exports `WORKFLOW_AGENTS`, `isWorkflowAgent(name: unknown): name is WorkflowAgent`, `localInstantOf(date: Date): string` (the `at` format), `journalDirOf(env: { CLAUDE_CONFIG_DIR?: string; home: string }): string` and `nodeJournal(dir: string): Journal`.

### library API of package `hook` in app `action-audit` — new

Client code: `src/cli.ts` and the Vitest suites, through `src/hook/index.ts`. The only code that knows Claude Code's field names.

Types:

```ts
type ActionLine, WorkflowAgent   // from package `journal`

type HookEvent = {
  name: 'UserPromptSubmit' | 'PostToolUse';
  session: string;
  cwd: string;
  agentId: string | null;     // null in the main agent
  agentType: string | null;
  // … transcriptPath, tool, input, response, prompt (in memory only)
}

type Named = { agent: WorkflowAgent; verb: string }   // one pair named by a human turn
type AgentMeta = { agentType: string; parentAgentId: string | null }
type Launch = { agent: WorkflowAgent; verb: string; target: string | null }
```

Interfaces:

```ts
interface Hook {
  /** null for an event of another name, a malformed payload, or one outside the handled tools. */
  parseEvent(stdin: string): HookEvent | null
  /** At most one line; mutates the session state only; never throws. */
  handle(event: HookEvent, env: HookEnv): ActionLine | null
}

interface HookEnv {
  now(): Date
  /** Home directory; expands `~` in written paths (R-ACTIONAUDIT-64). */
  home: string
  /** Subagent meta of the event's session; null when absent or unreadable. */
  meta(agentId: string): AgentMeta | null
  /** Nearest ancestor of dir holding `.git`, file or directory; dir itself when none. */
  projectOf(dir: string): string
  /** True when `<project>/features/<slug>` or `<project>/features/*/<slug>` is a directory. */
  isFeature(project: string, slug: string): boolean
  state: SessionState
}

interface SessionState {
  /** Replaces the pairs of the previous human turn. */
  setNamed(pairs: Named[]): void
  /** Takes one pair of that agent, atomically across concurrent hooks; null when none is left. */
  takeNamed(agent: WorkflowAgent): Named | null
  rememberLaunch(agentId: string, launch: Launch): void
  launchOf(agentId: string): Launch | null
}
```

The entry exports `hook: Hook`, the closed sets `VERB_TABLE`, `RELAUNCH_WORDS`, `COMPOUND_DOCUMENTS`, and the Node binding `nodeHookEnv(event: HookEvent, tmpDir: string, options?: NodeHookOptions): HookEnv` with `type NodeHookOptions = { now?: () => Date; home?: string }`, defaulting to the system clock and `os.homedir()`.

### library API of package `summary` in app `action-audit` — new

Client code: `src/cli.ts` and the Vitest suites, through `src/summary/index.ts`.

```ts
type ActionLine, Period, ReadResult   // from package `journal`

type Summary = {
  period: Period;
  project: string | null;
  total: number;
  byLauncher: Record<'user' | 'main agent' | 'boss' | 'workflow agents', number>;
  // … inBossRun, calls, writes, relaunches, skipped
}

interface Summarizer {
  /** Keeps the lines of the project when given; total 0 means no line, never "zero actions". */
  summarize(read: ReadResult, period: Period, project: string | null): Summary
  render(summary: Summary): string
}
```

The entry exports `summarizer: Summarizer`.

Client code, in `src/cli.ts`:

```ts
import { hook, nodeHookEnv } from './hook/index.js'
import { journalDirOf, nodeJournal } from './journal/index.js'
import { summarizer } from './summary/index.js'

const event = hook.parseEvent(await cli.stdin())
const line = event && hook.handle(event, nodeHookEnv(event, cli.tmpDir))
if (line) nodeJournal(journalDirOf(cli.env)).append(line)

const summary = summarizer.summarize(await nodeJournal(dir).read(period), period, project)
```

## Technical Constraints

- Toolchain of `code/bulker/`: Node 20.11 or later (22.18 installed, through nvm), ESM, TypeScript strict with bulker's `tsconfig.json`, Vite library build to `dist/` with `dist/cli.js` carrying the shebang, Vitest. Same install path: `npm install`, `npm run build`, `npm install -g .` for `summary`. The hook calls `dist/cli.js` by its path through `hooks/action-audit.sh`, so it needs no global install; `node` comes from the PATH Claude Code inherits.
- No runtime dependency: `node:fs`, `node:path`, `node:os`, `node:readline` only. The hook spawns no child process and opens no network connection.
- Never block, never slow down: the hook is registered `"async": true`, so Claude Code does not wait for it and ignores its result. Any exception is caught in `main`: exit 0, nothing written. stdout and stderr stay empty, since an async hook's output can reach the next turn as context.
- Volume: every Bash call, subagents included, spawns the hook; an event outside the handled cases exits before any file access. Startup cost about 40 ms of CPU, off the call path.
- Concurrency: parallel agent launches run parallel hooks. The journal append is a single `write` on a descriptor opened with `'a'` (O_APPEND), the line under 4096 bytes, so concurrent lines never interleave on a local macOS or Linux file system; Windows offers no such guarantee and is accepted. The session state uses one file per item, never a shared JSON rewritten in place: `takeNamed` is an `unlink` that only one process wins.
- Session state: `<os.tmpdir()>/action-audit/<session>/named/<seq>.<agent>.<verb>` (empty files, `seq` keeping the prompt order) and `agents/<agentId>` (JSON `Launch`). File names and contents come from closed sets, ids and matched targets only. Left to the OS tmp cleanup, as the notify hooks do.
- Undocumented formats, owned by Anthropic, observed with Claude Code 2.1.316 on 2026-11-01; every field name lives in package `hook`:
  - common input: `session_id`, `transcript_path`, `cwd`, `hook_event_name`; `agent_id` and `agent_type` inside a subagent only. UserPromptSubmit: `prompt`. PostToolUse: `tool_name`, `tool_input`, `tool_response`.
  - Agent: `tool_input.subagent_type` (absent means `general-purpose`), `tool_input.prompt`; `tool_response.agentId`, `tool_response.status` (`async_launched` for a background launch). SendMessage: `tool_input.to`. AskUserQuestion: `tool_response.answers`, question text to answer text. Edit: `file_path`, `old_string`, `new_string`; MultiEdit: `file_path`, `edits[]`; Write: `file_path`, `content`; Bash: `command`.
  - subagent meta: `<dirname(transcript_path)>/<session_id>/subagents/agent-<agentId>.meta.json`, fields `agentType`, `parentAgentId` (absent at depth 1), `spawnDepth`.
- PostToolUse fires only after success: a call refused at the permission prompt or failing before it runs produces no event, hence no line, with no code. A foreground Agent call fires at its end; all 499 Agent calls in this machine's transcripts returned `async_launched`, so the event fires at launch in practice (OQ-ACTIONAUDIT-12).
- Time: `at` is built from the local `Date` getters plus the offset (`2026-11-01T09:12:03.120+01:00`); the summary reads the day as its first 10 characters, never re-zoned.
- Privacy: prompts, messages, commands, answers and file contents stay in memory. Test fixtures are synthetic events built on the shapes above, never a copy of a real transcript.

## Requirements

Hook, `action-audit hook`:

- R-ACTIONAUDIT-01: The hook reads one event on stdin, appends at most one line, writes nothing on stdout or stderr, and exits 0 whatever happens: malformed input, missing meta, unwritable journal or state.
- R-ACTIONAUDIT-02: Handled: UserPromptSubmit; PostToolUse of Agent, SendMessage, AskUserQuestion, Edit, Write, MultiEdit, Bash. Any other event or tool gives no line and no state change.
- R-ACTIONAUDIT-03: No prompt, message, command, answer or file text reaches the journal or the session state: every value is a closed-set word, an id, a timestamp, the project, or a target.
- R-ACTIONAUDIT-04: `project` is the nearest ancestor of the event's `cwd`, itself included, holding a `.git` file or directory, else the `cwd`: a worktree, whose `.git` is a file, is its own project (OQ-ACTIONAUDIT-14).
- R-ACTIONAUDIT-05: `at` is the local time of the event (OQ-ACTIONAUDIT-12).

Agent calls and messages:

- R-ACTIONAUDIT-21: A PostToolUse of Agent is a `call` line when `subagent_type` is a workflow agent and `tool_response` names an `agentId`; `agent` is that type, `agentId` that id. A utility type, or no `agentId`, gives no line.
- R-ACTIONAUDIT-22: The verb is the first of the first four words of the prompt's first line, lowercased, punctuation stripped, found in the agent's table; else `create`, the UL verb of `<agent> <target>`. Table: epicman `update`, `done`; storyman `update`, `submit`, `done`, `ready`, with `refine` read `update` and `land` read `submit`; designman `update`; bulkman `resolve`, with `refresh` read `create`; fixman `reopen`, with `capture` read `create`; wkman `close`, with `open` read `create`; the other agents `create` only.
- R-ACTIONAUDIT-23: The target is the first of the first six words of the prompt's first line that is a path (starting with `/`, `~/`, `./` or `../`, or ending with `.md`, characters `[A-Za-z0-9._~/@-]` only) or a lowercase slug `[a-z0-9-]+` for which `isFeature` holds; else `null`.
- R-ACTIONAUDIT-24: Each `call` line records its `Launch` under its `agentId` in the session state.
- R-ACTIONAUDIT-25: A PostToolUse of SendMessage is a `message` line when `to` resolves to a workflow agent: through `launchOf`, which gives agent, verb and target; else through `meta`, which gives the agent, verb `create`, target `null`. `agentId` is `to`. Unresolved or utility: no line.

Launcher:

- R-ACTIONAUDIT-41: A main-agent event (no `agent_id`) has launcher `user` when `takeNamed` returns a pair of the line's agent, else `main agent`; a taken pair is never reused. When the call reads `create` and the pair carries another verb, the line takes the pair's verb.
- R-ACTIONAUDIT-42: Each human UserPromptSubmit, and each AskUserQuestion answer of the main agent, replaces the pairs (`setNamed`) with every whole-word occurrence of a workflow agent name in its text, in order, with the next word read through the table, else `create`. `wk` as the first word names wkman: `wk close` reads `close`, any other `wk` reads `create`.
- R-ACTIONAUDIT-43: A UserPromptSubmit carrying the re-entry markers of a background completion (`<task-notification>`, `SYSTEM NOTIFICATION`, `background-task event`, as `notify-start.sh` reads them) is not a human turn: no line, pairs kept.
- R-ACTIONAUDIT-44: A subagent event (`agent_id` present) walks the chain: the calling subagent, then its ancestors through `meta(...).parentAgentId`, at most 8 steps, stopping at a missing meta. The launcher is the nearest workflow agent of the chain, `boss` when it is boss, `main agent` when there is none; a utility agent is skipped, never a launcher. `run` is the agentId of the nearest boss of the chain.
- R-ACTIONAUDIT-45: A `call` line launching boss carries its own `agentId` as `run`; a main-agent line otherwise carries `run: null`.

Direct writes:

- R-ACTIONAUDIT-61: A direct write is a main-agent event only; inside a subagent, Edit, Write, MultiEdit and Bash give no line. Compound documents: a basename ending with `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md` or `.bulk.md`, or equal to `ROADMAP.md`. `ubiquitous-language.md` is not one.
- R-ACTIONAUDIT-62: Edit and MultiEdit, verb `edit`, kind by the first match in order: `resolution` when the new text holds a `- Resolution:` line with a value that the old text lacks; `status-line` when it holds a `**Status:**` or `**Status :**` line the old text lacks; `progress-block` when it holds `## Progress` or a gauge cell (`█`, `░`); `roadmap-item` for any edit of `ROADMAP.md`. No match: no line. Write, verb `edit`: `roadmap-item` on `ROADMAP.md`, `unknown` elsewhere.
- R-ACTIONAUDIT-63: Bash, verb `shell`: a write when a Compound document path is the operand of `>`, `>>` or `tee`, the destination of `cp` or `mv`, or an argument of a command carrying `sed -i` or `perl -i`; a command whose first word is `git` is never a write. Kind from the command text, same order: a `Resolution:` followed by a value; a `Status:` or `Status :` field, asterisks and backslashes ignored; `Progress` or a gauge cell; `ROADMAP.md` as the written path; else `unknown`.
- R-ACTIONAUDIT-64: One line per event: the first written Compound path is the target, `~` expanded and a relative path resolved against the `cwd`; the launcher is `main agent`.

Relaunch words:

- R-ACTIONAUDIT-81: A human UserPromptSubmit whose prompt, trimmed, lowercased, trailing `.` and `!` stripped, is one word of `RELAUNCH_WORDS` gives a `relaunch` line: `agent` the word, `verb` and `target` `null`, launcher `user`. Set: `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `continue`, `go`, `ok`, `oui`, `yes` (OQ-ACTIONAUDIT-13). Any other prompt gives no line; a slash command is never a relaunch.

Journal:

- R-ACTIONAUDIT-101: The journal is `<claude dir>/action-audit/<YYYY-MM>.jsonl`, the month of `at`, the directory created on first append; it holds every session of every project. The root `.gitignore` already excludes it.
- R-ACTIONAUDIT-102: A line is one JSON object, `v: 1`, fields in the order of §CLI API, `\n`-terminated, written by one `write` in append mode.

Summary:

- R-ACTIONAUDIT-121: `summary` parses its arguments and maps outcomes to the exit codes of §CLI API; `read` opens only the month files the period covers.
- R-ACTIONAUDIT-122: A line belongs to the period when its day (first 10 characters of `at`) is between `<from>` and `<to>`; `--project` keeps the lines whose `project` equals the resolved path.
- R-ACTIONAUDIT-123: The header counts actions by launcher (`user`, `main agent`, `boss`, workflow agents together), the share of `user` and `main agent` as a floored percentage of all actions, and the actions with a `run`. Sections: agent and verb for `call`, `(message)` suffixed for `message`, each row split by launcher; write kind for `write`, split by `edit` and `shell`; word for `relaunch`. Skipped lines are reported when there are any.
- R-ACTIONAUDIT-124: The summary carries counts only: no paperwork label, verdict or ratio of its own.
- R-ACTIONAUDIT-125: A period with no kept line exits 2 with its stderr message; it never prints a summary with zero actions.

App:

- R-ACTIONAUDIT-141: The app lives in `code/action-audit/` with its own `package.json` (`@robusta/action-audit`, bin `action-audit`), packages `src/journal/`, `src/hook/`, `src/summary/`, `src/cli.ts` exporting `main(cli: Cli): Promise<number>` and `src/bin.ts` binding it to the process, after bulker's `Cli` pattern, extended with `stdin()`, `env`, `tmpDir` and `now`.
- R-ACTIONAUDIT-142: `hooks/action-audit.sh` is the only entry Claude Code calls, as written in §CLI API.
- R-ACTIONAUDIT-143: The registration snippet of §CLI API is handed to Nicolas, who merges it into `<claude-config>/settings.json`; no agent writes that file. No CLAUDE.md change.

## Acceptance Criteria

- AC-ACTIONAUDIT-1 : Given un appel d'agent du workflow ou un message de suite à un agent déjà lancé, dans n'importe quel projet, When il a lieu, Then une ligne est ajoutée au journal à ce moment-là, avec horodatage, projet, session, agent, verbe, cible et lanceur, sans texte de prompt.
- AC-ACTIONAUDIT-2 : Given une action, When on lit sa ligne, Then elle porte un seul lanceur parmi utilisateur, agent principal, boss ou agent du workflow, et dans ce dernier cas l'agent qui l'a enchaînée est nommé ; dans un run de boss (boss → `storyman submit` → docman), docman a storyman pour lanceur et se rattache au run de boss.
- AC-ACTIONAUDIT-8 : Given une Resolution, une ligne Status, un bloc Progress ou un item de ROADMAP écrit par l'agent principal, par l'outil d'édition ou par commande shell, When l'écriture a lieu, Then une ligne la journalise avec son type d'écriture et le fichier visé.
- AC-ACTIONAUDIT-9 : Given un tour de Nicolas fait d'un seul mot qui relance une étape (lgtm, lfg, commit…), When il est envoyé, Then une ligne le journalise avec ce mot, lanceur utilisateur.
- AC-ACTIONAUDIT-10 : Given le journal d'un jour ou d'une période, optionnellement d'un projet, When Nicolas lance le résumé, Then il voit le nombre d'actions par agent et verbe, par type d'écriture et par mot de relance, et la part lancée par l'utilisateur ou l'agent principal, sans aucun verdict de paperasse.
- AC-ACTIONAUDIT-11 : Given les cas limites métier, When on les rejoue, Then un agent utilitaire n'est jamais une action, même appelé par un agent du workflow ; un appel refusé ou interrompu avant de tourner n'est pas une action ; un prompt qui nomme deux actions donne deux lignes lancées par l'utilisateur ; `refine` se lit `update` et `land` se lit `submit` ; une édition du glossaire qui contient le mot Resolution n'est pas une écriture de Resolution ; une période sans aucune ligne est annoncée comme telle, jamais comme zéro action.

Edge cases to test:

- An Explore launched by designman gives no line; a storyman launched by that Explore has launcher designman.
- An Agent call whose response names no agent (interrupted) gives no line.
- One prompt naming `bulkman resolve` then `storyman update` gives two lines with launcher user; a third `storyman update` the main agent chains after them has launcher main agent.
- An AskUserQuestion answer naming `designman update`, followed by that call, gives launcher user.
- A background completion re-entering as a prompt between a user prompt and its call keeps the user launcher.
- `storyman refine x` reads `storyman update`, `storyman land x` reads `storyman submit`, `wk close x` reads `wkman close`.
- boss → `storyman submit` → docman: docman has launcher storyman and the run of boss; the boss line carries its own agentId as run.
- A SendMessage to a running tddman is a `message` line with tddman's launch verb; one to a running Explore gives no line.
- An Edit of `ubiquitous-language.md` adding a `Resolution:` definition, and an Edit of a story body naming the word Resolution without a field line, give no line.
- A Resolution written by `sed -i` and a ROADMAP item written by `cat >> ROADMAP.md` give `write` lines of kinds `resolution` and `roadmap-item`, verb shell; a `grep` on a story gives none.
- A shell write on a story whose kind cannot be read gives a `write` line of kind `unknown`, never nothing.
- An Edit by a subagent on a story gives no line.
- `LGTM.` is a relaunch `lgtm`; `lgtm merci` gives no line.
- A session in the worktree `<home>/.herdr/worktrees/mm/epic-swaap` is logged under that path, not under `<home>/code/mm`.
- Actions at 23:59 and 00:01 local fall on two days; a one-day summary keeps only its own.
- A period with no line, or none for the given project, exits 2 with its message.

## Dependencies

- Depends on: nothing.
- Hand-off: the journal fills only once Nicolas merges the snippet of §CLI API into `<claude-config>/settings.json`.
- Starting point of: batch-preparation, through what Nicolas learns reading the journal; no code dependency.

## Open Questions & Gaps

- OQ-ACTIONAUDIT-12: Stamp a foreground agent call when its PostToolUse fires, at its end, or add a launch marker through PreToolUse?
- Proposition: the PostToolUse time, no marker.
- Rationale: all 499 Agent calls observed on this machine returned `async_launched`, so the event already fires at launch, and a marker doubles the hook processes and leaves orphans on refused calls.
- Resolution: lgtm (designman)

- OQ-ACTIONAUDIT-13: Which one-word turns count as relaunch words: a closed list, or any single word?
- Proposition: the closed list `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `continue`, `go`, `ok`, `oui`, `yes`, taken from the frequent one-word prompts of `history.jsonl` and the CLAUDE.md slang.
- Rationale: any other single word would be free text written to the journal.
- Resolution: lgtm (designman)

- OQ-ACTIONAUDIT-14: Is the project the raw working directory of the event, or its git root?
- Proposition: the nearest ancestor holding `.git`, else the working directory.
- Rationale: a `cd` in the main session moves the working directory into a subfolder, while a worktree keeps its own `.git` file and stays its own project.
- Resolution: lgtm (designman)

- OQ-ACTIONAUDIT-15: Does a user prompt naming an agent make its next call user-launched whatever verb the call carries?
- Proposition: yes, matched on the agent alone, one call per naming, the prompt's verb used when the call reads none.
- Rationale: the main agent rewords its prompts, so a verb match would turn real user launches into main-agent ones.
- Resolution: lgtm (designman)
