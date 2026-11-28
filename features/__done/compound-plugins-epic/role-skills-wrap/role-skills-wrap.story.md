# Story : Les agents de clôture et de worktree dans `rb-compound`

**Dernière mise à jour :** 2026-11-18
**Feature :** role-skills-wrap
**Infix :** ROLEWRAP
**Status :** SUBMITTED (2026-11-18, commit 93864d5)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** docman, archiman, doneman et wkman dans le plugin, chacun mince et porté par sa skill de rôle, **afin que** `storyman submit`, `storyman done` et `wk` tournent depuis le plugin comme depuis `<claude-config>`.

## Contexte & objectif

Batch B4 de compound-plugins-epic, aux conventions de role-skills-plan. Les quatre agents minces et leurs skills `rb-compound:<agent>-method` sont dans rb-compound (commit `93864d5`, branche `epic/compound-plugins-epic`) ; `tests/rolewrap-sweep.test.sh` et `tests/rolewrap-runs.test.sh` (commit `a7811db` de `<claude-config>`) sont verts : le sweep, les 12 cas live, AC 7/7.

Reste à Nicolas à plugin-rollout (R-ROLEWRAP-44) : Windows et Linux, la branche PowerShell de wkman, le chemin herdr de wkman, et le mot `wk` tapé en session une fois que `CLAUDE.md` ne le route plus vers `<claude-config>`.

## Ce que chaque agent perd en entrant

- docman, archiman : rien ; le template d'archi reste dans `archiman-method/SKILL.md`.
- doneman : le renvoi à `agents/storyman.md` §done devient une mention de `rb-compound:storyman-method` §done.
- wkman : la lecture de `CLAUDE.md` §Environment (le shell se choisit sur la plateforme de la session), le refus de `<claude-config>` et sa raison `<claude-config> is out of scope`, la ligne `Design:` ; les exemples nomment `<home>`. Il garde les chemins de la config de herdr et la racine par défaut `~/.herdr/worktrees`, exemptés du balayage par leur nom.

## Livré

### Requirements

- R-ROLEWRAP-01: `agents/{docman,archiman,doneman,wkman}.md` follow R-ROLEPLAN-03 with the `model`, `effort` and `tools` of §Boundaries; descriptions are the `<claude-config>` text, Compound names prefixed, examples included; wkman's loses « Refuses <claude-config>. »; `tools` is the `<claude-config>` line plus `Skill` when absent, wkman the only one gaining it.
- R-ROLEWRAP-02: `skills/{docman,archiman,doneman,wkman}-method/SKILL.md` follow R-ROLEPLAN-01, `SKILL.md` alone in each folder, no `allowed-tools`.
- R-ROLEWRAP-03: per R-ROLEPLAN-04, the role skills write in backticks `rb-compound:deslop`, `rb-compound:boundaries`, `rb-compound:schematic`, `rb-compound:code-comments`, `rb-compound:checker`, and every invocation of docman, archiman, doneman and storyman as `rb-compound:<agent> …`.
- R-ROLEWRAP-21: `docman-method` and `archiman-method` are the `<claude-config>` bodies with R-ROLEWRAP-03's prefixes only; archiman's template stays inline.
- R-ROLEWRAP-22: `doneman-method` is doneman's body with R-ROLEWRAP-03's prefixes and `` (`agents/storyman.md` §done) `` written `` (`rb-compound:storyman-method` §done) ``, a mention, no Read.
- R-ROLEWRAP-23: `wkman-method` is wkman's body without its `Design:` line, without Step 2 (the `<claude-config>` refusal, its prose and its two fences), without `<claude-config> is out of scope` in the refusal reasons; Steps 3 to 9 become 2 to 8, every step reference following.
- R-ROLEWRAP-24: in `wkman-method`, the Shell rule reads « zsh/bash on macOS and Linux, PowerShell on Windows, chosen on the session's platform »; the `~` expansion is written per §Technical Constraints; herdr's config locations and default root stay verbatim.
- R-ROLEWRAP-25: in `wkman-method`, the worked example reads `<home>/code/ubuntu-system`, `epic/vocal-sessions`, no config → `<home>/.herdr/worktrees/ubuntu-system/epic-vocal-sessions`, and the report example's path `<home>/.herdr/worktrees/demo/feat-ma-feat`.
- R-ROLEWRAP-41: `tests/rolewrap-sweep.test.sh` implements the CLI and the six passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; its header comment cites this design and R-ROLEWRAP-41 to 44.
- R-ROLEWRAP-42: on the delivered state the sweep exits 0; on a copy of the checkout with `color` in `agents/wkman.md`, `out of scope` in `wkman-method`, or one line edited in `docman-method`, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEWRAP-43: `tests/rolewrap-runs.test.sh` implements the CLI, the fixture and the cases of §Boundaries.
- R-ROLEWRAP-44: left to Nicolas at plugin-rollout, named in the submit report: Windows and Linux, wkman's PowerShell branch, wkman's herdr path, and the `wk` word typed in a session once `CLAUDE.md` no longer routes it to `<claude-config>`.

### Acceptance Criteria

- AC-ROLEWRAP-1 : Given le plugin, When on lit `agents/docman.md`, `archiman.md`, `doneman.md` et `wkman.md`, Then chacun ne porte que `name` (inchangé), `description`, `skills:` (sa skill `<agent>-method`), `model`, `effort` et `tools` (ceux de sa version `<claude-config>`, plus `Skill` s'il manque), sans corps de méthode : `haiku` / `low` pour docman, `sonnet` / `medium` pour archiman, doneman et wkman ; la description de wkman ne dit plus qu'il refuse `<claude-config>`.
- AC-ROLEWRAP-2 : Given un dépôt jetable avec une feature implémentée, commitée et validée par l'utilisateur (story ACTIVE, design APPROVED, un plan Documentation updates, un module à manifeste parmi les chemins touchés), copié deux fois, When `storyman submit` tourne sur une copie depuis le plugin et sur l'autre depuis `<claude-config>`, Then `rb-compound:docman` et `rb-compound:archiman` sont appelés, et les deux copies finissent avec les mêmes fichiers écrits, les mêmes sections et les mêmes statuts (story SUBMITTED, design IMPLEMENTED) ; la prose peut différer.
- AC-ROLEWRAP-3 : Given ces deux copies, la feature mergée en local sur leur `main` et ses tests verts, When `storyman done` tourne de la même façon, Then `rb-compound:doneman` déplace la feature dans `__done/` et réécrit les mêmes chemins que doneman de `<claude-config>` ; quand c'est la dernière story active d'une epic au À faire vide, l'epic passe dans `features/__done/<epic>/`, son bulk est supprimé et ses chemins réécrits ; avec une story encore active, l'epic reste et le rapport donne le nombre de stories restantes.
- AC-ROLEWRAP-4 : Given ce dépôt jetable, When `wk <feature>`, `wk <feature>` à nouveau, puis `wk close <feature>` passent par `rb-compound:wkman`, Then le worktree s'ouvre sur `feat/<feature>` au même emplacement, le second appel rapporte `resumed` sans rien créer, puis le worktree se ferme ; chaque rapport a les mêmes lignes que celui de wkman de `<claude-config>`, chemins et identifiant de workspace herdr à part.
- AC-ROLEWRAP-5 : Given les quatre skills de rôle, When on lit leur en-tête et leur contenu, Then aucune ne porte `disable-model-invocation: true` ni de champ hors standard, aucune ne nomme Rooftop ni un dossier personnel, aucune ne lit de fichier hors de la racine du plugin, la config de herdr à part, `wkman-method` ne contient ni `out of scope` ni ligne `Design:`, et aucun fichier de `<claude-config>/agents/` n'a changé.
- AC-ROLEWRAP-6 : Given les cas limites métier, When on les rejoue sur le dépôt jetable, Then doneman refuse une feature encore ACTIVE avec sa raison ; `storyman done` sur un commit SUBMITTED non mergé laisse la story SUBMITTED, sans doneman ; doneman archive une feature nommée par un fix au `Fixed:` vide et son rapport nomme le fix ouvert ; docman dérive un plan minimal pour une story sans plan de documentation et le nomme dans son rapport ; wkman refuse `wk close` lancé depuis le worktree qu'il ferme, et refuse en `worktree dirty` un worktree portant un fichier non suivi, worktree et branche conservés.
- AC-ROLEWRAP-7 : Given un fichier archi nommant un package retiré du code et un README nommant une commande renommée, When `rb-compound:archiman check <path>` et `rb-compound:docman check <feature>` tournent, Then chacun rapporte l'écart et `git status` ne montre aucun changement.

## Boundaries

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de Nicolas, `rb-compound:storyman` (`submit` appelle docman puis archiman, `done` appelle doneman) et le slang `wk` de la skill d'amorçage.

- Agents : `rb-compound:docman` (`haiku` / `low`), `rb-compound:archiman`, `rb-compound:doneman`, `rb-compound:wkman` (`sonnet` / `medium`, wkman gagne `Skill`). Invocations inchangées : `docman <story | feature>`, `docman check [feature | path]`, `archiman <path>`, `archiman root`, `archiman check [path]`, `doneman [<feature>]`, `wk <name>`, `wk open <name>`, `wk close <name>`.
- Skills : `rb-compound:docman-method`, `archiman-method`, `doneman-method`, `wkman-method`, `SKILL.md` seul, champs du standard seuls, chacune préchargée par son agent ; skills partagées utilisées inchangées : `deslop` (docman, archiman), `boundaries`, `schematic`, `code-comments` (archiman), `checker` (doneman).
- Sortie : inchangée : la documentation et les termes de `ubiquitous-language.md`, les `*.archi.md` et les en-têtes de package, les déplacements dans `__done/` avec les chemins réécrits, le rapport de wkman au format fixe, sans la raison de refus `<claude-config> is out of scope`.

## Décisions

- 2026-11-18 — archiman passe en `sonnet` / `medium`, docman reste en `haiku` / `low` (D119, boss atw). Pourquoi : en `haiku` / `low`, le fichier archi d'archiman manquait deux sections du template que la référence écrivait (cas S1).
- 2026-11-18 — Les runs d'acceptation ne forcent aucun mode de permission (`COMPOUND_PERMISSION_MODE`, `auto` par défaut), les agents du plugin ne portent pas de `permissionMode`, et les allow-lists des runs n'ont plus de forme `rtk`. Pourquoi : arbitrage de Nicolas ; rtk est retiré de la config utilisateur.
- 2026-11-18 — Les skills de rôle du plugin ne portent pas d'en-tête de package `Design:`. Pourquoi : la passe 5 du sweep compare leur corps à celui de `<claude-config>`, et R-ROLEWRAP-23 retire la ligne `Design:` de wkman.

## Documentation updates

- changed the agents section of `README.md` of rb-compound: twelve agents, docman, archiman, doneman and wkman with their role, the `storyman` step that launches them and their commands; the sentence on the missing closing agents removed
- changed the `description` of `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json` of rb-compound: it covers all the plugin's agents without listing them
- changed `rb-compound.archi.md`: the four agents and their role skills, `deslop` loaded, `git` and `herdr` for wkman, boss the only Compound agent outside the plugin

## Dependencies

- role-skills-plan (B4), SUBMITTED au commit `1ec4906` : levée.
- role-skills-build (B4), SUBMITTED au commit `0e5324f` : levée.
- bootstrap-skill (B4), SUBMITTED au commit `0dda463` : levée.
- plugin-skeleton (B3), SUBMITTED au commit `ad20ef1` : levée.
