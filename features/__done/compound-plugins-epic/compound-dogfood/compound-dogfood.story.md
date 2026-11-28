# Story : Compound développé dans son propre dépôt

**Dernière mise à jour :** 2026-11-23
**Feature :** compound-dogfood
**Infix :** COMPOUNDDOGFOOD
**Status :** SUBMITTED (2026-11-23, commit f2bf092)

## Story

En tant que Nicolas, je veux que les features et les sweeps de Compound vivent dans `rb-compound/features/` et que je travaille Compound depuis ce checkout, afin que RB Compound utilise sa propre méthode, que le plugin chargé soit le code en cours, et que `~/.claude` ne garde que ma configuration et mes outils personnels.

## Contexte & objectif

Les features et les sweeps de Compound vivent dans `rb-compound/features/`, copiés en un seul commit sur la branche courante, historique neuf. `~/.claude` garde `trwg-epic`, `trwg`, `toolman-epic`, `weekly-report`, `statusline`, `scripts`, `scriptman`. Les documents déplacés citent des chemins relatifs à la racine du dépôt, et `<checkout>` dans les sweeps.

## Livré

### Exigences

- R-COMPOUNDDOGFOOD-01 : Before any write, the 14 static sweeps run from the private repo against the checkout and rb-business-rules as they are; the verdict of each pass is kept in the scratch dir as the baseline (Dep 2). A FAIL outside skeleton-sweep stops the migration before the copy and is reported.
- R-COMPOUNDDOGFOOD-02 : The moved set is read from the private repo at a recorded HEAD, git-tracked files only. An uncommitted or untracked change under a moved path stops the copy.
- R-COMPOUNDDOGFOOD-03 : A moved name already present at the same path under `<checkout>/features/` stops the copy before any write; the report names it (7a).
- R-COMPOUNDDOGFOOD-04 : The copy keeps relative paths (`compound-plugins-epic/__done/…`, `__done/<feature>`) and file modes. The « Hors migration » folder and `.docx` of the story and the staying features stay out.
- R-COMPOUNDDOGFOOD-21 : In each moved file, `~/.claude/features/`, `$HOME/.claude/features/` and `/Users/nicolaszozol/.claude/features/` become `features/`; `/Users/nicolaszozol/code/robusta/rb-compound` becomes `<checkout>`; any other `~/.claude`, `$HOME/.claude` or `/Users/nicolaszozol/.claude` becomes `<claude-config>`, any other `/Users/nicolaszozol` becomes `<home>`.
- R-COMPOUNDDOGFOOD-22 : A markdown link target is relative to its file; a path cited in backticks or prose is relative to the repo root.
- R-COMPOUNDDOGFOOD-23 : The rewrite leaves alone a string inside a forbidden-string list or a guard pattern of a sweep (7b), the section « Fait » of `compound-plugins.epic.md`, the `decisions-and-questions.md` files, the `compound-dogfood` folder, which describes the migration and quotes the searched strings, and commit hashes, kept as text (7f).
- R-COMPOUNDDOGFOOD-24 : A name found by R-COMPOUNDDOGFOOD-63 becomes a neutral name: `acme` in a sweep fixture, « a client project » in prose. The sweep keeps checking its other forbidden forms.
- R-COMPOUNDDOGFOOD-41 : Each pass or case listed SKIP in §Boundaries prints its header and one SKIP line with its reason; its body and the setup only it used are deleted.
- R-COMPOUNDDOGFOOD-42 : br-sweep and inventory-sweep print the single line `SKIP <sweep>: <reason>` and exit 0.
- R-COMPOUNDDOGFOOD-43 : roleplan-sweep (passes 1 and 4) and plugin-publish-sweep (pass 4) list the checkout's files without `features/`.
- R-COMPOUNDDOGFOOD-44 : Nothing else changes in a sweep: no PASS line, no new pass, same invocation and exit codes.
- R-COMPOUNDDOGFOOD-45 : After the copy, the 14 static sweeps run on a scratch clone of the checkout where the copy is committed with a throwaway identity. The runs scripts and the live passes are not run; they are adapted by reading and checked with `bash -n`.
- R-COMPOUNDDOGFOOD-46 : Each pass's verdict is compared with the baseline: a PASS stays PASS or becomes a SKIP of §Boundaries; skeleton-sweep's passes red at HEAD are not counted (7d). Any other FAIL blocks the removal: the copy is corrected and R-COMPOUNDDOGFOOD-45 reruns (7e).
- R-COMPOUNDDOGFOOD-61 : A search of `~/.claude`, `$HOME/.claude` and `/Users/nicolaszozol` over the copy finds only the exceptions of R-COMPOUNDDOGFOOD-23.
- R-COMPOUNDDOGFOOD-62 : Each relative link of a moved `.md` resolves in the checkout, `__done/` included. A link to a staying feature or to a file of the private repo outside `features/` is listed and left as is (7c). A link already dangling in the private repo points to its target when exactly one file of that name exists in the copy, else it is listed. Links from staying features into the moved set are listed too.
- R-COMPOUNDDOGFOOD-63 : The name scan reads `~/.claude/compound-dogfood.names`, one name per line, matched as case-insensitive fixed strings over every file of the copy, sweeps included. A missing or empty list stops the scan. Nicolas writes the list; it sits at the root of the private repo, ignored by its `.gitignore`, and never enters the checkout.
- R-COMPOUNDDOGFOOD-64 : A secret scan runs `rg` over the copy: private key blocks, tokens `AKIA`, `ghp_`, `github_pat_`, `sk-ant-`, `sk-`, `xoxb-`, `xoxp-`, and `password`, `secret`, `token` or `api_key` assigned a literal of 8 characters or more. Each hit is triaged by hand and none stays.
- R-COMPOUNDDOGFOOD-65 : The report lists the baseline and after verdicts that differ, the SKIP passes, the links of R-COMPOUNDDOGFOOD-62, the count of names replaced and the triaged secret hits. It never quotes a name of the list.
- R-COMPOUNDDOGFOOD-81 : The removal starts only when the copy is committed on the checkout's current branch with the `features/` tree R-COMPOUNDDOGFOOD-45 tested, R-COMPOUNDDOGFOOD-46 is green, and no commit since the recorded HEAD and no uncommitted change touches a moved path in the private repo. Otherwise it does not start and the report says why (7e). A run that reaches this point before the copy commit stops; the removal resumes after it.
- R-COMPOUNDDOGFOOD-82 : The removal stages the deletion of the moved set in the private repo (`git rm -r`); `features/__done/` goes with its last entry. The commits of both repos follow the routine, never the agent (Dep 1).
- R-COMPOUNDDOGFOOD-83 : After the removal, `~/.claude/features/` holds the « Reste » features and the « Hors migration » folder and `.docx`, and the `robusta-build` entry of `plugins/known_marketplaces.json` names the checkout path.

### Critères d'acceptation

- AC-COMPOUNDDOGFOOD-1 : Given la migration faite, When on liste `~/.claude/features/`, Then il ne reste que les features de la liste « Reste », et tout ce qui est parti est dans `rb-compound/features/`. Seuls `decisions-and-questions.md` et la section « Fait » de `compound-plugins.epic.md` peuvent garder une mention personnelle historique.
- AC-COMPOUNDDOGFOOD-2 : Given une session ouverte dans le checkout `rb-compound`, When Nicolas lance `nxt` ou un agent `rb-compound:*`, Then il lit les features du checkout, et l'entrée `robusta-build` du marketplace se résout vers le chemin du checkout.
- AC-COMPOUNDDOGFOOD-3 : Given les documents déplacés, When on cherche `~/.claude`, `$HOME/.claude` et `/Users/nicolaszozol`, Then il ne reste que les chaînes interdites contrôlées par un sweep, les mentions historiques de « Fait » et de `decisions-and-questions.md`, et le dossier `compound-dogfood`, exempt de la réécriture de chemins.
- AC-COMPOUNDDOGFOOD-4 : Given les liens relatifs entre features, When on les suit depuis `rb-compound/features/`, Then aucun ne pend, y compris vers `__done/` ; les liens vers une feature restée dans `~/.claude` sont listés dans un rapport.
- AC-COMPOUNDDOGFOOD-5 : Given un sweep déplacé, When on le lance depuis `rb-compound` avec `<checkout>`, Then il passe ou il est classé SKIP, chaque SKIP imprime la passe écartée et sa raison, et aucune passe ne dépend d'un commit de `~/.claude`. Un sweep sans passe restante imprime une ligne SKIP et sort à zéro. Pendant la migration, seuls les 14 sweeps statiques sont lancés ; les scripts runs sont vérifiés par `bash -n`.
- AC-COMPOUNDDOGFOOD-6 : Given rb-compound public, When on scanne l'arbre copié avant le premier push avec la liste de noms hors dépôt, Then aucun nom de client ou de projet tiers n'apparaît, fixtures de sweeps comprises, et le scan de motifs de secrets (clés, jetons, mots de passe) ne trouve rien.
- AC-COMPOUNDDOGFOOD-7 : Given les cas limites, When ils sont rejoués, Then chacun se vérifie seul :

## Boundaries

Aucune API touchée. Les sweeps gardent leur contrat CLI : `bash <sweep>.test.sh <checkout>`, rulesplugin `<rb-business-rules>`, pluginrollout les deux. Le format de stdout ne change pas : en-tête `== pass`, lignes d'échec, `SKIP pass <n>: <raison>`, ligne finale `OK:` ou `FAIL:`, codes de sortie inchangés (0 si toutes les passes sont vertes ou SKIP, 1 si une échoue).

## Décisions

- 2026-11-23 — copie commitée en f2bf092 (rb-compound), retrait commité en 6b2779d (`~/.claude`). Why: la copie est testée sur un clone de travail avant le retrait.
- 2026-11-23 — 13 sweeps statiques verts, `skeleton-sweep` rouge sur ses seules passes B3 historiques, `bash -n` ok sur les 19 fichiers de sweep. Why: contrat de la 7d.

## Documentation updates

- changé la section « où vivent les features » dans `README.md` de rb-compound
- vérifié `CLAUDE.md` et `ubiquitous-language.md` de `~/.claude` : aucune feature Compound citée, rien à changer
- vérifié les chemins de `skills/compound-routine/references/` : aucun chemin personnel restant
- epic compound-plugins-epic : liens vers la story déjà résolus, la ligne « Fait » revient à epicman

## Dependencies

- Dep 1 : aucune branche créée sans l'accord de Nicolas ; la copie s'est commitée sur la branche courante de rb-compound.
- Dep 2 : lifted, le passage de base des sweeps a été capturé avant la copie.
