---
feature: epic-done
infix: EPICDONE
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '171848d'
sources: '[story](epic-done.story.md), [brainstorm](epic-done.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---

# Design: `epic done` archives the epic, `cancel` abandons

Status note: validated by boss atw

## Goal

`rbc:donebot` takes an epic as a direct target: it archives the finished stories of the epic, each with its brainstorm, design file and fix documents, then the epic itself when nothing retains it. `rbc:epicman done` ends on one `Launch: rbc:donebot <epic>`; `rbc:storyman cancel` and `rbc:epicman cancel` write the new status `cancelled`, which `__cancelled/` receives. The Go changes are the status sets of `internal/frontmatter` and the folders skipped by `internal/bulker` and `internal/harness`. Why: [story](epic-done.story.md).

## Boundaries

Packages of module `go`; the agents are prose, their invocations follow the figure.

```likec4
specification {
  element package
  tag modified
}
model {
  frontmattercmd = package 'internal/frontmattercmd'
  frontmatter = package 'internal/frontmatter' {
    #modified
  }
  bulker = package 'internal/bulker' {
    #modified
  }
  harness = package 'internal/harness' {
    #modified
  }
  frontmattercmd -> frontmatter 'library'
  bulker -> frontmatter 'library'
  harness -> frontmatter 'library'
}
```

- library API of package `internal/frontmatter` in module `go` — modified

Client code: packages `internal/frontmattercmd`, `internal/bulker`, `internal/harness`.

Types:

```ts
type DocKind = 'epic' | 'story' | 'design' | 'brainstorm' | 'fix';
type Presence = 'required' | 'optional' | 'unknown';
type Reason; // unchanged: 'status-out-of-set', 'unknown-key', …
```

Interfaces (Go package-level functions, signatures unchanged, contracts changed):

```ts
interface Schema {
  /** story: ACTIVE, SUBMITTED, DONE, cancelled (legacy LANDED, READY); epic: cancelled; brainstorm: none */
  Statuses(kind: DocKind): { written: string[]; legacy: string[] };
  /** epic status: optional; story statusDate: optional with cancelled; story commit, branch: unknown with cancelled */
  KeyPresence(kind: DocKind, key: string, status: string): Presence;
  /** status: exact, case-sensitive match of the kind's set */
  Validate(kind: DocKind, key: string, value: string): { reason: Reason; ok: boolean };
}
```

Client code, in package `internal/frontmattercmd`:

```ts
import { Check } from 'internal/frontmatter';

Check('epic', 'features/a/a.epic.md', text);    // status: cancelled -> []
Check('epic', 'features/a/a.epic.md', text);    // status: DONE -> [error status-out-of-set status]
Check('story', 'features/a/s/s.story.md', text); // cancelled + commit -> [warning unknown-key commit]
```

Guarantees:

- A story `status: cancelled` carries `statusDate` only; `commit` and `branch` are `unknown-key` warnings.
- An epic carries `status` optionally, sole value `cancelled`; `statusDate` and `commit` on an epic stay `unknown-key`.
- An epic `status` other than `cancelled` is a `status-out-of-set` error, where it was an `unknown-key` warning. A legacy epic `**Status :** <WORD>` marker migrates to that error.
- The marker `**Status :** cancelled (YYYY-MM-DD)` of a story without block reads as `status` and `statusDate`.

- CLI API of package `internal/frontmattercmd` — modified

```
rbc frontmatter check <target> [--json]   findings per the schema above; exit codes unchanged
rbc frontmatter migrate <target> ...      the walk includes __cancelled/, like __done/
```

- CLI API of package `internal/bulker` — modified

```
rbc bulker <epic> | rbc bulker resolve <epic>   no document under __cancelled/ is a source
```

Internal set touched: `skipDirs` (`scan.go`).

- CLI API of package `internal/harness` — modified

```
rbc harness ...   __cancelled/ is skipped wherever __done/ is: run target resolution, epic lookup,
                  check fixes, tidy tolerance; a story under __cancelled/ is never listed in a run
                  dependsOn index: __cancelled/ is read like __done/, a dependsOn naming a
                  cancelled story is not unknown
```

Internal sets touched: `excludedFolders` and `scanStories` with `withArchived` (`stories.go`), `storiesUnder` (`fixes.go`), `skippedEpicFolders` (`tidy.go`).

### Agent invocations

Prose contracts, not APIs. A `Launch:` line is a call returned to the caller, never run by an agent without the Agent tool.

- `rbc:donebot <name>` — modified: `<name>` is an epic (a directory `features/**/<name>/` holding a `*.epic.md`) or a feature. Both: refused, both paths named. Found only under `__done/` or `__cancelled/`: already archived, nothing written.

```
rbc:donebot <epic>
Checkbot: green <sha>                  optional; absent, a DONE story is archived-despite (tests no Checkbot line)

per story of the epic, __done/ __cancelled/ __future/ __chore/ aside:
  DONE       §1 verdict for DONE, then <epic>/__done/<story>/
  cancelled  no §1, then <epic>/__cancelled/<story>/
  other      stays, named as retaining the epic
then the epic, when no story retains it and its To do is empty:
  >= 1 story in <epic>/__done/   features/__done/<epic>/
  none                           features/__cancelled/<epic>/, status: cancelled written when absent
```

- `rbc:donebot <feature>` — modified: a cancelled story goes to `<epic>/__cancelled/<story>/`, a cancelled feature without epic to `features/__cancelled/<feature>/`, without §1. After every story move, whatever the target, the epic check above runs.
- `rbc:epicman done <epic>` — modified: the final lines are exactly one of

```
Launch: rbc:checkbot after <union of paths>     a story passes status..open fix, Checkbot absent or stale
Launch: rbc:donebot <epic>                      otherwise, even with no story to promote
Checkbot: green <sha>                           follows the donebot line when the prompt carried a fresh one
```

  An epic under `__done/` or `__cancelled/`: nothing written, no `Launch:`.
- `rbc:epicman cancel <epic>` — new: each story neither DONE nor cancelled (ACTIVE, READY, SUBMITTED, LANDED) gets `status: cancelled` and `statusDate`; the epic block gets `status: cancelled`; every To do line is written `cancelled` and moved to the end of Done. No checkbot, no Definition of Done. Final line `Launch: rbc:donebot <epic>`.
- `rbc:storyman cancel <story>` — new: ACTIVE or READY → `status: cancelled`, `statusDate`, then `rbc:donebot <feature>` by Agent (returned as `Launch:` without the Agent tool). DONE, SUBMITTED or LANDED: refused, nothing written, the status named. Already cancelled outside `__cancelled/`: donebot only.

## Technical Constraints

- Go 1.23 (`go/go.mod`); `go run ./cmd/build check` from `go/` gates the submit, as the routine states.
- `git mv <dir> <dest>` fails when the parent of `<dest>` does not exist: `__done/` and `__cancelled/` are created right before the first move into them, never before.
- Status values are case-sensitive: `cancelled` is lowercase, the other story statuses uppercase.
- epicman has no Agent tool; storyman has it. Boss never launches `cancel` nor donebot.

## Requirements

### frontmatter

- R-EPICDONE-01: The story status set adds `cancelled`, carrying `statusDate` only.
- R-EPICDONE-02: The epic gains an optional `status` key, sole value `cancelled`, without `statusDate` nor `commit`.
- R-EPICDONE-03: `Statuses` returns `cancelled` for the epic and nothing for the brainstorm; its doc comment and `frontmatter.archi.md` say so.
- R-EPICDONE-04: `frontmatter.md` §Status sets, §Presence per kind and §Migrate state the new sets, the epic `status` and the `__cancelled/` walk.

### donebot

- R-EPICDONE-21: `rbc:donebot <name>` resolves the name as an epic or a feature; both is a refusal naming both paths; an archived target changes nothing.
- R-EPICDONE-22: On an epic target, donebot archives each DONE story to `<epic>/__done/` and each cancelled story to `<epic>/__cancelled/`, and names each other story as retaining the epic.
- R-EPICDONE-23: Archiving a story moves its whole directory: brainstorm, design file and its own `*.fix.md`, which stays open.
- R-EPICDONE-24: An epic with no retaining story outside `__future/` and `__chore/`, and an empty To do, is archived to `features/__done/<epic>/` when its `__done/` holds a story, else to `features/__cancelled/<epic>/` with `status: cancelled`.
- R-EPICDONE-25: Archiving an epic, to either destination, rewrites the paths, moves its fix documents and deletes its `<epic>.bulk.md`, as §3 does today.
- R-EPICDONE-26: The epic check runs after every story archive, `rbc:donebot <feature>` included.
- R-EPICDONE-27: Archiving a cancelled story rewrites its epic line to `__cancelled/<story>/<story>.story.md`, status `cancelled`, and moves it to the end of Done in the same edit.
- R-EPICDONE-28: A cancelled feature without epic goes to `features/__cancelled/<feature>/`.
- R-EPICDONE-29: `__cancelled/` is created only when a move goes into it.
- R-EPICDONE-30: The report names the stories archived, archived-despite, retaining the epic, the ignored `__future/` and `__chore/` content, and the epic destination or why it stays.
- R-EPICDONE-31: The donebot description and §Invocation name its callers: `storyman done`, `storyman cancel`, and the caller of a `Launch: rbc:donebot` line.

### epicman

- R-EPICDONE-41: `epicman done` ends on one `Launch: rbc:donebot <epic>`, followed by the fresh `Checkbot: green <sha>` of its prompt, unless a story is pending checkbot; the archiving no longer goes through `storyman done`.
- R-EPICDONE-42: `epicman done` on an epic with no story to promote still returns the donebot launch; on an archived epic it writes nothing and returns none.
- R-EPICDONE-43: `epicman cancel <epic>` writes `cancelled` on the stories neither DONE nor cancelled, on the epic block and on every To do line, moves those lines to Done, and returns `Launch: rbc:donebot <epic>`.
- R-EPICDONE-44: The index derives `cancelled` from a story under `__cancelled/` or with status `cancelled`; a `cancelled` line without story file stays `cancelled`; Done holds `submitted`, `done` and `cancelled`.

### storyman

- R-EPICDONE-61: `storyman cancel <story>` writes `cancelled` and `statusDate` on an ACTIVE or READY story, then launches `rbc:donebot <feature>`, without checkbot nor Definition of Done.
- R-EPICDONE-62: `storyman cancel` refuses a DONE, SUBMITTED or LANDED story and writes nothing; on a cancelled story outside `__cancelled/` it launches donebot only.
- R-EPICDONE-63: The storyman mode list and golden rule 2 add `cancel`, which calls `rbc:donebot` only.

### routine and README

- R-EPICDONE-81: `compound-routine` §Routine step 8 and the README done section describe done per story and per epic, and `cancel`.
- R-EPICDONE-82: `__cancelled/` is skipped like `__done/` by every scan of `features/`, the frontmatter walk aside: Go (`internal/bulker`, `internal/harness`) and prose (the excluded folders of boss, the donebot scan, `epicman done`, `storyman resolve <epic>`, the location list of the glossary).

## Acceptance Criteria

- AC-EPICDONE-1 : Given un epic dont les stories SUBMITTED passent la Definition of Done, When `rbc:epicman done <epic>` est lancé, Then elles passent à DONE et un seul appel `rbc:donebot <epic>` est rendu pour archiver les stories de l'epic, chacune avec son brainstorm et son design file, puis l'epic, sans `storyman done` par story.
- AC-EPICDONE-2 : Given un epic dont toutes les stories sont déjà dans `__done/` ou `__cancelled/` et dont le To do est vide, When `rbc:epicman done <epic>` est lancé, Then l'epic est rangé dans `features/__done/<epic>/` alors qu'aucune story n'est à archiver.
- AC-EPICDONE-3 : Given un epic qui garde une story ni DONE ni cancelled, When `done` est demandé, Then les stories terminées sont archivées, l'epic reste en place et le rapport nomme les stories qui le retiennent.
- AC-EPICDONE-4 : Given un epic archivé, When on lit le projet, Then les chemins sont réécrits, les documents `*.fix.md` sont rangés avec lui et son `<epic>.bulk.md` est supprimé, comme pour l'archivage d'aujourd'hui.
- AC-EPICDONE-5 : Given les cas limites, When ils sont rejoués, Then une story refusée par un fix ouvert reste SUBMITTED et retient l'epic; `Checkbot: green <sha>` absent ou périmé donne un seul `Launch: rbc:checkbot after <paths>` pour tout l'epic; `rbc:storyman done <feature>` sur une story seule archive toujours son epic quand il devient complet; un epic déjà archivé ne change rien; les dossiers `__future/` et `__chore/` sont ignorés et le rapport le dit; un epic dont toutes les stories sont `cancelled` et aucune DONE part dans `__cancelled/` avec le statut `cancelled`, même sans `epicman cancel`; un document `*.fix.md` d'une story annulée suit la story et reste ouvert; les liens vers une story annulée d'un epic rangé dans `__done/` pointent dans `__done/<epic>/__cancelled/`.
- AC-EPICDONE-6 : Given une story ou un epic au statut `cancelled`, When l'archivage tourne, Then la story cancelled compte comme terminée pour l'epic, et la story ou l'epic cancelled est déplacé dans `__cancelled/`, répertoire créé seulement quand il y a quelque chose à y mettre; un epic annulé qui compte une story DONE part dans `__done/` avec ses stories annulées, et une feature sans epic annulée part dans `features/__cancelled/<feature>/`.
- AC-EPICDONE-7 : Given une story ou un epic à abandonner, When `rbc:storyman cancel <story>` ou `rbc:epicman cancel <epic>` est lancé, Then le statut `cancelled` est écrit sans checkbot ni Definition of Done, `storyman cancel` est refusé sur une story DONE et sur une story SUBMITTED hors balayage d'un epic, et `epicman cancel` écrit `cancelled` sur les lignes encore au To do et les range dans Fait avec l'epic.

Edge cases to test:

- `storyman cancel` on the last ACTIVE story of an epic whose other stories are archived DONE: the epic goes to `features/__done/<epic>/`.
- `epicman cancel` on an epic holding a SUBMITTED story: the story becomes `cancelled` and loses `commit` and `branch`.
- `epicman cancel` on a To do line without story file: the line reads `cancelled` in Done, and stays so at the next epicman pass.
- An epic with no story and an empty To do, not cancelled: archived to `features/__cancelled/<epic>/` with `status: cancelled`.
- A name that is both a story and an epic given to donebot: refused.
- A story under `__future/` of an epic archived to `__done/`: it moves with the epic, untouched.
