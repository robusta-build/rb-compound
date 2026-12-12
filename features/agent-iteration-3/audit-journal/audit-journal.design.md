---
feature: audit-journal
infix: AUDITJOURNAL
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'aed92fb'
sources: '[story](audit-journal.story.md), [brainstorm](audit-journal.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: audit-journal, the `rbc-audit/` journal behind a `rbc.yaml` key

Status note: validated by boss atw

## Goal

`rbc hook --audit`, registered `async` on four events, appends one JSON line per action or interruption to `${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl` when the `rbc.yaml` of the event's project root turns the audit on, and returns at once otherwise. A new package `internal/audit` owns the file format; package `internal/hook` stays the only code that knows Claude Code's payload fields. The why lives in the [story](audit-journal.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks/hooks.json)'
  user = external 'Nicolas (rbc.yaml)'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  internalHook = package 'internal/hook' {
    #modified
  }
  internalAudit = package 'internal/audit' {
    #new
  }
  internalConfig = package 'internal/config' {
    #modified
  }
  claudeCode -> cmdRbc 'CLI'
  user -> cmdRbc 'CLI'
  cmdRbc -> internalHook 'library'
  cmdRbc -> internalAudit 'library'
  cmdRbc -> internalConfig 'library'
  internalHook -> internalAudit 'library'
  internalHook -> internalConfig 'library'
}
```

Dependencies go one way: `internal/audit` imports neither `internal/hook` nor `internal/config`. `internal/config` is the `rbc.yaml` package of the story [project-config](../project-config/project-config.story.md); its real name is that design's, this design only adds the `audit` key to it.

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code through `hooks/hooks.json`; Nicolas through `rbc config` and his own tools on the JSONL.

```
rbc hook --audit     stdin: one hook event (UserPromptSubmit | PostToolUse | Notification | Stop)
                     stdout: none   stderr: none   exit: 0 always
                     appends 0..n lines to ${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl when the audit is on
rbc hook             unchanged: without --audit, today's dispatch (SessionStart, guards, refusal journal)
rbc config check [<project path>]   + key `audit`: true | false; another value → exit 1, one line naming `audit` and the value
rbc config show  [<project path>]   + one line: `audit`, its effective value, its source (rbc.yaml | default)
rbc config get audit [<project path>]   stdout: true | false, the effective value
```

`rbc.yaml`, top-level key:

```yaml
audit: true     # boolean; absent or false: off
```

Journal line, fields in this order, an absent value written `null`:

```json
{"v":"0.1.0-rc.3","at":"2026-12-12T10:41:07.512+01:00","project":"/home/me/code/shop","session":"0458abfe-756c-49a9-b8d4-53143c649af9","kind":"git","agent":"commit","verb":null,"target":null,"feature":null,"launcher":"rbc:boss","run":"a7c34f1c1992d04af","agentId":null}
```

- `kind`: closed list of nine, `call`, `message`, `write`, `relaunch`, `git`, `bulker`, `stop`, `question`, `permission`.
- `agent`: the called agent or the messaged recipient as received; the write kind for `write`; the word for `relaunch`; the operation for `git`; the mode for `bulker`; `null` for `stop`, `question`, `permission`.
- `verb`: the routine verb of a `call`, `edit` for a `write`, else `null`. `target`: a slug naming a folder `features/<slug>` or `features/*/<slug>` of the project, or a Compound document path, else `null`.
- `launcher`, `run`, `feature`: per R-AUDITJOURNAL-48.

Registration, client code in `hooks/hooks.json`. Every existing entry stays as is, the harness `Stop` entry stays synchronous:

```json
"UserPromptSubmit": [ { "hooks": [ { "type": "command", "command": "${CLAUDE_PLUGIN_ROOT}/go/bin/rbc", "args": ["hook", "--audit"], "async": true, "timeout": 10 } ] } ],
"PostToolUse": [ { "matcher": "Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash|PowerShell", "hooks": [ <same command> ] } ],
"Notification": [ { "matcher": "permission_prompt", "hooks": [ <same command> ] } ],
"Stop": [ <existing harness entry>, { "hooks": [ <same command> ] } ]
```

- library API of package `internal/audit` in module `go` — new

Client code: packages `internal/hook` and `cmd/rbc`.

Types:

```ts
type Kind = 'call' | 'message' | 'write' | 'relaunch' | 'git' | 'bulker' | 'stop' | 'question' | 'permission'

type Line = {
  kind: Kind;
  at: Date;               // written local ISO 8601, milliseconds and offset; its month names the file
  project: string;        // "" outside any repository
  agent: string | null;
  launcher: string;
  // … session, verb, target, feature, run, agentId; v is set by the journal
}
```

Interfaces:

```ts
interface Journal {
  /** One append-mode write of one `\n`-terminated JSON object; creates rbc-audit/ and the month file when absent.
      Throws ErrTooLong for a line of 4096 bytes or more, an I/O error otherwise; writes nothing then. */
  append(line: Line): void
}
```

The entry also exports `open(dataDir: string, version: string): Journal` (no I/O until the first `append`) and `RelaunchWords` (`lgtm`, `lfg`, `commit`, `ok`), the only relaunch list in Go.

- library API of package `internal/hook` in module `go` — modified

Client code: `cmd/rbc`.

Types:

```ts
type Journal, Config   // from internal/audit, internal/config

type Deps = {
  Audit: ((dataDir: string, version: string) => Journal) | null;   // new; null: nothing journaled
  AuditConfig: (dir: string) => Config;   // new; config.Load of the project root (R-AUDITJOURNAL-02); throws on an invalid rbc.yaml
  Version: string;                        // new; the RB Compound version (story version-key)
  // … Env, Executable, Draw, Open, Reports, Journal, Now, Config: unchanged
}
```

Interfaces:

```ts
interface Hook {
  /** Exported, called by cmd/rbc. Reads stdin once. Audit off, rbc.yaml invalid, CLAUDE_PLUGIN_DATA unset, unknown event or any failure: nothing written.
      Always 0, nothing on stdout or stderr. Runs no guard and no SessionStart. */
  RunAudit(stdio: Stdio, deps: Deps): 0
  Run(stdio: Stdio, deps: Deps): number   // unchanged
}
```

Client code, in `cmd/rbc/hook.go`:

```ts
import { hook } from 'internal/hook'
import { audit } from 'internal/audit'
import { config } from 'internal/config'
import { rbcversion } from 'internal/rbcversion'

if (args.includes('--audit'))
  return hook.RunAudit(stdio, { Env, Now, Audit: audit.Open, AuditConfig: config.Load, Version: rbcversion.Current() })
return hook.Run(stdio, deps)
```

- library API of package `internal/config` in module `go` — modified

Client code: `internal/hook`, `cmd/rbc` (`rbc config show`, `rbc config get`, `rbc harness write`).

Types:

```ts
type Value   // unchanged: key, source, value
type Config = {
  Audit: boolean | null;   // new; Go *bool, a pointer override like the other keys; null: absent, the audit is off
  // … Agents, Settings, Delivery, Budgets, Replay, Stories: unchanged
}
```

Interfaces:

```ts
interface ConfigValues {
  /** The effective switch: `false` with source `default` when Audit is null, else its value with source `rbc.yaml`. */
  AuditValues(c: Config): Value
}
```

`rbc config show` prints `AuditValues` among the effective values; `rbc config get audit` prints its value.

- A value of `audit` other than a YAML `true` or `false` is the error of an invalid value of project-config, naming `audit` and the value; the file is then never applied, audit included.

## Technical Constraints

- Go 1.23, no new dependency: `go.yaml.in/yaml/v3` is already in `go.mod`.
- `async: true`: Claude Code neither waits for the process nor reads its output; the `timeout` of 10 s still kills it. The cost of the off path is one process start per prompt, per matched tool call, per permission prompt and per Stop, in every project: read stdin, walk up from the event `cwd` to the nearest `.git` by `stat`, read its `rbc.yaml`, exit. No git call, no cache, no folder touched before the key reads `true`.
- `${CLAUDE_PLUGIN_DATA}` is per plugin install: a session run with a local `--plugin-dir` writes under another data folder than the marketplace install. One journal per install, all projects mixed.
- Appends: one `O_APPEND` write per line, below 4096 bytes, no lock. macOS and Linux append such writes whole to a local file; on Windows Go opens with `FILE_APPEND_DATA`, same guarantee.
- PostToolUse fires only on a successful tool call; PostToolUseFailure is not registered, so a failed `git commit` writes nothing. A command run with `run_in_background` has no known outcome: no line.
- Stop fires for the main agent only (a subagent fires SubagentStop, not registered for the audit) and not on Escape.
- Payload fields read by package `internal/hook` only: `hook_event_name`, `session_id`, `cwd`, `agent_id`, `agent_type`, `prompt`, `tool_name`, `tool_input`, `tool_response`, `notification_type`. Prompt, command, commit message, message body and edit text stay in memory.
- Git and `rbc bulker` segments are read with the shell reader of the push guard (`shell.go`), bash and PowerShell dialects; the command word comes after variable assignments and a leading `rtk`.
- A panic inside `RunAudit` is recovered: exit 0.

## Requirements

Switch:

- R-AUDITJOURNAL-01: `rbc hook --audit` reads one event on stdin, writes nothing on stdout or stderr and exits 0 whatever happens.
- R-AUDITJOURNAL-02: The audit is on only when the `rbc.yaml` of the event's project root is valid and holds `audit: true`, read at every event, no cache. The project root is the nearest ancestor of the event `cwd` holding `.git`, found by a `stat` walk without git call, else the `cwd` itself, as project-config reads it. No file, an empty file, `audit` absent or `false`, or an invalid file: off.
- R-AUDITJOURNAL-03: Off, or `${CLAUDE_PLUGIN_DATA}` unset or empty: no line, no file, no folder, no git call.
- R-AUDITJOURNAL-04: `rbc hook` without `--audit` keeps today's dispatch; with `--audit` it runs no guard and no SessionStart.

Journal:

- R-AUDITJOURNAL-21: The journal is `${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl`, the month of the line's local `at`; the folder and the month file are created by their first line, never before. The folder holds month files only.
- R-AUDITJOURNAL-22: One JSON object per line, fields `v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId` in that order, one append write; a line of 4096 bytes or more is not written.
- R-AUDITJOURNAL-23: `v` is the RB Compound version of the executable, as story [version-key](../version-key/version-key.story.md) defines it (`0.1.0-rc.3`, `0.0.0-dev` outside a tag). The journal has no format version of its own.
- R-AUDITJOURNAL-24: `project` is the nearest ancestor of the line's directory holding `.git`, file or directory, so a worktree gives its own root; `""` when none. The line's directory is the command directory for `git` and `bulker` (leading `cd`, `git -C`, read as the push guard reads them), else the event `cwd`.
- R-AUDITJOURNAL-25: A failed write (folder or file not writable, disk full, line too long) is dropped: no retry, no output, exit 0.
- R-AUDITJOURNAL-26: The hook never reads, writes or moves `~/.claude/action-audit/`, `.harness-state.json`, `.harness-reports/` or `.harness-denied.jsonl`.

Lines:

- R-AUDITJOURNAL-41: `call`: a PostToolUse of `Agent` gives one line. `agent` is `subagent_type` as received (`rbc:designman`, `Explore`, a name absent from the current list). `verb` is read on the first prompt line naming the agent: a verb of the glossary's §Workflow verbs (`update`, `resolve`, `submit`, `done`, `prepare`, `reopen`, aliases `refine` → `update`, `land` → `submit`, `refresh` → `create`), else `create` when the line names a target, else `null`. `target` is the plain word after it when `<project>/features/<slug>` or `<project>/features/*/<slug>` is a folder, or when it is a Compound document path; any other word is no target. `agentId` comes from `tool_response` when present.
- R-AUDITJOURNAL-42: `message`: a PostToolUse of `SendMessage` gives one line, `agent` the recipient (`to`) as received.
- R-AUDITJOURNAL-43: `write`: a PostToolUse of `Edit`, `Write` or `MultiEdit` from the main agent (no `agent_id`) on a `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md`, `.fix.md` or `.bulk.md` gives one line, `verb` `edit`, `target` the path. `agent` is the write kind: `resolution` when the edit deletes an `- Answer:` line, `status-line` when it touches the `status`, `statusDate` or `commit` key, `progress-block` when it touches `## Progress`, else `unknown`. A subagent's write gives none.
- R-AUDITJOURNAL-44: `relaunch`: a UserPromptSubmit whose prompt, trimmed of surrounding whitespace and lowercased, equals a word of `RelaunchWords` gives one line, `agent` that word. Any other prompt gives none: `lgtm merci`, `ok.`, a slash command.
- R-AUDITJOURNAL-45: `git`: one line per segment of a PostToolUse `Bash` or `PowerShell` command: `git commit` (`--amend` included) → `commit`; `git push` → `push`; `git merge` except `--abort`, `--quit` → `merge`; `gh pr create`, `glab mr create` → `pr`; `git worktree add` → `worktree-add`; `git worktree remove` → `worktree-remove`. `--dry-run`, or `-n` for push, gives none; every other subcommand gives none.
- R-AUDITJOURNAL-46: `bulker`: one line per segment running `rbc bulker`: mode `resolve` when the first positional is `resolve`, else `gather` (`refresh` included); none with `--dry-run`, `--help`, `-h`, `--version` or no target. `target` is the folder name of the target, the folder of a `.epic.md` or `.bulk.md` file.
- R-AUDITJOURNAL-47: `stop`: a Stop gives one line. `question`: a PostToolUse of `AskUserQuestion` gives one line per call. `permission`: a Notification of type `permission_prompt` gives one line; another type gives none. A Stop the ATW guard sends back, or one a background re-entry follows, still gives a `stop` line.
- R-AUDITJOURNAL-48: Each line is built from its event alone, no per-session state: `git`, `relaunch`, `stop`, `question` and `permission` lines carry `feature` `null`. `launcher`: `user` for `relaunch`; `agent_type` as received when the event carries an `agent_id`; else `main agent`. `run`: the `agent_id` when `agent_type` is `rbc:boss`, else `null`. `feature`: from the line's own target, a story, brainstorm, design or fix path giving its folder name, a slug giving itself when `<project>/features/<slug>` or `<project>/features/*/<slug>` is a folder without `.epic.md`; else `null`. `session`: `session_id`.

Privacy:

- R-AUDITJOURNAL-61: No line holds prompt text, command text, a commit message, a message body, a question or its answer, or edited text: only closed-set words, agent names as received, slugs, Compound document paths, ids and instants.

Configuration:

- R-AUDITJOURNAL-81: `rbc.yaml` takes a top-level key `audit`, YAML boolean, default `false`.
- R-AUDITJOURNAL-82: `rbc config check` exits non-zero on a value of `audit` other than `true` or `false`, naming the key and the value; `rbc config show` prints its effective value and its source, `rbc.yaml` or `default`; `rbc config get audit` prints its effective value.

Registration:

- R-AUDITJOURNAL-101: `hooks/hooks.json` registers `rbc hook --audit`, `async`, timeout 10, on UserPromptSubmit, on PostToolUse with matcher `Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash|PowerShell`, on Notification with matcher `permission_prompt`, and as a second Stop entry; the existing entries do not change.

## Acceptance Criteria

- AC-AUDITJOURNAL-1 : Given un projet sans `rbc.yaml` ou dont la clé d'audit est absente ou fausse, When une session tourne, Then aucune ligne n'est écrite pour ce projet, aucun fichier n'est créé et `rbc hook` rend la main aussitôt sur UserPromptSubmit, PostToolUse et Notification; si `rbc.yaml` active l'audit en cours de session, l'événement suivant est journalisé sans redémarrage; avec l'audit activé dans le projet A et coupé dans le projet B, une session de B n'ajoute aucune ligne.
- AC-AUDITJOURNAL-2 : Given la clé d'audit activée, When le premier événement journalisé survient, Then `rbc-audit/` du dossier de données du plugin est créé avec la première ligne; tant qu'aucun projet n'a journalisé, le dossier n'existe pas; la première ligne d'un nouveau mois crée `<AAAA-MM>.jsonl` dans le dossier existant.
- AC-AUDITJOURNAL-3 : Given l'audit activé, When une session enchaîne appels d'agents, messages, écritures directes sur un document Compound, relances d'un mot, opérations git et appels de `rbc bulker`, Then une ligne par action porte le `kind` correspondant et le nom courant de l'agent.
- AC-AUDITJOURNAL-4 : Given l'audit activé, When la session s'arrête, pose une question ou attend une permission, Then une ligne de kind `stop`, `question` ou `permission` est écrite.
- AC-AUDITJOURNAL-5 : Given l'audit activé, When n'importe quel événement est journalisé, Then la ligne ne contient ni texte de prompt, ni message de commit, ni commande; un prompt `lgtm` suivi d'un texte n'est pas un `relaunch` et son texte n'est jamais gardé.
- AC-AUDITJOURNAL-6 : Given `rbc config check` de la story `project-config`, When la clé d'audit porte une valeur invalide, Then la commande sort non nulle et nomme la clé et la valeur; `rbc config show` donne sa valeur effective et sa source.
- AC-AUDITJOURNAL-7 : Given les cas limites, When ils sont rejoués, Then le hook reste `async` et un échec d'écriture ne bloque ni ne dégrade la session; deux sessions de deux projets qui écrivent en même temps laissent chaque ligne entière; `${CLAUDE_PLUGIN_DATA}` absent ou non inscriptible n'écrit rien et le hook sort 0; un projet sans `.git` écrit un `project` vide plutôt que d'échouer; dans un worktree git (`.git` est un fichier), `project` est la racine du worktree; un agent absent de la liste courante est écrit sous son nom reçu; les fichiers `.harness-state.json`, `.harness-reports/` et `.harness-denied.jsonl` restent à leur place; l'ancien journal `~/.claude/action-audit/` n'est ni lu ni modifié.

Edge cases to test:

- `rbc.yaml` turned on between two events of one session: the second event writes a line.
- An invalid `rbc.yaml` that also says `audit: true`: no line.
- Two projects writing the same month file in parallel: every line parses whole.
- A first line on the first day of a month creates the new month file beside the previous one.
- `lgtm merci`, `LGTM`, ` ok ` and `ok.`: only `LGTM` and ` ok ` are relaunches.
- `git commit -m "… && git push"` gives one `commit` line, no `push`; `git commit --amend` gives `commit`; `git push --dry-run` and `git merge --abort` give none.
- A commit through `git -C <other repo>` carries that repository as `project`.
- An Edit of a story by `rbc:storyman` gives no `write` line; the same Edit by the main agent gives one.
- A call of an agent absent from the current list (`Explore`, a stale `codeman`) writes its name as received.
- A Notification of type `idle_prompt` gives no line.

## Dependencies

- Depends on: story [project-config](../project-config/project-config.story.md), the `rbc.yaml` reader and `rbc config check|show`; story [version-key](../version-key/version-key.story.md), the version the executable carries.
