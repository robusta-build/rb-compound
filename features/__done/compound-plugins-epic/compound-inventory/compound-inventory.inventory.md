# Inventaire de `<claude-config>` avant le plugin

**Date :** 2026-11-17
**Commit :** 27ebff6
**Story :** [compound-inventory](compound-inventory.story.md)

## Compound — partagé

### `skills/boundaries`

- Raison : notation des Boundaries, chargée par epicman, storyman, bsman, designman, tddman, codeman et archiman, et par la skill brainstorm.
- Appelle : aucun
- Charge : `skills/schematic`
- Nomme : `epicman`, `storyman`, `designman`, `tddman`, `codeman`, `archiman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

### `skills/checker`

- Raison : contrôle build, lint et tests, chargé par storyman (`done`), tddman, codeman et doneman.
- Appelle : aucun
- Charge : aucun
- Nomme : aucun
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

### `skills/code-comments`

- Raison : règles des commentaires de code et en-têtes de package, chargée par tddman, codeman et archiman.
- Appelle : aucun
- Charge : aucun
- Nomme : `tddman`, `codeman`, `archiman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

### `skills/deslop`

- Raison : règles anti-slop de la documentation, chargée par docman et archiman.
- Appelle : aucun
- Charge : aucun
- Nomme : `docman`, `archiman`
- Hors racine : `<claude-config>/CLAUDE.md`, `CLAUDE.md §AI Slop` (à couper)
- Rooftop : aucun
- CLI : aucun

### `skills/open-question`

- Raison : format des Open Questions & Gaps, chargé par epicman, storyman, bsman, designman, tddman et codeman, et par la skill brainstorm.
- Appelle : aucun
- Charge : `skills/relevant-oq`
- Nomme : `epicman`, `storyman`, `bsman`, `designman`, `boss`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/README.md` (à couper)
- Rooftop : `skills/open-question/SKILL.md:48`, `skills/open-question/SKILL.md:54`, `skills/open-question/SKILL.md:65`
- CLI : aucun

### `skills/relevant-oq`

- Raison : tri d'un doute en `ask`, `decide` ou `nothing`, chargé par epicman, storyman, bsman, designman et boss, et par la skill open-question.
- Appelle : aucun
- Charge : aucun
- Nomme : `epicman`, `storyman`, `bsman`, `designman`, `boss`
- Hors racine : `<claude-config>/CLAUDE.md`
- Rooftop : aucun
- CLI : aucun

### `skills/schematic`

- Raison : figures ASCII, chargée par archiman, bsman et fixman, et par la skill boundaries.
- Appelle : aucun
- Charge : aucun
- Nomme : aucun
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

## Compound — epicman

### `agents/epicman.md`

- Raison : agent de workflow, écrit et tient `<epic>.epic.md`.
- Appelle : aucun
- Charge : `skills/open-question`, `skills/relevant-oq`, `skills/boundaries`, `skills/schematic`, `templates/epic.template.md`, `agents/storyman.md`
- Nomme : `storyman`, `designman`, `doneman`
- Hors racine : `<claude-config>/skills/open-question/SKILL.md`, `<claude-config>/skills/relevant-oq/SKILL.md`, `<claude-config>/templates/epic.template.md`, `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/rooftop-parser/contract/fixtures/valid/` (à couper)
- Rooftop : `agents/epicman.md:75`
- CLI : aucun

### `templates/epic.template.md`

- Raison : gabarit de l'epic, lu par epicman seul.
- Appelle : aucun
- Charge : `skills/boundaries`, `skills/schematic`
- Nomme : `epicman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/rooftop-parser/contract/fixtures/valid/` (à couper)
- Rooftop : `templates/epic.template.md:9`
- CLI : aucun

## Compound — storyman

### `agents/storyman.md`

- Raison : agent de workflow, écrit la story et clôt la feature (`submit`, `done`).
- Appelle : `docman`, `archiman`, `epicman`, `doneman`, `storyman`
- Charge : `skills/open-question`, `skills/relevant-oq`, `skills/boundaries`, `skills/schematic`, `skills/checker`, `skills/humanize` (à couper), `templates/story.template.md`
- Nomme : `bsman`, `designman`, `bulkman`
- Hors racine : `<claude-config>/templates/story.template.md`, `<claude-config>/skills/checker/SKILL.md`, `<claude-config>/skills/open-question/SKILL.md`, `<claude-config>/skills/relevant-oq/SKILL.md`, `CLAUDE.md §sht behaviour`
- Rooftop : aucun
- CLI : aucun

### `templates/story.template.md`

- Raison : gabarit de la story, lu par storyman seul.
- Appelle : aucun
- Charge : aucun
- Nomme : `storyman`, `docman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/rooftop-parser/contract/fixtures/valid/` (à couper)
- Rooftop : `templates/story.template.md:9`
- CLI : aucun

## Compound — bsman

### `agents/bsman.md`

- Raison : agent de workflow, brainstorm autonome en onze axes.
- Appelle : aucun
- Charge : `skills/open-question`, `skills/relevant-oq`, `skills/boundaries`, `skills/schematic`
- Nomme : `storyman`, `designman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

### `skills/brainstorm`

- Raison : brainstorm interactif que la routine confie à Nicolas ; bsman et storyman ne font que la nommer, rattachée à la skill de rôle de bsman par la story.
- Appelle : aucun
- Charge : `skills/boundaries`, `skills/schematic`, `skills/open-question`, `skills/relevant-oq`
- Nomme : `storyman`, `bsman`, `designman`
- Hors racine : aucun
- Rooftop : `skills/brainstorm/SKILL.md:11`
- CLI : aucun

## Compound — designman

### `agents/designman.md`

- Raison : agent de workflow, écrit le design doc en DRAFT.
- Appelle : aucun
- Charge : `skills/open-question`, `skills/relevant-oq`, `skills/boundaries`, `skills/schematic`, `skills/bulk`, `templates/design.template.md`
- Nomme : `epicman`, `storyman`, `tddman`, `codeman`, `docman`, `boss`, `bulkman`
- Hors racine : `<claude-config>/skills/`, `<claude-config>/templates/design.template.md`
- Rooftop : `agents/designman.md:92`
- CLI : aucun

### `skills/bulk`

- Raison : contrat du bulk d'epic, chargé par designman seul (quand un bulk existe) ; sa description le dit chargé par storyman et epicman, que leurs fichiers ne chargent pas.
- Appelle : aucun
- Charge : aucun
- Nomme : `epicman`, `storyman`, `designman`, `bulkman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

### `templates/design.template.md`

- Raison : gabarit du design doc, lu par designman seul.
- Appelle : aucun
- Charge : aucun
- Nomme : `designman`, `tddman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/rooftop-parser/contract/fixtures/valid/` (à couper)
- Rooftop : `templates/design.template.md:8`, `templates/design.template.md:19`
- CLI : aucun

## Compound — tddman

### `agents/tddman.md`

- Raison : agent de workflow, implémente test d'abord depuis le design doc.
- Appelle : aucun
- Charge : `skills/checker`, `skills/code-comments`, `skills/boundaries`, `skills/schematic`, `skills/open-question`, `skills/relevant-oq`
- Nomme : `epicman`, `storyman`, `designman`, `docman`, `archiman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser` (à couper)
- Rooftop : `agents/tddman.md:136`, `agents/tddman.md:149`, `agents/tddman.md:150`, `agents/tddman.md:151`
- CLI : `rooftop-roadmap` (`cargo install --path <claude-config>/code/rooftop/rooftop-parser`) (à couper)

## Compound — codeman

### `agents/codeman.md`

- Raison : agent de workflow, implémente le code d'abord, tests là où ils paient.
- Appelle : aucun
- Charge : `skills/checker`, `skills/code-comments`, `skills/boundaries`, `skills/schematic`, `skills/open-question`, `skills/relevant-oq`
- Nomme : `epicman`, `storyman`, `designman`, `docman`, `archiman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser` (à couper)
- Rooftop : `agents/codeman.md:105`, `agents/codeman.md:118`, `agents/codeman.md:119`, `agents/codeman.md:120`
- CLI : `rooftop-roadmap` (`cargo install --path <claude-config>/code/rooftop/rooftop-parser`) (à couper)

## Compound — docman

### `agents/docman.md`

- Raison : agent de workflow, écrit la documentation après livraison.
- Appelle : aucun
- Charge : `skills/deslop`
- Nomme : `epicman`, `storyman`, `designman`, `archiman`, `bulkman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

## Compound — archiman

### `agents/archiman.md`

- Raison : agent de workflow, écrit les `*.archi.md` et les en-têtes de package.
- Appelle : aucun
- Charge : `skills/boundaries`, `skills/schematic`, `skills/deslop`, `skills/code-comments`
- Nomme : `storyman`, `tddman`, `codeman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

## Compound — doneman

### `agents/doneman.md`

- Raison : agent de workflow, archive une feature finie dans `__done/`.
- Appelle : aucun
- Charge : `skills/checker`, `agents/storyman.md`
- Nomme : `storyman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : aucun

## Compound — boss

### `agents/boss.md`

- Raison : agent de workflow, déroule la routine sans validation humaine et commite.
- Appelle : `storyman`, `bsman`, `designman`, `tddman`, `codeman`, `epicman`, `docman`, `archiman`
- Charge : `skills/relevant-oq`, `skills/commit`, `agents/fixman.md`, `agents/designman.md`
- Nomme : `doneman`, `bulkman`, `fixman`, `wkman`
- Hors racine : `<claude-config>/code/rooftop/rooftop-parser/README.md` (à couper), `<claude-config>/code/rooftop/rooftop-parser` (à couper)
- Rooftop : `agents/boss.md:205`, `agents/boss.md:475`, `agents/boss.md:505`, `agents/boss.md:506`, `agents/boss.md:507`
- CLI : `rooftop-roadmap` (`cargo install --path <claude-config>/code/rooftop/rooftop-parser`) (à couper)

### `skills/commit`

- Raison : convention de commit, chargée par boss seul ; les autres agents la nomment pour l'humain (`/commit`).
- Appelle : aucun
- Charge : aucun
- Nomme : `storyman`, `doneman`, `boss`
- Hors racine : `<claude-config>/CLAUDE.md`, `CLAUDE.md §Git Commits`
- Rooftop : aucun
- CLI : aucun

## Compound — bulkman

### `agents/bulkman.md`

- Raison : agent de workflow, enveloppe du CLI `bulker`.
- Appelle : aucun
- Charge : aucun
- Nomme : `storyman`, `designman`
- Hors racine : aucun
- Rooftop : aucun
- CLI : `bulker` (`npm install && npm run build && npm install -g .` depuis `code/bulker`)

### `code/bulker`

- Raison : CLI du bulk, lancé par bulkman seul ; porté dans le plugin par role-skills-plan avec bulkman.
- Appelle : aucun
- Charge : aucun
- Hors racine : `<claude-config>/code/bulker`
- Rooftop : `code/bulker/src/index.ts:12`
- CLI : aucun
- Origine : Robusta, ce dépôt
- Licence : MIT (package.json)
- Runtime : Node >= 20.11, dépendance `@masala/parser` 2.0.0, `dist/cli.js` construit par `npm run build` (vite et tsc), mis sur le PATH par `npm install -g .`

## Compound — fixman

### `agents/fixman.md`

- Raison : agent de workflow, capture un bug dans `<owner>.fix.md`.
- Appelle : aucun
- Charge : `skills/schematic`
- Nomme : `storyman`, `bsman`, `designman`, `tddman`, `codeman`, `docman`, `archiman`, `doneman`
- Hors racine : `<claude-config>/ubiquitous-language.md` (à couper)
- Rooftop : aucun
- CLI : aucun

## Compound — wkman

### `agents/wkman.md`

- Raison : agent de workflow, ouvre et ferme le worktree long d'une feature ou d'un epic.
- Appelle : aucun
- Charge : aucun
- Nomme : aucun
- Hors racine : `<claude-config>`, `CLAUDE.md §Environment` (à couper)
- Rooftop : aucun
- CLI : `herdr` (Homebrew ; optionnel, repli sur git)

## Compound — sans agent

### `commands/start.md`

- Raison : commande `/start`, racine Compound ; aucun agent ne la charge.
- Appelle : aucun
- Charge : aucun
- Nomme : aucun
- Hors racine : `<claude-config>/CLAUDE.md`, `CLAUDE.md §nxt behavior`
- Rooftop : aucun
- CLI : aucun

## BR

### `commands/record-rule.md`

- Raison : commande `/record-rule`, part BR de `rb-business-rules`.
- Appelle : aucun

### `skills/business-rule`

- Raison : skill des Business Rules, part BR de `rb-business-rules`.
- Appelle : aucun

## Hors Compound

### `agents/explore.md`

- Raison : agent utilitaire de recherche, hors de la fermeture Compound.
- Appelle : aucun

### `agents/jira-collector.md`

- Raison : collecteur Jira de weekly-report, personnel.
- Appelle : aucun

### `agents/jiraman.md`

- Raison : réécriture de tickets Jira, hors de la fermeture Compound.
- Appelle : aucun

### `agents/lovman.md`

- Raison : prompts Lovable, aucun appel trouvé depuis Compound.
- Appelle : aucun

### `agents/naming.md`

- Raison : agent de nommage, aucun appel trouvé depuis Compound.
- Appelle : aucun

### `agents/scriptman.md`

- Raison : personnel (Décision du 2026-10-31).
- Appelle : aucun

### `agents/solver.md`

- Raison : agent de propositions, hors de la fermeture Compound.
- Appelle : aucun

### `agents/toolman.md`

- Raison : personnel (Décision du 2026-10-31) ; boss cite `code/toolman/nfl` en exemple, sans le charger.
- Appelle : aucun

### `agents/viral.md`

- Raison : audit de croissance, hors de la fermeture Compound.
- Appelle : aucun

### `code/action-audit`

- Raison : journal d'audit des actions, qu'aucun agent n'appelle ; lancé par quatre hooks.
- Appelle : aucun
- Hook : UserPromptSubmit → `action-audit hook`
- Hook : PostToolUse `Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash` → `action-audit hook`
- Hook : Stop → `action-audit hook`
- Hook : Notification `permission_prompt` → `action-audit hook`

### `code/rooftop`

- Raison : app Rooftop et CLI `rooftop-roadmap`, hors Compound par la story malgré les appels de boss, tddman et codeman.
- Appelle : aucun

### `code/tempo`

- Raison : brouillon de feuille de temps de weekly-report, personnel.
- Appelle : aucun

### `code/toolman`

- Raison : scripts de corvée de toolman, personnel (Décision du 2026-10-31).
- Appelle : aucun

### `code/trwg`

- Raison : app personnelle de notes F1.
- Appelle : aucun

### `commands/christen.md`

- Raison : commande hors de la fermeture Compound.
- Appelle : aucun

### `commands/database.md`

- Raison : commande hors de la fermeture Compound.
- Appelle : aucun

### `commands/docs.md`

- Raison : `/docs`, remplacée par docman, qu'elle lance ; aucun agent Compound ne la charge.
- Appelle : `docman`

### `commands/scout.md`

- Raison : commande hors de la fermeture Compound.
- Appelle : aucun

### `hooks/README.md`

- Raison : documentation des hooks personnels de `settings.json`.
- Appelle : aucun

### `hooks/counter-dec.sh`

- Raison : hook de notification, personnel (Décision du 2026-10-31).
- Appelle : aucun
- Hook : SubagentStop → `bash <claude-config>/hooks/counter-dec.sh 2>/dev/null || true`

### `hooks/counter-inc.sh`

- Raison : hook de notification, personnel (Décision du 2026-10-31).
- Appelle : aucun
- Hook : PreToolUse `Agent|Task` → `bash <claude-config>/hooks/counter-inc.sh 2>/dev/null || true`

### `hooks/deny-read.sh`

- Raison : garde de lecture de la machine de Nicolas, hors de la fermeture Compound.
- Appelle : aucun
- Hook : PreToolUse `Bash|Read|Edit|Write|MultiEdit|NotebookEdit|Grep|SendUserFile` → `bash <claude-config>/hooks/deny-read.sh`

### `hooks/herdr-agent-state.sh`

- Raison : script installé et réécrit par herdr, hors de la fermeture Compound.
- Appelle : aucun
- Hook : SessionStart `^(startup|resume|clear|compact|fork)$` → `bash "<claude-config>/hooks/herdr-agent-state.sh" session`
- Origine : herdr, qui l'installe
- Licence : inconnue

### `hooks/hooks.archi.md`

- Raison : archi des hooks personnels.
- Appelle : aucun

### `hooks/notify-start.sh`

- Raison : hook de notification, personnel (Décision du 2026-10-31).
- Appelle : aucun
- Hook : UserPromptSubmit → `bash <claude-config>/hooks/notify-start.sh 2>/dev/null || true`

### `hooks/notify-stop.sh`

- Raison : hook de notification, personnel (Décision du 2026-10-31).
- Appelle : aucun
- Hook : Stop → `bash <claude-config>/hooks/notify-stop.sh 2>/dev/null || true`

### `hooks/notify-toast.ps1`

- Raison : hook de notification, personnel (Décision du 2026-10-31).
- Appelle : aucun

### `rtk`

- Raison : CLI RTK lancé par un hook, sans fichier dans le périmètre, personnel (Décision du 2026-10-31).
- Appelle : aucun
- Hook : PreToolUse `Bash` → `rtk hook claude`

### `skills/chatify`

- Raison : aller-retour avec un assistant sans dépôt, aucun chargement trouvé depuis Compound.
- Appelle : aucun

### `skills/context7-mcp`

- Raison : écrite hors Robusta, origine et licence non écrites dans `<claude-config>`.
- Appelle : aucun
- Origine : inconnue
- Licence : inconnue

### `skills/humanize`

- Raison : écrite hors Robusta (humanizer 2.1.1), sans fichier de licence ni dépôt d'origine ; storyman la charge, chargement à couper.
- Appelle : aucun
- Origine : inconnue
- Licence : inconnue

### `skills/planner`

- Raison : planification légère, hors de la fermeture Compound.
- Appelle : aucun

### `skills/reduction-ffmpeg`

- Raison : compression vidéo, personnelle.
- Appelle : aucun

### `skills/rovo-skill`

- Raison : API Jira et Confluence, personnelle (Décision du 2026-10-31).
- Appelle : aucun

### `skills/teachman`

- Raison : couche pédagogique, aucun chargement trouvé depuis Compound.
- Appelle : aucun

### `skills/weekly-report`

- Raison : feuille de temps hebdomadaire, personnelle (Décision du 2026-10-31).
- Appelle : `jira-collector`

### `statusline.sh`

- Raison : ligne d'état de la machine de Nicolas.
- Appelle : aucun

## Non suivi

- `skills/learner` : dossier vide, absent du commit.
- `skills/synced` : ignoré par `.gitignore`.
- `code/status-line` : dossier vide, absent du commit.
- `rules` : ignoré par `.gitignore` (`/*` sans `!rules/`).

## Champs ignorés par un agent de plugin

- Agents : aucun
- Skills `disable-model-invocation: true` : aucun

## Conflits avec l'epic

- boss-agent (B5) : « Les contrats livrés (boss-prepare, all-the-way, prepare-scope, `boss roadmap`) passent sans changement », alors que Rooftop et `rooftop-roadmap` restent hors Compound ; `agents/boss.md`, `agents/tddman.md` et `agents/codeman.md` lancent `rooftop-roadmap`.
- plugin-skeleton (B3) : cite humanize parmi les skills partagées à déplacer, alors qu'elle reste hors plugin (origine et licence inconnues) et que storyman seul la charge.
- role-skills-plan (B4) : range `bulk` parmi les skills qu'un agent du plan est seul à charger, alors que designman seul la charge (role-skills-build).
- role-skills-build (B4) : attache la skill `checker` à tddman, alors qu'elle est partagée (storyman, tddman, codeman, doneman) ; `code-comments` est aussi partagée (tddman, codeman, archiman).
