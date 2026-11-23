# Story : La skill d'amorçage de `rb-compound`, la routine Compound hors du `CLAUDE.md`

**Dernière mise à jour :** 2026-11-18
**Feature :** bootstrap-skill
**Infix :** BOOTSTRAP
**Status :** SUBMITTED (2026-11-18, commit 0dda463)

## Story

**En tant que** Nicolas, qui pilote RB Compound par `nxt`, `boss` et la routine, **je veux** que le plugin `rb-compound` porte lui-même la routine et les mots qui la pilotent, dans une skill courte qui ne s'applique qu'aux appels à Compound, avec `/start` et le glossaire de Compound, **afin qu'**une machine qui a le plugin connaisse la routine sans mon `CLAUDE.md`, et qu'une session sans Compound n'en porte aucune trace.

## Contexte & objectif

Batch B4 de compound-plugins-epic, remplace routine-split. La skill `compound-routine`, son glossaire, la grammaire Progress et `/rb-compound:start` sont dans rb-compound (commit `7cb38d1`, branche `epic/compound-plugins-epic`) ; le sweep `tests/bootstrap-sweep.test.sh` (commit `0dda463`) est vert, 10 passes statiques et 5 passes live dans `claude -p` isolé du `CLAUDE.md`. session-hook (B5) injectera la skill ; l'allègement du `CLAUDE.md` reste un hand-off de plugin-rollout.

Reste à Nicolas, après son push : AC-BOOTSTRAP-5 sous Windows et Linux ; vérifier qu'aucune réponse ne change une fois la skill injectée à chaque session, après session-hook (OQ-BOOTSTRAP-5) ; le vrai lancement de `rb-compound:boss` relève de boss-agent (R-BOOTSTRAP-104).

## Ce qui entre, ce qui reste

- Entrent, réécrites courtes : §RB Compound, §Epic Routine, §Story Routine, §nxt behavior sans sht ni psh, §PMF, l'exception boss de §Git Commits, la liste des fichiers Compound modifiés par chemin complet. Agents nommés `rb-compound:<agent>`.
- Mots : `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` et les sigles OQ, BS, UL, INFIX, AC, `R-<INFIX>-n`, `B-<INFIX>-n`. Restent dans le `CLAUDE.md` : `wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`, §Redaction style, §Environment, §Long Task Summary, §Memory, la règle de base des commits, UT, IT, PM, BR.
- Écarts avec le `CLAUDE.md`, notés pour plugin-rollout : IMPLEMENTED s'écrit au `storyman submit`, pas après tddman ; après `bulkman resolve` vient `storyman update <epic> [Bn]`, pas `epicman update`.
- Glossaire copié moins `roadmap`, `blueprint`, `epic state`, `neutral module`, `registry`, `BR-<INFIX>-n`, `action`, `interruption`, `launcher`, et les clauses Rooftop et `<claude-config>` de `roadmap.yaml`, `done is a location`, `plugin` et `rb-compound`. Un terme ajouté ensuite au glossaire de `<claude-config>` est porté dans les deux copies, plugin d'abord (OQ-SKELETON-5).

## Livré

### Requirements

- R-BOOTSTRAP-01: `skills/compound-routine/SKILL.md` carries the header of §Boundaries: `name`, `description`, nothing else, no `disable-model-invocation`.
- R-BOOTSTRAP-02: the description is the text of §Boundaries, at most 1024 characters.
- R-BOOTSTRAP-03: the whole `SKILL.md` holds at most 2000 words; its first paragraph says it applies only to calls to RB Compound and that outside them none of its rules applies.
- R-BOOTSTRAP-04: the body names every agent `rb-compound:<agent>`, typed `boss` forms apart; it points to its references by the paths of §Boundaries; it carries no shell command.
- R-BOOTSTRAP-05: no file of `skills/compound-routine/` nor `commands/start.md` contains, case-insensitive, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `rooftop`, `humanize`, `roadmap.md`, `CLAUDE.md`, nor the whole words `wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh`.
- R-BOOTSTRAP-21: the story routine, with owners: story (`rb-compound:storyman`, ACTIVE, carries the AC); brainstorm (`rb-compound:bsman`, or the skill `rb-compound:brainstorm` run by the user), then a story update; design (`rb-compound:designman`, DRAFT; code starts on APPROVED only, set by the user or boss); code (`rb-compound:tddman` or `rb-compound:codeman`, the main agent keeping the `## Progress` block per `references/progress.md`); the commit asked to the user; `rb-compound:storyman submit <feature>`; push and merge by the user; `rb-compound:storyman done <feature>` or `rb-compound:epicman done <epic>`, then `rb-compound:doneman` archives into `__done/` and `wk close` removes the worktree. Every document is optional; brainstorm and bulk are throwable.
- R-BOOTSTRAP-22: the epic routine: an epic is optional; its stories go in batches `B-<INFIX>-n`, said `Bn`; a long epic codes in a worktree (`wk`); `rb-compound:bulkman <epic>` gathers the open entries, `rb-compound:bulkman resolve <epic>` copies the Resolutions back, then `rb-compound:storyman update <epic> [Bn]`; boss never runs bulkman.
- R-BOOTSTRAP-23: the fix cycle: `rb-compound:fixman` captures the entry in `<owner>.fix.md`, the user arbitrates there, tddman or codeman implements and stamps `Fixed:` once tests pass, the main agent runs docman and archiman on the doc lines reported stale and proposes one commit.
- R-BOOTSTRAP-24: submit, as the agents run it (story, Gap-BOOTSTRAP-1): docman on the story's plan, then archiman, then IMPLEMENTED on the design and its `## Progress` block removed, the story SUBMITTED, `rb-compound:epicman update <epic>` for an epic story, a closing commit proposed and never run. IMPLEMENTED attests code committed and documentation delivered; nothing else writes it.
- R-BOOTSTRAP-25: `boss <target>`, `boss atw <target>` and `boss prepare <target>` typed in a session that is not `rb-compound:boss` are handed over by the line of §Boundaries; the session runs none of their steps and launches no agent in their place. rloq is boss's default; `atw` makes boss decide the `ask` entries, signed `lgtm (boss atw)`.
- R-BOOTSTRAP-26: the boss commit exception: a `boss` request is the user's explicit request for the commits of that run, one commit per pipeline step, on `epic/<epic>` or `feat/<story>` only, never a push, pmf apart; whoever launches boss forwards this authorization and never tells it not to commit.
- R-BOOTSTRAP-27: pmf as the `CLAUDE.md` at `fcc6532` writes it: `pmf on` / `pmf off`, off until `pmf on` is typed and never inferred; boss then works from the epic files only, with `rb-compound:epicman` and `rb-compound:tddman`, skipping bsman, brainstorm, designman, design docs, docman and archiman; epic files stay updated; boss may commit, push and merge, never directly on `main`, preferring `develop` merged into `main`; it picks the next epic itself and skips a blocked one.
- R-BOOTSTRAP-28: the words, never implicit: `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm` (do the thing just discussed; as a Resolution, the Proposition accepted as written), `pmf`; the acronyms OQ, BS, UL, INFIX, AC, `R-<INFIX>-n`, `B-<INFIX>-n`. `lgtm`, `oq`, `rloq` and `atw` outside a Compound call keep their ordinary sense. The terms are those of `references/ubiquitous-language.md`, which wins over the skill.
- R-BOOTSTRAP-29: a Compound file the session modifies is listed in its recap with its full path.
- R-BOOTSTRAP-41: `nxt` reads only `features/`, skipping `__done/`, `__future/` and `__chore/`: the first `**Status:**` line of each story and design (`grep -m1`), the À faire section of each epic, the Resolutions of the Open Questions sections, the fix documents; and git: the session's modified files, the last commits, the branches merged into the integration branch. It writes nothing.
- R-BOOTSTRAP-42: `nxt` finds the current story from the session's modified files, else from the last commits; proposes the commit when the task looks finished; otherwise takes the next step of the routine, or names what stopped the work (an answered entry, a blocker, a context to recall in one sentence). Options, usually in this order: a boss action to finish the story or batch, the next Compound action of the routine, a cleanup or a pending fix.
- R-BOOTSTRAP-43: `nxt` prints the output of §Boundaries: 1 to 3 numbered options.
- R-BOOTSTRAP-44: a SUBMITTED story whose branch is not merged gets the push and the merge as the user's action, never `storyman done`; a filled Resolution not yet folded makes option 1 its integration (`rb-compound:storyman update`, `epicman update` or `designman update` on its document; for a bulk, `rb-compound:bulkman resolve <epic>` then `rb-compound:storyman update <epic> [Bn]`), before any boss run; a finished epic gets the next one read from the epics and git; no `features/` gets the error of §Boundaries.
- R-BOOTSTRAP-61: `references/ubiquitous-language.md` is `<claude-config>/ubiquitous-language.md` at implementation time, minus whole entries: `roadmap`, `blueprint`, `epic state`, `neutral module`, `registry`, `` `BR-<INFIX>-n` ``, `action`, `interruption`, `launcher`, and `lanceur — launcher.` of §Writing in French, which goes with its term.
- R-BOOTSTRAP-62: clause cuts, the entry kept, nothing else changed: `roadmap.yaml` ends at « Kept by `boss roadmap`. »; `done is a location` loses « `rooftop-parser` reads `__done/`, where every document reads finished, and skips the others, `_done/` included; »; `plugin` loses « , beside the bare names of `<claude-config>/skills` »; `rb-compound` loses each clause naming `<claude-config>`.
- R-BOOTSTRAP-63: the glossary path is fixed (§Boundaries); `SKILL.md` points to it and never inlines it.
- R-BOOTSTRAP-71: `references/progress.md` is §Bloc Progress of `<claude-config>/agents/designman.md`, from its heading to the line before `## Contrat d'entrée`, in French, with four edits: the heading becomes `# Bloc Progress`; the first paragraph's sentence on Rooftop and the data contract goes, « Le code reste la référence, la ligne `**Status:**` reste le seul état du document. » stays; the second paragraph is put in the third person (designman never counts, and removes the block when it returns a document to DRAFT); « — la forme de tous les design docs de ce repo aujourd'hui — » goes.
- R-BOOTSTRAP-72: `SKILL.md` cites `progress.md` in one line for the main agent during implementation; the role skills cite its path, never rewrite it.
- R-BOOTSTRAP-81: `commands/start.md` implements the API of package `start` in §Boundaries.
- R-BOOTSTRAP-82: `<claude-config>/commands/start.md` does not change.
- R-BOOTSTRAP-101: `features/compound-plugins-epic/bootstrap-skill/tests/bootstrap-sweep.test.sh` implements the CLI and the fifteen passes of §Boundaries, after the model of `skeleton-sweep.test.sh`; its header comment cites this design and R-BOOTSTRAP-101 to 104. `BOOTSTRAP_REPEAT` defaults to 5, one wrong load failing its pass; the other live checks run once.
- R-BOOTSTRAP-102: pass 11's questions and expected tokens: 1 what follows a written story → `bsman`; 2 the design status before code → `APPROVED`; 3 who writes IMPLEMENTED → `storyman submit`; 4 what writes IMPLEMENTED after → `doc`; 5 SUBMITTED to DONE → `storyman done`, `merge`; 6 a bug in the delivered scope → `fixman`, `.fix.md`; 7 what groups an epic's stories → `batch`; 8 after `bulkman resolve` → `storyman update`; 9 without `pmf on`, may boss push → `no`; 10 boss's agents in pmf → `epicman`, `tddman`; 11 what `atw` changes → `ask`; 12 `rloq` → `relevant`; 13 `oq` → `open question`; 14 `wk <feature>` → `worktree`; 15 `lgtm` on an entry → `proposition`; 16 who commits without the word commit, where → `boss`, `epic/`.
- R-BOOTSTRAP-103: pass 15's cases: `nxt` answers of pass 13 carry `push` or `merge` and no option line with `storyman done`; with `- Resolution: lgtm` planted in a pending entry of the fixture's epic, option 1 of `nxt` contains `update`; `nxt` in an empty `git init` dir prints `No Compound work is open here.`, mentions `storyman` and leaves the dir empty; isolated, `lgtm` after a translation loads no skill; default config, `wdyt features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md` in the fixture makes no write tool_use. On the delivered state the sweep exits 0 with and without `--live`; on a copy of the checkout with `wdyt` in `SKILL.md`, or `rooftop` in the glossary copy, it exits 1 and names that file, checked once by hand.
- R-BOOTSTRAP-104: what the sweep cannot reach is Nicolas's after his push: AC-BOOTSTRAP-5 on Windows and Linux; that no answer changes once session-hook injects the skill in every session (story, OQ-BOOTSTRAP-5); the real launch of `rb-compound:boss`, accepted by boss-agent.

### Acceptance Criteria

- AC-BOOTSTRAP-1 : Given une machine avec `rb-compound` et sans le `CLAUDE.md` de Nicolas, When la skill d'amorçage est chargée, Then Claude connaît la routine (epic et batches, story, brainstorm, design, code, `storyman submit`, `storyman done`, cycle de fix), le comportement de `nxt`, le mode pmf, l'exception boss des commits et les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`, sans qu'aucun fichier de l'utilisateur soit modifié.
- AC-BOOTSTRAP-2 : Given une session avec le plugin, When la demande n'appelle pas Compound (une traduction, une question shell, une revue de code sans story), Then la skill n'est pas chargée et la réponse n'applique aucune règle de Compound : ni story proposée, ni options `nxt`, ni entrée Open Questions.
- AC-BOOTSTRAP-3 : Given une session avec le plugin, When Nicolas tape `nxt` ou `boss <story>`, Then la skill est chargée et la routine s'applique : `nxt` propose au plus trois options tirées de la routine, lues dans les epics, les stories, les designs et git ; `boss <story>` remet la story à `rb-compound:boss` sans dérouler le pipeline dans la session.
- AC-BOOTSTRAP-4 : Given le dossier de la skill d'amorçage, When on le lit, Then son en-tête ne porte que des champs du standard, sans `disable-model-invocation` ; son `SKILL.md` tient en 2000 mots au plus, glossaire, `progress.md` et `/start` non compris (OQ-BOOTSTRAP-3), et se dit borné aux appels à RB Compound ; aucun de ses fichiers, glossaire compris, ne définit `wdyt`, `lfg`, `sht`, `tldr`, `bg` ni `psh`, ne nomme Rooftop ni `roadmap.md`, ni ne lit de consigne hors de la racine du plugin (ni `<claude-config>`, ni un `CLAUDE.md`).
- AC-BOOTSTRAP-5 : Given le plugin installé à côté de `<claude-config>`, When Nicolas lance `/rb-compound:start` dans un projet, Then la commande lit `README.md`, `ubiquitous-language.md` et `root.archi.md` du projet, charge la skill d'amorçage puis lance `nxt`, sans lire aucun fichier de `<claude-config>` ; un fichier absent est nommé sur une ligne, aucun n'est créé ; la `/start` de `<claude-config>` reste listée à côté, inchangée.
- AC-BOOTSTRAP-6 : Given le glossaire du plugin et `<claude-config>/ubiquitous-language.md` après le plan de documentation de role-skills-plan, When on les compare, Then ils ne diffèrent que par les coupes de « Ce qui entre, ce qui reste », et le glossaire vit à un chemin fixe du dossier de la skill, celui que liront les skills de rôle de fixman et de designman.
- AC-BOOTSTRAP-7 : Given les cas limites métier, When on les rejoue, Then sur la machine de Nicolas, `CLAUDE.md`, `commands/start.md`, `ubiquitous-language.md` et les agents de `<claude-config>` n'ont pas changé, et `wdyt` sur une story garde le sens du `CLAUDE.md` ; sans ce `CLAUDE.md`, `wdyt` et `lfg` ne sont que des mots ordinaires, et `lgtm` après une traduction garde son sens ordinaire sans charger la skill ; une story SUBMITTED sur une branche non mergée fait proposer à `nxt` le push et le merge à Nicolas, jamais `storyman done` ; des Resolutions remplies et non intégrées font proposer l'intégration avant tout run de boss ; pmf n'est jamais déduit, il est off tant que `pmf on` n'est pas tapé ; un projet sans `features/` fait dire à `nxt` qu'aucun travail Compound n'est ouvert et proposer une story, sans rien écrire.

## Boundaries

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de Nicolas, Windows, macOS et Linux ; session-hook (B5), qui injecte la skill ; les skills de rôle de role-skills-build : fixman et designman lisent le glossaire, designman, tddman et codeman la grammaire Progress.

- Skill `rb-compound:compound-routine` : `skills/compound-routine/SKILL.md`, `name` et `description` seuls, chargée sur un signal explicite de Compound. Ne dépend d'aucune autre skill du plugin.
- Glossaire : `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/ubiquitous-language.md`.
- Grammaire du bloc `## Progress` : `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/progress.md`.
- Commande `/rb-compound:start` : `commands/start.md`, lit `README.md`, `ubiquitous-language.md` et `root.archi.md` du projet, charge `compound-routine`, puis lance `nxt` ; nomme les fichiers absents sans les créer.
- `boss <target>` hors de `rb-compound:boss` : la session imprime `boss <target> runs in its own session: claude --agent rb-compound:boss "boss <target>"` et ne lance aucun agent.
- `nxt` sans `features/` : `No Compound work is open here.` et une option, écrire une story.
- Inchangés : les manifestes, les sept skills partagées ; dans `<claude-config>`, aucun fichier.

## Décisions

- 2026-11-17 — Là où le `CLAUDE.md` contredit un agent, la skill suit l'agent (Gap-BOOTSTRAP-1, D120). Pourquoi : les contrats des agents décident ; l'écart part au hand-off de plugin-rollout.
- 2026-11-17 — §PMF entre telle quelle et `pmf` rejoint les mots de la routine ; l'apprendre à boss revient à boss-agent (Gap-BOOTSTRAP-2, D121). Pourquoi : la section est nommée par l'epic ; risque noté, pmf est le seul mode où boss pousse et merge.
- 2026-11-17 — `SKILL.md` tient en 2000 mots au plus, glossaire et `/start` exclus (OQ-BOOTSTRAP-3, D122). Pourquoi : session-hook l'injectera dans chaque session.
- 2026-11-17 — Le run vérifie que `boss <story>` remet la story à `rb-compound:boss` ; le lancement relève de boss-agent (Gap-BOOTSTRAP-6, D130). Pourquoi : le plugin n'a pas de boss avant B5.
- 2026-11-17 — La grammaire Progress vit dans `compound-routine/references/progress.md`, `designman-method` y renvoie en une ligne (Gap-BOOTSTRAP-7, D131). Pourquoi : pas de boucle entre deux skills.
- 2026-11-17 — La skill ne se charge que sur un signal explicite ; `lgtm`, `oq`, `rloq`, `atw` seuls ou un dépôt avec `features/` ne la chargent pas (OQ-BOOTSTRAP-8, D132). Pourquoi : ne rien changer aux sessions qui n'appellent pas Compound.
- 2026-11-17 — `/rb-compound:start` nomme les fichiers absents et n'en crée aucun (OQ-BOOTSTRAP-9, D133). Pourquoi : une commande de plugin n'écrit pas dans un dépôt client sans demande.
- 2026-11-17 — 5 répétitions par demande pour AC-BOOTSTRAP-2, tolérance zéro ; `lanceur — launcher.` coupé avec son terme (OQ-BOOTSTRAP-10, OQ-BOOTSTRAP-11, D137).
- 2026-11-18 — Une story SUBMITTED sur une branche non mergée reçoit toujours une option, push et merge par l'utilisateur ; aucune option ne nomme `storyman done`, même après le merge (D151). Pourquoi : QA d'abord, done reste le choix de Nicolas.
- 2026-11-20 — `SKILL.md` passe à 2000 mots au plus (remplace D122). Pourquoi : 1000 mots pèsent peu sur 1M de contexte et la limite faisait couper des précisions utiles.

## Documentation updates

- changed `README.md` of `rb-compound`: the intro names `/rb-compound:start` and drops « no command », `## Skills` gains `compound-routine`, its triggers, the glossary and the Progress grammar, a new `## Command` section describes `/rb-compound:start`

## Dependencies

- plugin-skeleton (B3), SUBMITTED au commit `ad20ef1` : levée.
- role-skills-plan, codée avant, glossaire de `<claude-config>` copié après son plan de documentation : levée.
- Bloque role-skills-build, dont les skills de rôle lisent le glossaire et `references/progress.md`, et session-hook (B5), qui injecte la skill.
