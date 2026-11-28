# Fix : worktree-epic

**Dernière mise à jour :** 2026-10-31
**Owner :** features/worktree-epic/worktree.epic.md
**Infix :** LONGWORKTREE
**Status :** CLOSED
**Grain :** BATCH

## FIX-LONGWORKTREE-1 — bulker et nxt ne sautent pas `features/__future/` (P4)

### Problem

Tout outil qui parcourt `features/` devrait sauter `__future/`, comme le font doneman, epicman done et docman. bulker et `nxt` le parcourent : une story ou un epic mis de côté peut apparaître dans `nxt` ou être rassemblé dans un bulk.

### Context

    saute __future/   doneman        agents/doneman.md:18
                      epicman done   agents/epicman.md:45
                      docman         agents/docman.md:77
    ne le saute pas   bulker         code/bulker/src/scan.ts:9, SKIP_DIRS sans __future
                      nxt            CLAUDE.md §nxt behavior, « always excluding `__done/` »
                      boss           agents/boss.md:108, résolution « outside `__done/` »
                      roadmap sync   skills/roadmap/SKILL.md, seul `__done/` est cité

Lignes citées relues le 2026-10-31, boss et `roadmap sync` confirmés. Aucun dossier `__future/` trouvé dans les repos locaux : défaut latent. La story chore-ignore écarte explicitement `__future` de son périmètre.

### Intended fix

Ajouter `__future/` à la liste des dossiers sautés de chaque outil, comme chore-ignore le fait pour `__chore/`.

### Resolution proposal

- La part `nxt` vit dans le `CLAUDE.md` global, fichier d'instructions de l'humain : hand-off, l'agent d'implémentation ne l'édite pas.
- Arbitrage (Nicolas, 2026-10-31) : corrigé dans le même passage que chore-ignore, qui touche les mêmes listes.

- Fixed: 2026-10-31 — part `nxt` en attente du hand-off CLAUDE.md (chore-ignore.design.md §CLAUDE.md hand-off)
