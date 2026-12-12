---
feature: no-git-flow
infix: NOGITFLOW
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'c3973d8'
sources: '[story](no-git-flow.story.md), [brainstorm](no-git-flow.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: RBC imposes no Git flow

Status note: validated by boss atw

## Goal

boss commits every step on the current branch (or on HEAD when detached), reads no expected branch, and runs no delivery phase. The `harness` CLI loses `settings.workBranch` and `write --deliver`, and `check clean` reports a merge or rebase in progress so that boss refuses it like a dirty tree. Why: [story](no-git-flow.story.md).

## Boundaries

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
  tag deleted
}
model {
  user = external 'Nicolas at a CLI'
  boss = package 'agents/boss.md' {
    #modified
  }
  delivery = package 'references/boss/delivery.md' {
    #deleted
  }
  rbc = package 'go/cmd/rbc' {
    #modified
  }
  harness = package 'go/internal/harness' {
    #modified
  }
  git = external 'git'
  user -> boss 'CLI'
  boss -> delivery 'CLI'
  boss -> rbc 'CLI'
  rbc -> harness 'library'
  harness -> git 'CLI'
}
```

- CLI API of package `boss` (`agents/boss.md`) — modified

```
boss [atw | all the way] <target> [until <step>]
boss [atw | all the way] resolve <target>
boss prepare [<target>] [with <path>, <path>]          unchanged

Refused before Phase 1, nothing written, no state file, no commit:
  deliver                 boss refused: deliver is not part of RBC; deliver with your own skill.
  on <branch>, sur <b>    boss refused: on <branch>: boss commits on the current branch; switch it yourself, then relaunch.
  (prepare keeps its own refusal line for both words)

Phase 1, after Target: harness check clean --target <target paths>
  exit 1, an `unsafe <reason>` line   boss refused: <reason>, finish or abort it, then relaunch.
  exit 1, path lines                  boss refused: dirty working tree, … (unchanged)
  then no branch step: no read of an expected branch, no switch, no creation, no comparison

Commits: each step on the current branch; on HEAD when detached
Report header: boss [atw] <target> — <branch> | detached HEAD
Push: pmf only, git push -u <remote> <current branch>, unchanged
Settings read: rloqAnswer, stopRight (workBranch gone)
Epic of a story: the folder above it holding a *.epic.md (Target), never the branch
  story whose `epic` key names an epic no folder above it holds:
                          boss stopped: <story> names epic <epic>, not found above it; pass the epic path.
                          nothing written
Detached HEAD: rloq and atw commit on HEAD; pmf refused at launch by harness write
```

- CLI API of package `delivery` (`references/boss/delivery.md`) — deleted: delivering depends on each user's Git flow; boss loses §Delivery and every call to `harness tidy`, `harness forge`, `harness check gate`, `harness check forge`.

- CLI API of package `go/cmd/rbc` in module `go` — modified

```
rbc harness write --preset atw|pmf --target <slug> [--reset]
  --deliver <branch>       exit 1, stderr `unknown argument "--deliver"`, nothing written
  detached HEAD            atw accepted; pmf refused, `detached HEAD: pmf needs a current branch` (unchanged)

rbc harness check clean [--target <paths>]
  stdout  unsafe <reason>  one per operation in progress, first: merge, rebase, cherry-pick, revert
          <path>           one per dirty tracked path (unchanged)
  exit    0 clean; 1 unsafe or path lines; 5 invalid use
  a detached HEAD alone is not unsafe here; --classify unchanged (detached HEAD stays unsafe)

rbc harness check gate | forge open-pr   without --epic
  exit 5, stderr `no epic given: pass --epic`; the branch is never read

rbc harness read   `settings` carries rloqAnswer, stopRight, pullRequest
```

- library API of package `go/internal/harness` in module `go` — modified

Types:

```ts
type Settings = {
  rloqAnswer: 'human' | 'boss';
  stopRight: 'free' | 'stop-list';
  pullRequest: boolean;
  // workBranch removed: a legacy key is dropped on read, whatever its value
};
type State; // version 4, unchanged otherwise; delivery.branch still emptied by Launch
```

Interfaces:

```ts
interface Harness {
  /** unchanged: dirty tracked paths minus the targets' Compound documents */
  CheckClean(dir: string, ...targets: string[]): string[];
  /** reasons of the operations in progress, in marker order, de-duplicated:
   *  "merge in progress", "rebase in progress", "cherry-pick in progress", "revert in progress";
   *  never "detached HEAD"; writes nothing; ErrNotRepository outside a repository */
  InProgress(dir: string): string[];
}
```

Errors and guarantees:

- `ErrNoEpic` text becomes `no epic given: pass --epic`; the epic lookup with an empty epic returns it without running git.
- `StateStore.Deliver` and `CheckDeliveryBranch` stay as library code with no CLI entry point; their retirement belongs to the `harness-delivery` follow-up (decision D1 of [decisions-and-questions.md](../decisions-and-questions.md)). `settings.pullRequest`, `delivery.merge` and `delivery.tidy` stay for the same reason.
- `ClassifyClean` reports `detached HEAD` then `InProgress`, as today.

Client code, in package `go/cmd/rbc`:

```ts
import { harness } from 'internal/harness';

const reasons = harness.InProgress(c.dir());
const paths = harness.CheckClean(c.dir(), ...targets);
reasons.forEach(r => out.println('unsafe ' + r));
paths.forEach(p => out.println(p));
return reasons.length + paths.length > 0 ? exitCheckFailed : 0;
```

## Technical Constraints

- Go 1.23 (`go/go.mod`). The state decoder runs with `DisallowUnknownFields`: the `workBranch` key is removed from `settings` before decoding, in the same pass as the legacy `review` key. The schema version stays 4: a newer binary reads an older file, an older binary reads a file without `workBranch` as its default.
- Markers of an operation in progress are read through `git rev-parse --git-path <marker>`, which resolves the private git dir of a linked worktree opened by `wk`.
- During a rebase Git detaches HEAD: `check clean` reports `rebase in progress`, never `detached HEAD`.
- `agents/boss.md` is the implementation of boss: R-NOGITFLOW-01 to 07 and 21 to 24 are written there. The test of `go/internal/harness/stopmotive_test.go` reads the motive numbers of its §Stop list: removing the delivery examples of motives 2 and 3 keeps the seven numbers.
- Binary path: `${CLAUDE_PLUGIN_ROOT}/go/bin/rbc`, `rbc.exe` on Windows; `go/bin` is rebuilt after the Go change.

## Requirements

Boss pipeline:

- R-NOGITFLOW-01: Phase 1 has no branch step: boss computes no expected branch and never switches, creates or compares a branch, in rloq, atw and pmf.
- R-NOGITFLOW-02: Each step commits on the current branch; `main`, `master`, `develop` and a worktree opened by `wk` get no refusal and no specific rule.
- R-NOGITFLOW-03: On a detached HEAD, an rloq or atw run commits on HEAD and its Phase 8 header names `detached HEAD` in place of the branch; a pmf run is refused at launch by `harness write --preset pmf` (unchanged), since pmf pushes the current branch and a detached HEAD has none.
- R-NOGITFLOW-04: No run merges, rebases, syncs, tidies, opens a pull request, waits on a gate or arms an auto-merge: §Delivery is deleted, the last submit leads to Phase 8, and no agent calls `harness tidy`, `harness forge`, `harness check gate` or `harness check forge`.
- R-NOGITFLOW-05: pmf pushes the current branch only, `git push -u <remote> <branch>`, `<remote>` the upstream's remote else `origin`; unchanged.
- R-NOGITFLOW-06: The epic of a story is the folder above it holding a `*.epic.md`, read by Target, whatever the current branch; the branch name is never read for it. A story whose `epic` key names an epic no folder above it holds stops boss with the line of §Boundaries, nothing written. This is the story's case "story of an epic on a foreign branch, no epic named" (AC-NOGITFLOW-6).
- R-NOGITFLOW-07: wkbot keeps its behaviour; no `wk sync` exists and no boss step reads, opens or requires a worktree.

Boss input:

- R-NOGITFLOW-21: `deliver` in a boss request is refused with the line of §Boundaries, before Phase 1: nothing written, no state file, no commit.
- R-NOGITFLOW-22: `on <branch>` (or `sur <branche>`) in a run or resolve request is refused the same way; `resolve` accepts `[atw | all the way] <target>` only.
- R-NOGITFLOW-23: `settings.workBranch` disappears from the settings boss reads; a state that still carries it changes nothing.
- R-NOGITFLOW-24: `skills/compound-routine/SKILL.md` §boss proposes `boss atw <target>` alone, never with `on <branch>`.

Harness state:

- R-NOGITFLOW-41: `Settings.WorkBranch` is removed from the type, the defaults, the presets and the validation; a `settings.workBranch` key of any value is dropped on read and absent from every rewritten file.
- R-NOGITFLOW-42: `harness write` drops `--deliver`: the flag is an unknown argument, exit 1, nothing written.
- R-NOGITFLOW-43: A resume keeps emptying `delivery.branch` (`Launch`, unchanged): an old state carrying it starts no delivery.

Clean check:

- R-NOGITFLOW-61: `InProgress` returns the operations in progress (merge, rebase, cherry-pick, revert), detached HEAD excluded.
- R-NOGITFLOW-62: `harness check clean` without `--classify` prints one `unsafe <reason>` line per operation in progress before the path lines, exit 1.
- R-NOGITFLOW-63: Phase 1 turns an `unsafe` line into `boss refused: <reason>, finish or abort it, then relaunch.`, nothing written; the dirty-tree refusal is unchanged.

Epic lookup:

- R-NOGITFLOW-81: The epic lookup of `harness check gate` and `harness forge open-pr` needs `--epic`; without it, exit 5 `no epic given: pass --epic`, the branch never read.

Documentation:

- R-NOGITFLOW-101: The sentence `RBC imposes no Git flow and integrates nothing back.` appears once, in `README.md` §Boss, English rendering of the story's French sentence; no rule of `agents/`, `skills/` or `README.md` names `epic/<epic>` or `feat/<story>` as a branch of boss.

## Acceptance Criteria

- AC-NOGITFLOW-1 : Given une branche courante quelconque, When `boss <cible>` tourne, Then il commite chaque étape sur cette branche, sans la changer, la créer ni la comparer à une branche attendue.
- AC-NOGITFLOW-2 : Given les agents, le skill compound-routine et le README, When on les lit, Then aucune règle ne nomme `epic/<epic>` ou `feat/<story>` comme branche de boss, et la phrase « RBC n'impose aucun flow Git et ne réintègre rien » y figure une fois.
- AC-NOGITFLOW-3 : Given un run par défaut, When il se termine, Then rien n'est fusionné, rebasé ni synchronisé : la réintégration de la story reste à l'utilisateur.
- AC-NOGITFLOW-4 : Given `wk <nom>`, When l'utilisateur le lance, Then wkbot ouvre le worktree comme avant; aucune étape du pipeline ne l'exige et aucune commande `wk sync` n'existe.
- AC-NOGITFLOW-5 : Given le réglage `workBranch`, When boss lit l'état, Then aucun comportement ne dépend plus d'une branche attendue (le réglage est supprimé, la clé d'un ancien état est ignorée à la lecture); un ancien état portant `delivery.branch` est ignoré aussi et aucune phase de livraison ne tourne à la reprise.
- AC-NOGITFLOW-6 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : boss commite sur HEAD et le dit ; `main`, `master` ou `develop` : boss commite dessus sans refus ; arbre sale : le refus de Phase 1 reste ; rebase ou merge en cours de l'utilisateur : boss refuse comme un arbre sale et dit pourquoi ; story d'epic sur une branche étrangère sans epic nommée : boss s'arrête et demande l'epic ; worktree ouvert par `wk` : boss y commite comme ailleurs
- AC-NOGITFLOW-7 : Given `boss <cible> deliver` ou `boss <cible> on <branche>`, When il est lancé, Then boss refuse ces mots, rien n'est écrit : aucune phase de livraison (tidy, push, pull request, porte de merge, auto-merge) n'existe dans RBC; pmf pousse seulement la branche courante.

Edge cases to test:

- A state file of version 4 with `settings.workBranch: "feature"`, or an invalid value, resumed: read without error, the key absent from the rewritten file.
- A state file with `delivery.branch` set, resumed by `harness write`: `delivery.branch` empty, boss goes from the last submit to Phase 8.
- A rebase stopped on an `edit` step with a clean tree: `check clean` exit 1, `unsafe rebase in progress`, no `detached HEAD` line.
- A merge with conflicts: the `unsafe merge in progress` line, then the unmerged paths.
- The same rebase in a linked worktree opened by `wk`: detected through that worktree's git dir.
- `boss atw x deliver`, `boss x on feat/x`, `boss resolve x on y`: refused, no state file, no commit, branch unchanged.
- An atw run on a detached HEAD: commits on HEAD, header `— detached HEAD`.
- A pmf run on a branch without upstream: `git push -u origin <branch>`.
- A story whose `epic` key names an epic absent from the folders above it, on any branch: `boss stopped: … not found above it; pass the epic path.`, no state file.

## Dependencies

- Shares files with run-trace and project-config (`go/internal/harness/state.go`, `harness write`): whichever lands second rebases on the other.
- The retirement of the `harness-delivery` epic and its Go code is a follow-up outside this epic (D1).
