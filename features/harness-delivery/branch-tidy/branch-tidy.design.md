---
lastUpdate: '2026-11-29'
feature: branch-tidy
infix: BRANCHTIDY
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: 'a0e6ab0'
sources: '[story](./branch-tidy.story.md), [brainstorm](./branch-tidy.brainstorm.md), [epic](../harness-delivery.epic.md), [decisions](../decisions-and-questions.md), [merge-review design](../merge-review/merge-review.design.md), [atw-state-file design](../../harness-mechanics/atw-state-file/atw-state-file.design.md)'
---
# Design: tidy the feature branch before the merge

Status note: validated by boss atw

## Goal

`internal/harness` gains `CheckTree`, `TidyRun` and `TidyPush`; `rb-compound harness` exposes them as `check tree`, `tidy run` and `tidy push`, and `harness write` gains `--deliver <branch>`, the only writer of `delivery.branch`. `boss-method` commits each correction after a rejection as a fixup, and its delivery runs tidy, push, then the review of merge-review. `commit` exempts the `fixup!` subject from its convention. Why: [story](./branch-tidy.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  skill `boss-method` [modified]      skill `commit` [modified]
      │ CLI                           (prose: the fixup subject)
      ↓
  package `cmd/rb-compound` [modified: harness.go]
      │ library
      ↓
  package `internal/harness` [modified: store.go, new tidy.go]
      │
      ├──→ .harness-state.json (read; written by `write --deliver`)
      └──→ git (process: rev-parse, log, diff, rebase, reset, push)
```

`mergeBase`, `runGit`, `State`, `Delivery`, `CheckVerdict` and the review commands are unchanged. permission-guard (same batch) lets `tidy push` through: AC-PERMISSIONGUARD-2.

### CLI API of package `cmd/rb-compound` (`rb-compound harness`) — modified

Client code: skill `boss-method`. Same entries of `go/bin`, same `allowed-tools` pattern `harness *`.

```
rb-compound harness check tree --before <commit> --after <commit>
    exit 0  same tree, stdout empty
    exit 1  one differing path per line, sorted
    exit 5  invalid use, one stderr line: missing flag, unknown commit, not a repository

rb-compound harness tidy run
    exit 0  stdout: the head sha before (unchanged head when nothing to tidy)
    exit 1  line 1: refused: <reason> | rolled back: <reason>, then the detail lines
    exit 5  invalid use, one stderr line: an argument, not a repository,
            no state file, unreadable state file, no base

rb-compound harness tidy push
    exit 0  stdout: pushed <remote> <branch> <sha>
    exit 1  line 1: refused: <reason>, then the detail lines
    exit 5  invalid use, same list as tidy run

rb-compound harness write --preset atw|pmf --batch <batch> [--reset] [--deliver <branch>]
    unchanged codes; --deliver refused (exit 1, stderr `delivery.branch: <rule>`)
    with --preset pmf, an empty name, develop or main
```

`tidy run` line 1 and its detail lines:

```
refused: delivery.tidy false
refused: protected branch <develop|main|detached HEAD>
refused: dirty worktree                    then `git status --short` lines, tracked only
refused: not a fixup                       then `<short sha> <subject>` of each squash!/amend! commit
rolled back: conflict                      then the conflicting paths
rolled back: tree differs                  then the differing paths (as check tree)
rolled back: fixup left                    then `<short sha> <subject>`: target not on the branch
```

`tidy push` line 1, after which a rejected push prints git's last stderr line:

```
refused: delivery.tidy false
refused: no explicit delivery
refused: protected branch <develop|main|detached HEAD>
refused: not the delivery branch <current>, delivery <delivery.branch>
refused: fixup left                        then `<short sha> <subject>`
refused: no remote <name>
refused: push rejected                     then git's line (`stale info` for a lease)
```

Only the first failing reason is printed, in the order above. `tidy` with no or another subcommand is exit 5.

### library API of package `internal/harness` — modified

Client code: package `cmd/rb-compound`.

Types:

```go
type TidyReason string // TidyOff, NoDelivery, ProtectedBranch, NotDeliveryBranch, DirtyWorktree, NotFixup, Conflict, TreeDiffers, FixupLeft, NoRemote, PushRejected
type TidyFailure struct {
    Reason     TidyReason
    RolledBack bool     // a rewrite ran and was undone
    Value      string   // protected branch, current/delivery branch, remote, git line
    Lines      []string // paths, or `<short sha> <subject>`, per reason
}
type Tidy struct { Before, After string } // full shas; After == Before when nothing was rewritten
type Pushed struct { Remote, Branch, Head string }
var ErrUnknownCommit error // CheckTree: a commit git cannot resolve
```

Interfaces:

```go
// CheckTree compares the trees of two commits; empty: same tree. Writes nothing.
CheckTree(dir, before, after string) ([]string, error)
// TidyRun absorbs the fixups of base..HEAD; a *TidyFailure leaves HEAD at Before.
TidyRun(dir string) (Tidy, error)
// TidyPush force-pushes the delivery branch with lease; a *TidyFailure pushed nothing.
TidyPush(dir string) (Pushed, error)
(*TidyFailure) Error() string
(*TidyFailure) Lines() []string // stdout of tidy run and tidy push, line 1 first

type StateStore interface {
    // … unchanged methods
    Deliver(branch string) error // sets delivery.branch; *FieldError for empty, develop, main
}
```

Errors: `ErrAbsent` (no state file), `ErrNotRepository`, `ErrNoBase` (neither develop nor main), `ErrUnknownCommit`, a `*FieldError` for an unreadable state: all exit 5. A `*TidyFailure`: exit 1.

Invariants:

- `CheckTree` passes iff `<before>^{tree}` equals `<after>^{tree}`. On a difference, the paths come from `git diff --name-only --no-renames <before> <after>`: a rename prints both paths.
- The base is `mergeBase(top, "")`: develop, else main (D15). No flag, no CLAUDE.md read; the tidy never moves the branch onto another base.
- A fixup is a commit of base..HEAD whose subject starts with `fixup! `. A subject starting with `squash! ` or `amend! ` refuses the tidy before any rewrite: it would change a message, and it would open an editor.
- Dirty means a tracked change, staged or not, or a rebase, merge or cherry-pick in progress in this worktree. Untracked files do not count and are never touched: `.harness-state.json`, `.harness-reports/` and `.harness-verdict.json` survive a rollback.
- No fixup in base..HEAD: no git write, `After == Before`. This covers a branch already tidied.
- The rewrite is one `git rebase -i --autosquash <base>` with `GIT_SEQUENCE_EDITOR=true`, no `--rebase-merges`: a merge commit is flattened, the tree check decides. Nothing else of the history changes (D14).
- After the rebase, `CheckTree(Before, HEAD)` must pass, then no fixup may remain in base..HEAD. A conflict runs `git rebase --abort`; a differing tree or a fixup left runs `git reset --hard <Before>`. In every failure, HEAD ends at `Before`.
- `TidyPush` checks, in order: `delivery.tidy`, `delivery.branch` non-empty, current branch neither develop, main nor detached, current branch equal to `delivery.branch`, no fixup in base..HEAD. The remote is the upstream remote of the branch (`branch.<name>.remote`), else `origin`.
- The push is `git push --set-upstream --force-with-lease=<branch>:<expected> <remote> HEAD:refs/heads/<branch>`, `<expected>` the sha of `refs/remotes/<remote>/<branch>`, empty when absent (the remote branch must not exist). Never `--force`, never a fetch before: a fetch would refresh the lease and protect nothing.
- `Deliver` writes under the state lock. `Launch` writes `delivery.branch` empty in every outcome, a resume included: a delivery is given per invocation, never inherited: a field inherited by a resume would push on a run the user did not mark (D20).

Client code, in package `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/harness"

tidy, err := harness.TidyRun(c.dir())
var failure *harness.TidyFailure
if errors.As(err, &failure) {
    for _, line := range failure.Lines() { fmt.Fprintln(stdio.Out, line) }
    return exitCheckFailed
}
if err != nil { return harnessFail(stdio, exitCheckUsage, err.Error()) }
fmt.Fprintln(stdio.Out, tidy.Before)
```

### skill `boss-method` — modified

Client code: agent `rb-compound:boss`. Decisions D20 (explicit delivery) and D21 (stop on a tidy failure) of [decisions](../decisions-and-questions.md).

- Input: `boss atw <epic> [on <branch>] deliver [<stop>]`. The word `deliver` is the explicit delivery: the launch becomes `harness write --preset atw --batch <batch> --deliver <expected branch of Phase 1>`. Without it, no `--deliver`. Editing the state file by hand is not a delivery: the Boss would write it, and the authorization would be its own.
- §Commits: a correction after a CI or review rejection, once the story's `feat` commit exists, is `git commit --fixup=<sha of that feat commit> -m "<rejection: the check report line, the verdict gap line or the CI job>"`. A correction spanning two stories is one fixup per story. The fix loop's corrections inside Phase 6, before the story commit, are unchanged.
- The "NEVER push, pmf apart" rule becomes: in atw, push only through `harness tidy push`; in pmf, §pmf; otherwise never.
- Phase 7 bis becomes the delivery, atw only, before the review steps of merge-review:
  1. `harness tidy run`. Exit 0: step 2. Exit 1: stop on motive 7, detail the stdout lines, no push and no review; the branch is back at its head before the tidy, the human tidies or pushes by hand. Exit 5: Boss's own call to fix.
  2. With `delivery.branch` set: `harness tidy push`, exit 1 stops on motive 7 the same way. Without it: no push, the report says `Not pushed: no explicit delivery`.
  3. The three review steps of merge-review. A correction after a failure (fixup above) goes back to step 1 here, never to `check report`: tidy, push, then a full review on the new head.
- `references/stop-list.md`: the motive 7 coverage line names a refused or rolled-back `tidy run` and a refused `tidy push`.

### skill `commit` — modified

Client code: every agent that commits. A subject `fixup! <subject of the target>` is git's, exempt from `type(scope): description`; its body carries the rejection reason. The commits that remain after the tidy follow the convention. No AI attribution in a fixup either.

## Technical Constraints

- Go 1.23, standard library and the `git` executable only, as the rest of `internal/harness`. Git through `exec` without shell. `runGit` has no environment parameter: the rebase needs a variant that adds `GIT_SEQUENCE_EDITOR=true` to the inherited environment; git runs that value through its own shell, present in Git for Windows.
- The rebase state lives in the git dir of the worktree: "in progress" is read with `git rev-parse --git-path rebase-merge` (and `rebase-apply`, `MERGE_HEAD`, `CHERRY_PICK_HEAD`), correct in a linked worktree.
- `--force-with-lease=<ref>:<expect>` with an empty expect needs git 1.8.5 or later; no other version constraint.
- The rebase needs a committer identity, as the Boss's own commits already do.
- Any change under `go/` ships with `go/bin` rebuilt and `fingerprint.txt` rewritten by `go run ./cmd/build build`, in the same commit; `go run ./cmd/build check` must exit 0.
- Go tests run on throwaway repositories, a bare repository standing for the remote.

## Requirements

Tree check:

- R-BRANCHTIDY-01: `CheckTree` passes iff the two tree ids are equal, else returns the differing paths sorted; it writes nothing.
- R-BRANCHTIDY-02: `check tree --before --after` exits 0 on pass, 1 with one path per line, 5 on invalid use.

Tidy:

- R-BRANCHTIDY-21: `TidyRun` refuses with no rewrite when `delivery.tidy` is false, on develop, main or a detached HEAD, on a dirty worktree, and on a `squash!` or `amend!` commit in base..HEAD; no state file is `ErrAbsent`.
- R-BRANCHTIDY-22: The base is the harness `mergeBase` (develop, else main), with no flag.
- R-BRANCHTIDY-23: With no fixup in base..HEAD, `TidyRun` writes nothing and returns `After == Before`.
- R-BRANCHTIDY-24: Otherwise it runs one non-interactive `rebase -i --autosquash` onto the base, without `--rebase-merges`; the commits other than fixups keep their content and message.
- R-BRANCHTIDY-25: After the rebase, a differing tree or a fixup left resets HEAD to `Before`; a conflict aborts the rebase; each failure names its paths or commits.
- R-BRANCHTIDY-26: `tidy run` prints the sha before on exit 0, the failure lines on exit 1.

Push:

- R-BRANCHTIDY-41: `TidyPush` refuses, pushing nothing, when `delivery.tidy` is false, `delivery.branch` is empty, the current branch is develop, main, detached or not `delivery.branch`, or a fixup remains in base..HEAD; no state file is `ErrAbsent`.
- R-BRANCHTIDY-42: It pushes HEAD to the branch's upstream remote, else `origin`, with `--force-with-lease` set to the remote-tracking sha, empty when absent, never fetching and never `--force`.
- R-BRANCHTIDY-43: A rejected push exits 1 with git's line and leaves the remote unchanged.

Explicit delivery:

- R-BRANCHTIDY-61: `harness write --deliver <branch>` sets `delivery.branch` through `StateStore.Deliver`; refused with `--preset pmf`, an empty name, develop or main.
- R-BRANCHTIDY-62: Every `Launch` writes `delivery.branch` empty; only `--deliver` on the same invocation sets it.

Skills:

- R-BRANCHTIDY-81: `boss-method` commits a correction after a CI or review rejection as a fixup of the story's `feat` commit, the rejection reason in its body, one fixup per story.
- R-BRANCHTIDY-82: In atw, the delivery runs `tidy run`, then `tidy push` when `delivery.branch` is set, then the review; a correction goes back to `tidy run` and a full review.
- R-BRANCHTIDY-83: A `tidy run` or `tidy push` exit 1 stops the run on motive 7 with the stdout lines; `stop-list.md` names both.
- R-BRANCHTIDY-84: In atw the Boss pushes only through `tidy push`; the request word `deliver` passes `--deliver <expected branch>` to `harness write`.
- R-BRANCHTIDY-85: `commit` exempts the `fixup! <subject>` subject from `type(scope): description` and keeps the convention for every other commit.

## Acceptance Criteria

- AC-BRANCHTIDY-1 : Given une correction après un rejet de CI ou de revue, When le Boss la commit, Then c'est un commit fixup rattaché au commit `feat` de la story qu'il corrige, la raison du rejet dans son corps, lisible dans l'historique avant rangement
- AC-BRANCHTIDY-2 : Given une branche de feature avec des commits fixup, When le Boss lance le rangement avant la fusion, Then la branche ne porte plus aucun fixup, chaque correction est absorbée dans son commit cible, et les autres commits sont inchangés
- AC-BRANCHTIDY-3 : Given une branche rangée, When le contrôle d'arbre compare l'état d'avant et d'après, Then il passe seulement si les deux arbres sont identiques, sans diff
- AC-BRANCHTIDY-4 : Given un rangement qui échoue (conflit de rebase, arbre différent, fixup restant), When la commande s'arrête, Then la branche est revenue d'elle-même à l'état d'avant rangement, rien n'est poussé, et l'échec nomme les fichiers qui diffèrent
- AC-BRANCHTIDY-5 : Given une branche rangée et contrôlée, When le Boss pousse, Then le push est forcé avec lease sur la branche de feature de la livraison explicite (`delivery.branch` du fichier d'état), jamais sur develop, main ni une autre branche, et il est refusé sans fichier d'état ou sans livraison explicite
- AC-BRANCHTIDY-6 : Given la livraison, When le Boss enchaîne rangement, push puis revue de fusion, Then la CI et la revue finale tournent sur la tête rangée, et une correction après rejet repasse par le rangement et une revue complète
- AC-BRANCHTIDY-7 : Given les cas limites, When ils sont rejoués, Then la branche sans fixup, ou déjà rangée, passe sans réécriture et garde son sha de tête ; un fixup dont la cible est avant la base (déjà dans develop) fait échouer le rangement, branche intacte ; une branche avec un merge de develop est aplatie et l'arbre décide ; un worktree sale refuse le rangement sans rien toucher ; un lease refusé (la branche distante a bougé) n'écrase rien et s'arrête ; un état d'épique en PMF (`tidy` faux) ne range ni ne pousse de force

Edge cases to test:

- A second `tidy run` on a tidied branch keeps the head sha, so a verdict written in between stays valid.
- A `tidy run` that rewrites the head turns an earlier verdict `stale`.
- A fixup whose target is in develop: rolled back, `fixup left`, head at `Before`.
- A merge of develop whose resolution adds content: flattened, `tree differs`, rolled back; a merge with no added content passes.
- An untracked file survives a rollback; a tracked change refuses before any rewrite.
- A `squash!` commit on the branch: refused before any rewrite.
- A first push, no remote branch yet: pushed under an empty lease; the remote branch created meanwhile: rejected.
- The remote branch moved since the last fetch: rejected, remote unchanged.
- `delivery.branch` set but the current branch differs, or names develop by hand: refused.

## Dependencies

- Depends on: atw-state-file (`Delivery{Branch, Merge, Tidy}`, `StateStore`), merge-review (the `stale` rule and the review steps of Phase 7 bis), Gap-HARNESS-1 of [harness.epic.md](../../harness/harness.epic.md) (push of the feature branch only, on explicit delivery).
- Same batch: permission-guard; its hook lets `rb-compound harness tidy push` through, and refuses a direct `git push` to develop or main.
- Blocks: merge-gate (B11) reads the tidied head.
