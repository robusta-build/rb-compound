# Epic : worktrees longs pour les repos projet, avec ou sans herdr

**Dernière mise à jour :** 2026-10-31
**Epic :** worktree-epic
**Infix :** LONGWORKTREE
**Version :** MVP

## Epic

En tant que développeur Compound sur un repo projet, je veux ouvrir, synchroniser et fermer un worktree git long par epic (ou par story) en une commande, afin de garder le checkout principal sur `main` et de travailler plusieurs semaines sur une branche sans réinstaller ni reconfigurer à la main.

## Contexte & architecture cible

- Problème : dans `~/code/ubuntu-system`, le checkout principal porte les dotfiles et doit rester sur `main`. L'epic `vocal-sessions` est parti à la main dans `~/code/ubuntu-system-vocal` via herdr, puis `yarn install`. À refaire pour chaque chantier long.
- herdr est prioritaire : Compound suit sa config et son layout par défaut, sans couture. Mais herdr n'est installé que chez Nicolas : environ 80 % de la valeur doit marcher avec git seul, Windows compris.
- Cible : le slang `wk` appelle l'agent `agents/wkman.md` (open, close, puis sync), sans script `wk.sh`/`wk.ps1`. Le script d'init du projet vit dans `features/__chore/` (`setup.sh`, `setup.ps1` facultatif). Les outils Compound ignorent `__chore` comme `__done`.
- `<claude-config>` est hors périmètre de wkman : il a ses propres règles de branche.

## Stories de l'epic

- [worktree](__done/worktree/worktree.story.md) — `wk <feature|epic>`, agent wkman modes open et close, convention `features/__chore/` — submitted
- [worktree-sync](worktree-sync/worktree-sync.story.md) — `wk sync` propose d'intégrer la branche dans `main` ; `epicman update` le propose à la clôture d'un batch, `storyman submit` pour une feature hors epic — en cours
- [chore-ignore](__done/chore-ignore/chore-ignore.story.md) — les outils Compound de `<claude-config>` (`nxt`, bulker, doneman, epicman, docman, boss, skill `roadmap`) ignorent `__chore` et `__future` comme `__done` — submitted

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  slang `wk` [modified: worktree]
       │
       │ CLI
       ↓
  agent wkman [new: worktree; modified: worktree-sync]
       │        │                  │
       │ CLI    │ CLI              │ CLI
       ↓        ↓                  ↓
      git    herdr (optional)   features/__chore/setup.sh|ps1
                                [new: worktree]

  agents epicman, storyman [modified: worktree-sync]
       │
       │ CLI (proposes, never runs)
       ↓
  agent wkman (wk sync)

  doneman, epicman done, docman, boss, skill roadmap,
  module bulker [modified: chore-ignore]
  `nxt` in global CLAUDE.md [modified: chore-ignore]
       │
       │ layout
       ↓
  folders `features/**/__chore/` and `features/**/__future/`
```

### CLI API of agent `wkman` — new (worktree), modified (worktree-sync)

- `wk <feature|epic>` : alias de `wk open`.
- `wk open|close <feature|epic>` : rapport court sur stdout (chemin, branche, init lancé ou non, herdr présent ou non). Arrêt sans écriture sur un cas refusé (`<claude-config>`, branche active dans le checkout principal, `wk close` lancé depuis le worktree visé).
- `wk sync <feature|epic>` (worktree-sync) : propose les commandes d'intégration de la branche dans `main` ; n'exécute jamais merge, rebase ni commit.

### CLI API of the init script `features/__chore/setup.sh` (et `setup.ps1`) — new (worktree)

- Invocation par wkman, cwd = racine du nouveau worktree, chemin du checkout principal en argument.
- Exit 0 = worktree prêt ; autre code = échec rapporté, worktree conservé.

### CLI API of agents `epicman` (update) and `storyman` (submit) — modified (worktree-sync)

- `epicman update` : quand un batch se ferme, le compte-rendu propose `wk sync <epic>`.
- `storyman submit` : pour une feature hors epic, le compte-rendu propose `wk sync <feature>`.

### Scan of `nxt`, doneman, epicman done, docman, boss, skill `roadmap sync`, module `bulker` (`scanSources`) — modified (chore-ignore)

- Les dossiers `__chore/` et `__future/` sont exclus du scan, comme `__done/`. Aucune signature ne change.
- `nxt` : ligne Signals de §nxt behavior du `CLAUDE.md` global, appliquée par Nicolas.

## Fait

- 2026-10-13 — [worktree](__done/worktree/worktree.story.md) (commit abb1b12) : agent `agents/wkman.md`, modes open et close, appelé par le slang `wk` ; convention `features/__chore/` et contrat du script d'init. Batch B1 terminé.
- 2026-10-31 — [chore-ignore](__done/chore-ignore/chore-ignore.story.md) (commit e1834cd) : bulker, doneman, epicman done, docman, boss et `roadmap sync` sautent `__chore/` et `__future/` ; FIX-LONGWORKTREE-1 fermé dans le même commit. Validé par Nicolas via boss, bulker 180/180, typecheck propre. Hand-off `nxt` appliqué par Nicolas au `CLAUDE.md` global, entrée « done is a location » de `ubiquitous-language.md` étendue à `__chore/` et `__future/`.

## À faire

* Batch B2
    - [worktree-sync](worktree-sync/worktree-sync.story.md) — story écrite, pas commencée

* Hors batch — follow-up de worktree
    - Vérifier sur une vraie machine le chemin herdr (AC-WORKTREE-2) et `setup.ps1` sous Windows (AC-WORKTREE-6) : non vérifiés à la validation, faite sur le chemin git seulement.

## Décisions structurantes

- 2026-10-13 — Le travail est une epic de trois stories : worktree, worktree-sync, chore-ignore.
- 2026-10-13 — `__chore` est conservé malgré le « chore » de toolman : toolman est personnel.
- 2026-10-13 — Emplacement des worktrees : celui de herdr. Avec herdr, `herdr worktree create` sans `--path` (défaut `~/.herdr/worktrees/<repo>/<branch-slug>`) ; sans herdr, `git worktree add` au même endroit, ou sous `worktrees.directory` de `~/.config/herdr/config.toml` s'il existe. Un worktree fait à la main est repris via `git worktree list`, jamais déplacé.
- 2026-10-13 — Un worktree long par epic est le standard, pas une obligation : une story peut avoir le sien.
- 2026-10-13 — Ni l'IA ni Compound ne mergent ou ne rebasent automatiquement : ils proposent. Seule exception : boss peut commiter.
- 2026-10-13 — La règle ROADMAP « modifiée sur `main` seulement » sort de cette epic.
- 2026-10-13 (Nicolas) — Pas de skill nommée `worktree` : le mot entre en collision avec git, herdr et Claude Code. Le travail est porté par l'agent `agents/wkman.md`, que le slang `wk` appelle. Toujours pas de `wk.sh`/`wk.ps1`.
- 2026-10-13 (worktree) — Pas de détection de dotfiles : wkman ne bascule jamais un checkout, donc tout checkout principal est protégé, dotfiles ou non.
- 2026-10-13 (worktree) — `wk <story>` d'un epic ouvre `feat/<story>`, jamais le worktree de l'epic ; le rapport signale ce dernier s'il existe. Pas de redirection cachée.
- 2026-10-13 (worktree) — `wk close` est refusé depuis le worktree qu'il ferme : herdr tuerait la session, git laisserait le shell dans un dossier supprimé.
- 2026-10-31 (Nicolas, OQ-CHOREIGNORE-1) — chore-ignore ne touche plus le worker vocal-sessions de `~/code/ubuntu-system` : il ne retient que les `*.epic.md`, et `__chore/` n'en contient jamais. Tout le changement vit dans `<claude-config>`.
- 2026-10-31 (chore-ignore) — Seul `__chore` est ajouté aux listes de dossiers sautés ; l'écart sur `__future/` (sauté par doneman, epicman et docman, pas par bulker ni `nxt`) part en fix séparé.
- 2026-10-31 (Nicolas, FIX-LONGWORKTREE-1) — Remplace la précédente : `__future/` est corrigé dans le même passage que chore-ignore, qui touche les mêmes listes.
- 2026-10-31 (chore-ignore) — Chaque outil nomme explicitement ses dossiers sautés, pas de règle générique `__*`. Aucun agent n'édite le `CLAUDE.md` global : la part `nxt` est un hand-off à Nicolas.

## Hors scope

- Un plugin herdr sur `worktree.created` qui lancerait le script d'init.
- Un traitement spécial de `<claude-config>`.
- Le design de `ROADMAP.md`.
