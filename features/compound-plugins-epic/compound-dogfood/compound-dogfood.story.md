# Story : Compound développé dans son propre dépôt

**Dernière mise à jour :** 2026-11-23
**Feature :** compound-dogfood
**Infix :** COMPOUNDDOGFOOD
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que les features et les sweeps de Compound vivent dans `rb-compound/features/` et que je travaille Compound depuis ce checkout, afin que RB Compound utilise sa propre méthode, que le plugin chargé soit le code en cours, et que `~/.claude` ne garde que ma configuration et mes outils personnels.

## Contexte & objectif

Aujourd'hui le code de Compound est dans `rb-compound` (public) et ses features dans `~/.claude` (privé) : une feature se livre en deux PR, une par dépôt (PR 3 et 4 pour la dernière). Le marketplace `robusta-build` est un marketplace dossier qui pointe sur le checkout : y travailler charge déjà le plugin en cours.

La migration est une copie simple : rb-compound repart d'un historique neuf, l'historique git reste dans `~/.claude`. Elle touche une centaine de fichiers qui citent `~/.claude` ou `/Users/nicolaszozol`, et publie des documents jusque-là privés : rb-compound est public.

Règle de chemin : les documents déplacés citent des chemins relatifs à la racine du dépôt (`features/...`, `skills/...`), et `<checkout>` dans les sweeps. Le même texte vaut pour un clone ailleurs.

La copie est un seul commit sur la branche courante de rb-compound : l'historique n'est pas porté et un passage des sweeps couvre tout l'arbre.

## Ce qui part, ce qui reste

- Part : `compound-plugins-epic` (avec `__done/`), `design-pipeline-epic`, `quality-gates-epic`, `worktree-epic`, `storyman`, `entry-key`, `fix-entry-shape`, et dans `__done/` better-bulkman, boss, bulk-resolve-copy, fixman, open-question-epic.
- Reste dans `~/.claude` : `trwg-epic`, `trwg`, `toolman-epic`, `weekly-report`, `statusline`, `scripts`, `scriptman`.
- Hors migration : `rooftop/` et le `.docx` de cadrage. Une mention de Rooftop dans une feature Compound copiée reste telle quelle.
- Les sweeps suivent leur story dans `compound-plugins-epic/*/tests`. Ils prennent `<checkout>` en argument, leur contrat ne change pas. Le décompte initial (vingt sweeps, 9 lisant l'historique de `~/.claude`) diverge des fichiers (19 `*.test.sh`, la plupart appellent `git -C` sur une racine) : le design recompte depuis les fichiers et donne à chaque sweep et à chaque passe son verdict (garde, SKIP avec une raison, retirée). Une passe qui lit seulement l'historique de `<checkout>` reste ; une passe qui lit l'historique de `~/.claude` est SKIP ou retirée, jamais reconstituée.
- Rien qui désigne un client ou un projet tiers n'entre dans rb-compound : noms de clients et de projets tiers, y compris ceux qui servent de chaînes interdites dans les fixtures des sweeps. Ces fixtures reçoivent un nom neutre et le sweep contrôle toujours la forme interdite. La liste des noms scannés avant le premier push est un fichier hors du dépôt public, passé en argument au scan : elle n'est jamais commitée dans rb-compound.

## Acceptance Criteria

- AC-COMPOUNDDOGFOOD-1 : Given la migration faite, When on liste `~/.claude/features/`, Then il ne reste que les features de la liste « Reste », et tout ce qui est parti est dans `rb-compound/features/`. Seuls `decisions-and-questions.md` et la section « Fait » de `compound-plugins.epic.md` peuvent garder une mention personnelle historique.
- AC-COMPOUNDDOGFOOD-2 : Given une session ouverte dans le checkout `rb-compound`, When Nicolas lance `nxt` ou un agent `rb-compound:*`, Then il lit les features du checkout, et l'entrée `robusta-build` du marketplace se résout vers le chemin du checkout.
- AC-COMPOUNDDOGFOOD-3 : Given les documents déplacés, When on cherche `~/.claude`, `$HOME/.claude` et `/Users/nicolaszozol`, Then il ne reste que les chaînes interdites contrôlées par un sweep, les mentions historiques de « Fait » et de `decisions-and-questions.md`, et le dossier `compound-dogfood`, exempt de la réécriture de chemins.
- AC-COMPOUNDDOGFOOD-4 : Given les liens relatifs entre features, When on les suit depuis `rb-compound/features/`, Then aucun ne pend, y compris vers `__done/` ; les liens vers une feature restée dans `~/.claude` sont listés dans un rapport.
- AC-COMPOUNDDOGFOOD-5 : Given un sweep déplacé, When on le lance depuis `rb-compound` avec `<checkout>`, Then il passe ou il est classé SKIP, chaque SKIP imprime la passe écartée et sa raison, et aucune passe ne dépend d'un commit de `~/.claude`. Un sweep sans passe restante imprime une ligne SKIP et sort à zéro. Pendant la migration, seuls les 14 sweeps statiques sont lancés ; les scripts runs sont vérifiés par `bash -n`.
- AC-COMPOUNDDOGFOOD-6 : Given rb-compound public, When on scanne l'arbre copié avant le premier push avec la liste de noms hors dépôt, Then aucun nom de client ou de projet tiers n'apparaît, fixtures de sweeps comprises, et le scan de motifs de secrets (clés, jetons, mots de passe) ne trouve rien.
- AC-COMPOUNDDOGFOOD-7 : Given les cas limites, When ils sont rejoués, Then chacun se vérifie seul :
  - 7a : une feature au même nom dans les deux dépôts bloque la copie, rien n'est copié et le nom est signalé ;
  - 7b : un sweep dont la forme interdite est contrôlée (`~/`, `$HOME` dans les agents) garde cette chaîne et passe ; un exemple de chemin personnel dans un document est réécrit, sauf si un sweep contrôle cette chaîne exacte ;
  - 7c : un lien vers une feature restée dans `~/.claude` est signalé, jamais réécrit en silence ;
  - 7d : `skeleton-sweep` garde son échec historique B3, non compté comme régression ;
  - 7e : un sweep en échec après la copie, ou une feature modifiée dans `~/.claude` entre la copie et le retrait, bloque le retrait ; la copie est corrigée, le retrait ne démarre pas ;
  - 7f : un hash de commit de `~/.claude` cité dans un design reste en texte, aucune passe ne le résout.

## Boundaries

Aucune API touchée. Les sweeps gardent leur contrat CLI : `bash <sweep>.test.sh <checkout>`, rulesplugin `<rb-business-rules>`, pluginrollout les deux. Le format de stdout ne change pas : en-tête `== pass`, lignes d'échec, `SKIP pass <n>: <raison>`, ligne finale `OK:` ou `FAIL:`, codes de sortie inchangés (0 si toutes les passes sont vertes ou SKIP, 1 si une échoue).

## Documentation updates

- change la section « où vivent les features » dans `README.md` de rb-compound — why: les features sont dans le dépôt, plus dans `~/.claude`.
- change `CLAUDE.md` et `ubiquitous-language.md` de `~/.claude` — why: ils ne renvoient plus à des features Compound qui n'y sont plus.
- change les chemins de `skills/compound-routine/references/` — why: ils citent `~/.claude/features`.
- change compound-plugins-epic (références à la story, liens) — why: l'epic lie la story dans son dépôt d'arrivée.

## Dependencies

- Dep 1 : aucune branche créée sans l'accord de Nicolas ; la copie se commite sur la branche courante de rb-compound.
- Dep 2 : un passage de base des sweeps dans `~/.claude` est capturé avant toute copie, pour comparer après.
