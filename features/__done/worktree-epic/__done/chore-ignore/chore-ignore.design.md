---
lastUpdate: '2026-10-31'
feature: chore-ignore
infix: CHOREIGNORE
status: IMPLEMENTED
statusDate: '2026-10-31'
commit: 'e1834cd'
sources: '[story](chore-ignore.story.md), [brainstorm](chore-ignore.brainstorm.md), [epic](../../worktree.epic.md), [fix FIX-LONGWORKTREE-1](../../worktree.fix.md)'
---
# Design: chore-ignore — Compound scans skip `__chore/` and `__future/`


## Goal

Every Compound tool that walks `features/` adds `__chore` to its own list of skipped folders, and `__future` where it is missing (FIX-LONGWORKTREE-1, same pass). Explicit names per list, no generic `__*` rule, no signature change. Why: see the [story](chore-ignore.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  module `bulker` [modified]     agents doneman, epicman,
      │                          docman, boss [modified]
      │ layout                       │ layout
      ↓                              ↓
  folders `features/**/__chore/`  ←─layout── skill `roadmap`
  and `features/**/__future/`                [modified]
  [unchanged]
      ↑
      │ layout
  `nxt` in global CLAUDE.md [modified, hand-off]
```

### library API of module `bulker` — modified

Client code: `src/pipeline.ts` (`bulker <epic>`, called by bulkman). Behaviour only, signature unchanged.

```ts
interface ScanFs {
  readDirEntries(path: string): { name: string; isDirectory: boolean }[]   // unchanged
}

/** skips, at any depth, directories named exactly
 *  __done, _done, __future, __chore, node_modules, dist, and dot entries */
scanSources(dir: string, fs: ScanFs, path: PathFlavour): string[]
```

Guarantees:

- Match on the exact directory name, never a prefix or substring: `chore-ignore/` stays walked.
- Output stays sorted; removing a branch from the walk never reorders what remains.
- No new error: a skipped directory is never read.

### CLI API of agents `doneman`, `epicman done`, `docman`, `boss` and skill `roadmap sync` — modified

Invocations, exit behaviour and report formats unchanged. Each prompt's skip sentence ends up naming these folders:

- `agents/doneman.md:18`, scan without argument: `__done/`, `_done/`, `__future/`, `__chore/`, at the root and inside each epic.
- `agents/epicman.md:45`, `done`: `__done/`, `__future/`, `__chore/`.
- `agents/docman.md:77`, project scope: `__done/`, `__future/`, `__chore/`.
- `agents/boss.md:108`, name resolution: outside `__done/`, `__future/` and `__chore/`.
- `skills/roadmap/SKILL.md`, `roadmap sync` mode line: `__future/` and `__chore/` directories are never walked, no status is derived from them and no `story:` path is filled into them. `__done/` keeps its role in §Status derivation (delivered).

## Technical Constraints

- bulker: Node >= 20.11, ESM, vitest (`npm test` in `code/bulker`). Tests use the in-memory `fsOf` fake of `scan.spec.ts`; no real filesystem.
- Prompts (`.md` agents and skill) have no runtime: their change is verified by reading the skip sentence and by a manual replay.

## Requirements

### chore-ignore

- R-CHOREIGNORE-01: `scanSources` skips any directory named `__chore`, at any depth of the scanned folder.
- R-CHOREIGNORE-02: `doneman` without argument skips `__chore/` at the root of `features/` and inside each epic: never archived, never reported as refused.
- R-CHOREIGNORE-03: `roadmap sync` never walks `__chore/`: no item proposed or updated for it, no `story:` path pointing into it.
- R-CHOREIGNORE-04: `epicman done`, `docman` project scope and `boss` name resolution name `__chore/` among their skipped folders.
- R-CHOREIGNORE-05: §nxt behavior skips `__chore/` through the CLAUDE.md hand-off below; no agent edits CLAUDE.md.

### FIX-LONGWORKTREE-1

- R-CHOREIGNORE-21: `scanSources` skips any directory named `__future`, at any depth (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-22: `boss` name resolution and `roadmap sync` skip `__future/` (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-23: §nxt behavior skips `__future/` through the same hand-off line (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-24: once R-CHOREIGNORE-21 and -22 land with `npm test` green, the implementation stamps `Fixed:` on FIX-LONGWORKTREE-1, naming the pending CLAUDE.md hand-off and reporting `code/bulker/README.md:56` as a stale doc line (`__future/` missing).

## Acceptance Criteria

- AC-CHOREIGNORE-1 : Given un repo avec `features/__chore/setup.sh`, When je tape `nxt` ou `start`, Then aucune ligne ne cite `__chore`.
- AC-CHOREIGNORE-2 : Given un epic dont le dossier `__chore/` contient un fichier nommé comme un document Compound (`notes.story.md`), When je lance `bulkman <epic>`, Then ce fichier ne produit aucune entrée dans le bulk.
- AC-CHOREIGNORE-3 : Given `features/__chore/` présent, When je lance `doneman` sans argument, Then `__chore` n'apparaît ni parmi les archivés ni parmi les refusés.
- AC-CHOREIGNORE-5 : Given un `__chore/` imbriqué dans un epic (`features/<epic>/__chore/`), When je lance `doneman` sans argument, Then `__chore` n'est ni archivé avec les stories de l'epic ni signalé parmi les refusés.
- AC-CHOREIGNORE-6 : Given `features/__chore/` présent et un `ROADMAP.md`, When je lance `roadmap sync`, Then aucun item n'est proposé ni mis à jour pour `__chore`, et aucun chemin `story:` n'y pointe.
- AC-CHOREIGNORE-7 : Given un repo sans `__chore/`, When je lance `nxt`, `bulkman <epic>`, `doneman` ou `roadmap sync`, Then leur sortie est celle d'avant la story.
- AC-CHOREIGNORE-8 : Given une feature dont le nom contient « chore » (`chore-ignore`), When je lance `nxt` ou `bulkman <epic>`, Then elle reste listée.

AC-CHOREIGNORE-1 turns green only after the CLAUDE.md hand-off is applied.

Edge cases to test:

- A Compound-named file (`notes.story.md`) inside `__chore/`, both at the scanned root and nested one level down: not returned by `scanSources`.
- A `chore-ignore/` folder beside `__chore/`: its documents stay returned.
- A `__future/` folder holding a story, at the root and nested in an epic: not returned by `scanSources`.

## Dependencies

- Depends on: story [worktree](../worktree/worktree.story.md), convention `features/__chore/` — lifted (commit abb1b12).

## CLAUDE.md hand-off

For Nicolas, `<claude-config>/CLAUDE.md` §nxt behavior, line 131. Serves R-CHOREIGNORE-05 and R-CHOREIGNORE-23.

Current:

```
Signals (cheap greps, always excluding `__done/`):
```

Replacement:

```
Signals (cheap greps, always excluding `__done/`, `__future/` and `__chore/`):
```
