# Story : Le squelette du plugin `rb-compound` et ses skills partagées

**Dernière mise à jour :** 2026-11-17
**Feature :** plugin-skeleton
**Infix :** SKELETON
**Status :** SUBMITTED (2026-11-17, commit ad20ef1)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** un plugin installable depuis son dépôt privé, sous licence PolyForm Noncommercial, qui livre déjà les sept skills partagées de Compound, **afin que** les stories de B4 y posent les skills de rôle et les agents sur une fondation qui s'installe sur mes trois machines.

## Contexte & objectif

Batch B3 de compound-plugins-epic. Le dépôt `rb-compound` est devenu le plugin `rb-compound` et la marketplace `robusta-build` (commit `a38d7e4` de rb-compound), sans agent : ils arrivent en B4. Les sept skills partagées y sont copiées, pas retirées de `<claude-config>`, jusqu'à plugin-rollout ; humanize reste hors plugin, avec les seuls champs du standard.

Reste à Nicolas, après son push et avant `storyman done` : les vérifications manuelles de R-SKELETON-103.

## Ce que chaque skill perd en entrant

- open-question : le renvoi au contrat de données et les trois mentions de Rooftop.
- deslop : la lecture de `<claude-config>/CLAUDE.md` ; la liste anti-slop se lit dans les consignes déjà chargées par Claude Code.
- boundaries, checker, code-comments, relevant-oq, schematic : rien.
- Aucune ne gagne de préfixe : les skills se nomment entre elles par leur nom court.

## Livré

### Requirements

- R-SKELETON-01: the files of rb-compound are exactly the tree of §Boundaries; every file is LF, mode 100644, no symlink.
- R-SKELETON-02: `plugin.json` and `marketplace.json` carry the fields of §Boundaries and no `version` key, in the manifest nor in the entry.
- R-SKELETON-03: `claude plugin validate <checkout>` exits 0, its only warnings the missing `version`.
- R-SKELETON-21: `LICENSE` is the line `Required Notice: Copyright 2026 Robusta Build`, a blank line, then the official PolyForm Noncommercial 1.0.0 text, fetched once by hand from polyformproject.org (markdown in `polyformproject/polyform-licenses`), unchanged.
- R-SKELETON-41: the seven skills of §Boundaries, `schematic/references/patterns.md` included, are byte copies of `<claude-config>/skills/<skill>` at implementation time, the cuts of R-SKELETON-42 and R-SKELETON-43 apart.
- R-SKELETON-42: in `open-question/SKILL.md`, three lines change, nothing else.
- R-SKELETON-43: in `deslop/SKILL.md`, layer 2 becomes « 2. The machine's slop list: the same heading in the user's own instructions, already loaded by Claude Code. », nothing else.
- R-SKELETON-61: `<claude-config>/skills/humanize/SKILL.md` carries the header of §Boundaries, body unchanged; git tracks `SKILL.md` and no longer `SKILL.Md`.
- R-SKELETON-62: no other file of `<claude-config>/agents/` or `<claude-config>/skills/` changes in this story; humanize enters no plugin.
- R-SKELETON-81: `README.md` of rb-compound, in English, at least 40 words: the seven skills, the GitHub install, the git credentials remedy, the local path loaded in place, updates without `version`, the license. Paths are written `<path-to-checkout>`.
- R-SKELETON-101: `features/compound-plugins-epic/plugin-skeleton/tests/skeleton-sweep.test.sh` implements the CLI and the ten passes of §Boundaries.
- R-SKELETON-102: on the delivered state, the sweep exits 0; on a copy of the checkout with a `version` added to `plugin.json`, or `rooftop` written in a skill, it exits 1 and names that file.
- R-SKELETON-103: what the sweep cannot reach is checked by hand by Nicolas after his push to `main`, before `storyman done`: visibility `PRIVATE`, AC-SKELETON-1 on Windows, macOS and Linux, humanize loaded on Linux, both `open-question` copies listed side by side, the missing-credential failure of AC-SKELETON-7.

### Acceptance Criteria

- AC-SKELETON-1 : Given une machine de Nicolas sous Windows, macOS ou Linux, avec un accès git au dépôt privé, When il lance `/plugin marketplace add robusta-build/rb-compound` puis `/plugin install rb-compound@robusta-build`, Then l'installation réussit et les sept skills partagées sont listées sous `rb-compound:<skill>`, sans agent, hook ni fichier `commands/` ; et après un commit poussé sur `main`, `/plugin marketplace update robusta-build` (ou l'auto-update activé dans `/plugin`) fait charger le nouveau contenu à la session suivante, sans `version`.
- AC-SKELETON-2 : Given le dépôt `rb-compound`, When on lit sa racine, Then `.claude-plugin/` ne porte que `plugin.json` (`name: rb-compound`, aucune `version`) et `marketplace.json` (marketplace `robusta-build`, une entrée `rb-compound` de source `./`, sans `version`), et `LICENSE` est le texte de PolyForm Noncommercial 1.0.0 au nom de Robusta Build, le MIT retiré ; le dépôt reste privé.
- AC-SKELETON-3 : Given chaque fichier du plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/` et `rooftop`, Then rien n'est trouvé : aucun fichier ne lit hors du projet de travail ni des consignes déjà chargées par Claude Code, et aucun ne copie le contrat de Rooftop.
- AC-SKELETON-4 : Given une skill partagée dans le plugin et sa copie dans `<claude-config>`, When on les compare, Then elles ne diffèrent que par les coupes de « Ce que chaque skill perd en entrant », et chaque skill du plugin ne porte que des champs du standard (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`).
- AC-SKELETON-5 : Given `<claude-config>/skills/humanize`, When on lit son en-tête et `git ls-files skills/humanize`, Then l'en-tête ne porte que des champs du standard, son `name` est celui de son dossier, git suit `SKILL.md` (et plus `SKILL.Md`), storyman la charge sous Linux, et elle n'est pas dans le plugin.
- AC-SKELETON-6 : Given le plugin installé sur une machine qui a aussi `<claude-config>`, When un agent de `<claude-config>` charge `open-question`, Then il charge la copie de `<claude-config>`, pas `rb-compound:open-question` ; les deux sont listées côte à côte, sans collision ; et aucun fichier de `<claude-config>/agents/` ni de `<claude-config>/skills/` n'a changé dans cette story, humanize à part.
- AC-SKELETON-7 : Given les cas limites métier, When on les rejoue, Then une machine sans clé SSH GitHub ni credential HTTPS enregistré échoue au `marketplace add`, et le README donne le remède (`gh auth login` puis `gh auth setup-git`, ou `CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1`) ; sur la machine où la marketplace vient du checkout local, une skill modifiée sans commit est chargée à la session suivante, ce que le README dit ; un correctif d'une skill partagée écrit après cette story est porté dans les deux copies, et le diff d'AC-SKELETON-4 ne montre toujours que les coupes.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code, Nicolas's machines   Compound agents of `<claude-config>`
            │ CLI                     │ CLI         │ CLI
            ↓                         ↓             ↓ storyman only
  app `rb-compound` [new]     shared skills of   skill `humanize`
                              `<claude-config>`        of `<claude-config>`
                                                 [modified]
```

### CLI API of app `rb-compound` — new

Client code : le Claude Code de Nicolas, Windows, macOS et Linux.

- Installation : `/plugin marketplace add robusta-build/rb-compound` (dépôt privé, credentials git de la machine), puis `/plugin install rb-compound@robusta-build` ; mise à jour par `/plugin marketplace update robusta-build` ou l'auto-update ; essai sans installation : `claude --plugin-dir <path-to-checkout>`.
- Racine du dépôt = racine du plugin = racine de la marketplace : `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` (source `./`), aucun des deux avec `version` ; `LICENSE`, `README.md`, `skills/<shared>/SKILL.md` pour les sept, `skills/schematic/references/patterns.md`.
- Skills : `rb-compound:boundaries`, `rb-compound:checker`, `rb-compound:code-comments`, `rb-compound:deslop`, `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:schematic`.

### CLI API of skill `humanize` of `<claude-config>` — modified

- En-tête : `name: humanize` (était `humanizer`), `description`, `allowed-tools` ; `version: 2.1.1` passe sous `metadata`.
- Fichier : `SKILL.Md` renommé `SKILL.md` dans git, lisible sous Linux.

## Décisions

- 2026-11-17 — Plugin à la racine du dépôt, `.claude-plugin/` portant `plugin.json` et `marketplace.json` (Gap-SKELETON-1). Pourquoi : un sous-dossier `plugins/` est un niveau de trop pour un seul plugin.
- 2026-11-17 — Marketplace nommée `robusta-build`, comme l'organisation GitHub (OQ-SKELETON-2). Pourquoi : elle listera aussi `rb-business-rules`.
- 2026-11-17 — Le glossaire de Compound entre dans le plugin avec bootstrap-skill (B4), pas ici (Gap-SKELETON-3). Pourquoi : le déplacer casserait fixman de `<claude-config>`.
- 2026-11-17 — Le run prouve le plugin sur macOS depuis le checkout local ; l'install GitHub sur les trois OS est une vérification manuelle de Nicolas (OQ-SKELETON-4). Pourquoi : boss ne pousse jamais.
- 2026-11-17 — Jusqu'à plugin-rollout, un correctif d'une skill partagée va dans les deux copies, plugin d'abord (OQ-SKELETON-5). Pourquoi : un gel laisserait les agents quotidiens sur une règle périmée.
- 2026-11-17 — Le dépôt, PUBLIC aujourd'hui, passe en privé par Nicolas avant son push ; le sweep ne lit pas la visibilité (Gap-SKELETON-8). Pourquoi : la visibilité sort de l'autorisation du run.
- 2026-11-17 — `claude plugin validate` avertit aussi `ICON_MISSING` ; aucune icône ajoutée, R-SKELETON-03 se lit donc faux au sens strict. Pourquoi : l'icône sort de l'arbre conçu.

## Documentation updates

- created the install guide, in English, in `README.md` of `rb-compound`
- changed `<claude-config>/ubiquitous-language.md`: plugin, marketplace, `rb-compound`

## Dependencies

- compound-inventory (B2), SUBMITTED au commit `ba23d12` : levée.
- Bloque tout le batch B4 (role-skills-plan, role-skills-build, role-skills-wrap, bootstrap-skill).
