# Story : rb-compound se présente au public, prêt à s'installer en deux commandes

**Dernière mise à jour :** 2026-11-19
**Feature :** plugin-publish
**Infix :** PLUGINPUBLISH
**Status :** SUBMITTED (2026-11-19, commit 7261009)

## Story

**En tant que** développeur qui découvre RB Compound sur GitHub, **je veux** un dépôt public dont le README m'installe le plugin en deux commandes et me dit ce que la licence permet, **afin d'** essayer la routine epic, story, design, test-first sans rien demander, et de savoir quand une licence payante s'impose.

## Contexte & objectif

Batch B8 de compound-plugins. Le dépôt `robusta-build/rb-compound` est public alors que son README parlait d'un dépôt privé : la marketplace `robusta-build` liste désormais `rb-compound` et `rb-business-rules`, le README installe le plugin en deux commandes et dit la licence PolyForm Noncommercial 1.0.0 (source-available, jamais open source), la description de `rb-compound:commit` ne se charge plus à tort. La clé de licence (B9) vient après.

## Livré

### Requirements

- R-PLUGINPUBLISH-01: `marketplace.json` lists `rb-compound`, unchanged, then `rb-business-rules` per §Boundaries; `name`, `description` and `owner` of the marketplace unchanged; no `version` in either manifest; `plugin.json` unchanged.
- R-PLUGINPUBLISH-02: no file under `agents/`, `skills/`, `commands/`, `hooks/` names `rb-business-rules`; only `marketplace.json`, `README.md` and `rb-compound.archi.md` may.
- R-PLUGINPUBLISH-21: `skills/commit/SKILL.md` carries the description of §Boundaries verbatim; nothing else in the file changes.
- R-PLUGINPUBLISH-41: line 9 of `bulker/test/fixtures/corpus/poste-dev/poste-dev.brainstorm.md` reads ``Source story: `features\poste-dev\poste-dev.story.md` ``; the rest of the file is byte-identical.
- R-PLUGINPUBLISH-42: the tracked files of `rb-compound` pass the string rules of pass 4; `skills/bulkman-method/scripts/`, `masala-parser/LICENSE` included, and the rest of module `bulker` are not changed.
- R-PLUGINPUBLISH-61: sections in this order: H1 `rb-compound` and its intro, `## Install`, `## First steps`, `## Agents`, `## boss`, `## Skills`, `## Command`, `## Hook`, `## Compatibility`, `## bulker`, `## Install from a local checkout`, `## Updates`, `## License`. `## Install from GitHub` is removed. The intro says the plugin is source-available.
- R-PLUGINPUBLISH-62: §Install gives `/plugin marketplace add robusta-build/rb-compound` then `/plugin install rb-compound@robusta-build`, in this order, in one fenced block; then `/plugin install rb-business-rules@robusta-build`, the Business Rules plugin of the same marketplace, installed on its own; then the trial `claude --plugin-dir <path-to-checkout>`; Node 20.11 or later as prerequisite.
- R-PLUGINPUBLISH-63: §First steps walks epic, story, design, test-first, one step each, with `epicman <epic>`, `storyman <feature>`, `designman <story>`, the user setting the design's `**Status:**` line to APPROVED, then `rb-compound:tddman` with `LFG`. Every backticked span of the section that opens with an agent name, `rb-compound:` or `LFG` is a backticked span of §Agents, or `rb-compound:<agent>` alone.
- R-PLUGINPUBLISH-64: §License holds, verbatim, ``rb-compound is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build`` and keeps the `masala-parser` paragraph as it is.
- R-PLUGINPUBLISH-65: §Updates gives `/plugin marketplace update robusta-build` as the only update advice: the manifests carry no `version`, an installed plugin follows the commits of `main`. No `auto-update`, `git pull` nor other `plugin update` form in the README.
- R-PLUGINPUBLISH-66: the `commit` bullet of §Skills says the user types `/rb-compound:commit`, boss loads it before its first commit, and Claude loads it when the user asks for a commit; `before any git commit` and `in every session` are gone.
- R-PLUGINPUBLISH-67: nowhere in the README: `private`, `open source`, `open-source`, `gh auth`, `credential`, `SSH key`, `CLAUDE_CODE_PLUGIN_PREFER_HTTPS`, `license key`, `license number`, an e-mail address, `€`, `£`, a `$` followed by a digit, `USD`, `EUR`, `price`, `pricing` (case-insensitive); a line naming `Windows` or `Linux` never holds `tested`, `verified`, `validated` or `checked`; no `marketplace remove` nor `uninstall` step. Every `robusta.build` reads `https://robusta.build`, never followed by a path.
- R-PLUGINPUBLISH-68: the README keeps the strings the earlier sweeps read (§Technical Constraints) and is English.
- R-PLUGINPUBLISH-81: `features/compound-plugins-epic/plugin-publish/tests/plugin-publish-sweep.test.sh` implements the CLI and the ten passes of §Boundaries; its header cites this design and R-PLUGINPUBLISH-81.
- R-PLUGINPUBLISH-82: ABSENT_SLANG, FOREIGN_NAMES and FRENCH_STOP_WORDS candidates are declared once at the head of the sweep; the plugin's agent, skill and command names, the hook header and the French strings of `headers.md` are read from the checkout, never copied.
- R-PLUGINPUBLISH-101: `agentsenglish-sweep.test.sh` pass 1 reads module `bulker` and its scripts at EN_FEAT per §Boundaries; its header adds this design and R-PLUGINPUBLISH-101.
- R-PLUGINPUBLISH-102: no other change to earlier sweeps. A pass red after the story and not listed: pinned the same way when it compares the plugin with a state before plugin-publish, otherwise the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.
- R-PLUGINPUBLISH-121: `--live` starts at most six `claude -p` processes, with the flags of §Technical Constraints, after the plugin edits are committed; static passes 1 to 5 or 7 red, it prints `SKIP live: static passes red` and starts nothing.
- R-PLUGINPUBLISH-141: no agent pushes, changes a repository's visibility, creates a release, a tag, a PR or a marketplace publication, nor installs a plugin into a real config. The story's hand-offs stay with Nicolas, the Windows and Linux checks included, then `storyman done plugin-publish`.

### Acceptance Criteria

- AC-PLUGINPUBLISH-1 : Given la marketplace `robusta-build` du dépôt, When on la lit, Then elle liste `rb-compound` et `rb-business-rules`, sans `version` figée ; l'entrée `rb-business-rules` pointe son dépôt GitHub et ne fait que le cataloguer : aucun agent, skill ni commande de `rb-compound` ne le nomme, et chacun s'installe sans l'autre : une session qui n'a que `rb-business-rules@robusta-build` ne charge rien de Compound, et retirer `rb-compound` plus tard ne le gêne pas.
- AC-PLUGINPUBLISH-2 : Given le README du dépôt, When un développeur le lit, Then il y trouve l'installation en deux commandes (`marketplace add` puis `install`), l'essai par `claude --plugin-dir`, la licence PolyForm Noncommercial 1.0.0 dite en une phrase (gratuit pour un usage non commercial, payant pour un usage commercial), le plugin présenté comme source-available et jamais comme open source, un lien vers la racine `https://robusta.build` pour obtenir une licence commerciale, sans adresse e-mail ni tarif (une entreprise qui cherche un prix ne trouve que ce lien et la phrase de licence, rien que B9 contredira), et les premiers pas epic, story, design, test-first avec les vrais verbes des agents : chaque verbe cité est une forme listée dans la liste des agents du README. Un développeur qui suivait l'ancien README (dépôt privé, `gh auth login`) n'y trouve plus aucune étape d'identification ; le seul conseil de mise à jour est `/plugin marketplace update robusta-build`.
- AC-PLUGINPUBLISH-3 : Given la description de la skill `rb-compound:commit`, qui se charge dans toute session où le plugin est installé, When on la relit, Then elle dit en une ou deux phrases quand charger la skill (un commit demandé, `/rb-compound:commit`), ne promet aucune action automatique, et une question sans rapport avec un commit, posée dans une session du plugin, ne charge pas la skill (R-BOSSAGENT-85).
- AC-PLUGINPUBLISH-4 : Given un Claude Code sans Compound et un projet neuf sans `CLAUDE.md`, When la session démarre avec `claude --plugin-dir` sur le checkout, Then les agents `rb-compound:` sont disponibles et Claude connaît la routine Compound dès la première session, sans que le développeur touche à un fichier de son projet ou de sa configuration (hérite d'AC-COMPOUNDPLUGIN-1, l'installation depuis GitHub restant à Nicolas).
- AC-PLUGINPUBLISH-5 : Given `rb-compound` seul chargé, sous sonnet, When on enchaîne epic, story, design puis implémentation test-first d'une seule petite fonction sur un seul projet neuf dont le README est en anglais (un dossier temporaire sous `git init`, une fonction de slug de titre testée par `node --test`, aucune dépendance), Then epicman, storyman, designman et tddman produisent chacun leur document ou leur code au format Compound et dans la langue du README du projet, et aucun n'appelle ni ne propose un agent, une skill ou un mot de slang absent du plugin (hérite d'AC-COMPOUNDPLUGIN-2).
- AC-PLUGINPUBLISH-6 : Given les cas limites de publication, When on relit les fichiers publics, Then le README ne dit plus le dépôt privé ; il n'annonce ni numéro de licence (B9) ni vérification Windows ou Linux non faite ; aucun fichier public ne contient de chemin ou de nom personnel (`/Users/`, `<claude-config>`, `nicolas`), `rtk` ni Rooftop, le chemin personnel de la fixture de test `poste-dev` étant nettoyé ; l'avis des composants tiers livrés (`masala-parser`) reste tel quel, et la vérification de nom personnel exclut par chemin le LICENSE de `masala-parser`, dont la ligne de copyright n'est pas une violation ; une entrée de marketplace dont le dépôt n'existe pas encore échoue à l'installation sans gêner `rb-compound`.

## Hand-offs à Nicolas

Aucun agent ne pousse, ne change la visibilité d'un dépôt, ne crée de release, de tag, de PR ni de publication de marketplace.

- pousser `rb-compound` (branche `epic/compound-plugins-epic`) et s'assurer que le dépôt est public (OQ-COMPOUNDPLUGIN-18) ;
- créer et rendre public `robusta-build/rb-business-rules` s'il ne l'est pas (hand-off de rules-plugin-publish) ;
- sur sa machine, retirer d'abord la marketplace locale `robusta-build` (ajoutée depuis le checkout) avant `marketplace add robusta-build/rb-compound`, et garder une seule des deux installations de `rb-business-rules` (`@rb-business-rules` ou `@robusta-build`) pour ne pas le charger deux fois ; le README ne donne aucune de ces étapes ;
- depuis GitHub, sur Windows, macOS et Linux : les deux commandes d'installation, `/plugin install rb-business-rules@robusta-build`, une première session ;
- puis `storyman done plugin-publish`.

## Boundaries

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de tout développeur, une fois le dépôt public ; celui de Nicolas.

- Marketplace `robusta-build` (`.claude-plugin/marketplace.json`) : deux entrées, `rb-compound` (source `./`) et `rb-business-rules` (source `{ "source": "github", "repo": "robusta-build/rb-business-rules" }`, vérifiée par `claude plugin validate`), sans `version`.
- Installation : `/plugin marketplace add robusta-build/rb-compound`, `/plugin install rb-compound@robusta-build` ; `/plugin install rb-business-rules@robusta-build` pour l'autre ; essai : `claude --plugin-dir <checkout>`.
- `README.md` : la devanture décrite par AC-PLUGINPUBLISH-2 et 6.
- Skill `rb-compound:commit` : seule la `description` du front matter change.

`rb-business-rules` et les agents, skills et commandes de `<claude-config>` : aucune API modifiée.

## Décisions

- 2026-11-19 — Le README est écrit par docman au submit, depuis le contrat du design (R-PLUGINPUBLISH-61 à 68), pas par l'implémenteur. Why: le contrôle de la passe 6 reste rouge tant que la devanture n'est pas écrite.

## Documentation updates

- changed `README.md` de rb-compound : installation en deux commandes, premiers pas, licence source-available, lien robusta.build, mise à jour par `/plugin marketplace update robusta-build`
- changed `rb-compound.archi.md` de rb-compound : l'entrée `rb-business-rules` de la marketplace, la commande d'installation et sa source github
- changed `bulker/test/fixtures/README.md` de rb-compound : trois copies diffèrent de leurs sources, la fixture `poste-dev` incluse

## Dependencies

- agents-english (B7) : SUBMITTED, lifted.
- rules-plugin-publish (B5) : SUBMITTED ; son hand-off (`robusta-build/rb-business-rules` public) conditionne l'installation de l'entrée, pas son écriture.
- OQ-COMPOUNDPLUGIN-18 (epic, en attente) : la story suit sa Proposition ; le dépôt est public.
- session-hook et plugin-rollout : SUBMITTED, lifted.
- Bloque license-key (B9).
