---
lastUpdate: '2026-10-13'
feature: worktree
infix: WORKTREE
status: IMPLEMENTED
statusDate: '2026-10-13'
commit: 'abb1b12'
sources: '[story](worktree.story.md), [epic](../../worktree.epic.md) (decisions of 2026-10-13). No brainstorm. herdr 0.9.3: [config reference](https://raw.githubusercontent.com/herdrdev/herdr/v0.9.3/docs/next/website/src/data/config-reference.json), source `src/worktree.rs`, `src/workspace/git/discovery.rs`, `src/app/api/worktrees.rs`, `src/config/io.rs` at tag `v0.9.3`.'
---
# Design: wk — open and close the long worktree of a feature or an epic


## Goal

A new agent definition `agents/wkman.md`, called by the slang `wk`, opens, resumes or closes the long-lived git worktree of a feature (`feat/<feature>`) or an epic (`epic/<epic>`) in a project repo. It delegates to herdr when herdr is usable and to plain git otherwise, both landing on the same path, then runs the project's init script from `features/__chore/`. An agent rather than a skill `worktree`: that name collides with git, herdr and Claude Code. Why the feature: see the [story](worktree.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  slang `wk` (CLAUDE.md) [modified]
       │
       │ CLI
       ↓
  agent `wkman` [new] ────CLI──→ features/__chore/setup.sh|ps1 [new, per project]
       │                  │
       │ CLI              │ CLI (JSON stdout)
       ↓                  ↓
   git ≥ 2.31        herdr 0.9.3 (optional)
```

wkman is an agent definition only, run with the caller's cwd in its own shell (zsh/bash, PowerShell on Windows). It ships no script of its own: each step is one git or herdr command, and the slug, location and report rules are written in `agents/wkman.md` with worked examples. A script pair (`wk.sh`, `wk.ps1`) would double the code for Windows and freeze herdr's JSON shape in two languages.

### CLI API of agent `wkman` — new

Invocation:

```
wk <name>                 # alias of wk open <name>
wk open <name>
wk close <name>
```

- `<name>` is a feature or an epic, resolved against the main checkout's `features/` tree, `__done/` excluded:
  - an `*.epic.md` declaring `**Epic :** <name>` → branch `epic/<name>`;
  - otherwise → branch `feat/<name>`, whether `<name>/<name>.story.md` exists or not (the report says when no story was found);
  - both an epic declaring `<name>` and a `<name>/<name>.story.md` → refused, ambiguous.
- `<name>` written `feat/<x>` or `epic/<x>` is taken verbatim as the branch, without resolution. This is the disambiguator, and the way to force a story's own worktree.

Stdout, one report per run, fixed keys, one line each:

```
wk <open|close> <name> — <outcome>
path:   <absolute worktree path>
branch: <branch> (<new from main | existing>)
herdr:  <workspace <id> | absent | unreachable>
init:   <ran | failed (exit <n>): <last stderr line> | none: <reason> | skipped: resumed>
note:   <new Claude project: settings.local.json permissions do not follow | …>
```

- `<outcome>` is one of `created`, `resumed`, `closed`, `refused: <reason>`. `refused` writes nothing: no branch, no directory, no herdr workspace.
- `init:` appears for `open` only. `note:` appears for `open`, and for `close` refused as `caller inside the worktree`, where it gives `wk close <name>` to run from the main checkout. The settings reminder appears on `created` only; the epic's worktree, when `<name>` is a story of an epic that has one, appears on any `open`.
- Refusal reasons are fixed strings: `<claude-config> is out of scope`, `branch active in main checkout <path>`, `ambiguous name: epic and story`, `location occupied: <path>`, `prunable worktree entry: run git worktree prune`, `worktree dirty`, `caller inside the worktree`, `main checkout cannot be closed`.

Guarantees:

- No `git switch`, `checkout`, `merge`, `rebase`, `commit`, `fetch`, `prune`, `branch -d` anywhere. The main checkout's HEAD never moves.
- An existing worktree is never moved, recreated or re-initialised.
- `--force` is never passed, neither to git nor to herdr.

### CLI API of the init script `features/__chore/setup.sh` (and `setup.ps1`) — new convention

Documented in `agents/wkman.md`; each project writes its own.

```
bash features/__chore/setup.sh <main-checkout-abs-path>         # macOS, Linux
pwsh -File features/__chore/setup.ps1 <main-checkout-abs-path>  # Windows
```

- cwd = root of the new worktree; the script is read from the new worktree, not from the main checkout.
- Exit 0 = worktree ready. Any other code = failure; the worktree stays, the report carries the code and the last stderr line.
- stdout and stderr are not parsed beyond that last line.
- On Windows `setup.sh` alone counts as no init script.

### CLI API of herdr 0.9.3 used by wkman — existing

All four commands print JSON on stdout. `<main>` is always the main checkout: herdr rejects a linked worktree as `--cwd` (`linked_worktree_source`).

```
herdr worktree list   --cwd <main>
herdr worktree open   --cwd <main> --branch <branch> --label <name>
herdr worktree create --cwd <main> --branch <branch> --base main --label <name>
herdr worktree remove --workspace <open_workspace_id>
```

- `list` returns the worktrees with `path`, `branch`, `is_prunable`, `open_workspace_id`.
- `open` requires an existing worktree for the branch (`worktree_not_found` otherwise). It reuses a worktree anywhere on disk, hand-made ones included.
- `create` checks out the branch when it exists and creates it from `--base` otherwise; it returns the created `worktree.path`.
- `remove` only knows workspaces: a worktree not open in herdr has no id and is removed through git.

### Worktree location — herdr's rule, verified on 0.9.3

`<root>/<repo>/<branch-slug>`:

- `<root>` — `worktrees.directory` of the herdr config, `~` expanded, default `~/.herdr/worktrees`. Config file: `$HERDR_CONFIG_PATH`, else `$XDG_CONFIG_HOME/herdr/config.toml`, else `~/.config/herdr/config.toml`; on Windows `%APPDATA%\herdr\config.toml` replaces the last one.
- `<repo>` — basename of the parent of the git common dir (`.git`), i.e. the main checkout's directory name, whatever linked worktree the caller stands in.
- `<branch-slug>` — `branch_to_path_slug`: each ASCII letter or digit kept, lowercased; every run of other characters becomes one `-`; leading and trailing `-` trimmed; an empty result becomes `worktree`. `feat/ma-feat` → `feat-ma-feat`, `epic/vocal-sessions` → `epic-vocal-sessions`.

Example: `~/.herdr/worktrees/ubuntu-system/epic-vocal-sessions`.

## Technical Constraints

- herdr's CLI talks to a running herdr server. Installed is not usable: usable means `herdr` on PATH and `herdr worktree list --cwd <main>` exiting 0.
- `herdr worktree remove` closes the workspace and its panes. A Claude session running inside that workspace dies with it, hence R-WORKTREE-85.
- No TOML parser is assumed. wkman reads `directory = "<path>"` under a `[worktrees]` table, or a root-level `worktrees.directory = "<path>"`; any other form falls back to the default and the report says so.
- git ≥ 2.31 for `git rev-parse --path-format=absolute --git-common-dir`. Paths are compared after resolving symlinks (`<claude-config>`, macOS `/private`).
- `git worktree list --porcelain` is the only source for resume: the `branch refs/heads/<branch>` line of each entry, `prunable` flag included.
- Shell per `CLAUDE.md` §Environment: PowerShell syntax on Windows. The init script runs through `bash` or `pwsh` explicitly, so no exec bit and no shebang are required.

## Requirements

- R-WORKTREE-01: `<name>` resolves to a branch per §CLI API of agent `wkman`; a story of an epic opens `feat/<story>`, and the report names the epic's worktree when one exists. No hidden redirection to the epic's worktree.
- R-WORKTREE-02: the main checkout is the parent of the absolute git common dir; every git and herdr call targets it, wherever the caller stands.
- R-WORKTREE-03: a repo whose main checkout resolves to `<claude-config>` is refused, its linked worktrees included.
- R-WORKTREE-21: without herdr, a new worktree is created at the location of §Worktree location; with herdr, herdr places it (no `--path`).
- R-WORKTREE-22: the location already exists on disk and is not that branch's worktree → refused.
- R-WORKTREE-41: open looks up the branch in `git worktree list` first. A linked worktree found → `resumed`: nothing created, no init; with herdr, `herdr worktree open`.
- R-WORKTREE-42: the branch found in the main checkout → refused `branch active in main checkout`; the main checkout is never switched. No dotfiles detection: since no code path switches a checkout, a repo carrying dotfiles is protected like any other.
- R-WORKTREE-43: a prunable entry for the branch → refused; wk never prunes.
- R-WORKTREE-44: no worktree found, herdr usable → `herdr worktree create`; the path comes from its JSON result.
- R-WORKTREE-45: no worktree found, herdr not usable → `git worktree add <location> <branch>` for an existing branch, `git worktree add -b <branch> <location> main` otherwise.
- R-WORKTREE-46: a herdr command failing after the usability check is reported as is; no git fallback, so no second worktree can appear.
- R-WORKTREE-47: the report follows §CLI API of agent `wkman`; on `created` it carries the settings.local.json reminder.
- R-WORKTREE-61: the init script runs only when this run created the worktree, after creation, from the new worktree, with the main checkout as sole argument.
- R-WORKTREE-62: a failed init leaves the worktree in place; the report gives the exit code, the last stderr line and the command to rerun it.
- R-WORKTREE-63: no init script for the OS → the worktree is created, `init: none: <reason>`.
- R-WORKTREE-81: close finds the branch's linked worktree; none → `closed` with nothing removed and the report says so.
- R-WORKTREE-82: herdr usable and the entry has an `open_workspace_id` → `herdr worktree remove --workspace <id>`; otherwise `git -C <main> worktree remove <path>`.
- R-WORKTREE-83: a dirty worktree is refused (`worktree dirty`), never forced.
- R-WORKTREE-84: the branch is kept and nothing is merged. The story or epic status is reported, never checked as a gate: DONE informs, it does not block.
- R-WORKTREE-85: the main checkout cannot be closed; a caller inside the target worktree is refused (`caller inside the worktree`) and the report gives `wk close <name>` to run from a session in the main checkout. With herdr the removal would kill the calling session; with git the shell would be left in a deleted directory, and Windows refuses to remove a directory in use.
- R-WORKTREE-101: the agent definition lives in `agents/wkman.md`, frontmatter like the other agents of `agents/`: `name: wkman`, `description` with `<example>` blocks triggering on `wk`, `model: opus`, `tools: Read, Glob, Grep, Bash`. No `wk.sh`, no `wk.ps1`, no skill. It documents the `features/__chore/` convention and the init script contract.

## Acceptance Criteria

- AC-WORKTREE-1 : Given un repo projet avec `features/__chore/setup.sh` et sans herdr, When je tape `wk ma-feat`, Then la branche `feat/ma-feat` existe, son worktree est créé à l'emplacement herdr, le script d'init a tourné, et le rapport donne le chemin, signale herdr absent et rappelle que les permissions locales ne suivent pas.
- AC-WORKTREE-2 : Given herdr installé, When je tape `wk ma-feat`, Then le workspace herdr s'ouvre sur le worktree, via `worktree open` si un worktree portait déjà la branche et `worktree create` sinon, placé par herdr.
- AC-WORKTREE-3 : Given la branche déjà active dans un worktree, y compris fait à la main hors de l'emplacement herdr, When je tape `wk ma-feat`, Then ce worktree est repris là où il est, rien n'est créé et le script d'init ne rejoue pas.
- AC-WORKTREE-4 : Given un epic, When je tape `wk mon-epic`, Then la branche est `epic/mon-epic` ; et `wk ma-story` sur une story de cet epic ouvre `feat/ma-story`, le rapport signalant le worktree de l'epic s'il existe.
- AC-WORKTREE-5 : Given une story ou un epic DONE, When je lance `wk close`, Then le worktree est retiré (`herdr worktree remove` ou `git worktree remove`) et la branche reste ; rien n'est mergé.
- AC-WORKTREE-6 : Given les cas limites, When on les rejoue, Then `wk` ne bascule jamais le checkout principal ; `wk close` lancé depuis le worktree qu'il ferme est refusé, le rapport donnant la commande à lancer depuis le checkout principal ; une branche active dans le checkout principal est signalée au lieu d'être dupliquée ; sans script d'init le worktree est créé et le rapport le dit ; un script d'init en échec laisse le worktree en place avec l'erreur au rapport ; sous Windows `setup.ps1` tourne sans partie herdr ; `wk` sur `<claude-config>` est refusé.

Edge cases to test:

- A branch that exists without a worktree (after a `wk close`): recreated at the herdr location from the existing branch, init runs again.
- With herdr, a hand-made worktree outside `~/.herdr/worktrees` (`~/code/ubuntu-system-vocal`): `herdr worktree open` adopts it in place.
- `wk` run from inside another linked worktree of the same repo: same location, same main checkout as from the main checkout.
- herdr installed but its server stopped: git path, report `herdr: unreachable`; a later herdr finds the worktree where it expects it.
- A name that is both an epic and a story: refused; `wk feat/<name>` and `wk epic/<name>` both work.
- `wk close` on a worktree with uncommitted changes: refused, nothing removed.

## Dependencies

- Blocks: worktree-sync (extends wkman with `wk sync`), chore-ignore (needs the `__chore` name settled here).
- `features/__chore/setup.sh` of `~/code/ubuntu-system` is written in that repo, outside this feature.
