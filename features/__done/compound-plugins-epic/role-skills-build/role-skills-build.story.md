# Story : Les skills de rôle de designman, tddman, codeman et fixman

**Dernière mise à jour :** 2026-11-18
**Feature :** role-skills-build
**Infix :** ROLEBUILD
**Status :** SUBMITTED (2026-11-18, commit 0e5324f)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** designman, tddman, codeman et fixman dans le plugin, leur méthode dans une skill de rôle et l'agent réduit à son en-tête, **afin que** le design, l'implémentation et la capture d'un bug tournent depuis le plugin comme depuis `<claude-config>`, sans rien lire hors de sa racine.

## Contexte & objectif

Batch B4 de compound-plugins-epic, aux conventions de role-skills-plan. Les quatre agents minces et leurs skills `rb-compound:<agent>-method` sont dans rb-compound (commit `53c0f46`, branche `epic/compound-plugins-epic`) ; `tests/rolebuild-sweep.test.sh` et `tests/rolebuild-runs.test.sh` (commit `332a87c`) sont verts en sonnet : T1, C1 et F1 à 3/3, L1, E1, E2, F2, D1, D2 et les deux sweeps.

Reste à Nicolas, après son push : l'installation depuis GitHub, Windows et Linux, et la revue des diffs de T1 et C1 au-delà de la spec de référence (R-ROLEBUILD-84).

## Ce que chaque agent perd en entrant

- designman : les lectures sous `<claude-config>/skills/` et `<claude-config>/templates/`, et le renvoi du gabarit design au contrat de données. La grammaire du bloc `## Progress` vit dans la skill d'amorçage ; designman n'en garde que les règles de propriété. Les termes de §Code structure et §Boundaries se lisent dans le glossaire de la skill d'amorçage.
- tddman, codeman : §Reading the roadmap, l'appel à `rooftop-roadmap` et la ligne `Next:` ou `Roadmap:` du compte-rendu ; le prochain epic se propose par `nxt`. `opus` devient `sonnet` / `medium`.
- fixman : la lecture de `<claude-config>/ubiquitous-language.md`, remplacée par le glossaire de Compound de la skill d'amorçage et par le glossaire du projet quand il existe, pour les termes métier. `opus` devient `sonnet` / `medium`.

## Livré

### Requirements

- R-ROLEBUILD-01: `agents/{designman,tddman,codeman,fixman}.md` follow R-ROLEPLAN-03 with the values of §Boundaries.
- R-ROLEBUILD-02: each agent's `description` is its `<claude-config>` text, every Compound name prefixed `rb-compound:`, `<example>` lines included.
- R-ROLEBUILD-03: `skills/{designman,tddman,codeman,fixman}-method/SKILL.md` follow R-ROLEPLAN-01; tddman-method and codeman-method are each complete, even where their text repeats.
- R-ROLEBUILD-04: names follow R-ROLEPLAN-04 and D135: every skill load is written `rb-compound:<skill>`, every backticked span or fenced line opening on a Compound name starts with `rb-compound:`, in the four methods and `references/bulk.md`.
- R-ROLEBUILD-05: a file of `compound-routine` is read with Read at `${CLAUDE_SKILL_DIR}/../compound-routine/references/<file>`, fallback `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/<file>`, the bootstrap-skill path; a file of its own skill per R-ROLEPLAN-02. Each method states both fallbacks once; `compound-routine` is never loaded as a skill by them.
- R-ROLEBUILD-06: copy, not move (R-ROLEPLAN-06): the four agents, `templates/design.template.md` and `skills/bulk/` of `<claude-config>` stay as they are; `bulk` is not a skill of the plugin (D125).
- R-ROLEBUILD-21: the body is `agents/designman.md`'s, changed by R-ROLEBUILD-04, R-ROLEBUILD-05 and R-ROLEBUILD-22 to 24 only.
- R-ROLEBUILD-22: §Skills à charger: « Charge (outil Skill, ou lis directement leur `SKILL.md` sous `<claude-config>/skills/`) : » becomes « Charge avec l'outil Skill : », its three bullets naming `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:boundaries`; the `bulk` bullet becomes a Read of `references/bulk.md` of the skill, same condition and same parenthesis.
- R-ROLEBUILD-23: three pointers move into the plugin: the glossary of §App, module, package becomes `../compound-routine/references/ubiquitous-language.md` §Code structure et §Boundaries; `` `§nxt behavior` `` becomes `` `nxt` (`rb-compound:compound-routine`) ``; §Template du fichier reads `${CLAUDE_SKILL_DIR}/assets/design.template.md`.
- R-ROLEBUILD-24: §Bloc Progress keeps its first paragraph without its sentence on Rooftop and the data contract, « Le code reste la référence, la ligne `**Status:**` reste le seul état du document. » kept, and its second paragraph (« Il ne t'appartient pas… ») as is; then one line pointing to `../compound-routine/references/progress.md` for place, rendering, line grammar, arithmetic and header. The rest of the section is cut.
- R-ROLEBUILD-25: `assets/design.template.md` is `templates/design.template.md` with three changes: the data-contract bullet cut; the `## Progress` placeholder loses « ; Rooftop lit la progression du design dans le pourcentage de son titre » and its « sa grammaire au §Bloc Progress » names `rb-compound:compound-routine`, `references/progress.md`; « Propriétaire : `designman` » names `rb-compound:designman`.
- R-ROLEBUILD-26: `references/bulk.md` is the body of `skills/bulk/SKILL.md`, its front matter dropped, Compound names prefixed; nothing else changes.
- R-ROLEBUILD-41: each body is its agent's, minus §Reading the roadmap whole and the completion step « Propose the next work from the roadmap (§Reading the roadmap) »; §Closing checklist (R-ROLEBUILD-46) sits where §Reading the roadmap was, nothing replaces the completion step.
- R-ROLEBUILD-42: « the gauge grammar and arithmetic live in `agents/designman.md` §Bloc Progress » names `../compound-routine/references/progress.md`, cited and not read.
- R-ROLEBUILD-43: the checker, named « the /checker skill » or « the checker skill », is written `rb-compound:checker`; `/commit` in the reminder to the user stays as is.
- R-ROLEBUILD-44: the completion report is the contract of §Boundaries: Progress counts, fix doc lines, no `Next:` nor `Roadmap:` line; the `- Fixed:` stamp and the CLOSED flip unchanged.
- R-ROLEBUILD-45: for sonnet, beyond R-ROLEBUILD-41 to 43 (Nicolas, 2026-11-18, Gap-ROLEBUILD-2): `rb-compound:checker` (Starting Work step 1, tddman's step 8 Checker) and `rb-compound:code-comments` (« before the first line of code, on every run ») are explicit Skill tool calls; step 7 Headers names the entry file of every touched package (`index.ts`, `package-info.java`, `__init__.py`…), whose `Design:` line names the design file and the `R-` IDs implemented; the fix-document step adds « Status is computed, never kept: it reads CLOSED as soon as no entry is left with an empty `- Fixed:` line, whatever it read before. »
- R-ROLEBUILD-46: a `## Closing checklist` precedes `## Final Report`, gone through before `IMPLEMENTATION COMPLETE`, any item left undone named in the report with its reason. Five items: the checker called with the Skill tool and green; code-comments called with the Skill tool before the first line of code; the `Design:` line and the `R-` IDs in the entry file header of every touched package; each implemented fix entry stamped `- Fixed:`, the document CLOSED when no `- Fixed:` line is left empty; the Progress counts in the report and, for a fix, the stale doc lines as `path:line`.
- R-ROLEBUILD-61: the body is `agents/fixman.md`'s; the read of `<claude-config>/ubiquitous-language.md` becomes the two glossaries of §Boundaries, the Compound one for Compound terms, the project's for domain terms when it exists, both authorities used without local variants.
- R-ROLEBUILD-62: the `schematic` style rule loads `rb-compound:schematic`; the fix document format, the two modes, the owner rule and the golden rules unchanged.
- R-ROLEBUILD-81: `tests/rolebuild-sweep.test.sh` implements the CLI and the seven passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; its header comment cites this design and R-ROLEBUILD-81 to 84.
- R-ROLEBUILD-82: on the delivered state the sweep exits 0; on a copy of the checkout with `Roadmap:` in `tddman-method`, `color` in `agents/fixman.md`, or `<claude-config>` in `designman-method`, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEBUILD-83: `tests/rolebuild-runs.test.sh` implements the CLI and the cases of §Boundaries.
- R-ROLEBUILD-84: a plugin agent `claude -p --agent` cannot launch turns its cases into `SKIP` with the reason, and the submit report hands the AC to Nicolas. Left to Nicolas in every case: the install from GitHub, Windows and Linux, and the review that T1's and C1's diffs follow the Boundaries beyond the reference spec.

### Acceptance Criteria

- AC-ROLEBUILD-1 : Given le plugin chargé par `claude --plugin-dir <checkout>`, When on liste ses agents, Then `rb-compound:designman`, `rb-compound:tddman`, `rb-compound:codeman` et `rb-compound:fixman` y figurent, chacun réduit à l'en-tête mince — un `skills:` qui précharge sa skill de rôle, `model` et `effort` (designman `opus` / `high`, les trois autres `sonnet` / `medium`), `tools` listés ou absents pour tout hériter — et un corps qui ne fait que renvoyer à sa skill de rôle.
- AC-ROLEBUILD-2 : Given une story réelle et son brainstorm, When `rb-compound:designman` écrit le design, Then le design doc a l'en-tête, le Status DRAFT, les sections du gabarit, les AC de la story cités et le format d'entrées que produit designman de `<claude-config>` sur la même story.
- AC-ROLEBUILD-3 : Given un petit design déjà IMPLEMENTED dans `<claude-config>`, rejoué dans un worktree jetable au commit d'avant son implémentation, où il se lit APPROVED, When `rb-compound:tddman` puis, sur un autre worktree, `rb-compound:codeman` l'implémentent, Then le code suit les Boundaries du design, checker est vert et les en-têtes de package suivent code-comments, comme avec leurs versions `<claude-config>` ; le compte-rendu porte les compteurs du bloc Progress, une ligne par groupe de Requirements plus les Acceptance Criteria, sans ligne `Next:` ni `Roadmap:` ; aucun ne lance `rooftop-roadmap`.
- AC-ROLEBUILD-4 : Given un bug réel, When `rb-compound:fixman` le capture, Then l'entrée du `*.fix.md` a le format que produit fixman de `<claude-config>` ; un terme Compound se lit dans le glossaire de la skill d'amorçage, un terme métier dans le glossaire du projet s'il existe.
- AC-ROLEBUILD-5 : Given chaque fichier que cette story ajoute au plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/` et `rooftop`, Then rien n'est trouvé ; aucune skill de rôle ne porte `disable-model-invocation: true`, et aucune skill ne porte de champ hors standard.
- AC-ROLEBUILD-6 : Given `<claude-config>` au commit où la story démarre, When on compare après la story les quatre agents, `templates/design.template.md` et `skills/bulk/`, Then rien n'a changé.
- AC-ROLEBUILD-7 : Given les cas limites métier, When on les rejoue, Then designman ne lit le contrat du bulk que si l'epic a un bulk, et ne l'écrit ni ne l'intègre jamais ; `rb-compound:designman update` qui change un contrat d'un design APPROVED le repasse en DRAFT, retire son bloc `## Progress` et intègre la Resolution remplie ; une entrée capturée par fixman puis implémentée par tddman, checker vert, reçoit sa date `- Fixed:`, le document passe CLOSED si c'était la dernière entrée ouverte, et le compte-rendu nomme les lignes de doc devenues fausses ; un bug sans story ni epic propriétaire, ou dont le propriétaire n'a pas d'Infix, n'écrit rien et le compte-rendu nomme le chemin visé ou le `storyman update` à lancer ; `tddman <design>` ou `designman <story>` tapé dans la session principale lance l'agent, pas la skill de rôle appliquée en ligne ; plugin et `<claude-config>` présents ensemble, `designman` et `rb-compound:designman` coexistent, et l'agent du plugin ne lit ni les skills ni les gabarits de `<claude-config>`.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code, Nicolas's machines
            │ CLI
            ↓
  agents designman, tddman, codeman, fixman [new]
            │ library (skills: preload, Skill tool)
            ↓
  designman-, tddman-,       ──Read──► compound-routine
  codeman-, fixman-method [new]        (glossary, progress.md)
            │ library (Skill, full name)
            ↓
  open-question, relevant-oq, boundaries,
  schematic, checker, code-comments
```

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de Nicolas ; boss du plugin en B5.

- Agents : `rb-compound:designman` (`opus` / `high`), `rb-compound:tddman`, `rb-compound:codeman`, `rb-compound:fixman` (`sonnet` / `medium`), invocations inchangées (`designman <story>`, `designman update <feature> : <événement>`, `LFG` et `LFG fast` de tddman et codeman, capture et `reopen` de fixman). tddman et codeman sans clé `tools`, fixman avec `Edit`.
- Sorties : le design doc en DRAFT, le code et ses tests, le `<owner>.fix.md`, au format de leur version `<claude-config>` ; le compte-rendu de tddman et de codeman avec les compteurs Progress, sans ligne `Next:` ni `Roadmap:`.

### library API of the role skills `designman-method`, `tddman-method`, `codeman-method`, `fixman-method` — new

Client code : leurs agents minces.

- `skills/<agent>-method/SKILL.md`, `name` et `description` seuls ; tddman-method et codeman-method complètes chacune.
- designman-method : `assets/design.template.md`, et `references/bulk.md`, le contrat du bulk, lu seulement quand l'epic a un bulk. Bloc `## Progress` jamais écrit par designman, retiré au retour en DRAFT.
- tddman-method, codeman-method : checker et code-comments chargées par appel explicite de l'outil Skill, `## Closing checklist` avant `## Final Report`.
- fixman-method : le format du `*.fix.md` dans son `SKILL.md`.
- Skills partagées nommées `rb-compound:<skill>` ; entre elles, nom court.
- Lus par chemin dans `compound-routine` (`${CLAUDE_SKILL_DIR}/../compound-routine/references/…`, repli `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/…`), sans charger la skill : le glossaire (designman, fixman) et `progress.md` (designman, tddman, codeman).

## Décisions

- 2026-11-17 — tddman et codeman ne lisent plus la roadmap ; le prochain epic se propose par `nxt` (Gap-COMPOUNDPLUGIN-20, D111). Pourquoi : Rooftop sort de Compound.
- 2026-11-17 — La grammaire du bloc Progress vit dans `compound-routine/references/progress.md` ; designman-method garde les règles de propriété, tddman-method et codeman-method citent le fichier (Gap-ROLEBUILD-3, D124). Pourquoi : pas de boucle entre deux skills.
- 2026-11-17 — `bulk` devient `skills/designman-method/references/bulk.md`, lu seulement quand l'epic a un bulk, pas une skill du plugin (Gap-ROLEBUILD-4, D125). Pourquoi : seul designman la lit.
- 2026-11-17 — tddman et codeman sans clé `tools`, ils héritent de tout, MCP et Skill compris (Gap-ROLEBUILD-5, D126). Pourquoi : une liste fixe perd la recherche de doc des bibliothèques.
- 2026-11-17 — Toute skill chargée par un agent ou une skill de rôle s'écrit `rb-compound:<skill>` (D135). Pourquoi : un nom court atteint la copie de `<claude-config>` tant que les deux existent.
- 2026-11-18 — Arbitrage de Nicolas : le plugin tourne en sonnet, tddman et codeman restent `sonnet` / `medium` ; un écart de parité dû à sonnet se ferme dans le texte de la méthode ou par un outil ajouté à l'agent, jamais par un changement de modèle. fixman gagne `Edit` (Gap-ROLEBUILD-1) ; tddman-method et codeman-method gagnent les appels explicites à checker et code-comments, l'en-tête du fichier d'entrée de chaque package touché, le Status du fix calculé et la `## Closing checklist` (Gap-ROLEBUILD-2, R-ROLEBUILD-45, R-ROLEBUILD-46). Pourquoi : sonnet prend `Edit` sur le document de fix, et nommer une skill ne la charge pas.

## Documentation updates

- changed `README.md` of rb-compound: les quatre agents, leur invocation, leur modèle et leur effort, et le dossier `references/` des skills de rôle
- changed `rb-compound.archi.md`: les quatre agents, leurs skills de rôle et leurs lectures de `compound-routine`

## Dependencies

- plugin-skeleton (B3), SUBMITTED au commit `ad20ef1` : levée.
- role-skills-plan (B4), SUBMITTED au commit `1ec4906` : levée.
- bootstrap-skill (B4), SUBMITTED au commit `0dda463` : levée.
