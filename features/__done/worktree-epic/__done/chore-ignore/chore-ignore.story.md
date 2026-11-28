# Story : les outils Compound ignorent `features/__chore/` comme `__done/`

**Dernière mise à jour :** 2026-10-31
**Feature :** chore-ignore
**Infix :** CHOREIGNORE
**Status :** DONE (2026-10-31, commit e1834cd sur main)

## Story

**En tant que** développeur Compound, **je veux** que les outils qui parcourent `features/` sautent `features/__chore/` comme ils sautent `__done/`, **afin de** ne jamais voir le script d'init du worktree pris pour une feature, un epic ou un candidat à l'archivage.

## Contexte & objectif

La story [worktree](../worktree/worktree.story.md) a créé `features/__chore/`, qui porte le script d'init du worktree et n'est ni une feature ni un epic. Chaque outil qui parcourt `features/` garde sa propre liste de dossiers sautés : `__chore` y est ajouté, et `__future` là où il manquait (FIX-LONGWORKTREE-1, même passage). Tout le changement vit dans `<claude-config>`.

## Livré

### Requirements

- R-CHOREIGNORE-01 : `scanSources` skips any directory named `__chore`, at any depth of the scanned folder.
- R-CHOREIGNORE-02 : `doneman` without argument skips `__chore/` at the root of `features/` and inside each epic: never archived, never reported as refused.
- R-CHOREIGNORE-03 : `roadmap sync` never walks `__chore/`: no item proposed or updated for it, no `story:` path pointing into it.
- R-CHOREIGNORE-04 : `epicman done`, `docman` project scope and `boss` name resolution name `__chore/` among their skipped folders.
- R-CHOREIGNORE-05 : §nxt behavior skips `__chore/` through the CLAUDE.md hand-off below; no agent edits CLAUDE.md.
- R-CHOREIGNORE-21 : `scanSources` skips any directory named `__future`, at any depth (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-22 : `boss` name resolution and `roadmap sync` skip `__future/` (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-23 : §nxt behavior skips `__future/` through the same hand-off line (FIX-LONGWORKTREE-1).
- R-CHOREIGNORE-24 : once R-CHOREIGNORE-21 and -22 land with `npm test` green, the implementation stamps `Fixed:` on FIX-LONGWORKTREE-1, naming the pending CLAUDE.md hand-off and reporting `code/bulker/README.md:56` as a stale doc line (`__future/` missing).

Hand-off en attente : R-CHOREIGNORE-05 et R-CHOREIGNORE-23 restent à appliquer par Nicolas dans `<claude-config>/CLAUDE.md` §nxt behavior (ligne « Signals (cheap greps, always excluding `__done/`, `__future/` and `__chore/`): », texte exact dans [le design](chore-ignore.design.md) §CLAUDE.md hand-off). AC-CHOREIGNORE-1 ne passe au vert qu'après.

### Acceptance Criteria

- AC-CHOREIGNORE-1 : Given un repo avec `features/__chore/setup.sh`, When je tape `nxt` ou `start`, Then aucune ligne ne cite `__chore`.
- AC-CHOREIGNORE-2 : Given un epic dont le dossier `__chore/` contient un fichier nommé comme un document Compound (`notes.story.md`), When je lance `bulkman <epic>`, Then ce fichier ne produit aucune entrée dans le bulk.
- AC-CHOREIGNORE-3 : Given `features/__chore/` présent, When je lance `doneman` sans argument, Then `__chore` n'apparaît ni parmi les archivés ni parmi les refusés.
- AC-CHOREIGNORE-5 : Given un `__chore/` imbriqué dans un epic (`features/<epic>/__chore/`), When je lance `doneman` sans argument, Then `__chore` n'est ni archivé avec les stories de l'epic ni signalé parmi les refusés.
- AC-CHOREIGNORE-6 : Given `features/__chore/` présent et un `ROADMAP.md`, When je lance `roadmap sync`, Then aucun item n'est proposé ni mis à jour pour `__chore`, et aucun chemin `story:` n'y pointe.
- AC-CHOREIGNORE-7 : Given un repo sans `__chore/`, When je lance `nxt`, `bulkman <epic>`, `doneman` ou `roadmap sync`, Then leur sortie est celle d'avant la story.
- AC-CHOREIGNORE-8 : Given une feature dont le nom contient « chore » (`chore-ignore`), When je lance `nxt` ou `bulkman <epic>`, Then elle reste listée.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  app `bulker` [modified]        agents doneman, epicman,
      │                          docman, boss [modified]
      │ layout                       │ layout
      ↓                              ↓
  folders `features/**/__chore/`  ←─layout── skill `roadmap`
  and `features/**/__future/`                [modified]
  [unchanged]
      ↑
      │ layout
  `nxt` in global CLAUDE.md [modified, hand-off pending]
```

### library API of app `bulker` — modified

Comportement seul, signature inchangée.

```ts
scanSources(dir, fs, path)   // skips __done, _done, __future, __chore, node_modules, dist, dot entries
```

### CLI API of agents `doneman`, `epicman done`, `docman`, `boss` and skill `roadmap sync` — modified

Invocations, codes de sortie et formats de rapport inchangés ; la liste des dossiers sautés de chaque prompt nomme `__future/` et `__chore/`.

## Décisions

- 2026-10-31 — Noms explicites dans chaque liste, sans règle générique sur les dossiers `__*`. Pourquoi : aucune signature ne change et `chore-ignore/` reste parcouru.
- 2026-10-31 (Nicolas, OQ-CHOREIGNORE-1) — Le worker vocal-sessions de `~/code/ubuntu-system` sort du périmètre. Pourquoi : il ne retient que les `*.epic.md`.
- 2026-10-31 (Nicolas) — `__future/` est corrigé dans le même passage (FIX-LONGWORKTREE-1, fermé dans e1834cd). Pourquoi : mêmes listes.

## Documentation updates

- changed la liste des dossiers sautés in `code/bulker/README.md` (`__future/`, `__chore/`)
- changed la section Sources et les dossiers sautés in `code/bulker/bulker.archi.md` (archiman)
- changed l'entrée « done is a location » in `ubiquitous-language.md` — why: `__chore/` et `__future/` sont d'autres dossiers-lieux sautés par les scans ; écrite par epicman, greffier de l'UL.

## Dependencies

- Dep 1 : story [worktree](../worktree/worktree.story.md), convention `features/__chore/` — levée (SUBMITTED, commit abb1b12).
