---
lastUpdate: '2026-11-28'
feature: frontmatter-dogfood
infix: FRONTDOGFOOD
status: ACTIVE
---

# Story : Les `features/` de rb-compound passent au frontmatter

## Story

En tant que Nicolas, je veux migrer les documents de `features/` de rb-compound avec le programme livré, afin que le dépôt qui porte le standard le suive lui-même et que `migrate` et `check` soient éprouvés sur un vrai projet avant les autres machines.

## Contexte & objectif

`frontmatter migrate` et `frontmatter check` sont livrés (`frontmatter-migrate`), les agents écrivent le frontmatter (`frontmatter-agents`). Restent les documents existants de `features/`, `__done/` compris (décision de l'epic).

Ce dépôt n'a ni `CLAUDE.md` ni `.claude` : la racine du projet Claude remonte au `~/.claude` du répertoire personnel, et les chemins du rapport sont relatifs à `~`. Un `migrate features --dry-run` en lecture seule compte 144 fichiers à écrire, 0 conflit : il inclut les 31 fichiers non commités de `features/bulker/` et `features/harness*/`, travail d'une autre épique qui ne doit pas bouger.

La story est une opération sur les documents, sans code livré : une anomalie du programme part en fix ou en story du programme, jamais en retouche ici. Les cinq runs se font dossier par dossier, jamais sur `features`, chacun précédé de son `--dry-run` (`migrate` n'a pas d'option d'exclusion).

## Documents visés

- Migrés : les 121 `.epic`, `.story`, `.design`, `.brainstorm`, `.fix` commités de `features/__done/` (95), `features/frontmatter/` (22, la story de cette feature porte déjà son frontmatter), `features/fixman/` (2), `features/open-questions/` (1), `features/storyman/` (1).
- Intacts : `features/bulker/`, `features/harness/`, `features/harness-mechanics/`, `features/harness-delivery/`, `features/harness-tuning/` ; les `.bulk.md` et `.prd.md`.
- Statut composite avec reste (16 documents) : le reste devient une ligne `Status note:`, rien de ce que Nicolas avait écrit n'est perdu.
- `**Epic :**` dans 4 stories et 1 brainstorm : clé inconnue du schéma pour ces types. Elle migre telle quelle, `check` la signale, Nicolas en reçoit la liste, en avertissement ; ni le schéma ni le programme ne changent.
- Commit : les fichiers listés par les runs sont indexés par chemin, jamais `features/` ; le commit reste à la demande de Nicolas.

## Acceptance Criteria

- AC-FRONTDOGFOOD-1 : Given les 121 documents commités des cinq dossiers, When la migration tourne, Then chacun porte le frontmatter de son type, ses lignes grasses de métadonnée sont retirées, et son diff git se limite à l'en-tête (lignes `Status note:` comprises)
- AC-FRONTDOGFOOD-2 : Given les fichiers non commités de l'autre épique (31 à ce jour, l'instantané prend tous ceux présents au moment du run) et les fichiers non commités de `features/frontmatter/frontmatter-dogfood/`, When la migration est finie, Then leurs sommes de contrôle sont celles d'avant et `git status --short` les liste comme avant
- AC-FRONTDOGFOOD-3 : Given le projet migré, When `check` tourne sur les cinq dossiers, Then il rapporte 6 erreurs, les clés que les documents n'ont jamais eues (`infix` et `status` de `features/storyman/storyman.story.md`, `lastUpdate` des brainstorms `bootstrap-skill`, `session-hook`, `relevant-oq`, `version` de `features/__done/design-pipeline-epic/design-pipeline.epic.md`), et 7 avertissements `unknown-key` (`epic` des cinq documents, `sources` des brainstorms `boss-agent` et `role-skills-build`), toutes rapportées à Nicolas sans correction à la main
- AC-FRONTDOGFOOD-4 : Given les cinq runs finis, When on additionne leurs `written`, Then la somme vaut 121 ; And When `migrate` est relancé sur les cinq dossiers, Then il n'écrit aucun fichier et sort en 0
- AC-FRONTDOGFOOD-5 : Given un document migré, When nxt, le hook `SessionStart` et bulker le lisent, Then les rapports `bulker --dry-run --json` et l'`additionalContext` du hook sont identiques octet pour octet avant et après la migration, et un tableau du mot de statut, de l'infix et de l'epic des 121 documents, relevé avant et après, est identique ; And When `nxt` tourne une fois après la migration, Then Nicolas relit sa sortie
- AC-FRONTDOGFOOD-6 : Given les cas limites, When ils sont rejoués, Then une story `LANDED` ou `READY` est écrite telle quelle et `nxt` la range comme avant ; les archives de `__done/` sont migrées ; un document déjà au frontmatter reste inchangé ; un état git non propre dans un dossier cible arrête Nicolas avant le run

## Boundaries

Aucune API créée ni modifiée : la story lance la CLI API de package `frontmatter` (`migrate`, `check`) livrée par `frontmatter-migrate`, sans la changer. La frontière à protéger est organisationnelle : les fichiers non commités de l'autre épique.

Les conflits et les fins de ligne CRLF (0 fichier concerné ici) relèvent des tests du programme, pas de ce run.

## Dependencies

- Dep 1: `frontmatter-agents` livré (B5), `frontmatter-migrate` livré (commit 27767bf).
- Dep 2: l'état git des dossiers cibles est propre avant le run, `migrate` ne lisant pas git.
