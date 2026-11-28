# Story : L'inventaire de `<claude-config>` avant le plugin

**Dernière mise à jour :** 2026-11-17
**Feature :** compound-inventory
**Infix :** INVENTORY
**Status :** SUBMITTED (2026-11-17, commit ba23d12)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** l'inventaire rangé de tout ce que porte `<claude-config>`, avec ce qui empêche chaque fichier Compound d'entrer tel quel dans un plugin, **afin que** chaque story suivante de l'epic parte d'une liste vérifiée au lieu de refouiller le dépôt, et que rien de personnel ne parte dans un plugin.

## Contexte & objectif

Batch B2 de compound-plugins, seul, entre la sortie des BR (B1) et la construction de `rb-compound` (B3 à B6). Livré : `compound-inventory.inventory.md`, 67 entrées rangées Compound, BR ou hors Compound, qui décrit `<claude-config>` au commit `27ebff6`, et son balayage d'acceptation `tests/inventory-sweep.test.sh`. Aucun agent, skill, commande, hook, gabarit ni CLI n'a changé ; une story qui trouve ses fichiers changés depuis lit le diff, l'inventaire n'a pas de mode de rafraîchissement.

## Livré

### Requirements

- R-INVENTORY-01: `features/compound-plugins-epic/compound-inventory/compound-inventory.inventory.md`, one file in French, follows the format of §Boundaries.
- R-INVENTORY-02: the described commit is the HEAD of `epic/compound-plugins-epic` when the writing starts; every fact is read at that commit, with `git show <commit>:<path>` and `git ls-tree`, never in the working tree. `**Date :**` is the day of the writing.
- R-INVENTORY-03: one entry per element of the perimeter at the commit, chatify, lovman and naming included, plus one per CLI a hook launches with no file in the perimeter (`rtk`). No entry for `business-rules.md`, `features/`, a section of `CLAUDE.md` or a key of `settings.json`.
- R-INVENTORY-04: privacy: an entry names a personal file and its role, never copies its content nor the text of a personal section of `CLAUDE.md`.
- R-INVENTORY-21: every entry carries Raison, one line, and Appelle. A BR or Hors Compound entry's Appelle names the workflow agents it calls (`commands/docs.md` → `docman`).
- R-INVENTORY-22: every Compound entry carries Charge, Hors racine, Rooftop and CLI, and Nomme outside `code/`; an empty one reads `aucun`.
- R-INVENTORY-23: Appelle lists every agent the file launches, workflow or utility; Charge every skill and template it reads or runs, a loaded skill's own loads included; a skill only named is absent from Charge. A target that enters no plugin carries `(à couper)`.
- R-INVENTORY-24: Nomme lists the workflow agents the file names without calling them, its own agent excepted.
- R-INVENTORY-25: Hors racine lists each path read outside the future plugin root and each section of `CLAUDE.md` read, `CLAUDE.md §<section>`, a personal one followed by `(à couper)`.
- R-INVENTORY-26: Rooftop lists every line of the entry's files at the commit that names Rooftop, rooftop-parser or `rooftop-roadmap`, case-insensitive, as `<path>:<line>`.
- R-INVENTORY-27: CLI lists each CLI the file launches that is installed outside the plugin, with how it is installed today.
- R-INVENTORY-28: each hook of `settings.json` at the commit is one Hook line of the entry of the script or CLI it launches; the other keys of `settings.json` appear nowhere.
- R-INVENTORY-29: a file written outside Robusta carries Origine and Licence, read in `<claude-config>` only, `inconnue` otherwise; it sits in a plugin section only when its license allows redistribution. `skills/humanize` sits under `Hors Compound`, storyman's load marked `(à couper)`.
- R-INVENTORY-30: `code/bulker` carries Runtime (Node, `@masala/parser`, `dist/cli.js` built) and `Licence : MIT (package.json)`; its Raison names role-skills-plan, which carries it with bulkman.
- R-INVENTORY-41: Compound is the closure of the story's roots: the thirteen agent files, `code/bulker`, `commands/start.md`, the three templates, `skills/brainstorm`, and what they load or call, step by step.
- R-INVENTORY-42: a Compound element sits under `Compound — partagé` when two workflow agents or more load it, under `Compound — <agent>` when one does, under `Compound — sans agent` otherwise.
- R-INVENTORY-43: `Hors Compound` holds the rest: personal files, action-audit and its hooks, the Rooftop app, chatify, lovman and naming unless a load or a call is found, and every third-party file left out.
- R-INVENTORY-44: `BR` holds `skills/business-rule` and `commands/record-rule.md`.
- R-INVENTORY-45: fixed placements, checked by pass 3 (liste au design).
- R-INVENTORY-46: `Non suivi` names each directory of the perimeter present on disk and absent from the commit, once, with its reason.
- R-INVENTORY-47: `Champs ignorés par un agent de plugin` carries the two lines of §Boundaries.
- R-INVENTORY-48: `Conflits avec l'epic` names the clash between the Rooftop app out of Compound and the boss-agent line on `boss roadmap`, and any other clash met while ranging.
- R-INVENTORY-61: `tests/inventory-sweep.test.sh` implements the CLI of §Boundaries, passes 1 to 8, in bash 3.2.
- R-INVENTORY-62: on the delivered inventory the sweep exits 0; on a copy with one entry removed, or `skills/humanize` moved under a Compound section, it exits 1 and names that path.

### Acceptance Criteria

- AC-INVENTORY-1 : Given chaque élément du périmètre lu, chatify, lovman et naming compris, When l'inventaire est écrit, Then chacun y figure une seule fois, rangé Compound, BR ou hors Compound avec sa raison en une ligne, aucun fichier personnel ou hors Compound (Décision du 2026-10-31) n'est rangé dans un plugin, et l'inventaire porte la date et le commit de `<claude-config>` qu'il décrit. Hérite d'AC-COMPOUNDPLUGIN-5.
- AC-INVENTORY-2 : Given un fichier rangé Compound, When on lit son entrée, Then elle donne chaque chemin qu'il lit hors de la future racine du plugin (`<claude-config>/…`, `CLAUDE.md`, un gabarit), chaque section personnelle de `CLAUDE.md` qu'il lit, chaque mention de Rooftop ou de rooftop-parser avec sa ligne, et chaque CLI qu'il lance hors du plugin (`bulker`, `rooftop-roadmap`, `herdr`) avec la façon dont il s'installe aujourd'hui ; un fichier qui n'en a aucun le dit.
- AC-INVENTORY-3 : Given un fichier rangé Compound, When on lit son entrée, Then elle liste chaque agent qu'il appelle et chaque skill ou gabarit qu'il charge, sans exception, pour que les stories de rôle les écrivent au nom complet `rb-compound:<agent>` ; une skill seulement nommée n'y figure pas comme chargée, et l'entrée d'un fichier hors Compound nomme chaque agent Compound qu'il appelle (`/docs` lance docman).
- AC-INVENTORY-4 : Given les règles de Claude Code pour un plugin, When on lit l'inventaire, Then il nomme chaque agent Compound qui porte `hooks`, `mcpServers`, `permissionMode` ou `initialPrompt` et ce qui en dépend, et chaque skill marquée `disable-model-invocation: true` ; une liste vide s'écrit « aucun ».
- AC-INVENTORY-5 : Given une skill ou un gabarit Compound, When on lit son entrée, Then il est dit partagé ou rattaché à la skill de rôle de son seul agent ; open-question, relevant-oq et boundaries ressortent partagées, brainstorm rattachée à celle de bsman.
- AC-INVENTORY-6 : Given les cas limites métier, When on les rejoue, Then un fichier personnel qu'un agent Compound charge, ou une section personnelle de `CLAUDE.md` qu'une skill Compound lit, reste hors plugin et la lecture est relevée comme dépendance à couper ; un fichier écrit hors Robusta porte son origine et sa licence et n'entre dans un plugin que si cette licence permet la redistribution, et reste dehors quand l'une ou l'autre est inconnue (humanize) ; action-audit et ses hooks, qu'aucun agent n'appelle, sont rangés hors Compound ; un hook de `settings.json` est rangé avec le script ou le CLI qu'il lance ; un dossier présent sur le disque mais absent du commit décrit n'est pas rangé et est nommé une fois comme non suivi ; `business-rules.md` et les documents de `features/` ne sont rangés dans aucun plugin.

## Boundaries

Aucune API d'app, de module ou de package touchée. Deux contrats nouveaux, décrits au [design](compound-inventory.design.md#boundaries) : le format de `compound-inventory.inventory.md`, lu par les agents de B3 à B9 et par le balayage, et la CLI de `tests/inventory-sweep.test.sh` (exit 0, 1 ou 2).

## Décisions

- 2026-11-17 — Compound est la fermeture de ce que chargent ou appellent les treize agents, `bulker`, `/start`, les gabarits et `brainstorm` ; action-audit et ses hooks restent hors de tout plugin. Pourquoi : un hook global écoute toutes les sessions, Compound ou non (OQ-INVENTORY-2).
- 2026-11-17 — Un fichier écrit hors Robusta n'entre dans un plugin que si la licence de son origine permet la redistribution ; humanize reste dehors, la lecture de storyman est à couper. Pourquoi : origine et licence absentes de `<claude-config>` (Gap-INVENTORY-1).
- 2026-11-17 — Rooftop et `rooftop-roadmap` restent hors Compound, chaque appel est une dépendance à couper ; qui reprend la tenue de la roadmap revient aux stories suivantes. Pourquoi : ne pas réécrire le plan des batches suivants depuis B2 (Gap-INVENTORY-4).
- 2026-11-17 — `brainstorm` est Compound, rattachée à la skill de rôle de bsman. Pourquoi : la routine la confie à Nicolas (Gap-INVENTORY-5).
- 2026-11-17 — `bulker` est porté dans le plugin par role-skills-plan, avec bulkman, son seul appelant. Pourquoi : pas de story à part pour un CLI d'un seul agent (Gap-INVENTORY-6).
- 2026-11-17 — L'inventaire n'est pas un document Compound : ni Status ni Open Questions, et il décrit `27ebff6`, le commit d'avant son ajout.

## Dependencies

- business-rules-out (B1), SUBMITTED au commit `5e12622` : levée.
- Bloque plugin-skeleton (B3), puis toutes les stories suivantes de l'epic.
