---
lastUpdate: '2026-11-18'
feature: rules-plugin-publish
infix: RULESPLUGIN
status: SUBMITTED
statusDate: '2026-11-18'
commit: 'b6d9c24'
---
# Story : Le plugin rb-business-rules, empaqueté et installé chez Nicolas

Status note: in rb-business-rules, commit 8d47a5a in <claude-config>

## Story

**En tant que** Nicolas, qui tient des rule catalogs dans ses projets, **je veux** la skill `business-rule` et `/record-rule` empaquetées dans le plugin `rb-business-rules`, gratuit, MIT, dans son propre dépôt, **afin de** les installer sur toutes mes machines avant `rb-compound`, et que n'importe quel projet les utilise avec ou sans RB Compound.

## Contexte & objectif

Batch B5 de compound-plugins. La part BR sortie par business-rules-out est copiée dans `~/code/robusta/rb-business-rules`, plugin et marketplace MIT, renommée (rule catalog, rule curator) et ouverte aux rule catalogs tels qu'ils sont écrits. Les copies de `<claude-config>` restent jusqu'à plugin-rollout ; d'ici là, un correctif va dans les deux copies, plugin d'abord.

## Hand-offs à Nicolas

- créer `robusta-build/rb-business-rules`, public, et y pousser le dépôt local, le plugin sur la branche par défaut ;
- installer le plugin sur ses machines Windows, macOS et Linux, puis vérifier AC-RULESPLUGIN-5 ;
- puis `storyman done rules-plugin-publish`.

## Livré

### Requirements

- R-RULESPLUGIN-01: the repository of §Technical Constraints holds exactly the files of the app block of §Boundaries, `README.md` from submit on.
- R-RULESPLUGIN-02: `plugin.json` holds `name: rb-business-rules`, a one-sentence `description` naming the rule catalog, `author.name: Robusta Build`, `license: MIT`, no `version`.
- R-RULESPLUGIN-03: `marketplace.json` holds `name: rb-business-rules`, `owner.name: Robusta Build`, one plugin `rb-business-rules`, `source: ./`, the same `description`, no `version`.
- R-RULESPLUGIN-04: `LICENSE` is the MIT licence text, first line `MIT License`, notice `Copyright (c) 2026 Robusta Build`.
- R-RULESPLUGIN-21: `skills/business-rule/SKILL.md` is `<claude-config>/skills/business-rule/SKILL.md` at implementation time, its header that of §Boundaries, its body changed by R-RULESPLUGIN-22 to 24 only.
- R-RULESPLUGIN-22: the opening paragraph reads « The rule catalog: `business-rules.md` next to the project README, the single source. » in place of « Durable registry: … »; its roles sentence reads « the user validates a rule; the rule curator, `/rb-business-rules:record-rule`, records it, assigns its number and rewords it, sole writer of `business-rules.md` »; « stays out of the registry » becomes « stays out of the rule catalog ».
- R-RULESPLUGIN-23: every `/record-rule` of the skill becomes `/rb-business-rules:record-rule`.
- R-RULESPLUGIN-24: test 2 gains, on its own indented line after « Propose the term first. », the sentence « Without `ubiquitous-language.md` at the project root, the vocabulary test rejects only code words — backticks, tokens, data structures, API and screen names — and a rule passing the other tests is recorded. »
- R-RULESPLUGIN-41: `commands/record-rule.md` is `<claude-config>/commands/record-rule.md` at implementation time, its front matter that of §Boundaries, its body changed by R-RULESPLUGIN-42 to 49 only.
- R-RULESPLUGIN-42: the usage lines and every mention of the command read `/rb-business-rules:record-rule`; the opening paragraph names the command the rule curator; step 1 reads « Load the skill `rb-business-rules:business-rule` with the Skill tool ».
- R-RULESPLUGIN-43: every « registry » becomes « rule catalog », the reply `not recorded: BR-<INFIX>-<n> is not in the rule catalog` and the heading `## Created rule catalog` included.
- R-RULESPLUGIN-44: §Files lists the H1 of `README.md`, read when the catalog is created; step 3 tests against `ubiquitous-language.md` when it exists and carries R-RULESPLUGIN-24's sentence.
- R-RULESPLUGIN-45: placement, replacing the source's: « A new rule goes right after the last rule of its Infix, wherever that rule sits; a rule of an Infix absent from the file goes at the end of the file. No heading is added, and nothing else of the file moves. »
- R-RULESPLUGIN-46: numbering, replacing the source's: « Its number is 1 + the highest `<n>` of a `BR-<INFIX>-<n>` of its Infix in the file, whatever the form of the entry that carries it, 1 when none; a missing number stays free and is never reused. »
- R-RULESPLUGIN-47: form: « A new or reworded entry reads `- **BR-<INFIX>-<n>** — <rule>`, whatever the form of the entries around it. » Step 5 replaces the reworded entry's line, its ID kept.
- R-RULESPLUGIN-48: « An existing catalog keeps its header, its headings and its other entries as written. » and « On a catalog that holds no rule, the rule replaces « None recorded to date. » and the paragraph that follows it. »
- R-RULESPLUGIN-49: §Created rule catalog holds, in its fence, the header of §Boundaries byte for byte.
- R-RULESPLUGIN-61: no file of the skill, the command and `README.md` matches, case-insensitive, `registr(y|ies|e|ar)` or `greffier`; each contains `rule catalog` and `rule curator`; the command and `README.md` name `business-rules.md`.
- R-RULESPLUGIN-62: no file of the checkout contains, case-insensitive, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `.claude/`, the names AC-RULESPLUGIN-4 forbids, `nicolas`, `bulker`, `rb-compound`, `rb compound`, nor the whole words `archiman`, `boss`, `bsman`, `bulkman`, `codeman`, `designman`, `docman`, `doneman`, `epicman`, `fixman`, `storyman`, `tddman`, `wkman`; nor, case-sensitive, `Route:`.
- R-RULESPLUGIN-63: `<claude-config>/skills/business-rule/SKILL.md`, `<claude-config>/commands/record-rule.md`, `<claude-config>/ubiquitous-language.md` and the `rb-compound` checkout are not modified by this story.
- R-RULESPLUGIN-81: `tests/rulesplugin-sweep.test.sh` implements the CLI and the eleven passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; `EDITED`, its pass 5 exclusion, is case-insensitive `registr|record-rule|business-rule|nicolas|\.claude|ubiquitous-language|glossary|number|placement|entry|reword|none recorded|^## rules`. Its header comment cites this design and R-RULESPLUGIN-81 to 84.
- R-RULESPLUGIN-82: on the delivered state the sweep exits 0; on a copy of the checkout with `registry` in `SKILL.md`, `version` in `plugin.json`, or `disable-model-invocation` removed from the command, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-RULESPLUGIN-83: `tests/rulesplugin-runs.test.sh` implements the CLI, the fixture and case R1 of §Boundaries.
- R-RULESPLUGIN-84: left to Nicolas, named in the submit report: AC-RULESPLUGIN-5 on Windows, macOS and Linux after his push; the sweep rerun after docman writes `README.md`.

### Acceptance Criteria

- AC-RULESPLUGIN-1 : Given le dépôt `~/code/robusta/rb-business-rules`, When on le lit, Then c'est à la fois un plugin et sa marketplace, nommée `rb-business-rules`, sous licence MIT au nom de Robusta Build, sans `version` figée, qui livre la skill `business-rule` et la commande `/record-rule`, et rien d'autre : ni agent, ni hook, ni `bulker`.
- AC-RULESPLUGIN-2 : Given une session qui charge le plugin depuis son checkout, sans `rb-compound`, avec les copies de `<claude-config>` encore installées, When l'utilisateur tape `/rb-business-rules:record-rule <INFIX> <règle>` avec une règle validée, sur un projet sans `business-rules.md`, Then c'est la skill du plugin qui teste la règle, pas la copie, le rule catalog est créé avec un en-tête qui dit rule catalog, la règle y porte le numéro 1 de son Infix, et la réponse tient en une ligne.
- AC-RULESPLUGIN-3 : Given la skill, la commande et ses réponses, l'en-tête d'un rule catalog créé et le README du plugin, When on les lit, Then ils disent rule catalog et rule curator, jamais registre, registry, greffier ni registrar, et le fichier s'appelle `business-rules.md`.
- AC-RULESPLUGIN-4 : Given le plugin, When on lit ce qu'il nomme et ce qu'il lit, Then il ne nomme ni agent Compound, ni Rooftop, ni Nicolas, ni `<claude-config>`, ne lit rien hors de sa racine et du projet, et n'écrit que `business-rules.md`, par la commande que tape l'utilisateur.
- AC-RULESPLUGIN-5 : Given le dépôt poussé par Nicolas, When il installe le plugin depuis sa marketplace `rb-business-rules` sur ses machines Windows, macOS et Linux, Then la skill et la commande y sont disponibles sous le préfixe `rb-business-rules:`, à côté des copies de `<claude-config>`.
- AC-RULESPLUGIN-6 : Given les cas limites métier, When on lit la commande et la skill, Then un rule catalog existant, même avec un en-tête qui dit encore registry ou sans titre `## Rules`, reçoit la règle juste après la dernière règle de son Infix, ou en fin de fichier pour un Infix absent, sans titre ajouté ni rien d'autre déplacé ; la règle prend le numéro qui suit le plus haut de son Infix, quelle que soit la forme des entrées existantes, et un numéro retiré reste libre ; la nouvelle entrée suit la forme de la skill, `- **BR-<INFIX>-<n>** — <règle>`, même entre des voisines écrites autrement ; sur un projet sans `ubiquitous-language.md`, la règle est enregistrée et le test de vocabulaire n'écarte que les mots de code (backticks, tokens, structures de données, noms d'API et d'écrans) ; une règle qui échoue l'un des quatre tests n'est pas enregistrée et la réponse nomme sa destination (UL, R-, AC) ; le modèle ne lance jamais la commande de lui-même ; installé à côté de `rb-compound`, aucun des deux ne nomme l'autre dans ses skills, commandes, agents et README, les listings de marketplace mis à part.

## Boundaries

### CLI API of app `rb-business-rules` — new

Client code : le Claude Code d'un projet qui tient un rule catalog, avec ou sans RB Compound ; celui de Nicolas d'abord.

- Dépôt : `~/code/robusta/rb-business-rules`, à pousser sur `robusta-build/rb-business-rules` ; racine du plugin et de sa marketplace `rb-business-rules` (`.claude-plugin/plugin.json`, `marketplace.json`, source `./`, sans `version`), `LICENSE` MIT, `README.md`.
- Installation : `/plugin marketplace add robusta-build/rb-business-rules`, puis `/plugin install rb-business-rules@rb-business-rules` ; essai sans installation : `claude --plugin-dir <checkout>`.
- Skill : `rb-business-rules:business-rule`, citer, tester, enregistrer ou reformuler une BR ; champs du standard seulement, aucune valeur de `Route`.
- Commande : `/rb-business-rules:record-rule <INFIX> <règle>` et `/rb-business-rules:record-rule BR-<INFIX>-<n> <règle>`, `disable-model-invocation: true` ; réponses d'une ligne `recorded BR-<INFIX>-<n> in <path>`, `reworded BR-<INFIX>-<n> in <path>`, `not recorded: <raison>` (dont `not recorded: fails <test> — goes to <destination>` et `BR-<INFIX>-<n> is not in the rule catalog`).
- Sortie : `business-rules.md` à la racine du projet, le rule catalog ; chaque entrée écrite a la forme `- **BR-<INFIX>-<n>** — <règle>`, les entrées existantes ne sont pas réécrites.

Les agents, skills et commandes de `<claude-config>` : aucune API modifiée.

## Décisions

- 2026-11-18 — `rb-business-rules` est sa propre marketplace, du même nom ; plugin-publish l'inscrit plus tard dans `robusta-build`. Pourquoi : deux marketplaces du même nom entrent en collision (OQ-RULESPLUGIN-1).
- 2026-11-18 — Le plugin dit rule catalog et rule curator, n'écrit ni ne lit aucune valeur de `Route` ; `curator` reste réservé à `rb-business-rules`. Pourquoi : aucun lecteur de `Route` aujourd'hui (OQ-RULESPLUGIN-2).
- 2026-11-18 — Les copies `<claude-config>` de `business-rule` et `/record-rule` partent à plugin-rollout, avec les copies Compound. Pourquoi : aucune machine ne perd `/record-rule` avant d'avoir le plugin (OQ-RULESPLUGIN-3).
- 2026-11-18 — Les rule catalogs sont acceptés tels qu'écrits : sans `## Rules`, la règle suit la dernière de son Infix, un nouvel Infix va en fin de fichier ; la nouvelle entrée prend toujours la forme de la skill. Pourquoi : huit catalogs sur neuf n'ont pas de `## Rules` (OQ-RULESPLUGIN-4, OQ-RULESPLUGIN-6).
- 2026-11-18 — Sans `ubiquitous-language.md`, la règle est enregistrée, le test de vocabulaire n'écartant que les mots de code. Pourquoi : un plugin BR ne doit pas exiger le glossaire de Compound (OQ-RULESPLUGIN-5).
- 2026-11-18 — Sur un catalog sans règle, la première règle remplace « None recorded to date. » et le paragraphe qui suit (OQ-RULESPLUGIN-7).

## Documentation updates

- created `README.md` in `~/code/robusta/rb-business-rules` : installation, la skill, la commande, la licence MIT, les termes rule catalog et rule curator.

## Dependencies

- business-rules-out (B1), SUBMITTED, commit `f8453b9` : levée.
- OQ-COMPOUNDPLUGIN-16 (epic, en attente) : le dépôt suit sa Proposition.
- Bloque plugin-rollout (B6), qui installe le plugin et retire les copies `<claude-config>`, et plugin-publish (B8), qui l'inscrit dans `robusta-build`.
