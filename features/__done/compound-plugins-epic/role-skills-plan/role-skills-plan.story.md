# Story : Les agents de planification dans `rb-compound` : epicman, storyman, bsman, bulkman

**Dernière mise à jour :** 2026-11-18
**Feature :** role-skills-plan
**Infix :** ROLEPLAN
**Status :** SUBMITTED (2026-11-18, commit 1ec4906)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** epicman, storyman, bsman et bulkman dans le plugin, chacun mince et adossé à une skill de rôle qui porte sa méthode, **afin que** l'epic, la story, le brainstorm et le bulk s'écrivent depuis le plugin comme depuis `<claude-config>`, sans rien lire hors de sa racine.

## Contexte & objectif

Batch B4 de compound-plugins-epic, codée la première du batch : ses conventions sont reprises par role-skills-build et role-skills-wrap. Les quatre agents, leurs skills de rôle, `brainstorm` et `bulker` sont dans rb-compound (commits `ade8f77` et `fa4def6`, branche `epic/compound-plugins-epic`) ; les fichiers de `<claude-config>` n'ont pas changé. Acceptation sur macOS par `roleplan-sweep.test.sh` (11 passes) et `roleplan-runs.test.sh` (parité avec `<claude-config>`, verts).

Reste à Nicolas, après son push et avant `storyman done` : l'installation depuis GitHub, Windows et Linux, et un `/rb-compound:brainstorm` interactif (R-ROLEPLAN-84).

## Conventions et coupes

Conventions, reprises par role-skills-build et role-skills-wrap :

- Skill de rôle : `skills/<agent>-method/SKILL.md`, `name: <agent>-method`, pour les treize agents : homonyme, `/rb-compound:storyman` appliquerait la méthode en ligne au lieu de lancer l'agent. Sa description dit qu'elle est la méthode de l'agent et qu'une session qui demande l'agent lance `rb-compound:<agent>`.
- Fichiers propres au rôle dans la skill : gabarits sous `assets/`, CLI sous `scripts/`, dossiers du standard Agent Skills, lus par chemin relatif à la skill.
- Agent mince : `name`, `description`, `skills:` (sa seule skill de rôle), `model`, `effort`, `tools` ; `Skill` dans tous les `tools`, car sous `claude --agent` `skills:` ne précharge pas la skill de rôle ; `Agent` (pas `Task`) pour storyman. Le corps tient en une ligne : `Load your method with the Skill tool, skill rb-compound:<agent>-method, then apply it to the request.`
- Noms complets : agents et skills de rôle nomment toute skill `rb-compound:<skill>`, dans `skills:` comme à chaque chargement ; un nom court atteindrait la copie de `<claude-config>` tant que les deux existent. Les skills partagées gardent entre elles leur nom court (Gap-ROLEPLAN-6).
- Références croisées : un appel d'agent s'écrit `rb-compound:<agent>` ; la méthode d'un autre rôle se lit par sa skill (epicman lit la Definition of Done dans `storyman-method`, plus dans `agents/storyman.md`).

Coupes :

- storyman : la charge de humanize (Gap-INVENTORY-1), sans remplaçant ; `sht`, qui reste dans le `CLAUDE.md` de Nicolas (OQ-COMPOUNDPLUGIN-12), devient la consigne qu'il abrège, écrite en clair ; les lectures `<claude-config>/...` deviennent des skills chargées par leur nom complet.
- epicman et les gabarits epic et story : le renvoi au contrat de données de Rooftop ; le format vit dans les gabarits (décision du 2026-11-17 sur Gap-COMPOUNDPLUGIN-7).
- brainstorm : les lignes d'en-tête qui citent des designs de `<claude-config>`, Rooftop compris.
- bulker : la ligne `Design:` qui nomme Rooftop et ses requirements ; les autres lignes `Design:` restent, trace des requirements sans équivalent dans `rb-compound` (OQ-ROLEPLAN-8). Aussi le `cd <claude-config>/code/bulker` de son README, les chemins `~/` de ses fixtures et `/home/` de ses tests.
- Aucun des quatre ne lance `rooftop-roadmap` : Gap-COMPOUNDPLUGIN-20 vise boss, tddman et codeman.

## Livré

### Requirements

- R-ROLEPLAN-01: a role skill is `skills/<agent>-method/SKILL.md`, `name: <agent>-method`, standard fields only, never `disable-model-invocation`; its description reads « Method of the agent rb-compound:<agent>, preloaded by it. A request for <agent> launches the agent rb-compound:<agent>; this skill is never applied inline. », kept verbatim though the agent loads it with the Skill tool (D143): `skills:` stays in every thin agent, and the sentence routes a request to the agent; its body is the `<claude-config>` agent's body minus its story's cuts, in its current language.
- R-ROLEPLAN-02: a file owned by one role lives in its skill — templates under `assets/`, CLIs under `scripts/`, other reference files under `references/` — and is read as `${CLAUDE_SKILL_DIR}/<path>`, with the `${CLAUDE_PLUGIN_ROOT}/skills/<agent>-method/<path>` fallback stated once in the skill. Another role's method is read with Read at `${CLAUDE_SKILL_DIR}/../<other>-method/SKILL.md`, section named, never loaded as a skill.
- R-ROLEPLAN-03: a thin agent carries `name` (unchanged), `description` (the `<claude-config>` text, Compound names prefixed), `skills:` with its role skill alone, `model`, `effort` and `tools`; no `color`. Every `tools` lists `Skill`, and `Agent`, never `Task`, when the method launches agents; an absent `tools` inherits every tool (D126). The body is the one line `Load your method with the Skill tool, skill rb-compound:<agent>-method, then apply it to the request.` (D143).
- R-ROLEPLAN-04: in agents, role skills with their files, and `brainstorm`, every backticked span and fenced line starting with a Compound skill or agent name starts with `rb-compound:`: `skills:`, each load, each launch, each follow-up handed to the caller. Shared skills keep naming each other by short name (D135); a role named in prose without backticks stays bare.
- R-ROLEPLAN-05: no tracked file of the plugin carries `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop` or `humanize`, case-insensitive; the only exemption is herdr's two config locations in wkman's files (D117).
- R-ROLEPLAN-06: copy, not move: the `<claude-config>` agents, skills, templates and `code/bulker` stay as they are until plugin-rollout; a later fix lands in both copies, plugin first (OQ-SKELETON-5).
- R-ROLEPLAN-07: each later B4 story keeps its acceptance scripts in its own story folder, runs `roleplan-sweep.test.sh` unchanged for passes 1 to 6, and scopes its own passes to the paths it owns (tree, header values, listing by inclusion); its parity runs reuse the throwaway copy, `claude -p --agent` and `form` of `roleplan-runs.test.sh`.
- R-ROLEPLAN-21: `agents/{epicman,storyman,bsman,bulkman}.md` follow R-ROLEPLAN-03 with `model: sonnet`, `effort: medium` and exactly the `tools` of §Boundaries, `Edit` in epicman's (D144), `Skill` in bulkman's (D143).
- R-ROLEPLAN-22: `epicman-method` is epicman's body with these changes only: the Rooftop data-contract paragraph cut, its last sentence (« Les deux lignes suivent `**Version :**`. ») kept; the two `<claude-config>/skills/…` reads become loads of `rb-compound:open-question` and `rb-compound:relevant-oq`; the template is `assets/epic.template.md`; the Definition of Done is read in `storyman-method` §done per R-ROLEPLAN-02.
- R-ROLEPLAN-23: `storyman-method` is storyman's body with these changes only: « `sht`, et passe par la skill `humanize` » becomes « réponses courtes : la ressource demandée, rien de plus », nothing added in humanize's place; `Task` becomes `Agent`; the template is `assets/story.template.md`; `checker` is loaded as `rb-compound:checker`; « Sa procédure vit dans `agents/<x>.md` » names `rb-compound:<x>-method`; the launches of docman, archiman, epicman, doneman and storyman, and the integration lines handed back without the Agent tool, are written `rb-compound:<agent>`.
- R-ROLEPLAN-24: `storyman-method` gains one rule in §submit: an agent the sequence delegates to and the session does not list stops the sequence at its step, reported as in §Boundaries Errors.
- R-ROLEPLAN-25: `bsman-method` is bsman's body, Compound names prefixed, nothing else.
- R-ROLEPLAN-26: `bulkman-method` is bulkman's body with the install paragraph replaced by: `node --version` first, a stop below 20.11 or without Node as in §Boundaries Errors, then `node "${CLAUDE_SKILL_DIR}/scripts/bulker.mjs" …`, never `bulker` from the PATH, never `npm`. Follow-ups relayed from the report are written `rb-compound:<agent> …`.
- R-ROLEPLAN-41: `assets/epic.template.md` and `assets/story.template.md` are the `<claude-config>` templates without their data-contract bullet, owner names prefixed.
- R-ROLEPLAN-42: `skills/brainstorm/SKILL.md` is the `<claude-config>` skill, header unchanged, its comment header reduced to its `Package brainstorm` line, Compound names prefixed; `brainstorm.archi.md` is not copied.
- R-ROLEPLAN-61: `bulker/` is `code/bulker/` of `<claude-config>` without `bulker.archi.md` nor `tsconfig.build.json`, cut as follows: in `src/index.ts`, the `Design:` line naming Rooftop and its `Requirements:` line (the other `Design:` lines stay, OQ-ROLEPLAN-8); in `src/resolve-target.spec.ts`, test paths rooted at `/srv/` instead of `/home/`; in the corpus fixtures, `<claude-config>` written `.claude`; `README.md` rewritten for the plugin (build from `bulker/`, no global install, Node 20.11). The suite stays green.
- R-ROLEPLAN-62: `bulker/package.json` and `vite.config.ts` per §Technical Constraints.
- R-ROLEPLAN-63: `npm run build` writes exactly `scripts/bulker.mjs`, `scripts/masala-parser/masala-parser.mjs` and `scripts/masala-parser/LICENSE`, deterministic: a rebuild equals the committed files.
- R-ROLEPLAN-64: `bulker.mjs` answers the invocations, exit codes and JSON report of `bulker` 0.6.0; `--version` prints `0.6.0`.
- R-ROLEPLAN-81: `tests/roleplan-sweep.test.sh` implements the CLI and the eleven passes of §Boundaries, after the model of `plugin-skeleton/tests/skeleton-sweep.test.sh`; its header comment cites this design and R-ROLEPLAN-81 to 84.
- R-ROLEPLAN-82: on the delivered state the sweep exits 0; on a copy of the checkout with `rooftop` written in a role skill, a hand edit in `bulker.mjs`, or `color` in an agent, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEPLAN-83: `tests/roleplan-runs.test.sh` implements the CLI and the cases of §Boundaries.
- R-ROLEPLAN-84: a plugin agent that `claude -p --agent` cannot launch turns its parity cases into `SKIP` with the reason, and the submit report hands AC-ROLEPLAN-2 to Nicolas. Left to Nicolas in every case: the install from GitHub, Windows and Linux, and an interactive `/rb-compound:brainstorm`.

### Acceptance Criteria

- AC-ROLEPLAN-1 : Given le plugin chargé par `claude --plugin-dir <checkout>`, When on liste ses agents et ses skills, Then `rb-compound:epicman`, `storyman`, `bsman` et `bulkman` sont listés, verbes inchangés, chacun en `sonnet` / `medium`, son fichier ne portant que l'en-tête mince et un renvoi à sa skill ; leurs quatre skills de rôle et `rb-compound:brainstorm` sont listées.
- AC-ROLEPLAN-2 : Given une copie jetable d'un vrai dossier de cette epic par run, When chaque agent du plugin et sa version `<claude-config>` reçoivent la même invocation (epicman update, storyman création puis update d'intégration, bsman sur une story ACTIVE, bulkman gather puis resolve sur un bulk qui porte au moins une Resolution remplie), Then les deux documents ont le même en-tête, les mêmes statuts, les sections obligatoires du gabarit dans le même ordre et des entrées au format open-question ; bulkman rend le même code de sortie et les mêmes clés traitées.
- AC-ROLEPLAN-3 : Given chaque skill du plugin, When on lit son en-tête, Then elle ne porte que des champs du standard (`name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`) et aucune ne porte `disable-model-invocation: true`.
- AC-ROLEPLAN-4 : Given chaque fichier suivi par git dans le dépôt du plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop` et `humanize`, Then rien n'est trouvé ; dans `storyman-method`, chaque lancement de docman, archiman, epicman, doneman et storyman s'écrit `rb-compound:<agent>` ; chaque skill chargée par un agent ou une skill de rôle s'écrit `rb-compound:<skill>` ; le script de `bulker` commité est identique à une reconstruction depuis `bulker/`.
- AC-ROLEPLAN-5 : Given `<claude-config>` au commit d'où part la story, When on compare `agents/`, `skills/` hors `skills/humanize/`, `templates/` et `code/bulker/` à cet état, Then rien n'a changé, et storyman de `<claude-config>` charge toujours humanize.
- AC-ROLEPLAN-6 : Given une machine avec Node 20.11 ou plus, When `rb-compound:bulkman` lance un gather ou un resolve, Then il lance le `bulker` du plugin, jamais celui du PATH, sans `npm install` ; sans Node ou avec un Node plus ancien, il s'arrête avant `bulker`, nomme la version trouvée et 20.11, et n'écrit rien.
- AC-ROLEPLAN-7 : Given les cas limites métier, When on les rejoue, Then sur une machine qui a aussi les copies de `<claude-config>`, un agent du plugin charge les skills `rb-compound:`, jamais celles de `<claude-config>` ; `rb-compound:storyman update <epic>` lancé en sous-agent rend une ligne `rb-compound:storyman update <story> — integration only` par story candidate, et lancé par `claude --agent rb-compound:storyman` il lance `rb-compound:storyman` pour chacune ; `rb-compound:storyman <story>` tapé dans la session principale lance l'agent, pas `storyman-method` appliquée en ligne ; `rb-compound:storyman submit` avant role-skills-wrap s'arrête à l'étape 1, nomme `rb-compound:docman` absent, et la story et le design gardent leur statut ; `rb-compound:epicman done <epic>` sur une story ACTIVE et une SUBMITTED n'examine que la SUBMITTED et laisse l'ACTIVE intacte ; la SUBMITTED ne passe à DONE que si sa Definition of Done, lue dans `storyman-method`, peut être vérifiée, sinon elle reste SUBMITTED et la réponse nomme l'étape.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code, Nicolas's machines
            │ CLI
            ↓
  app `rb-compound` [modified]
            │ CLI, agent bulkman only
            ↓
  module `bulker` in `rb-compound` [new]
```

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de Nicolas, session principale et sous-agents ; macOS dans le run, Windows et Linux à la main.

- Agents : `rb-compound:epicman`, `rb-compound:storyman`, `rb-compound:bsman`, `rb-compound:bulkman`, verbes et sorties de leur version `<claude-config>`. storyman appelle `rb-compound:docman`, `archiman`, `epicman`, `doneman` et `storyman`.
- Skills : `rb-compound:epicman-method`, `storyman-method`, `bsman-method`, `bulkman-method`, chacune chargée par son agent avec l'outil Skill ; `rb-compound:brainstorm`, interactive, lancée par Nicolas. Les skills partagées de plugin-skeleton, inchangées, chargées par leur nom complet.
- Gabarits : `skills/epicman-method/assets/epic.template.md`, `skills/storyman-method/assets/story.template.md`, lus par leur seule skill.

### CLI API of module `bulker` in `rb-compound` — new

Client code : la skill de rôle de bulkman.

- Invocation inchangée : `bulker <target> [--json] [--dry-run]`, `bulker resolve <target> [--json] [--dry-run]`, codes de sortie 0 à 4 et rapport JSON de `bulker` 0.6.0.
- Construit dans `skills/bulkman-method/scripts/` : `bulker.mjs`, et `@masala/parser` dans son propre fichier non minifié à côté, avec son `LICENSE` copié tel quel (Gap-ROLEPLAN-7). Sources et tests dans `bulker/` à la racine du dépôt, lien de build seulement.
- Lancé par `node` depuis sa place dans la skill de bulkman, jamais depuis le PATH, sans rien à installer ; Node 20.11 ou plus.

## Décisions

- 2026-11-17 — La skill de rôle s'appelle `<agent>-method`, dans `skills/<agent>-method/`, pour les treize agents (OQ-ROLEPLAN-3, D114). Pourquoi : un nom homonyme ferait appliquer la méthode en ligne au lieu de lancer l'agent.
- 2026-11-17 — `brainstorm` entre comme skill à part, `rb-compound:brainstorm` (Gap-ROLEPLAN-1, D115). Pourquoi : bsman ne la charge pas, Nicolas la lance lui-même.
- 2026-11-17 — `bulker` entre construit sous `scripts/` de `bulkman-method`, lancé par `node`, sources et tests dans `bulker/` (Gap-ROLEPLAN-2, D116). Pourquoi : le plugin ne lit rien hors de sa racine.
- 2026-11-17 — Agents et skills de rôle nomment toute skill `rb-compound:<skill>` ; les skills partagées gardent entre elles leur nom court (Gap-ROLEPLAN-6, D135). Pourquoi : un nom court atteint la copie de `<claude-config>` tant que les deux existent.
- 2026-11-17 — `@masala/parser` reste dans son propre fichier non minifié, son `LICENSE` à côté (Gap-ROLEPLAN-7, D136). Pourquoi : règle de l'epic sur le code tiers.
- 2026-11-17 — Les lignes `Design:` de `bulker` restent, sauf celle qui nomme Rooftop (OQ-ROLEPLAN-8). Pourquoi : trace des requirements sans équivalent dans `rb-compound`.
- 2026-11-18 — Chaque agent mince liste `Skill` et charge sa skill de rôle avec l'outil Skill (D143). Pourquoi : sous `claude -p --agent`, `skills:` ne précharge pas la skill.
- 2026-11-18 — epicman du plugin gagne `Edit` (D144). Pourquoi : sonnet s'en sert, et sans lui l'epic restait inchangé.
- 2026-11-18 — Un sous-agent tient l'outil Agent (Claude Code 2.1.322) : `storyman update <epic>` en sous-agent passe sur les lignes d'intégration ou sur un lancement par story (D146). Pourquoi : observé dans les runs.
- 2026-11-18 — `epicman done` passe quand seules les SUBMITTED sont examinées ; une SUBMITTED dont la Definition of Done ne peut pas tourner reste SUBMITTED et la réponse nomme l'étape (Gap-ROLEPLAN-1 du design, D148). Pourquoi : la Definition of Done exige le merge sur la branche d'intégration.

## Documentation updates

- changed `README.md` of `rb-compound`: the four agents (launch, model, effort), the role skills and `brainstorm`, `bulker` and its Node prerequisite, `@masala/parser` and its license
- changed the `description` in `.claude-plugin/plugin.json` and in the `rb-compound` entry of `.claude-plugin/marketplace.json`
- changed `rb-compound` in `<claude-config>/ubiquitous-language.md`, created `role skill`
- created `rb-compound.archi.md` of `rb-compound` (archiman)

## Dependencies

- plugin-skeleton (B3), SUBMITTED au commit `a38d7e4` de rb-compound : levée.
- Fixe les conventions de role-skills-build et role-skills-wrap (R-ROLEPLAN-01 à 07).
- `rb-compound:storyman submit` et `done` attendent docman, archiman et doneman de role-skills-wrap.
