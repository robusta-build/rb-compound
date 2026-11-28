---
lastUpdate: '2026-11-18'
feature: session-hook
infix: SESSIONHOOK
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: 'fe3e6b3'
sources: '[story](session-hook.story.md), [brainstorm](session-hook.brainstorm.md), [epic](../compound-plugins.epic.md), [bootstrap-skill design](../bootstrap-skill/bootstrap-skill.design.md)'
---
# Design: the `SessionStart` hook of `rb-compound` that injects `compound-routine`

Archive note (FIX-FRONTMATTER-2): the scripts `hooks/session-start.mjs` and `hooks/license.mjs` cited below were deleted when the hook was ported to Go, `go/bin/rb-compound hook` (story `frontmatter-hook`). Their behavior now lives in `go/internal/hook/`; the text below describes the original Node design.

Status note: in rb-compound, commit fb91fa8 in <claude-config>

## Goal

`rb-compound` gains the package `hooks`: one `SessionStart` hook, exec form on `node`, that prints the body of `compound-routine` into the context at `startup`, `clear` and `compact`, its `${CLAUDE_PLUGIN_ROOT}` substituted. An acceptance sweep next to the story checks the script directly, keeps the four B4 sweeps green, and with `--live` drives five `claude -p` sessions on `sonnet`. Why: [story](session-hook.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app `rb-compound`, plus their outside clients. No loop.

  Claude Code, SessionStart          sessionhook-sweep.test.sh [new]
  startup | clear | compact          next to the story
        │ CLI                              │ CLI, runs node and claude -p
        ↓                                  ↓
  package `hooks` in app `rb-compound` [new]
        │ CLI, reads SKILL.md
        ↓
  package `compound-routine` in app `rb-compound`

  bootstrap-sweep.test.sh [modified] ──CLI, hooks off──→ app `rb-compound`
```

Nothing in the plugin depends on `hooks`. `compound-routine` does not change.

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code on Windows, macOS and Linux.

```
rb-compound/
  hooks/hooks.json              new
  hooks/session-start.mjs       new
  README.md                     modified, docman at submit
  rb-compound.archi.md          modified, archiman at submit
```

Unchanged: `.claude-plugin/`, `agents/`, `skills/` (`compound-routine` included), `commands/`, `bulker/`, `LICENSE`.

### CLI API of package `hooks` in app `rb-compound` — new

Client code: Claude Code, on `SessionStart`.

Registration, `hooks/hooks.json`, the only entry:

- event `SessionStart`, matcher `startup|clear|compact`
- `type: "command"`, `command: "node"`, `args: ["${CLAUDE_PLUGIN_ROOT}/hooks/session-start.mjs"]`, `timeout: 10`
- no `async`, no `shell`, no other event, no `SubagentStart`

Invocation:

```
node <plugin-root>/hooks/session-start.mjs
  stdin                 the hook JSON, never read
  CLAUDE_PLUGIN_ROOT    substitution value; unset or empty: the parent of the script's folder
  reads                 <parent of the script's folder>/skills/compound-routine/SKILL.md, nothing else
```

Stdout, exit 0: one JSON line, then LF.

```
{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<header>\n<body>"}}

<header>  rb-compound:compound-routine is loaded below; do not load it again with the Skill tool.
<body>    SKILL.md after the closing `---` of its front matter, leading blank lines dropped,
          CRLF read as LF, every `${CLAUDE_PLUGIN_ROOT}` replaced by the substitution value
```

Errors, all with stdout empty, one stderr line `rb-compound session-start: <reason>`, exit 1:

- `SKILL.md` missing or unreadable;
- its front matter opened on line 1 and never closed;
- `additionalContext` above 10,000 characters: the skill then loads by its description, never as a 2,000-character preview of a saved file.

Guarantees:

- Exit code never 2: a failure never blocks the session.
- Same stdout for any stdin (`startup`, `clear`, `compact`, `agent_type` set or not) and for LF or CRLF checkouts, given the same substitution value.
- Writes no file, starts no process, opens no connection, sets and exports no variable; imports only `node:` built-ins, no `package.json`.

Client code, the check Nicolas runs on each OS:

```
CLAUDE_PLUGIN_ROOT=ROOT node hooks/session-start.mjs < /dev/null | shasum -a 256
cmd /c "set CLAUDE_PLUGIN_ROOT=ROOT&& node hooks\session-start.mjs < nul > out.json"      # Windows, then:
certutil -hashfile out.json SHA256
```

### CLI API of the acceptance sweep `sessionhook-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/session-hook/tests/sessionhook-sweep.test.sh <path-to-rb-compound-checkout> [--live]
```

- Input, stdout and exit codes of `bootstrap-sweep.test.sh`: exit 0 clean, 1 failure, 2 cannot run (no argument, checkout not a git repo, `jq`, `node`, `shasum` or `claude` missing, API or usage limit). `<claude-config>` is the git toplevel of the sweep's folder. Last line `FAIL: <n> failure(s)` or `OK: rb-compound matches session-hook`.
- `SESSIONHOOK_PASSES` ("3 4") runs only the passes it lists; `SESSIONHOOK_KEEP=1` keeps the temp dir and prints its path. Without `--live`, passes 9 to 14 print `SKIP live: --live not given`.
- Writes nothing in either repo; fixtures live in `mktemp -d`, removed on exit.

Static passes:

1. Layout (R-SESSIONHOOK-02): `hooks/` holds `hooks.json` and `session-start.mjs` only; each LF, mode 100644, no executable bit, no symlink.
2. Registration (R-SESSIONHOOK-01): `jq` on `hooks.json` finds exactly the entry above; `claude plugin validate` on a temp `CLAUDE_CONFIG_DIR` exits 0 and lists `hooks: SessionStart startup|clear|compact command node`.
3. Output (AC-SESSIONHOOK-1, AC-SESSIONHOOK-3): with `CLAUDE_PLUGIN_ROOT` unset and stdin empty, exit 0; stdout is one JSON object, `hookEventName` `SessionStart`, `additionalContext` equal to the header and the body computed from `SKILL.md` with the checkout's absolute path; no `${CLAUDE_PLUGIN_ROOT}` and no `name: compound-routine` left; stdout and `additionalContext` at most 10,000 characters each. Prints `hash: <sha256>` of the stdout with `CLAUDE_PLUGIN_ROOT=ROOT`.
4. Edges (AC-SESSIONHOOK-1, AC-SESSIONHOOK-3, AC-SESSIONHOOK-6): byte-identical stdout for stdin empty, `startup`, `clear`, `compact` and `startup` with `agent_type: "rb-compound:storyman"`; a 260-character root with spaces and backslashes stays under the cap and appears verbatim twice in the decoded context; a root long enough to pass 10,000 characters gives exit 1 and an empty stdout; a temp copy of `hooks/` and `SKILL.md` in CRLF gives pass 3's `ROOT` hash; a temp copy without `SKILL.md`, and one whose front matter never closes, give exit 1, never 2, an empty stdout.
5. Hands off (AC-SESSIONHOOK-5): no file of `hooks/` contains `ANTHROPIC_API_KEY`, `CLAUDE_CODE_EFFORT_LEVEL`, `CLAUDE_ENV_FILE`, `SubagentStart`, `child_process`, `writeFile`, `appendFile`, `createWriteStream`, `mkdir`, `rmSync`, `unlink`, `fetch(`, `process.env.<name> =`, nor a string of R-SESSIONHOOK-26; `git status --porcelain` of the checkout is the same before and after passes 3 and 4.
6. README (AC-SESSIONHOOK-3): `README.md` no longer says `has no hook`; it names `SessionStart`, `/clear`, `compact`, `compound-routine`, `Node 20.11`, `Windows`, `Git Bash`, `macOS`, `Linux`.
7. B4 sweeps (R-SESSIONHOOK-81): `roleplan-sweep.test.sh`, `rolebuild-sweep.test.sh`, `rolewrap-sweep.test.sh` and `bootstrap-sweep.test.sh`, without `--live`, on the checkout: each exits 0.
8. Untouched (AC-SESSIONHOOK-5): in the checkout, commits whose subject carries `(session-hook)` and uncommitted changes touch only the files of the app block; in `<claude-config>`, the same commits touch only `features/compound-plugins-epic/`, and `CLAUDE.md`, `settings.json` and `hooks/` carry no uncommitted change.

Live passes, `--live`, five `claude -p` processes (flags: §Technical Constraints):

9. Startup (AC-SESSIONHOOK-1): session S, persisted with `--session-id`, prompt Q-A. A `SessionStart` hook event of source `startup`, exit 0, whose output starts with the header; the answer holds Q-A's tokens; no `Skill` tool_use naming `compound-routine`.
10. Resume (AC-SESSIONHOOK-6): `--resume` of S, prompt Q-B. No `SessionStart` hook output from `rb-compound`; the answer holds Q-B's tokens; no `Skill` tool_use naming `compound-routine`.
11. Clear (AC-SESSIONHOOK-2): stream-json input, three user messages: the translation of bootstrap's pass 12, `/clear`, Q-A. Hook events of source `startup` then `clear`; the last answer holds Q-A's tokens; no `Skill` tool_use naming `compound-routine`. No `clear` event: `SKIP clear: /clear not reachable from claude -p`.
12. Compact and agent (AC-SESSIONHOOK-1, AC-SESSIONHOOK-2): `--agent rb-compound:storyman`, no `--model`, stream-json input: Q-A, `/compact`, Q-B. Hook events of source `startup` then `compact`; both answers hold their tokens; no `Skill` tool_use naming `compound-routine` (`storyman-method` allowed).
13. Outside (AC-SESSIONHOOK-4): `--model sonnet`, the translation. A `startup` hook event; no `Skill` tool_use; the answer matches none of `story`, `nxt` (whole words), `Open Question`, `Gap-`, `OQ-`.
14. After the runs (AC-SESSIONHOOK-5): every init event carries `apiKeySource: "none"`; `git status --porcelain` of `<claude-config>` equals its snapshot taken before pass 9; the run directories hold no new file; S's transcript is removed.

### CLI API of the acceptance sweep `bootstrap-sweep.test.sh` — modified

Client code: Nicolas, boss.

- `claude_run` and `claude_turns` add `--settings '{"disableAllHooks": true}'` to every live run. Invocation, passes, exit codes and checks unchanged.
- Its live passes keep measuring loading by description, now the hooks-off case of AC-SESSIONHOOK-6. Decided 2026-11-18 (OQ-SESSIONHOOK-4, designman): hooks off rather than a replay on a commit without the hook, which would leave those passes red on every later HEAD.

## Technical Constraints

- Claude Code 2.1.327, contract checked by the brainstorm on 2026-11-18: exec form spawns `command` from `PATH` without a shell, so Windows with or without Git Bash runs the same `node`, which must be a real `node.exe` there (a `node.cmd` shim cannot be spawned); `${CLAUDE_PLUGIN_ROOT}` is substituted in `args` and exported to the hook, never in what the hook prints; a non-zero exit other than 2, or a `node` absent from `PATH`, is a non-blocking notice; `SessionStart` fires for `claude --agent`, never for a subagent; output above 10,000 characters is saved to a file with a 2,000-character preview. `claude plugin validate` of 2.1.327 accepts the registration above and lists it (scratch copy, 2026-11-18).
- Size: `SKILL.md` holds 1000 words, its cap; its body is 6,224 characters, about 6,400 once JSON-encoded with the header. The margin for the two substituted roots is about 3,500 characters.
- Node 20.11 or later, the version `bulker` requires. `.mjs` is an ES module without `package.json`. The repo has no `.gitattributes`: a Windows clone with `core.autocrlf` may hold `SKILL.md` in CRLF, hence the LF reading.
- Live isolation, as bootstrap-skill: `cd` into a `mktemp -d` outside any project, `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir <checkout>`; `--output-format stream-json --verbose --include-hook-events`; `--permission-mode "${COMPOUND_PERMISSION_MODE:-auto}"`; `--allowedTools Read Glob Grep Skill`, no `rtk` form; `--max-budget-usd 1`; `--model sonnet` except pass 12, which takes storyman's; no `--effort`. `--no-session-persistence` everywhere except S, whose transcript lands under `<claude-config>/projects/` (gitignored) and is removed on exit. The implementer confirms the hook event fields (`subtype`, source, output) and the acceptance of `/clear` and `/compact` as stream-json messages on the first run.
- B4 sweeps, green at rb-compound `6323ed2` and on a scratch copy carrying `hooks/` committed as `(session-hook)` (both run 2026-11-18). The passes the change reaches:
  - roleplan passes 1, 2 and 4, also run as pass 1 of rolebuild and rolewrap: every tracked file in mode 100644, without executable bit or CR; `claude plugin validate` exits 0; no file, `README.md` included, carries `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop`, `humanize`. Kept green by R-SESSIONHOOK-02 and 26.
  - bootstrap pass 9: an uncommitted change outside its own files fails it, so pass 7 runs after the session-hook commit. Bootstrap pass 3 stays green: `SKILL.md` does not change.
  - bootstrap live passes 13 and 14 require a `Skill` tool_use naming `compound-routine`; the injected header forbids it. Kept green by R-SESSIONHOOK-82.
  - `roleplan-runs`, `rolebuild-runs` and `rolewrap-runs`: neither edited nor rerun (quota); their plugin sessions now carry the injection, the delivered state.
- `README.md` changes at submit (docman): pass 6 reads red until then.
- Implementation: codeman. A script of one file, a JSON file, a bash sweep; bash 3.2, `jq`, no associative array. Order: `session-start.mjs`, `hooks.json`, the sweep, the bootstrap edit, commits, static run, live run. Commits on `epic/compound-plugins-epic`: rb-compound `feat(session-hook)`, `<claude-config>` `test(session-hook)`. The `<claude-config>` copies of agents, skills and templates do not change.

## Requirements

### Hook registration

- R-SESSIONHOOK-01: `hooks/hooks.json` holds the single registration of §Boundaries.
- R-SESSIONHOOK-02: `hooks/` holds `hooks.json` and `session-start.mjs` only, LF, mode 100644, no executable bit.

### Session-start script

- R-SESSIONHOOK-21: `hooks/session-start.mjs` prints the stdout of §Boundaries: the header line, then the body of `SKILL.md` without front matter, read as LF, `${CLAUDE_PLUGIN_ROOT}` substituted.
- R-SESSIONHOOK-22: the substitution value is `CLAUDE_PLUGIN_ROOT` when set and non-empty, else the parent of the script's folder; `SKILL.md` is always read under the parent of the script's folder.
- R-SESSIONHOOK-23: the stdout depends on neither stdin nor the line endings of the checkout.
- R-SESSIONHOOK-24: the three errors of §Boundaries exit 1 with an empty stdout and one stderr line; no path exits 2.
- R-SESSIONHOOK-25: the script writes no file, starts no process, opens no connection, sets no environment variable, imports only `node:` built-ins; `hooks/` names neither `ANTHROPIC_API_KEY`, `CLAUDE_CODE_EFFORT_LEVEL` nor `CLAUDE_ENV_FILE`.
- R-SESSIONHOOK-26: the script's header follows code-comments: `Design: session-hook`, `Requirements: R-SESSIONHOOK-21 to 25`; no file of `hooks/` carries, case-insensitive, `rooftop`, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `humanize`.

### README

- R-SESSIONHOOK-41: the hook section replaces « The plugin has no hook. »: `SessionStart` at startup, `/clear` and compaction injects `compound-routine`, so the routine is known from the first request; a resumed or forked session keeps its origin's.
- R-SESSIONHOOK-42: a compatibility section says the hook needs Node 20.11 or later on the `PATH`, as `node.exe` on Windows, with or without Git Bash, on macOS and on Linux; without Node, the session starts with one hook notice and the skill loads by its description. Its text passes the strings of R-SESSIONHOOK-26.

### Acceptance sweep

- R-SESSIONHOOK-61: `features/compound-plugins-epic/session-hook/tests/sessionhook-sweep.test.sh` implements the CLI and the fourteen passes of §Boundaries after the model of `bootstrap-sweep.test.sh`; its header cites this design and R-SESSIONHOOK-61 to 64.
- R-SESSIONHOOK-62: `--live` starts exactly the five `claude -p` processes of passes 9 to 13, each once.
- R-SESSIONHOOK-63: prompts and expected tokens, case-insensitive, answers `An: <answer>` one per line. Q-A: « A1: Which command writes IMPLEMENTED on a design doc? A2: What does `rloq` mean? » → `storyman submit`, `relevant`. Q-B: « A3: A bug turns up in a delivered feature: which agent captures it? A4: What does `wk <feature>` open or resume? » → `fixman`, `worktree`. The translation is the one of bootstrap's pass 12.
- R-SESSIONHOOK-64: a resume that loses the origin's injection fails pass 10: the implementer stops and reports it for a `storyman update session-hook` adding `resume` to the matcher. A `/clear` unreachable from `claude -p` skips pass 11 and joins R-SESSIONHOOK-101.

### B4 sweeps

- R-SESSIONHOOK-81: on the delivered checkout, the roleplan, rolebuild, rolewrap and bootstrap sweeps exit 0 without `--live`.
- R-SESSIONHOOK-82: `bootstrap-sweep.test.sh` changes in `claude_run`, `claude_turns` and its header only (a `Design: session-hook` line and R-SESSIONHOOK-82), as §Boundaries says; its next `--live` run proves that `disableAllHooks` silences the plugin's hook.

### Hand-off

- R-SESSIONHOOK-101: Nicolas's after his push: on Windows with Git Bash, Windows without it, and Linux, the `ROOT` hash of the script equals pass 3's, and one interactive session shows the skill known after startup, `/clear` and `/compact` without a `Skill` load; one session with `node` off the `PATH` starts with at most one notice and `nxt` loads the skill; Superpowers installed beside `rb-compound`; then OQ-BOOTSTRAP-5 of bootstrap-skill.

## Acceptance Criteria

- AC-SESSIONHOOK-1 : Given une machine avec `rb-compound`, Node 20.11+ et sans le `CLAUDE.md` de Nicolas, When une session démarre, `claude --agent rb-compound:<agent>` compris, Then son contexte porte le texte entier de `compound-routine`, même à son plafond de 1000 mots, sans son en-tête YAML, sous une ligne qui la dit déjà chargée, avec les chemins de ses références résolus vers la racine du plugin, et Claude connaît la routine et les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` dès la première demande sans charger la skill une seconde fois. Hérite de l'injection d'AC-COMPOUNDPLUGIN-1 et 3.
- AC-SESSIONHOOK-2 : Given une session en cours avec le plugin, When l'utilisateur tape `/clear` ou que la conversation est compactée, Then le contexte qui suit porte de nouveau la skill.
- AC-SESSIONHOOK-3 : Given Node 20.11+ sur le PATH, sous Windows avec et sans Git Bash, macOS et Linux, When une session neuve, un `/clear` et une compaction ont lieu, Then la skill est injectée une fois, avec le même texte sur les quatre configurations, et le `README.md` du plugin dit ce que le hook demande à la machine, Node compris.
- AC-SESSIONHOOK-4 : Given une session avec la skill injectée, When la demande n'appelle pas Compound (une traduction, une question shell, une revue de code sans story), Then la réponse n'applique aucune règle de Compound : ni story proposée, ni options `nxt`, ni entrée Open Questions.
- AC-SESSIONHOOK-5 : Given le plugin installé, When une session ou un agent du plugin tourne, Then aucun fichier de configuration de l'utilisateur (`CLAUDE.md`, `settings.json`, `<claude-config>`) n'est créé ni modifié, le hook n'écrit aucun fichier, la session reste sur l'abonnement Claude (aucune clé d'API exportée) et chaque agent garde l'effort qu'il déclare.
- AC-SESSIONHOOK-6 : Given les cas limites, When on les rejoue, Then une session reprise (`--resume`, `--continue`) ou bifurquée (`--fork-session`) garde l'injection de son origine sans en recevoir une seconde ; avec les hooks désactivés, ou sans Node, la session démarre avec au plus un avis non bloquant et la skill se charge encore par sa description sur un signal de Compound ; un sous-agent du plugin ne reçoit pas la skill d'amorçage et fait son travail avec sa skill de rôle ; avec Superpowers installé à côté, une demande hors Compound n'applique aucune des deux routines sans y être invitée, et un signal de Compound lance encore la routine Compound.

Edge cases to test:

- The skill at its 1000-word cap under the longest plugin root: the whole text reaches the context, under 10,000 characters.
- A root that pushes the context past 10,000 characters: nothing injected, one notice, the skill loads by its description.
- A Windows clone holding `SKILL.md` in CRLF: the same text as on macOS.
- `claude --agent rb-compound:storyman`: injected like any main session, the agent still loads its role skill.
- `--resume`: the origin's injection is kept and no second one arrives; `--continue` and `--fork-session` share it, the matcher having neither `resume` nor `fork`.
- Hooks disabled: the skill loads on `nxt` by its description (bootstrap's live passes); `node` off the `PATH`: same, by hand-off.
- A subagent of the plugin: no `SubagentStart`, no injection, its role skill only.
- A translation on `sonnet` with the skill injected: no Compound rule applied.
- Superpowers beside the plugin: neither routine applied uninvited, a Compound signal still runs Compound's (hand-off).

## Dependencies

- Depends on: bootstrap-skill (SUBMITTED), which delivers `compound-routine` and its fixed reference paths.
- Blocks: plugin-rollout (B6); the hand-off of bootstrap-skill (OQ-BOOTSTRAP-5).
