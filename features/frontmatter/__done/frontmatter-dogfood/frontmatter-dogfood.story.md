---
feature: frontmatter-dogfood
infix: FRONTDOGFOOD
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---

# Story : Les `features/` de rb-compound passent au frontmatter

## Story

En tant que Nicolas, je veux migrer les documents de `features/` de rb-compound avec le programme livré, afin que le dépôt qui porte le standard le suive lui-même et que `migrate` et `check` soient éprouvés sur un vrai projet avant les autres machines.

## Contexte & objectif

Les documents commités de `features/` de rb-compound sont migrés au frontmatter par `frontmatter migrate`, cinq runs dossier par dossier, `__done/` compris. Les fichiers non commités de `features/bulker/` et `features/harness*/` sont intacts. Aucun code livré : la story est une opération sur les documents.

## Livré

### Exigences

- R-FRONTDOGFOOD-01: Every command runs from the worktree root with `go/bin/rb-compound`.
- R-FRONTDOGFOOD-02: Before the first run, the snapshot "before" is taken: SHA-256 of every file under `features/bulker/`, `features/harness*/` and `features/frontmatter/__done/frontmatter-dogfood/`, `git status --short` on these paths, the `bulker --dry-run --json` report of each folder listed in §Boundaries, the `additionalContext` of the hook, and the metadata table of R-FRONTDOGFOOD-45.
- R-FRONTDOGFOOD-03: Each real run is preceded by its `--dry-run`; the run proceeds only when the dry-run exits 0, `conflicts` and `unreadable` are empty, `written` has the expected count (storyman 1, open-questions 1, fixman 2, frontmatter 22, `__done` 95), and every file of `written` is clean in git. A dirty file of the target folder that is not on `written` does not stop the run: the `## Progress` block of this design, written during the implementation, sits in `features/frontmatter` and `migrate` leaves it unchanged. Otherwise the run stops and the report names the cause.
- R-FRONTDOGFOOD-21: The five runs go in the order `storyman`, `open-questions`, `fixman`, `frontmatter`, `__done`: the smallest first, so the diff of one file is read before 95 are written.
- R-FRONTDOGFOOD-22: Each real run exits 0 and its `written` list equals the one of its dry-run; the five `written` add up to 121.
- R-FRONTDOGFOOD-23: An exit 3, a non-empty `conflicts`, `repeated` or `unreadable`, or a `written` that differs from the dry-run stops the sequence; an exit 4 allows one second `migrate` of the same folder, then stops. Each stop is reported as an anomaly of the program, never fixed by hand.
- R-FRONTDOGFOOD-41: For each written file, `git diff -U0` touches only the lines before the first `## ` heading: the added block at line 1, the removed bold marker lines, and a `Status note:` line where a status line carried a rest.
- R-FRONTDOGFOOD-42: A second `migrate --dry-run --json` then a real `migrate --json` on each of the five folders gives an empty `written` and exit 0.
- R-FRONTDOGFOOD-43: The snapshot "after" of the files of R-FRONTDOGFOOD-02 equals the snapshot "before", SHA-256 and `git status --short` alike.
- R-FRONTDOGFOOD-44: `check --json` on the five folders returns exactly 6 errors `missing-key` (`infix` and `status` of `features/storyman/storyman.story.md`, `lastUpdate` of the brainstorms `bootstrap-skill`, `session-hook`, `relevant-oq`, `version` of `features/__done/design-pipeline-epic/design-pipeline.epic.md`) and 7 warnings `unknown-key` (`epic` of the five documents carrying `**Epic :**`, `sources` of the brainstorms `boss-agent` and `role-skills-build`, which carry `**Sources :**`), and exits 3 because of the errors. None is fixed by hand.
- R-FRONTDOGFOOD-45: The readers see the same values before and after: the `bulker --dry-run --json` reports and the hook `additionalContext` are identical byte for byte (`systemMessage` excluded), and a table of the status word, infix and epic of each of the 121 documents, read by the rule of `skills/compound-routine/SKILL.md` §Frontmatter (key first, bold marker as fallback), is identical. The table is built by a one-off read in the session scratchpad, never committed. `nxt` is not compared: it reads the modified files and last commits, which the migration changes. It runs once after the five runs and its output goes to Nicolas.
- R-FRONTDOGFOOD-61: The report to Nicolas gives the per-folder written and unchanged counts and their sum, the `check` findings, the files that received a `Status note:` line, the result of each comparison, the output of the `nxt` run after the migration, and each anomaly with the `rb-compound:fixman` or `rb-compound:storyman` call that would take it.

### Acceptance Criteria

- AC-FRONTDOGFOOD-1 : Given les 121 documents commités des cinq dossiers, When la migration tourne, Then chacun porte le frontmatter de son type, ses lignes grasses de métadonnée sont retirées, et son diff git se limite à l'en-tête (lignes `Status note:` comprises)
- AC-FRONTDOGFOOD-2 : Given les fichiers non commités de l'autre épique (31 à ce jour, l'instantané prend tous ceux présents au moment du run) et les fichiers non commités de `features/frontmatter/__done/frontmatter-dogfood/`, When la migration est finie, Then leurs sommes de contrôle sont celles d'avant et `git status --short` les liste comme avant
- AC-FRONTDOGFOOD-3 : Given le projet migré, When `check` tourne sur les cinq dossiers, Then il rapporte 6 erreurs, les clés que les documents n'ont jamais eues (`infix` et `status` de `features/storyman/storyman.story.md`, `lastUpdate` des brainstorms `bootstrap-skill`, `session-hook`, `relevant-oq`, `version` de `features/__done/design-pipeline-epic/design-pipeline.epic.md`), et 7 avertissements `unknown-key` (`epic` des cinq documents, `sources` des brainstorms `boss-agent` et `role-skills-build`), toutes rapportées à Nicolas sans correction à la main
- AC-FRONTDOGFOOD-4 : Given les cinq runs finis, When on additionne leurs `written`, Then la somme vaut 121 ; And When `migrate` est relancé sur les cinq dossiers, Then il n'écrit aucun fichier et sort en 0
- AC-FRONTDOGFOOD-5 : Given un document migré, When nxt, le hook `SessionStart` et bulker le lisent, Then les rapports `bulker --dry-run --json` et l'`additionalContext` du hook sont identiques octet pour octet avant et après la migration, et un tableau du mot de statut, de l'infix et de l'epic des 121 documents, relevé avant et après, est identique ; And When `nxt` tourne une fois après la migration, Then Nicolas relit sa sortie
- AC-FRONTDOGFOOD-6 : Given les cas limites, When ils sont rejoués, Then une story `LANDED` ou `READY` est écrite telle quelle et `nxt` la range comme avant ; les archives de `__done/` sont migrées ; un document déjà au frontmatter reste inchangé ; un état git non propre dans un dossier cible arrête Nicolas avant le run

## Boundaries

Aucune API créée ni modifiée : la story lance la CLI API de package `frontmatter` (`migrate`, `check`) livrée par `frontmatter-migrate`, sans la changer. La frontière à protéger est organisationnelle : les fichiers non commités de l'autre épique.

Les conflits et les fins de ligne CRLF (0 fichier concerné ici) relèvent des tests du programme, pas de ce run.

## Dépendances

- Dep 1: `frontmatter-agents` livré (B5), `frontmatter-migrate` livré (commit 27767bf).
- Dep 2: l'état git des dossiers cibles est propre avant le run, `migrate` ne lisant pas git.
