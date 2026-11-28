---
lastUpdate: '2026-11-03'
feature: audit-coverage
infix: AUDITCOVERAGE
status: IMPLEMENTED
statusDate: '2026-11-03'
commit: '94d1452'
sources: '[story](audit-coverage.story.md), [brainstorm](audit-coverage.brainstorm.md), [epic](../compound-plugins.epic.md), [origin design](../__done/action-audit/action-audit.design.md)'
---
# Design: audit-coverage, the small workflow steps in the action-audit journal


## Goal

The `action-audit` hook also journals git operations, `bulker` runs, head-word relaunches and interruptions, several lines per event when a shell command chains actions, every line carrying the feature it counts for. `summary` adds per-feature counts and counts per git operation, `bulker` mode and interruption type. The why lives in the [story](audit-coverage.story.md).

This design replaces R-ACTIONAUDIT-01, -02, -81, -102 and -125 of the [origin design](../__done/action-audit/action-audit.design.md); its other requirements stay in force.

## Boundaries

No Compound agent changes. Only app `action-audit` changes; `<claude-config>/settings.json` is never written by an agent, its registration below is a hand-off for Nicolas. Dependencies keep their direction.

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code                          Nicolas
      │ CLI (hook: + Stop,                 │ CLI (summary)
      │ Notification)                      │
      └───────────────┐      ┌─────────────┘
                      ↓      ↓
            src/cli.ts [modified]
          │ library            │ library
          ↓                    ↓
    package `hook`       package `summary`
    [modified]           [modified]
          │ library            │ library
          └─────────┐  ┌───────┘
                    ↓  ↓
             package `journal` [modified]
```

### CLI API of app `action-audit` — modified

Client code: Claude Code through `action-audit hook`; Nicolas through `action-audit summary`.

```
action-audit hook
action-audit summary [<from> [<to>]] [--project <path>]
action-audit --help | --version
```

- `hook`: one event on stdin, zero, one or several lines appended. Nothing on stdout or stderr, exit 0 always, async.
- `summary`: arguments and exit codes 0 and 1 unchanged; exit 2 when the period holds no line of any kind (R-AUDITCOVERAGE-143).

Journal line, `v: 2`, field `feature` after `target`:

```json
{"v":2,"at":"2026-11-03T10:41:07.512+01:00","project":"C:/Users/nicolas.zozol/.claude","session":"0458abfe-756c-49a9-b8d4-53143c649af9","kind":"git","agent":"commit","verb":null,"target":null,"feature":"audit-coverage","launcher":"boss","run":"a7c34f1c1992d04af","agentId":null}
```

- `kind`: + `git`, `bulker`, `interruption`.
- `agent`: for `git` the operation (`commit`, `push`, `merge`, `pr`, `worktree-add`, `worktree-remove`), for `bulker` the mode (`gather`, `resolve`), for `interruption` the type (`stop`, `question`, `permission`).
- `verb`, `agentId`: `null` for the three new kinds. `target`: `null` for `git` and `interruption`, the epic or feature slug for `bulker`.
- `feature`: the feature the line counts for, `null` when none (R-AUDITCOVERAGE-101).

Stdout of `summary`, after the existing header and sections, each new section omitted when empty:

```md
## By feature

- audit-coverage: user 4, main agent 9 · interruptions 6
- action-audit: user 1, main agent 3 · interruptions 2

## Without feature

- user 2, main agent 5 · interruptions 3

## Git operations

- commit: 7 — main agent 5, boss 2

## Bulker runs

- gather: 2 — bulkman 2

## Interruptions

- stop: 14 — main agent 14
- question: 3 — main agent 2, boss 1
```

Client code, `<claude-config>/settings.json` — hand-off, Nicolas merges it. Append one group to the existing `Stop` array, add the `Notification` key (absent today); every other hook stays as is:

```json
"Stop": [
  { "hooks": [ { "type": "command", "command": "bash <claude-config>/hooks/notify-stop.sh 2>/dev/null || true", "timeout": 10 } ] },
  { "hooks": [ { "type": "command", "command": "action-audit hook", "timeout": 10, "async": true } ] }
],
"Notification": [
  { "matcher": "permission_prompt", "hooks": [ { "type": "command", "command": "action-audit hook", "timeout": 10, "async": true } ] }
]
```

### library API of package `journal` in app `action-audit` — modified

Client code: `src/cli.ts`, packages `hook` and `summary`, the Vitest suites, through `src/journal/index.ts`.

Types:

```ts
type WorkflowAgent, Launcher, WriteKind, Period   // unchanged
type GitOperation = 'commit' | 'push' | 'merge' | 'pr' | 'worktree-add' | 'worktree-remove'
type BulkerMode = 'gather' | 'resolve'
type InterruptionType = 'stop' | 'question' | 'permission'
type LineKind = 'call' | 'message' | 'write' | 'relaunch' | 'git' | 'bulker' | 'interruption'   // was ActionKind

type JournalLine = {          // was ActionLine
  v: 1 | 2;                   // written 2; 1 for the lines journaled before this story
  kind: LineKind;
  agent: string;              // + a GitOperation, BulkerMode or InterruptionType
  feature: string | null;     // new
  launcher: Launcher;
  // … at, project, session, verb, target, run, agentId — unchanged
}

type ReadResult = { lines: JournalLine[]; skipped: number }
```

Interfaces:

```ts
interface Journal {
  /** One append-mode write per line; a line of 4096 bytes or more is not written. Throws on I/O, the hook catches. */
  append(line: JournalLine): void
  /** Lines whose day falls in the period; a v1 line comes back with the feature its target names (R-AUDITCOVERAGE-122). */
  read(period: Period): Promise<ReadResult>
}
```

The entry also exports `GIT_OPERATIONS`, `BULKER_MODES`, `INTERRUPTION_TYPES` and `isAction(line: JournalLine): boolean`, false for an `interruption` line only.

### library API of package `hook` in app `action-audit` — modified

Client code: `src/cli.ts` and the Vitest suites, through `src/hook/index.ts`. Still the only code that knows Claude Code's field names.

Types:

```ts
type JournalLine, WorkflowAgent   // from package `journal`

type HookEvent = {
  name: 'UserPromptSubmit' | 'PostToolUse' | 'Stop' | 'Notification';
  agentId: string | null;
  notificationType: string | null;   // new; only `permission_prompt` passes parseEvent
  input: Record<string, unknown>;
  response: unknown;
  // … session, cwd, agentType, transcriptPath, tool, prompt — unchanged
}
```

Interfaces:

```ts
interface Hook {
  /** null for another event, a Stop carrying an agent_id, a Notification of another type, a malformed payload or an unhandled tool. */
  parseEvent(stdin: string): HookEvent | null
  /** One line per recognised action or interruption, in event order; mutates the session state only; never throws. */
  handle(event: HookEvent, env: HookEnv): JournalLine[]
}

interface HookEnv {
  /** The feature a target names, target a slug or an absolute path (R-AUDITCOVERAGE-103); null otherwise. */
  featureOf(project: string, target: string): string | null
  /** The slug of the first `<slug>.epic.md` the directory holds, in name order; null when none or unreadable. */
  epicOf(dir: string): string | null
  // … now, home, meta, projectOf, isFeature, state — unchanged
}

interface SessionState {
  /** Keeps the instant of an end of turn, replacing a held one. */
  holdEndOfTurn(at: string): void
  /** The held instant, once, atomically across concurrent hooks; null when none. */
  takeEndOfTurn(): string | null
  rememberFeature(feature: string): void
  /** The last feature a line of the session carried as its own; null when none. */
  lastFeature(): string | null
  // … setNamed, takeNamed, rememberLaunch, launchOf — unchanged
}
```

The entry also exports `HEAD_WORDS` (new) and `RELAUNCH_WORDS` (gains `rloq`); `hook`, `VERB_TABLE`, `COMPOUND_DOCUMENTS`, `nodeHookEnv` unchanged.

Client code, in `src/cli.ts`:

```ts
import { hook, nodeHookEnv } from './hook/index.js'
import { journalDirOf, nodeJournal } from './journal/index.js'

const event = hook.parseEvent(await cli.stdin())
const lines = event === null ? [] : hook.handle(event, nodeHookEnv(event, cli.tmpDir, { now: () => cli.now(), home: cli.env.home }))
const journal = nodeJournal(journalDirOf(cli.env))
for (const line of lines) journal.append(line)
```

### library API of package `summary` in app `action-audit` — modified

Client code: `src/cli.ts` and the Vitest suites, through `src/summary/index.ts`.

```ts
type Row, Split, LauncherGroup   // unchanged

type FeatureRow = { feature: string | null; user: number; mainAgent: number; interruptions: number }   // null: without feature

type Summary = {
  total: number;              // actions only, interruptions excluded
  features: FeatureRow[];     // new, sorted; the row without feature last
  git: Row[];                 // new
  bulker: Row[];              // new
  interruptions: Row[];       // new
  // … period, project, byLauncher, inBossRun, calls, writes, relaunches, skipped — unchanged
}

interface Summarizer {
  /** Keeps the lines of the project when given; no action and no interruption means no line. */
  summarize(read: ReadResult, period: Period, project: string | null): Summary
  render(summary: Summary): string
}
```

Client code, in `src/cli.ts`:

```ts
const summary = summarizer.summarize(await nodeJournal(dir).read(period), period, project)
if (summary.total === 0 && summary.interruptions.length === 0) return noLine(cli, period, project)
cli.stdout(summarizer.render(summary))
```

## Technical Constraints

- Toolchain unchanged: Node 20.11 or later, ESM, TypeScript strict, Vite, Vitest. No runtime dependency, no child process, no network.
- Stop and Notification payloads, per the Claude Code hooks reference, not yet observed on this machine (no such event reaches action-audit today): Stop `session_id`, `transcript_path`, `cwd`, `hook_event_name`, `stop_hook_active`; Notification the same plus `message` and `notification_type` (`permission_prompt`, `idle_prompt`, `auth_success`, `elicitation_dialog`). `message` is never read. Every field name stays in package `hook`; the first registered session confirms them.
- Stop does not fire when Nicolas interrupts a turn with Escape. It fires again after a background re-entry: `notify-stop.sh` already treats a Stop with agents in flight as premature. A held end of turn is replaced, so a human prompt takes at most one.
- The Stop hook and the re-entry prompt hook both run async: a re-entry hook finishing before the Stop hook has written leaves a held end of turn for the next human prompt, one over-count. Accepted, the process start (about 40 ms) is far below a re-entry delay.
- A failed Bash call fires PostToolUseFailure, not registered, and no PostToolUse. A command has a single exit status: `git commit; git push` whose commit fails while the push succeeds writes both lines, as does `git push || true`. Accepted.
- PreToolUse `rtk hook claude` rewrites Bash commands on this machine, so PostToolUse may carry `rtk git commit …`.
- Windows: the event `cwd` is `C:\…`, Git Bash commands carry `/c/…`; `path.resolve` alone reads `/c/x` as `C:\c\x`.
- Session state, beside `named/` and `agents/` under `<os.tmpdir()>/action-audit/<session>/`: `end-of-turn` (the `at` string) and `feature` (the slug). A take reads then unlinks, only the unlink winner returns the value. Left to the OS tmp cleanup; a session resumed another day keeps its files.
- Several appends per event, each its own single write: lines never interleave on macOS or Linux, as before.
- Privacy unchanged: commit messages, commands, notification messages, prompts and answers stay in memory; the state holds instants, closed-set words and slugs only.

## Requirements

Hook:

- R-AUDITCOVERAGE-01: The hook reads one event on stdin and appends one line per action or interruption it recognises — none, one or several, never two for the same one —, writes nothing on stdout or stderr, and exits 0 whatever happens. Replaces R-ACTIONAUDIT-01.
- R-AUDITCOVERAGE-02: Handled events: those of R-ACTIONAUDIT-02, plus Stop of the main agent and Notification of type `permission_prompt`. Another Notification type, SubagentStop, or a Stop carrying an `agent_id` gives no line and no state change. Replaces R-ACTIONAUDIT-02.
- R-AUDITCOVERAGE-03: A path read from a command (`git -C`, leading `cd`, `bulker` target, written path) is resolved against the event `cwd` after `~` expansion; when that `cwd` carries a drive letter, a Git Bash path `/<letter>/…` reads `<LETTER>:/…`. A path word holding `$` or a backtick is not resolved: the `cwd` stands.
- R-AUDITCOVERAGE-04: A command is cut into segments by the lexer of the shell writes, quoted words and heredoc bodies staying whole. The command word of a segment is its first word after variable assignments and a leading `rtk`. A leading `cd <dir>` segment, followed by `&&` or `;`, sets the command directory of every later segment; no other `cd` is followed.
- R-AUDITCOVERAGE-05: Git and `bulker` lines come only from a foreground Bash call that succeeded: a response flagged `interrupted`, or a call with `run_in_background`, gives none.

Git operations:

- R-AUDITCOVERAGE-21: One `git` line per segment whose command is `git commit` (`--amend` included) → `commit`; `git push` → `push`; `git merge`, except with `--abort` or `--quit` → `merge`; `gh pr create` or `glab mr create` → `pr`; `git worktree add` → `worktree-add`; `git worktree remove` → `worktree-remove`. With `--dry-run`, or `-n` for push, none; every other subcommand (`status`, `log`, `diff`, `pull`, …) none.
- R-AUDITCOVERAGE-22: The git subcommand is the first non-option word after the global options; `-C <dir>` and `-c <name=value>` take a value, repeated `-C` compose.
- R-AUDITCOVERAGE-23: `project` follows R-ACTIONAUDIT-04 from the `-C` directory resolved against the command directory, else from the command directory.
- R-AUDITCOVERAGE-24: Launcher `main agent` for a main-agent event; in a subagent, the chain of R-ACTIONAUDIT-44, executing agent first, which also gives `run`. A git line never takes a named pair and never has launcher `user`: a git operation Nicolas asked for counts as his relaunch line.

Interruptions:

- R-AUDITCOVERAGE-41: A Stop holds the end of turn with its instant, replacing a held one; no line.
- R-AUDITCOVERAGE-42: A human UserPromptSubmit takes the held end of turn: a `stop` line dated with the held instant, launcher `main agent`, written before the prompt's relaunch line. A re-entry prompt (R-ACTIONAUDIT-43) takes it and writes nothing. An end of turn never taken gives no line.
- R-AUDITCOVERAGE-43: A PostToolUse of AskUserQuestion gives one `question` line per call, whatever the number of questions, dated at the event: the question counts at its answer, through the event already registered, and a question dismissed without an answer gives no line. This diverges from AC-AUDITCOVERAGE-2, which writes the question line « aussitôt », at its display.
- R-AUDITCOVERAGE-44: A Notification `permission_prompt` gives one `permission` line, dated at the event.
- R-AUDITCOVERAGE-45: A `question` or `permission` line has the launcher and `run` of R-AUDITCOVERAGE-24 when the event carries an `agent_id`, else `main agent` and `null`.

Relaunch words:

- R-AUDITCOVERAGE-61: A human UserPromptSubmit gives a `relaunch` line, launcher `user`, `agent` the word, when its prompt, trimmed and lowercased, is one word of `RELAUNCH_WORDS` (`lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `rloq`, `continue`, `go`, `ok`, `oui`, `yes`) once trailing `.` and `!` are stripped, or opens with a word of `HEAD_WORDS` (`lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `rloq`) followed by whitespace, trailing `.`, `!`, `,`, `:` and `;` stripped from that word. A word elsewhere in the prompt, or a slash command, is no relaunch. Replaces R-ACTIONAUDIT-81.
- R-AUDITCOVERAGE-62: Each answer of an AskUserQuestion, read by the rule of R-AUDITCOVERAGE-61, gives a relaunch line, launcher `user`, after the `question` line.

Bulker runs:

- R-AUDITCOVERAGE-81: One `bulker` line per segment whose command is `bulker`: mode `resolve` when the first positional is `resolve`, else `gather` (`refresh` included). With `--dry-run`, `--help`, `-h`, `--version`, `-V`, or no target, none.
- R-AUDITCOVERAGE-82: The folder is the target's directory for a `.epic.md` or `.bulk.md` target, else the target, resolved per R-AUDITCOVERAGE-03; `target` is `epicOf(folder)`, else the folder name.
- R-AUDITCOVERAGE-83: Launcher and `run` per R-AUDITCOVERAGE-24; `project` per R-ACTIONAUDIT-04 from the command directory.

Feature of a line:

- R-AUDITCOVERAGE-101: Every line carries `feature`: the one `featureOf` reads from its own target (a call's or message's target, a write's path, a `bulker` folder), else the session's `lastFeature`, else `null`. Git, interruption and relaunch lines, and a write of `ROADMAP.md`, always inherit.
- R-AUDITCOVERAGE-102: A line with a feature of its own records it through `rememberFeature`. A feature named in prompt text only is never read: only the target of a journaled line sets the session's feature.
- R-AUDITCOVERAGE-103: `featureOf`: a story, brainstorm or design doc gives its directory's name; a slug or a directory under `<project>/features/`, `__done/` included, gives its name when it holds no `.epic.md`; anything else (an epic folder or slug, a bulk, `ROADMAP.md`, a path outside `features/`) gives `null`.

Journal:

- R-AUDITCOVERAGE-121: A line is written `v: 2`, fields `v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId` in that order; one JSON object, `\n`-terminated, one append write. Replaces R-ACTIONAUDIT-102.
- R-AUDITCOVERAGE-122: `read` keeps `v: 1` and `v: 2` lines. A v1 line takes its feature from its target text: a slug as is, a story, brainstorm or design path its directory name, else `null`; an epic slug of a v1 line counts as a feature, accepted for the lines journaled before this story. Another `v`, an unknown kind, or an `agent` outside the closed set of a new kind counts in `skipped`.

Summary:

- R-AUDITCOVERAGE-141: Actions are every line but `interruption`. The header of R-ACTIONAUDIT-123 counts actions only, git and `bulker` lines included; its format is unchanged.
- R-AUDITCOVERAGE-142: After the existing sections, in this order: `By feature`, one row per feature with at least one line — user actions, main-agent actions, interruptions —, sorted by interruptions descending, then name; `Without feature`, the same counts for the lines without feature; `Git operations`, `Bulker runs`, `Interruptions`, one row per value, split by launcher as the calls are.
- R-AUDITCOVERAGE-143: Exit 2 when the period, after `--project`, holds no line of any kind; a period holding interruptions only prints its summary with `Actions: 0`. Replaces R-ACTIONAUDIT-125.

App:

- R-AUDITCOVERAGE-161: `ActionLine` becomes `JournalLine` and `ActionKind` becomes `LineKind` across the app: an interruption line is not an action.
- R-AUDITCOVERAGE-162: The registration snippet of §CLI API is handed to Nicolas, who merges it into `<claude-config>/settings.json`; without it no interruption appears. No agent writes that file.

## Acceptance Criteria

- AC-AUDITCOVERAGE-1 : Given un commit, un push, un merge, une MR/PR ouverte ou un worktree créé ou supprimé depuis Claude Code, dans n'importe quel projet, When la commande réussit, Then une ligne la journalise avec son opération, l'agent qui l'a exécutée et, comme projet, le dépôt visé par la commande (`git -C`, `cd` en tête), sans message de commit ni texte de commande.
- AC-AUDITCOVERAGE-2 : Given le workflow qui rend la main à Nicolas, When une AskUserQuestion ou une demande de permission s'affiche, ou qu'une fin de tour reçoit le prompt suivant de Nicolas, Then une ligne d'interruption la journalise avec son type : une question ou une permission aussitôt, lancée par l'agent qui demande (l'agent principal quand l'événement ne le nomme pas) ; une fin de tour à ce prompt, datée de la fin de tour, lancée par l'agent principal.
- AC-AUDITCOVERAGE-3 : Given un prompt de Nicolas qui commence par `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt` ou `rloq`, suivi de texte, When il est envoyé, Then une ligne de relance le journalise avec ce mot, lanceur utilisateur, sans le reste du prompt ; `ok`, `oui`, `yes`, `go` et `continue` ne comptent que seuls, comme aujourd'hui.
- AC-AUDITCOVERAGE-4 : Given `bulker` lancé par une commande shell, When il réussit, Then une ligne le journalise avec son mode, `gather` ou `resolve`, l'epic visée ou la feature quand son dossier n'a pas d'epic, et l'agent qui l'a lancé.
- AC-AUDITCOVERAGE-5 : Given le journal d'une période, optionnellement d'un projet, When Nicolas lance le résumé, Then il voit après les sections actuelles, par feature, le nombre d'actions lancées par lui, par l'agent principal et le nombre d'interruptions, une section « sans feature », puis les comptes par opération git, par mode de `bulker` et par type d'interruption.
- AC-AUDITCOVERAGE-6 : Given les cas limites métier, When on les rejoue, Then un commit fait par boss porte son run ; `commit` en tête de prompt suivi d'un commit de l'agent principal donne une relance de Nicolas et une ligne git de l'agent principal, jamais deux lignes lancées par Nicolas ; une réponse `lgtm` à une AskUserQuestion donne une interruption `question` et une relance `lgtm` ; une fin de tour reprise par un agent en arrière-plan, jamais reprise ou coupée par Escape n'est pas une interruption, mais l'est si Nicolas écrit avant la fin de l'agent en arrière-plan ; la fin d'un sous-agent et la notification d'inactivité ne sont pas des interruptions ; un mot de slang au milieu d'une phrase n'est pas une relance ; une commande qui commit puis push écrit deux lignes, aucune si elle échoue ; une session ouverte la veille garde aujourd'hui la feature nommée la veille.

Edge cases to test:

- `git merge --abort`, `git pull`, `git commit --dry-run` and `git push --dry-run` give no git line; `git commit --amend` gives one `commit` line.
- A commit through `git -C <other repo>`, or after a leading `cd /c/…` on Windows, carries that repository as project, written `C:/…`.
- `rtk git commit -m "…"` gives one `commit` line; a commit message holding `&& git push` gives no `push` line.
- A Stop, a background re-entry, a second Stop, then Nicolas's prompt give one `stop` line dated at the second Stop.
- A Stop then a slash command from Nicolas give one `stop` line and no relaunch.
- `lgtm merci` now gives a relaunch `lgtm`; `ok merci` gives none; `LGTM.` still gives `lgtm`.
- `bulker refresh` reads `gather`; `bulker --dry-run`, `--help`, `--version` give no line.
- `bulker` on a lone feature folder gives that feature as target and feature; on an epic folder, the epic as target and the session's feature.
- A `call` on a story path sets the feature that a later `commit` relaunch, git line and `stop` line inherit; a `call` on an epic slug leaves it unchanged.
- A journal mixing v1 and v2 lines: a v1 call on a feature slug counts for that feature, a v1 relaunch counts without feature.
- A period holding interruptions only prints `Actions: 0` and the `Interruptions` section; a period with no line exits 2.

## Dependencies

- Depends on: nothing.
- Hand-off: no Stop or Notification line appears until Nicolas merges the snippet of §CLI API into `<claude-config>/settings.json`.
- Downstream: boss-prepare reads what the summary shows; no code dependency.
