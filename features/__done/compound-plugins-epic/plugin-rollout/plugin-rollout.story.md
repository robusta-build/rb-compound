---
lastUpdate: '2026-11-18'
feature: plugin-rollout
infix: PLUGINROLLOUT
status: SUBMITTED
statusDate: '2026-11-18'
commit: '4ba3c6a'
---
# Story : Compound passe par le plugin, `<claude-config>` perd ses copies

Status note: in rb-compound, commit d3c35da in <claude-config>

## Story

En tant que Nicolas, je veux que Compound ne vive plus que dans `rb-compound` et `rb-business-rules`, et que `<claude-config>` ne garde que ma configuration personnelle, afin qu'aucun agent n'existe en deux copies qui divergent et que mon `CLAUDE.md` ne contredise plus les agents.

## Contexte & objectif

Batch B6 de compound-plugins-epic. Le plugin finit ses restes (`/rb-compound:start`, README, glossaire), le journal action-audit lit les noms du plugin et les sweeps de B1 à B5 passent en SKIP sur une copie retirée de `<claude-config>`. Le retrait des copies et l'allègement de `CLAUDE.md` forment un seul commit révertable, posé par boss juste après le commit de clôture de ce submit : la story passe SUBMITTED un commit avant d'être entière.

## Hand-offs de Nicolas

Jamais faits par un agent, et aucun AC ne les exige :

- Après le commit de retrait et avant d'ouvrir une nouvelle session, installer les deux plugins depuis les checkouts locaux : `claude plugin marketplace add ~/code/robusta/rb-compound`, `claude plugin install rb-compound@robusta-build`, `claude plugin marketplace add ~/code/robusta/rb-business-rules`, `claude plugin install rb-business-rules@rb-business-rules`.
- `npm uninstall -g @robusta/bulker` : le `bulker` global est un lien npm vers `<claude-config>/code/bulker`, qui pend après le retrait.
- Supprimer `<claude-config>/RTK.md` (non suivi) et le binaire `rtk`, si Nicolas le veut.
- Créer `robusta-build/rb-business-rules`, pousser les deux dépôts, régler leur visibilité (Gap-SKELETON-8, OQ-COMPOUNDPLUGIN-18 sans Resolution).
- Installer les deux plugins sous Windows et Linux, puis rejouer un batch sur chaque machine par `claude --agent rb-compound:boss "boss atw <epic> batch <Bn>"`.
- Les runs de boss sous Windows et Linux (R-BOSSAGENT-85) et les vérifications Windows et Linux restées ouvertes en B3 à B5, dont `wk` tapé en session, la branche PowerShell et herdr de wkman (R-ROLEWRAP-44).
- La première mesure du modèle et de l'effort par agent dans le journal action-audit, plugin installé. Le journal ne porte ni modèle ni effort : le nom `rb-compound:<agent>` les donne par le frontmatter de l'agent.

Risque : fusionner cette branche de `<claude-config>` sur une machine avant d'y installer les plugins retire Compound de cette machine.

## Livré

### Requirements

- R-PLUGINROLLOUT-01: `commands/start.md` step 2 loads `rb-compound:compound-routine` with the Skill tool only when the context does not hold the line `rb-compound:compound-routine is loaded below`; steps 1 and 3 and the printed output are unchanged; its header comment adds `Design: plugin-rollout` and `Requirements: R-PLUGINROLLOUT-01` (D162 form).
- R-PLUGINROLLOUT-02: the `rb-compound` README's `compound-routine` bullet says the hook injects the skill into every main session, `claude --agent` included, and that a subagent does not receive it; its `/rb-compound:start` paragraph says the command loads the skill only when the hook did not inject it.
- R-PLUGINROLLOUT-03: the plugin glossary's `submit` entry says push and merge request stay human except in pmf, where boss pushes the current branch (D190); the line « four agent definitions are French » names what is French in place (the role skills of epicman, storyman and designman, the story template). Both lines equal R-PLUGINROLLOUT-41's.
- R-PLUGINROLLOUT-04: the story changes no other plugin file than those of the app block; it adds no `permissionMode`, no `rtk`, no mention of Rooftop, no `Route` value, no `registrar`; it renames, adds and removes no agent and leaves every agent front matter as is.
- R-PLUGINROLLOUT-21: package `hook` maps an agent type to a workflow agent in one place: `<agent>` or `rb-compound:<agent>`, `<agent>` one of the thirteen, gives `<agent>`; any other value gives none. The three readings use it: `subagent_type` of an Agent call, `agent_type` of the event, `agentType` of an agent's meta.
- R-PLUGINROLLOUT-22: journal lines keep bare names in `agent` and `launcher`; package `journal`, `WORKFLOW_AGENTS`, `v: 2` and `summary` are unchanged.
- R-PLUGINROLLOUT-23: a call prompt opening with `rb-compound:<agent>` reads the same verb and target as one opening with `<agent>`.
- R-PLUGINROLLOUT-24: a Bash command whose command word is `node` and whose first non-option argument has the basename `bulker.mjs`, `/` or `\` separated, reads as `bulker` with the arguments that follow: same mode, target, feature, launcher and no-run exclusions. Another `node` script gives no line.
- R-PLUGINROLLOUT-25: `src/hook/hook.spec.ts` covers R-PLUGINROLLOUT-21 to 24, red before the code; the package header of `src/hook/index.ts` adds this design and R-PLUGINROLLOUT-21 to 24; typecheck and tests green, then `npm run build`.
- R-PLUGINROLLOUT-41: `<claude-config>/ubiquitous-language.md`: the `submit` entry and the French line take the text of R-PLUGINROLLOUT-03, written there first; the `rb-compound` entry takes the plugin's entry verbatim.
- R-PLUGINROLLOUT-42: from the story base to the removal's parent, no commit touches the paths removed by the removal commit, nor `CLAUDE.md`; nothing is ported back into the `<claude-config>` agents.
- R-PLUGINROLLOUT-61: each pass listed in §Boundaries prints `SKIP pass <n>: <path> absent from <claude-config>` and counts no failure when the `<claude-config>` copy it reads is absent from the working tree, and runs unchanged when present.
- R-PLUGINROLLOUT-62: `bootstrap-sweep` pass 7 prints SKIP when `<claude-config>/ubiquitous-language.md` holds no `- submit — ` entry.
- R-PLUGINROLLOUT-63: no other change to the B1–B5 sweeps; a pass the rehearsal finds red gets the same guard only if it reads an absent `<claude-config>` copy, otherwise the implementer stops and reports it. Each changed sweep's header adds this design and R-PLUGINROLLOUT-61 to 63.
- R-PLUGINROLLOUT-81: `features/compound-plugins-epic/plugin-rollout/tests/pluginrollout-sweep.test.sh` implements the CLI and the ten passes of §Boundaries; its header cites this design and R-PLUGINROLLOUT-81 to 83.
- R-PLUGINROLLOUT-82: before the removal commit exists, the removal checks print SKIP and the sweep exits 0 on a green tree; pass 3 reads `<claude-config>` at `HEAD`, then at the removal's parent.
- R-PLUGINROLLOUT-83: `--live` starts one `claude -p` process for pass 9 and the eight sessions of the run scripts for pass 10, none for pass 10 after the removal; no live run is required for the acceptance.
- R-PLUGINROLLOUT-101: rehearsal 1, after group 2 is committed and before submit: in a fresh clone, the removal of R-PLUGINROLLOUT-121 to 126 is applied and committed inside the clone, then every static sweep and the new one run there against the real checkouts and exit 0. A fix lands in a commit of group 2 before submit.
- R-PLUGINROLLOUT-102: rehearsal 2, after the closing commit: same steps on a fresh clone of `HEAD`. Green, the real removal commit is made in `<claude-config>` and its tree equals the rehearsed one (`git diff --quiet <rehearsal> HEAD` after a fetch from the clone); the sweeps then run again on the real `HEAD`. A sweep fix found here lands in its own commit before the removal, never after.
- R-PLUGINROLLOUT-103: the rehearsal writes nothing in `<claude-config>` but the fetched objects; its clone is deleted afterwards.
- R-PLUGINROLLOUT-111: `storyman submit plugin-rollout` runs after groups 1 and 2, on the `<claude-config>` agents. docman finds R-PLUGINROLLOUT-02, 03 and 41 already done and writes the `<claude-config>` README, the action-audit README `call` and `bulker` entries, `business-rules.md` line 5 and the rooftop-parser « Used by » line as the state after the removal; its closing commit precedes the removal commit.
- R-PLUGINROLLOUT-121: one commit of `<claude-config>` deletes, with `git rm -r`, exactly the paths of the Compound agents block, and drops `!templates/` from `.gitignore`.
- R-PLUGINROLLOUT-122: `CLAUDE.md` loses the `RB Compound` comment and section, the Terms entries `lgtm`, `nxt`, `oq`, `rloq`, `atw`, `wk`, `pmf`, the Glossary lines OQ, BS, INFIX, AC, `R-<INFIX>-n`, `B-<INFIX>-n`, the body of §nxt behavior, §Epic Routine, §Story Routine, §PMF with its two comments, the boss exception and every mention of boss in §Git Commits. It keeps everything else; `sht behaviour` and `psh behavior` move under §Slang Reference, `French adaptation` and `AI Slop` under §Redaction style, text unchanged. `@RTK.md` is already absent (6f67cc9) and stays so.
- R-PLUGINROLLOUT-123: `ubiquitous-language.md` keeps a header naming the `<claude-config>` apps, one line pointing to the glossary of `rb-compound:compound-routine` (`references/ubiquitous-language.md`), and only the ten entries the plugin's copy cut, under their sections, text unchanged: `action`, `interruption` (Acting on files and code), `registry`, `roadmap` (Documents), `BR-<INFIX>-n` (Identifiers), `blueprint`, `epic state`, `neutral module` (States and locations), `launcher` (Actors), `lanceur` (Writing in French). Every other entry leaves, `roadmap.yaml`, `done is a location`, `plugin` and `rb-compound` included: the shared terms live in `compound-routine` alone (D164). `/record-rule` in the kept entries becomes `/rb-business-rules:record-rule`.
- R-PLUGINROLLOUT-124: `commands/docs.md` follows the `/docs` block; `business-rules.md` points to `rb-business-rules:business-rule` and `/rb-business-rules:record-rule`; the rooftop-parser « Used by » line drops the removed agents, skill and templates, when submit left them.
- R-PLUGINROLLOUT-125: after the commit, no kept file outside `features/` and the test data of pass 4 names a removed path, launches a removed agent by its bare name, or names `/start` or `/record-rule` bare.
- R-PLUGINROLLOUT-126: no commit of the story stages `skills/humanize/SKILL.md`; its uncommitted change is still there after the removal.
- R-PLUGINROLLOUT-127: `git revert` of the removal commit restores its paths and `CLAUDE.md` byte for byte as at its parent.
- R-PLUGINROLLOUT-141: no agent installs a plugin into a real config, pushes, creates a GitHub repository, changes a visibility, runs `npm uninstall -g`, deletes `RTK.md` or the `rtk` binary, merges, or proposes or runs `storyman done` or `epicman done` before the merge. The last report lists the story's hand-offs, the install of both plugins first.

### Acceptance Criteria

- AC-PLUGINROLLOUT-1 : Given les gabarits, la grammaire des entrées Open Questions et les skills de méthode du plugin à son dernier commit de la story, et les copies de `<claude-config>` au commit d'avant le retrait, When on compare leurs lignes d'en-tête, leurs valeurs de statut et leurs champs d'entrée, Then ils concordent ; les runs côte à côte de B4 (epic, story, brainstorm, design) se rejouent à la demande, avant le retrait seulement.
- AC-PLUGINROLLOUT-2 : Given le commit de retrait, When on liste `agents/`, `skills/`, `templates/`, `commands/` et `code/` de `<claude-config>`, Then il ne reste ni les treize agents Compound, ni les sept skills partagées, ni `brainstorm`, `bulk`, `commit`, ni les trois gabarits, ni `commands/start.md`, ni `business-rule` et `commands/record-rule.md`, ni `code/bulker`, et chacun a son équivalent dans `rb-compound` ou `rb-business-rules` (pour `bulk` : `designman-method/references/bulk.md`) ; hors `features/`, aucun fichier gardé ne nomme un chemin retiré ni ne lance un agent retiré par son nom nu : `/docs` lance `rb-compound:docman`, `business-rules.md` renvoie à `rb-business-rules:business-rule`.
- AC-PLUGINROLLOUT-3 : Given `<claude-config>/CLAUDE.md` au commit de retrait, When on le lit à côté de `compound-routine`, Then il a perdu ce que la skill porte (l'intro RB Compound, les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`, §nxt behavior, §Epic Routine, §Story Routine, §PMF, l'exception boss des commits, les sigles OQ, BS, INFIX, AC, `R-`, `B-`) et l'import `@RTK.md`, et il garde le reste : `wdyt`, `lfg`, `sht`, `tldr`, `bg`, toute la section `psh`, Vocabulary, UT, IT, PM, BR, UL, le style, l'environnement, la mémoire, Long Task Summary, French adaptation, AI Slop et la règle générale des commits ; aucune ligne restante ne fait écrire IMPLEMENTED ailleurs qu'au `storyman submit`, ne suit `bulkman resolve` d'autre chose que `storyman update <epic> [Bn]`, ni ne fait fusionner ou changer de branche pmf (D190) ; `CLAUDE.md` ne change pas avant ce commit.
- AC-PLUGINROLLOUT-4 : Given une session où le hook a injecté `compound-routine`, When Nicolas tape `/rb-compound:start`, Then la commande lit le README, le glossaire et `root.archi.md` du projet puis lance `nxt` sans charger la skill une seconde fois ; sans injection (pas de Node, hooks coupés), elle la charge une fois par l'outil Skill.
- AC-PLUGINROLLOUT-5 : Given la story livrée, When on relit l'historique des deux dépôts, Then le retrait est un seul commit, le dernier de `<claude-config>`, posé après les commits du plugin et le commit de clôture du submit ; son `git revert` rend agents, skills, gabarits, `/start`, `/record-rule` et la routine de `CLAUDE.md` tels qu'avant la story ; aucun agent de `<claude-config>` n'a été modifié avant ; à ce commit, les sweeps de B1 à B5 restent verts, chaque passe qui lit une copie retirée de `<claude-config>`, ou son glossaire réduit, affichant SKIP.
- AC-PLUGINROLLOUT-6 : Given les cas limites, When on les rejoue, Then ce qui est hors Compound reste dans `<claude-config>` (naming, explore, toolman, scriptman, rovo-skill, weekly-report, action-audit et ses hooks, `statusline.sh`, `settings.json`, `business-rules.md`, `features/`) ; `skills/humanize` reste et sa modification non commitée n'est jamais indexée ; le glossaire de `<claude-config>` garde les termes de ses apps, dont `action`, `interruption` et `launcher`, et renvoie au glossaire de `compound-routine` ; le plugin ne gagne ni `permissionMode`, ni `rtk`, ni mention de Rooftop, ni valeur de `Route`, aucun agent n'est renommé et rien n'est reporté dans les agents de `<claude-config>` ; aucune sortie ne propose `storyman done` avant le merge.
- AC-PLUGINROLLOUT-7 : Given le plugin installé, When `rb-compound:storyman` est lancé ou que bulkman exécute le `bulker.mjs` du plugin, Then le journal action-audit écrit la même ligne que pour le `storyman` et le `bulker` de `<claude-config>`, au format `v: 2`.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

          Claude Code: Nicolas                 Claude Code hook events
         │ CLI                │ CLI                     │ CLI
         ↓                    ↓                         ↓
  Compound agents of   app `rb-compound`         app `action-audit`
  `<claude-config>`          [modified]                [modified]
  [modified: removed]         ↑
                              │ CLI
                     command `/docs` of `<claude-config>`
                     [modified]
```

### CLI API of the Compound agents of `<claude-config>` — modified

Client code : le Claude Code de Nicolas.

- Retirés au commit de retrait : `agents/` des treize agents (`boss.md` compris), `skills/` boundaries, checker, code-comments, deslop, open-question, relevant-oq, schematic, brainstorm, bulk, commit et business-rule, `templates/` epic, story et design, `commands/start.md`, `commands/record-rule.md`, `code/bulker`, la ligne `!templates/` de `.gitignore`.
- Remplacés par : `rb-compound:<agent>`, `rb-compound:<skill>`, `/rb-compound:start`, `rb-business-rules:business-rule`, `/rb-business-rules:record-rule`.
- `CLAUDE.md` : plus de routine ni de mot Compound, au même commit.
- `ubiquitous-language.md` : réduit aux termes des apps de `<claude-config>`, avec un renvoi au glossaire de `compound-routine`.

### CLI API of app `rb-compound` — modified

- `/rb-compound:start` : charge `compound-routine` seulement quand la ligne du hook manque au contexte. Sortie inchangée.

### CLI API of command `/docs` of `<claude-config>` — modified

- `/docs [<feature>]` : lance `rb-compound:docman` au lieu de `docman` ; sans le plugin, l'agent manque.

### CLI API of app `action-audit` — modified

Client code : les hooks de Claude Code, déclarés dans `settings.json` (inchangé).

- `action-audit hook` : un `subagent_type` `rb-compound:<agent>` d'un agent de workflow donne la même ligne `call` que `<agent>` ; une ligne Bash `node <chemin>/bulker.mjs [resolve] <cible>` donne une ligne `bulker`. Journal `v: 2` et `summary` inchangés.

## Décisions

- 2026-11-18 — Le retrait est un seul commit, le dernier de `<claude-config>`, après le commit de clôture du submit ; le submit tourne sur les agents de `<claude-config>` et docman décrit l'état d'après le retrait (Gap-PLUGINROLLOUT-1, D195).
- 2026-11-18 — `CLAUDE.md` est allégé dans ce même commit et ne perd que ce que porte `compound-routine`, `@RTK.md` déjà absent : un `git revert` rend agents et routine ensemble (OQ-PLUGINROLLOUT-6 et 7, D201, D202).
- 2026-11-18 — `<claude-config>/ubiquitous-language.md` garde les dix termes de ses apps que la copie du plugin a coupés, avec un renvoi au glossaire de `compound-routine` (Gap-PLUGINROLLOUT-2, OQ-PLUGINROLLOUT-10, D196).
- 2026-11-18 — Une passe de sweep qui lit une copie retirée de `<claude-config>` affiche SKIP ; la passe glossaire de bootstrap-sweep aussi, une fois le glossaire réduit (Gap-PLUGINROLLOUT-3, D197, D199).
- 2026-11-18 — `code/bulker` part au retrait ; le `bulker` global, lien npm vers ce dossier, se désinstalle à la main (D198).
- 2026-11-18 — Le hook action-audit lit `rb-compound:<agent>` comme l'agent nu et un `node …/bulker.mjs` comme un `bulker`, avant le retrait ; journal `v: 2` inchangé (Gap-PLUGINROLLOUT-5, D200). Préfixe exactement `rb-compound:` (D204).
- 2026-11-18 — `/docs` lance `rb-compound:docman` (OQ-PLUGINROLLOUT-8).
- 2026-11-18 — br-sweep passe 3 exclut aussi rules-plugin-publish et plugin-rollout, documents qui ne nomment le mot que pour l'interdire (D205).
- 2026-11-18 — Répétition 1 du retrait verte sur un clone jetable (97 fichiers, toutes les passes statiques) ; la répétition 2 se refait sur l'arbre d'après le commit de clôture, avant le vrai commit (D206).

## Documentation updates

- changed `README.md` of `<claude-config>` : Compound passe par `rb-compound` et `rb-business-rules`, noms préfixés par le plugin ; les sections des agents et skills qui partent sont retirées.
- changed the `submit` entry and the French line in `<claude-config>/ubiquitous-language.md` and in `skills/compound-routine/references/ubiquitous-language.md` of `rb-compound` (589714b, 4ba3c6a).
- changed the `rb-compound` entry of `<claude-config>/ubiquitous-language.md`, égale à celle du plugin (589714b).
- changed the `compound-routine` bullet and the `/rb-compound:start` paragraph of `README.md` of `rb-compound` (4ba3c6a).
- changed `<claude-config>/business-rules.md` : renvoie à `rb-business-rules:business-rule` et `/rb-business-rules:record-rule`.
- changed `code/rooftop/rooftop-parser/rooftop-parser.archi.md` : « Used by » et Boundaries sans les agents, la skill et les gabarits qui partent.
- changed the `call` and `bulker` entries of `code/action-audit/README.md` : le journal lit `rb-compound:<agent>` et le `bulker.mjs` du plugin.
- changed `code/action-audit/action-audit.archi.md` and `rb-compound.archi.md` (archiman).

## Dependencies

- B5 fait : rules-plugin-publish, session-hook et boss-agent SUBMITTED le 2026-11-18 (levée).
