---
lastUpdate: '2026-10-13'
feature: worktree
infix: WORKTREE
status: DONE
statusDate: '2026-11-01'
commit: 'abb1b12'
branch: 'main'
---
# Story : wk ouvre le worktree long d'une feature ou d'un epic


## Story

**En tant que** développeur Compound sur un repo projet, **je veux** taper `wk <feature|epic>` pour ouvrir ou reprendre le worktree de cette feature ou de cet epic, **afin de** garder le checkout principal sur `main` et travailler plusieurs semaines sur une branche sans réinstaller ni reconfigurer à la main.

## Contexte & objectif

Story (a) de `worktree-epic`. L'agent `agents/wkman.md`, appelé par le slang `wk`, ouvre, reprend ou ferme le worktree d'une branche `feat/<feature>` ou `epic/<epic>`, via herdr s'il est là, via git sinon, au même emplacement, puis lance le script d'init de `features/__chore/`. L'ancien sens de `wk` (`isolation: "worktree"`) a disparu.

## Livré

### Requirements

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

### Acceptance Criteria

- AC-WORKTREE-1 : Given un repo projet avec `features/__chore/setup.sh` et sans herdr, When je tape `wk ma-feat`, Then la branche `feat/ma-feat` existe, son worktree est créé à l'emplacement herdr, le script d'init a tourné, et le rapport donne le chemin, signale herdr absent et rappelle que les permissions locales ne suivent pas.
- AC-WORKTREE-2 : Given herdr installé, When je tape `wk ma-feat`, Then le workspace herdr s'ouvre sur le worktree, via `worktree open` si un worktree portait déjà la branche et `worktree create` sinon, placé par herdr.
- AC-WORKTREE-3 : Given la branche déjà active dans un worktree, y compris fait à la main hors de l'emplacement herdr, When je tape `wk ma-feat`, Then ce worktree est repris là où il est, rien n'est créé et le script d'init ne rejoue pas.
- AC-WORKTREE-4 : Given un epic, When je tape `wk mon-epic`, Then la branche est `epic/mon-epic` ; et `wk ma-story` sur une story de cet epic ouvre `feat/ma-story`, le rapport signalant le worktree de l'epic s'il existe.
- AC-WORKTREE-5 : Given une story ou un epic DONE, When je lance `wk close`, Then le worktree est retiré (`herdr worktree remove` ou `git worktree remove`) et la branche reste ; rien n'est mergé.
- AC-WORKTREE-6 : Given les cas limites, When on les rejoue, Then `wk` ne bascule jamais le checkout principal ; `wk close` lancé depuis le worktree qu'il ferme est refusé, le rapport donnant la commande à lancer depuis le checkout principal ; une branche active dans le checkout principal est signalée au lieu d'être dupliquée ; sans script d'init le worktree est créé et le rapport le dit ; un script d'init en échec laisse le worktree en place avec l'erreur au rapport ; sous Windows `setup.ps1` tourne sans partie herdr ; `wk` sur `<claude-config>` est refusé.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  slang `wk` [modified]
       │
       │ CLI
       ↓
  agent `wkman` [new] ────CLI──→ features/__chore/setup.sh|ps1 [new]
       │                  │
       │ CLI              │ CLI
       ↓                  ↓
      git              herdr (optional)
```

### CLI API of agent `wkman` — new

- `wk <feature|epic>` : alias de `wk open`.
- `wk open|close <feature|epic>` : un rapport court sur stdout (chemin du worktree, branche, init lancé ou non, herdr présent ou non).
- Arrêt sans écriture sur un cas refusé (`<claude-config>`, `wk close` depuis le worktree visé).

### CLI API of the init script `features/__chore/setup.sh` (et `setup.ps1`) — new

- Invocation : par wkman, cwd = racine du nouveau worktree, chemin du checkout principal en argument.
- Exit 0 = worktree prêt ; autre code = échec rapporté, worktree conservé.

## Décisions

- 2026-10-13 — Agent `wkman` plutôt qu'une skill `worktree`, sans `wk.sh` ni `wk.ps1`. Pourquoi : le mot collisionne avec git, herdr et Claude Code.
- 2026-10-13 — Pas de détection de dotfiles : aucun chemin de code ne bascule un checkout, donc tout repo est protégé.
- 2026-10-13 — `wk <story>` ouvre `feat/<story>` même dans un epic ; le rapport signale le worktree de l'epic. Pourquoi : pas de redirection cachée.
- 2026-10-13 — `wk close` refusé depuis le worktree qu'il ferme. Pourquoi : herdr tuerait la session, git laisserait le shell dans un dossier supprimé.
- 2026-10-13 — Le rapport de close porte toujours une `note:` (rien retiré, statut de la story), un peu plus large que le design. Pourquoi : R-WORKTREE-81 et R-WORKTREE-84 en ont besoin.
- 2026-10-13 — Validation à la main sur un repo jetable, chemin git seulement. Non vérifiés : le chemin herdr (AC-WORKTREE-2) et `setup.ps1` sous Windows (partie de AC-WORKTREE-6).

## Documentation updates

- changed la ligne `wk` du slang in `CLAUDE.md`
- changed §Code Routine in `CLAUDE.md` : étape 2b `wk` et `wk close` après DONE
- changed la ligne 100 in `agents/boss.md`
- changed la ligne 16, §Worktree isolation (ligne 26) et la ligne 139 in `README.md`
- created la convention `features/__chore/` in `agents/wkman.md`
