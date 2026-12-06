---
lastUpdate: '2026-12-06'
feature: boss-prepare
infix: BOSSPREPARE
status: IMPLEMENTED
statusDate: '2026-12-06'
commit: 'a59e10a'
sources: '[story](boss-prepare.story.md), [brainstorm](boss-prepare.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: boss prepare makes the repository ready for boss runs

Status note: validated by boss atw

## Goal

`harness check clean --classify` labels each dirty tracked path with the Compound owner it belongs to, or `other`, and reports the git states that forbid a commit. `boss prepare` reads that output, commits the Compound documents one commit per owner, commits the code paths the user confirmed by name, runs the update chain of its target, and reports the branch, the commits and the state of each epic. pmf runs the same commits before its update. Why: [story](boss-prepare.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: boss.md]
      │ CLI
      └──────────→ package `rbc` in module `go`  [modified]
                       │ library
                       └──────→ package `harness` in module `go`  [modified]
```

### CLI API of package `rbc` in module `go` — modified

Client code: `agents/boss.md`, through Bash. The output without `--classify` is unchanged: boss Phase 1 and §Update read it.

```
rbc harness check clean [--target <path>[,<path>…]] --classify
  <path>  : as today, a `.story.md`, an `.epic.md` or a folder holding an `*.epic.md`; optional
  stdout  : either one line per unsafe state, `unsafe <reason>`, and nothing else
              reason: detached HEAD | merge in progress | rebase in progress
                    | cherry-pick in progress | revert in progress
            or one line per tracked path that differs from HEAD, staged or not, `<class> <path>`, sorted by path
              class: target        a path `--target` tolerates
                   | epic:<slug>   a Compound document under the folder of the epic `<slug>.epic.md`, sibling stories included
                   | story:<slug>  a Compound document in the folder of the story `<slug>.story.md`, no epic above it
                   | other         anything else: code, config, an unmerged path, a Compound document with no owner
  exit 0  : no line
  exit 1  : lines printed, `unsafe` or classified
  exit 5  : not a repository, unknown argument, a <path> that is none of the three (one stderr line)
```

Rules of the classes, first match wins:

1. An unmerged path is `other`, whatever its name.
2. A path `--target` tolerates is `target` (story target: its story, brainstorm, design and the fix document of its owner; epic target: every Compound document under the epic folder, `__done/`, `__future/`, `__chore/` and dotted folders skipped).
3. A path ending in `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md`, `.fix.md` or `.bulk.md`, whose nearest ancestor folder holds an `*.epic.md`: `epic:<stem of that file>`, first in byte order when several.
4. Same suffixes, no epic above, its folder holds a `<slug>.story.md`: `story:<slug>`.
5. Anything else: `other`.

A deleted path is classified by its folder as it stands on disk: a consumed bulk next to its epic is `epic:<slug>` or `target`.

### library API of package `harness` in module `go` — modified

```ts
type DirtyPath = {
  class: string; // "target" | "epic:<slug>" | "story:<slug>" | "other"
  path: string;  // relative to the worktree root, `/` separators
}
type CleanState = {
  unsafe: string[];   // the reasons of §CLI, empty when a commit is safe
  paths: DirtyPath[]; // empty when unsafe is not; sorted by path
}

interface harness {
  CheckClean(dir: string, ...targets: string[]): string[]; // unchanged
  /** reads git and the file system, writes nothing.
   *  Errors: ErrNotRepository; *FieldError{Field: "target"}, as CheckClean. */
  ClassifyClean(dir: string, ...targets: string[]): CleanState;
}
```

Guarantee: when `unsafe` is empty, the paths of `ClassifyClean` whose class is not `target` are exactly the paths `CheckClean` returns for the same targets.

Client code, in package `rbc` (`harnessCommand.checkClean`):

```ts
const f = flags(args, ["--target"], ["--classify"]);
const state = harness.ClassifyClean(c.dir(), ...targets); // *FieldError → exit 5
state.unsafe.forEach(r => stdio.Out.println("unsafe " + r));
state.paths.forEach(p => stdio.Out.println(p.class + " " + p.path));
return state.unsafe.length + state.paths.length > 0 ? exitCheckFailed : 0;
```

### agent API of package `agents` (`boss`) — modified

An agent's API is its request and its final message.

```
boss prepare [<target>] [with <path>, <path>]
  <target>  : an epic or a story, resolved as Phase 2 Target, like `boss update <target>`; none: every epic
  refused   : a mode word, `until`, `deliver`, `new story`, `on <branch>`
              `boss refused: prepare takes [<target>] [with <path>, <path>] only.`
  runs      : the prepare commits, then the update chain of §Update on <target>, then the report
              no target: the prepare commits and the report, no update
  never     : a branch switch, created or merged; stash, checkout, reset; push; `harness write`
```

Prepare commits, in order, every commit by `git commit --only -m <message> -- <paths>`:

1. `rbc harness check clean [--target <target paths>] --classify`. An `unsafe` line: stop, nothing committed. Exit 5: stop with the stderr line.
2. `target` paths: `docs(<target>): prepare`, `<target>` the epic or story slug.
3. Each `epic:<slug>` group, slug order: `docs(<slug>): prepare`.
4. Each `story:<slug>` group, slug order: `docs(<slug>): prepare`, reported `no epic`.
5. The `with` paths that step 1 listed, whatever their class and not already committed: `chore(<target>): prepare confirmed paths`, `chore: prepare confirmed paths` with no target. A `with` path step 1 did not list is reported `ignored, not modified` and committed by no step.
6. `other` paths left unconfirmed: stop after the commits above, no update; the report lists them and the relaunch line.

The `with` paths are matched verbatim against the paths of step 1. Boss keeps no memory of an earlier stop: a confirmed path is committed when it is dirty at this run, listed in the stop or not.

The update chain is §Update steps 1 to 7 on the target, epic or story; Phase 1 does not run, so prepare switches no branch. Without a target no update runs: atw and pmf run their own on their target first.

Report, the last message:

```
boss prepare agent-iteration — epic/agent-iteration
Commits:
    - 4f2a9c1 docs(agent-iteration): prepare
    - 7c1d0e2 docs(billing): prepare
    - 9b3e1f0 docs(lonely-page): prepare — no epic
    - 3b9e1a4 chore(agent-iteration): prepare confirmed paths — go/cmd/rbc/harness.go
Ignored, not modified: go/go.mod
Update: storyman, designman boss-prepare — commit 8d02f7c
Epics:
    - agent-iteration: ready
    - billing: blocked by drop-nxt, invoices (not found)
    - invoices: pending RLOQ OQ-INVOICES-2, Gap-INVOICES-1
    - search: blocked by billing; pending RLOQ OQ-SEARCH-4
```

```
boss prepare agent-iteration — epic/agent-iteration
Commits:
    - 4f2a9c1 docs(agent-iteration): prepare
Stopped: code or config modified, nothing committed for:
    - go/cmd/rbc/harness.go
    - hooks/permissions.template.json
Relaunch to commit them: boss prepare agent-iteration with go/cmd/rbc/harness.go, hooks/permissions.template.json
```

```
boss prepare agent-iteration — detached HEAD
boss stopped: detached HEAD, nothing committed.
```

- Header: the target, or `all epics`, and the current branch (`git branch --show-current`), `detached HEAD` when empty.
- `Commits: none` on a clean tree. The `Update:` line is §Update's.
- `Epics:` one line per epic of `features/**/*.epic.md` outside `__done/`, `__future/`, `__chore/`, done epics omitted; with a target, the line of its epic only, or `<story>: no epic`.
- `blocked by <items>`: the unsatisfied `dependsOn` items, worded as §pmf (`<item>`, `<item> (not found)`, `<item> (ambiguous)`), a cycle read blocked. `pending RLOQ <keys>`: the entries carrying `- Rloq: true` and an empty `Resolution:` in the epic document and the story, brainstorm and design documents under its folder; a keyless entry shows its file name. Both facts on one line, joined by `; `. Neither: `ready`.

pmf, order of a run: Pick of the epic (read only) → prepare commits on the picked epic (steps 1 to 6, no update) → `harness check clean --target <epic folder>` → `harness write --preset pmf` → update → step 1. A prepare stop ends the run before `harness write`, so the rollback tag never covers the prepare commits.

rloq and atw runs: unchanged. Phase 1 keeps its refusal on a dirty tree, and the update already runs before the phases (boss-update).

## Technical Constraints

- Go 1.23, no cgo. A change under `go/` rebuilds the committed executables, `cd go && go run ./cmd/build build`; `go run ./cmd/build check` then passes on the fingerprint.
- `ClassifyClean` reuses `toleranceOf` for `target` and the marker files `dirtyFailure` reads (`rebase-merge`, `rebase-apply`, `MERGE_HEAD`, `CHERRY_PICK_HEAD`), plus `REVERT_HEAD`, located with `git rev-parse --git-path`. Detached HEAD: `git symbolic-ref -q HEAD` fails.
- `git commit --only -- <paths>` commits the working state of those paths and leaves every other index entry staged: files staged by another session stay staged and out of the commit. `git add` followed by `git commit` would carry them, and is not used. A deleted path known to HEAD is accepted by the pathspec.
- `git status --porcelain=v1 -z` gives paths relative to the worktree root with `/`, on Windows included; the class lookup works in that form.
- `with` splits on `, `: a path holding `, ` cannot be confirmed. Compound and code paths of the plugin hold none.

## Requirements

Classification:

- R-BOSSPREPARE-01: `harness check clean --classify` prints `<class> <path>` per dirty tracked path, classes and rules of §Boundaries; without `--classify` the output and exits are those of today.
- R-BOSSPREPARE-02: with `--classify`, a detached HEAD, or a merge, rebase, cherry-pick or revert in progress, prints one `unsafe <reason>` line per fact and no path, exit 1, even on a clean tree.
- R-BOSSPREPARE-03: `target` holds exactly the paths `--target` tolerates; with a story target, a sibling story of the same epic is `epic:<slug>`.
- R-BOSSPREPARE-04: an unmerged path is `other`; a deleted Compound document is classified by its folder; untracked and ignored files never appear.
- R-BOSSPREPARE-05: `--classify` works with or without `--target`; it reads git and the file system and writes nothing.

Prepare:

- R-BOSSPREPARE-21: `boss prepare` runs the prepare commits of §Boundaries in order, one commit per owner, every commit by `git commit --only -- <paths>`, never `git add .`, stash, checkout, reset or push.
- R-BOSSPREPARE-22: an `unsafe` line or a `check clean` exit 5 stops prepare before any commit; the report names the cause.
- R-BOSSPREPARE-23: `other` paths not confirmed by `with` are never committed; prepare stops after the document commits, runs no update, lists the paths and prints the relaunch line `boss prepare [<target>] with <path>, <path>`.
- R-BOSSPREPARE-24: `with` takes paths only, no global word; a confirmed path dirty at this run is committed in the `chore(...)` commit and listed in the report, a confirmed path not dirty is reported ignored.
- R-BOSSPREPARE-25: prepare commits on the current branch whatever it is, never switches, creates or merges one, and its report names the branch (D49).
- R-BOSSPREPARE-26: after the commits, with a target and no stop, prepare runs the update chain of §Update on the target, without Phase 1; without a target it runs none.
- R-BOSSPREPARE-27: the report gives the commits, the ignored paths, the update line, then one line per epic: `ready`, `blocked by <items>`, `pending RLOQ <keys>`, or both facts on one line.
- R-BOSSPREPARE-28: a clean tree gives no commit and the report alone; a second run right after commits nothing.
- R-BOSSPREPARE-29: prepare writes no state file and no document; `harness check doc` does not run, no agent wrote the committed documents.
- R-BOSSPREPARE-30: `boss prepare` with a mode word, `until`, `deliver`, `new story` or `on <branch>` is refused, nothing written; it runs the same with pmf on, without pushing.
- R-BOSSPREPARE-31: `<target>` is an epic or a story, resolved as Phase 2 Target; a story target commits its documents in `docs(<story>): prepare` and runs the update on the story.

Chain with the runs:

- R-BOSSPREPARE-41: pmf runs the prepare commits on the picked epic before `harness check clean --target`, `harness write` and the update; a prepare stop ends the pmf run before `harness write`.
- R-BOSSPREPARE-42: atw and rloq runs keep Phase 1 and its refusal on a dirty tree; their update keeps running before the phases.

Vocabulary:

- R-BOSSPREPARE-61: `ubiquitous-language.md` gains the entry `prepare`, one line: makes the repository ready for boss runs; the roadmap `prepare` removed by drop-roadmap-prepare is another word, and the Go comments citing that design refer to it.
- R-BOSSPREPARE-62: the commit sentence of `skills/compound-routine/SKILL.md` §boss names `boss prepare`, which commits on the current branch.

## Acceptance Criteria

- AC-BOSSPREPARE-1 : Given seuls des documents Compound de la cible sont modifiés, When `boss prepare <epic>` tourne, Then ils sont commités (`docs(<epic>): prepare`), puis `boss update` replie les réponses dans son propre commit, l'arbre est propre et le rapport nomme les commits
- AC-BOSSPREPARE-2 : Given des documents Compound d'autres épiques sont modifiés, When `boss prepare` tourne, Then un commit séparé par épique les enregistre et le rapport les nomme ; une story sœur de la cible compte comme document de son épique, pas de la cible ; une story sans épique a son propre commit, nommé d'après elle, et le rapport dit qu'elle n'a pas d'épique ; un document suivi supprimé (bulk consommé) est commité avec les documents de son épique
- AC-BOSSPREPARE-3 : Given un fichier de code ou de configuration est modifié, When `boss prepare` tourne, Then rien n'est commité pour ce fichier, boss s'arrête en listant les chemins et la relance qui les confirme, `boss prepare <epic> with <chemin>, <chemin>`, sans stash, checkout ni reset ; les documents Compound modifiés dans le même temps sont déjà commités et l'arrêt ne les défait pas
- AC-BOSSPREPARE-4 : Given boss s'est arrêté sur des fichiers de code, When Nicolas relance `boss prepare <epic> with <chemin>, <chemin>`, Then seuls ces chemins (pas de mot global `all`) sont commités avec le reste et les autres restent intacts ; un chemin non modifié est rapporté ignoré ; un chemin absent de la liste de l'arrêt n'est commité que s'il est modifié à cet instant, et le rapport le liste
- AC-BOSSPREPARE-5 : Given aucune cible, When `boss prepare` tourne, Then toutes les épiques sont traitées et le rapport donne pour chacune : prête, bloquée par `dependsOn` (avec la cause), RLOQs en attente (avec les clés) ; une épique à la fois bloquée et avec des RLOQs en attente montre les deux faits sur sa ligne
- AC-BOSSPREPARE-6 : Given `boss atw` ou pmf, When le run démarre, Then atw fait un `boss update` avant le run, pmf fait prepare puis update, et un arbre encore sale pour une autre raison garde le refus actuel
- AC-BOSSPREPARE-7 : Given les cas limites, When ils sont rejoués, Then arbre déjà propre : aucun commit, rapport seul ; fichier non suivi : ignoré ; épique bloquée : rapportée, jamais lancée ; branche courante quelle qu'elle soit : commit sur elle sans en changer, le rapport nomme la branche ; HEAD détaché : arrêt, rien commité, le rapport le dit ; fusion ou rebase en cours : arrêt, rien commité ; fichiers déjà indexés par une autre session : seuls les chemins classés sont commités, par chemin explicite, les autres restent indexés

Edge cases to test:

- A story target and a modified sibling story of its epic: the sibling is `epic:<slug>`, committed in its epic's commit, not the target's.
- A standalone story with a modified design: its own `docs(<slug>): prepare` commit, reported `no epic`.
- A consumed bulk deleted from the tree: the deletion lands in its epic's commit.
- A modified document and a modified code file of the same epic: the document committed, the code listed, stop before the update, the document commit kept.
- A relaunch with a `with` path that is not modified: reported ignored, nothing committed for it.
- A relaunch with a `with` path absent from the stop's list but modified since: committed and listed.
- A file staged by another session and outside the classified paths: still staged after prepare, absent from every prepare commit.
- A detached HEAD on a clean tree: stop, nothing committed, no update.
- A merge in progress, conflicts already resolved: stop, nothing committed.
- An unmerged Compound document after a conflicting stash pop: `other`, never committed without `with`.
- An epic both blocked by `dependsOn` and carrying pending RLOQs: both facts on its line.
- pmf on a dirty code file: the run stops at prepare, no `harness write`, no rollback tag.
- prepare on `main`: commits on `main`, no switch, the header names `main`.

## Dependencies

- Depends on: boss-update (SUBMITTED), whose update chain prepare runs and whose `--target` tolerance gives the class `target`.
