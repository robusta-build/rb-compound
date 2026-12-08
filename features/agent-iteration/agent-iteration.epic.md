---
lastUpdate: '2026-12-06'
epic: agent-iteration
infix: AGENTITERATION
version: MVP
---
# Epic : Revenir à de simples agents Claude Code, sous le préfixe rbc, avec un Boss réduit

## Epic

En tant que Nicolas, je veux que chaque rôle Compound soit un agent Claude Code complet, sous le préfixe `rbc`, et que le Boss ne décrive plus ce que le Go garantit déjà, afin d'avoir un plugin plus simple à lire et à faire évoluer, et un Boss plus court que l'ancien agent (7 574 mots). Fini quand les quatorze méthodes vivent dans `agents/`, que `rbc:boss` se lance sans trace de l'ancien préfixe, que `boss prepare`, `boss roadmap` et les fichiers `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` n'existent plus dans le plugin vivant, et que le Boss pèse moins de 7 574 mots avec ses références.

## Contexte & architecture cible

Décision de Nicolas, 2026-11-29. Il ne travaille que sur des agents Claude Code ; un autre moteur (Mistral, agent local) sera traité le jour où il le sera, pas maintenant.

Aujourd'hui : un agent mince précharge ou charge la skill `<agent>-method`, où vit la méthode. Cible : le corps de chaque `skills/<agent>-method/SKILL.md` devient le corps de `agents/<agent>.md`, par copie, sans réécriture. Les fichiers annexes se lisent à la demande par `${CLAUDE_PLUGIN_ROOT}/...`.

```
  Avant                                  Après
  agents/boss.md  (mince)                agents/boss.md  (méthode)
    └ Skill boss-method                    ├ ${CLAUDE_PLUGIN_ROOT}/references/...
        ├ references/ (6 fichiers)         ├ ${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/...
        └ ${CLAUDE_SKILL_DIR}/../...       └ ${CLAUDE_PLUGIN_ROOT}/go/bin/rbc
  prefixe rb-compound:boss               prefixe rbc:boss
```

Faits établis le 2026-11-29 :

- Sonde : un agent de plugin jetable dont le corps contient `${CLAUDE_PLUGIN_ROOT}` et `${CLAUDE_PLUGIN_DATA}` voit les deux remplacés par de vrais chemins, en sous-agent comme sous `claude -p --agent` ; il a lu `${CLAUDE_PLUGIN_ROOT}/refs/side.md` avec Read. La variable d'environnement `$CLAUDE_PLUGIN_ROOT` est vide dans le Bash de l'agent : les commandes s'appuient sur le texte substitué. Le plugin de la sonde était chargé par `--plugin-dir`, pas installé depuis la marketplace : la première livraison le confirme sur le plugin réellement installé. Risque accepté (Nicolas) : dépendre du comportement de Claude Code d'une mise à jour à l'autre.
- Quatorze skills de méthode : archiman, boss, bsman, bulkman, codeman, designman, docman, doneman, epicman, fixman, reviewman, storyman, tddman, wkman. Neuf ne contiennent que `SKILL.md`. Fichiers annexes : boss 6 (`references/atw.md` 1 187 mots, `stop-list.md` 571, `decision-register.md` 455, `replay.md` 283, lus à chaque run atw ou courts : intégrés à l'agent ; `prepare.md` 1 781 et `roadmap.md` 641 sont supprimés avec les commandes), designman (`assets/design.template.md`, `references/bulk.md`), epicman (`assets/epic.template.md`), storyman (`assets/story.template.md`), fixman (`references/fix-loop.md`, lu aussi par le Boss).
- Les skills de méthode atteignent aussi des fichiers partagés par `${CLAUDE_SKILL_DIR}/../compound-routine/...` et le binaire par `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound` : dans un agent, le premier devient `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/...`.
- Restent des skills : celles que plusieurs agents partagent (relevant-oq, open-question, boundaries, deslop, code-comments, commit, checker, schematic, frontmatter) et celles de session (start, compound-routine, brainstorm, interactive : un agent ne dialogue pas avec Nicolas).
- Références : 168 fichiers vivants (hors `__done`) citent `-method` ; les tests Go `go/internal/harness/stopmotive_test.go` et `register_test.go` lisent des chemins sous `skills/boss-method/`. Les tests sous `__done` qui vérifient la forme d'agent mince sont retirés.
- Préfixe : 1 732 occurrences de `rb-compound:` dans 208 fichiers vivants, dont 68 dans `go/`. Le nom du dépôt et la marketplace `robusta-build` restent. À réinstaller sur chaque machine (`rbc@robusta-build`) ; les `CLAUDE.md` d'autres projets qui citent `rb-compound:` sont à mettre à jour. Les documents `__done` restent tels quels.
- Taille du Boss, en mots avec ses références : ancien agent `~/.claude/agents/boss.md` (2026-11-11) 7 574 ; juste après le découpage (5b7808e, 2026-11-18) 8 240 ; avant les épiques harness (f013c66) 8 379 ; aujourd'hui (5889a32) 12 795, soit +53 %, tout venant des quatre épiques harness (sections Phase 7 bis Review, Delivery, Pull request et auto-merge, Merge gate ; références atw, stop-list, decision-register, replay). Le harnais devait déplacer la mécanique dans le Go, mais la prose a grossi à côté.

Faits vérifiés le 2026-11-29 sur les suppressions :

- `roadmap.yaml`, dans la prose d'aujourd'hui, est une carte de modules (système, modules avec id, nom, nature et chemin, dépendances externes) tenue par `boss roadmap` depuis les manifestes de build. Ce n'est pas de la planification. Aucun projet sous `~/code` n'en a un, rb-compound non plus.
- Bug que cela cause : `harness check boundaries` (`go/internal/harness/boundaries.go`) ajoute l'échec `roadmap.yaml missing` (exit 1) dès que le fichier est absent ; vérifié sur rb-compound (`--epic features/harness-delivery/harness-delivery.epic.md --base f013c66`). Dans atw, `skills/fixman-method/references/fix-loop.md:27` traite cet exit 1 comme motif d'arrêt 5. La porte ne passe donc sur aucun dépôt aujourd'hui. Correctif : chaque bloc Boundaries porte une ligne `Path :`, blocs de module et d'app compris, et la porte ne lit aucun fichier de configuration. Les raisons `RoadmapMissing`, `RoadmapUnreadable`, `UnknownModule`, `NewModule` et la lecture YAML disparaissent, avec leurs tests (`boundaries_test.go`, `boundaries_epic.go`, `review_test.go`, `go/cmd/rb-compound/harness_test.go`), `go/internal/harness/README.md` et `harness.archi.md`.
- Clé `module` : schéma frontmatter Go (`go/internal/frontmatter/frontmatter.go:81` liste des clés, `marker.go:15` `"Module": "module"`, `schema.go:62` clés facultatives d'épique `module`, `dependsOn`), `skills/epicman-method/SKILL.md` (lignes ~70-117 : dérivation du module, lignes de rapport), `assets/epic.template.md`, `skills/compound-routine/references/ubiquitous-language.md` (entrées epic, roadmap.yaml, module), `references/headers.md` (moduleOmitted), `skills/boundaries/SKILL.md` (définition du module, « located by its id in roadmap.yaml »). Aucune épique vivante ne porte `module:`. `dependsOn` reste.
- Autres fichiers vivants qui citent `roadmap.yaml` ou roadmap : `agents/boss.md`, `skills/boss-method/SKILL.md` (détection de la racine « features/, roadmap.yaml ou CLAUDE.md » en Phase 1, §boss roadmap, §References), `skills/boss-method/references/roadmap.md`, `README.md`, `rb-compound.archi.md`.
- `compound.yaml` n'apparaît que dans des documents du harnais : `features/harness/harness.epic.md` (un item À faire « compound.yaml et paliers de modèles » et une décision), `features/harness-delivery/merge-review/*`, `features/harness-mechanics/fixman-budgets/fixman-budgets.brainstorm.md`. L'item ouvert de `harness.epic.md` est retiré (Hors scope, renvoi à agent-iteration) ; les lignes de `decisions-and-questions.md` ne sont jamais éditées ; les documents de story SUBMITTED sont de l'historique et restent. `rooftop.yaml` n'apparaît nulle part.
- Références vivantes de `boss prepare` : `skills/boss-method/SKILL.md` (18), `references/prepare.md`, `references/atw.md` (1), `skills/compound-routine/SKILL.md` (1), `README.md` (2), `rb-compound.archi.md` (2).

Ordre : audit, suppressions, méthodes dans les agents, préfixe `rbc`, réduction du Boss. La story de suppressions précède le déplacement pour que celui-ci porte moins de texte ; sa partie Go (porte, schéma frontmatter) se fait test d'abord (tddman), sa partie prose par codeman. Les deux items mécaniques (méthodes, préfixe) n'ont besoin ni de brainstorm ni de design : codeman directement, un commit chacun, le déplacement d'abord, le renommage ensuite. Ils touchent les mêmes fichiers : à lancer quand aucune autre branche n'est ouverte. L'audit, en lecture seule, peut commencer tout de suite.

Prérequis hors épique : la modification non commitée de `skills/boss-method/SKILL.md` dans le checkout principal (`~/code/robusta/rb-compound`, branche develop) est commitée avant le déplacement.

Les numéros de lot de cette épique (B1 à B12) lui sont propres, sans lien avec ceux de la famille `harness`.

## Stories de l'epic

- [audit-boss](audit-boss/audit-boss.story.md) — comparer ce que le Go garantit à ce que la prose du Boss et des agents décrit encore — landed
- [drop-roadmap-prepare](drop-roadmap-prepare/drop-roadmap-prepare.story.md) — supprimer `boss prepare`, `boss roadmap`, les noms `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` et la clé `module` ; la porte boundaries ne lit que `Path :` ; le Boss refuse de démarrer sur un arbre sale (vérification Go) — landed
- [methods-into-agents](methods-into-agents/methods-into-agents.story.md) — le corps de chaque skill de méthode devient l'agent ; les fichiers annexes du Boss sont atw, stop-list, decision-register, replay — landed
- [rbc-prefix](rbc-prefix/rbc-prefix.story.md) — le préfixe `rb-compound` devient `rbc` partout hors `__done`, et l'exécutable Go devient `rbc` — landed
- [boss-reduction](boss-reduction/boss-reduction.story.md) — réduire le Boss sous 7 574 mots, guidé par l'audit ; Review, Delivery, Pull request et Merge gate passent dans `references/boss/delivery.md` ; une seule règle `Status:` — landed
- [remove-boundaries-gate](remove-boundaries-gate/remove-boundaries-gate.story.md) — retirer `harness check boundaries` et les lignes `Mode :` et `Path :` des epics — landed
- [agent-levels](agent-levels/agent-levels.story.md) — trois niveaux d'agents lisibles à leur nom, boss, *man, *bot ; codeman, doneman, reviewman deviennent des *bot, le skill `checker` devient l'agent checkbot — landed
- [drop-archiman](drop-archiman/drop-archiman.story.md) — retirer l'agent archiman ; les fichiers `*.archi.md` ne sont plus tenus par personne — landed
- [tdd-review-loop](tdd-review-loop/tdd-review-loop.story.md) — tddman fait vérifier chaque story par checkbot puis relire par reviewbot, et discute les objections ; plus de revue à la livraison — landed
- [submit-with-fix](submit-with-fix/submit-with-fix.story.md) — une story bloquée au motif 7 est soumise avec un fix ouvert au lieu d'arrêter le run ; un fix ouvert bloque DONE — landed
- [definition-of-done](definition-of-done/definition-of-done.story.md) — une seule Definition of Done, tenue par doneman, distincte des Acceptance Criteria — landed
- [drop-batches](drop-batches/drop-batches.story.md) — supprimer les batchs ; une story part quand les stories de son `dependsOn` sont SUBMITTED ; la clé `grain` des fix disparaît — landed
- [epic-story-deps](epic-story-deps/epic-story-deps.story.md) — le `dependsOn` d'une epic accepte des slugs de story, résolus comme celui d'une story — landed
- [boss-update](boss-update/boss-update.story.md) — boss intègre seul les réponses de l'utilisateur (bulk, stories, designs, epic) avant chaque run — landed
- [boss-prepare](boss-prepare/boss-prepare.story.md) — `boss prepare` commite les documents Compound en attente et rend l'arbre propre avant `boss atw` ou `boss pmf` — landed
- [drop-nxt](drop-nxt/drop-nxt.story.md) — sortir `nxt` du plugin, raccourci personnel dont les règles divergent de celles du Boss — landed

## Boundaries

Zoom : les packages du plugin `rb-compound`. Les noms de dossiers sont des esquisses, fixés à la première livraison.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`
  [modified: drop-roadmap-prepare, methods-into-agents, rbc-prefix,
             boss-reduction, drop-archiman]
      │ read   (${CLAUDE_PLUGIN_ROOT}/...)
      ├───────────────→ package `references`
      │                 [new: methods-into-agents]
      │                 [modified: boss-reduction]
      │ read
      ├───────────────→ package `skills`
      │                 [modified: drop-roadmap-prepare,
      │                  methods-into-agents, rbc-prefix]
      │ CLI
      └───────────────→ package `go`
      │                 [modified: drop-roadmap-prepare, rbc-prefix]
      │                 [read-only: audit-boss]
      │ hook
      └───────────────→ package `hooks`  [modified: rbc-prefix]
```

### library API of package `agents` — modified

```ts
type Agent = { name: string; model: string; effort: string; tools: string[]; body: string }
// body = former SKILL.md of <agent>-method, copied; boss loses prepare and roadmap
```

### library API of package `references` — new

Dossier à la racine du plugin, un sous-dossier par agent : modèles de documents, références lues à la demande. `references/boss/` s'ajoute avec boss-reduction : `delivery.md`, lu seulement avec `delivery.branch`.

```ts
type SideFile = { agent: string; path: string }   // read with Read through ${CLAUDE_PLUGIN_ROOT}
// references/boss/delivery.md: read only when `harness read` shows delivery.branch
```

### library API of package `skills` — modified

```ts
type Skill = { name: string; sharedBy: string[] }   // the 14 <agent>-method skills disappear; no `module` key in epicman
// fix-loop.md joins skills/compound-routine/references/
```

### CLI API of package `go` — modified

Couvre `cmd`, `internal/harness` et `internal/frontmatter`. Une nouvelle vérification d'arbre propre s'ajoute au harnais. L'exécutable devient `rbc` (`go/cmd/rb-compound` → `go/cmd/rbc`, `go/bin/rbc-*`) ; les 68 occurrences du préfixe et les chemins de `skills/boss-method/` dans ses tests changent. La porte boundaries est retirée (remove-boundaries-gate) ; le schéma frontmatter perd la clé `module`. L'audit le lit sans l'écrire.

```
rbc <command>           // was rb-compound; prefix rb-compound: -> rbc: in messages, tests, fixtures
// rbc harness check boundaries: removed (remove-boundaries-gate)
rbc harness check clean [--target <path>...]               // delivered (drop-roadmap-prepare, boss-update); with --target refuses only paths outside the tolerated Compound documents
rbc bulker resolve --if-exists                             // new (boss-update); exit 0 without a bulk, run by boss at the start of every run
rbc harness check clean --classify                         // new (boss-prepare); sorts modified tracked files by owner, used by boss prepare
```

### library API of package `hooks` — modified

`hooks/hooks.json` appelle `go/bin/rbc-*` au lieu de `go/bin/rb-compound-*`.

## Fait

- 2026-11-29 — audit-boss : rapport en lecture seule [audit-boss.report.md](audit-boss/audit-boss.report.md), commit e2cb479. Total de référence 12 737 mots : Go 546, en partie 2 681, prose seule 6 616, à part (prepare, roadmap) 2 894. Estimation après réduction 7 433 mots, soit 141 sous la cible. Deux contradictions prose/Go relevées, liste inverse des commandes Go avec leur appelant.
- 2026-11-29 — drop-roadmap-prepare : `boss prepare`, `boss roadmap`, les noms `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` et la clé `module` supprimés ; la porte boundaries ne lit que les lignes `Path :` ; vérification Go d'arbre propre ajoutée, le Boss refuse un arbre sale. Validé par Nicolas (boss atw agent-iteration), commit 3815651. Débloque le lot B3.
- 2026-11-30 — methods-into-agents : le corps des quatorze skills `<agent>-method` est devenu celui de `agents/<agent>.md` ; `skills/*-method/` supprimé ; les annexes de designman, epicman et storyman vivent sous `references/<agent>/`, `fix-loop.md` sous `skills/compound-routine/references/` ; `atw.md`, `stop-list.md`, `decision-register.md` et `replay.md` sont intégrés à l'agent Boss. Validé par Nicolas, commit 376945e. SUBMITTED, AC-METHODSAGENTS-5 tenu sur la moitié `--plugin-dir` seulement (voir À faire). Débloque le lot B4.
- 2026-11-30 — rbc-prefix : le préfixe du plugin `rb-compound` est devenu `rbc` et l'exécutable Go est devenu `rbc` (`go/cmd/rbc`, `go/bin/rbc-*`) ; `features/` reste tel quel (D13). Reports livrés : `questionReason` cite les sections du Boss, l'en-tête de conception de drop-roadmap-prepare est corrigé. Validé par Nicolas (boss atw agent-iteration), commit eaedeb0, SUBMITTED. Débloque le lot B5.
- 2026-11-30 — boss-reduction : le Boss pèse 7 502 mots (`agents/boss.md` 6 728 + `references/boss/delivery.md` 774), contre 9 933 avant, sous la cible de 7 574 ; Review, Delivery, Pull request et Merge gate vivent dans `references/boss/delivery.md` ; une seule règle `Status:`. 19 exigences sur 19, 6 critères d'acceptation sur 7. Validé par Nicolas (boss), commit 2589ea8, SUBMITTED. AC-BOSSREDUCTION-5 reste ouvert (voir À faire).
- 2026-11-30 — remove-boundaries-gate : `rbc harness check boundaries`, les lignes `boundaries:` de `check report` et `check gate` et les lignes `Mode :`, `Path :` et `— unchanged` des epics sont retirés ; la boucle de correction tourne toujours en atw, le motif 5 réduit à une correction qui exige de changer le code d'une autre epic ; la recherche d'epic vit dans `go/internal/harness/epic.go`. Validé par le boss (atw), commit 96d29e2, SUBMITTED. Débloque le lot B7.
- 2026-11-30 — agent-levels : codeman, doneman, reviewman et wkman sont devenus codebot, donebot, reviewbot et wkbot ; le skill `checker` est devenu l'agent checkbot ; aucun alias des anciens noms. Validé par le boss (atw), commit 187096b, SUBMITTED. Débloque le lot B8 (drop-archiman).
- 2026-12-01 — drop-archiman : l'agent archiman est supprimé, plus aucun agent ne tient les fichiers `*.archi.md` ; l'étape 1 du submit est docman seul. Validé par le boss (atw), commit 68c86a4, SUBMITTED. Débloque le lot B9.
- 2026-12-01 — tdd-review-loop : tddman discute les objections de reviewbot story par story ; la revue d'epic est retirée (Phase 7 bis du Boss, reviewbot en mode epic, `harness check verdict`, `harness verdict write`, `harness check report`, condition de la porte reviewer, `settings.review`). Validé par le boss (atw), commit da41eb6, SUBMITTED. Débloque le lot B10.
- 2026-12-01 — submit-with-fix : en atw, une story arrêtée au motif 7 avec checkbot vert est soumise SUBMITTED avec un fix ouvert et le run continue ; un fix ouvert bloque son DONE et la porte de merge (`fix: open <key>`). Validé par le boss (atw), commit b0a987d, SUBMITTED. Débloque le lot B11.
- 2026-12-01 — definition-of-done : une seule Definition of Done, tenue par donebot §1 ; `storyman done` et `epicman done` la lisent sans la recopier ; le submit se fonde sur les Acceptance Criteria. Validé par le boss (atw), commit 77039ff, SUBMITTED. Débloque le lot B12 (drop-batches).
- 2026-12-01 — drop-batches : les batchs de Compound sont supprimés, sans alias ; une story part quand les stories de son `dependsOn` sont SUBMITTED ; la clé `grain` des fix disparaît, un seul document `<owner>.fix.md`. Validé par le boss (atw), commit 9868268, SUBMITTED.
- 2026-12-02 — epic-story-deps : le `dependsOn` d'une epic accepte des slugs de story, résolus comme le `dependsOn` d'une story ; la règle d'écriture à deux éléments vit dans `agents/epicman.md`. Validé par Nicolas (boss atw), commit 843782d, SUBMITTED.
- 2026-12-06 — boss-update : le Boss intègre seul les réponses de l'utilisateur avant chaque run (boss, rloq, atw, pmf, et `boss update <target>` seul) : `bulker resolve --if-exists`, puis intégrateurs des seuls documents à Resolution remplie, puis un commit `docs(<epic>): integrate answers` qui reprend tout document Compound modifié de la cible ; `harness check clean --target` ne refuse que les chemins hors de cet ensemble. Validé par Nicolas (boss atw), commit b223d21, SUBMITTED, 7 critères d'acceptation sur 7.
- 2026-12-06 — boss-prepare : `boss prepare [<cible>]` commite les documents Compound en attente, un commit par propriétaire classé par `harness check clean --classify`, lance `boss update` sur sa cible et rapporte chaque epic ; commits sur la branche courante. Validé par Nicolas (boss atw), commit a59e10a, SUBMITTED, 7 critères d'acceptation sur 7.
- 2026-12-06 — drop-nxt : `nxt` est sorti du plugin ; `/rbc:start` s'arrête au but du projet et aux fichiers absents. Validé par Nicolas (boss atw drop-nxt), commit 4309057, SUBMITTED.

## À faire

- Reprise de AC-BOSSREDUCTION-5 par Nicolas : lancer les deux lignes `rbc harness replay run` de [boss-reduction.report.md](boss-reduction/boss-reduction.report.md), avant (24bf058) et après (2589ea8) le changement de prose, et comparer les rejeux. La story n'est pas validée sur ce point tant que la comparaison n'est pas faite.
- Reprise de AC-METHODSAGENTS-5 sur le plugin installé : après fusion et réinstallation, Nicolas vérifie que `${CLAUDE_PLUGIN_ROOT}` est substitué, qu'un fichier annexe se lit avec Read, sous `claude -p --agent` et en sous-agent, et que `references/` n'est listé ni comme agent ni comme skill. Seule la moitié `--plugin-dir` est tenue ; la story n'est pas validée sur ce point tant que la reprise n'est pas faite.
- Permissions du Boss : les motifs `Bash(.../rb-compound harness *)` et `bulker *` ont quitté les `allowed-tools` des skills avec la suppression de `boss-method` et `bulkman-method`. `boss` et `bulkman` s'appuient désormais sur leur outil Bash et sur les réglages de permission de Nicolas ; à surveiller aux premiers runs sous `rbc`, à reprendre dans boss-reduction si les invites reviennent.
- Par machine, après fusion : réinstaller le plugin (`rbc@robusta-build`) et mettre à jour les `CLAUDE.md` des autres projets qui citent encore `rb-compound:`.

## Décisions structurantes

- 2026-11-29 — Les rôles Compound redeviennent de simples agents Claude Code : le corps de chaque `skills/<agent>-method/SKILL.md` devient celui de `agents/<agent>.md`, par copie, sans réécriture ; les fichiers annexes se lisent à la demande par `${CLAUDE_PLUGIN_ROOT}/...` (Nicolas). Pourquoi : il ne travaille que sur des agents Claude Code ; un autre moteur sera traité le jour où il le sera.
- 2026-11-29 — Renverse la décision du 2026-11-17 de `features/__done/compound-plugins-epic/compound-plugins.epic.md` (« la méthode de chaque rôle vit dans une skill ; l'agent devient mince … les skills serviront plus tard à un autre moteur ») et l'amendement du 2026-11-18 (nom `<agent>-method`, chargement par l'outil Skill, devenu sans objet). Le motif n'a aucune trace en amont (ni brainstorm, ni OQ, ni ligne de registre) : introduit par le commit 3d4a52c dans `~/.claude` pendant une restructuration d'épique (Nicolas). L'épique archivée n'est pas modifiée.
- 2026-11-29 — Restent des skills celles que plusieurs agents partagent (relevant-oq, open-question, boundaries, deslop, code-comments, commit, schematic, frontmatter) et celles de session (start, compound-routine, brainstorm, interactive : un agent ne dialogue pas avec Nicolas). `fix-loop.md`, lu par fixman et par le Boss, passe aux références de `compound-routine` (Nicolas). Corrigé le 2026-11-30 : `checker` ne reste pas un skill, il devient l'agent checkbot (agent-levels).
- 2026-11-29 — Aucun nouvel agent : `boss prepare` et `boss roadmap` sont supprimés avec leurs références (`prepare.md`, `roadmap.md`), sans renvoi. `atw.md`, `stop-list.md`, `decision-register.md` et `replay.md`, lus à chaque run atw ou courts, sont intégrés à l'agent Boss (Nicolas).
- 2026-11-29 — Les noms `roadmap.yaml`, `compound.yaml` et `rooftop.yaml` disparaissent du plugin vivant. La porte `harness check boundaries` ne lit plus aucun fichier de configuration : chaque bloc Boundaries, module et app compris, porte une ligne `Path :`. Corrige l'échec `roadmap.yaml missing` qui empêchait la porte de passer sur tout dépôt (Nicolas).
- 2026-11-29 — La clé `module` du frontmatter est supprimée (schéma Go, epicman, gabarit, glossaire, headers, skill boundaries). Elle reviendra plus tard, strictement facultative, quand Rooftop en aura besoin. `dependsOn` reste (Nicolas).
- 2026-11-29 — L'exécutable Go est renommé `rbc` (`go/cmd/rbc`, `go/bin/rbc-*`, `hooks/hooks.json`, la prose), dans le travail `rbc-prefix` (Nicolas).
- 2026-11-29 — Le préfixe du plugin `rb-compound` devient `rbc` (agents `rbc:boss`, `rbc:storyman`…). Aucune lecture double du préfixe : les anciennes transcriptions, l'historique de runs et les données de baseline sous l'ancien préfixe ne sont pas conservées, aucun doublon porté. Le nom du dépôt et la marketplace `robusta-build` restent (Nicolas).
- 2026-11-30 — Les motifs de permission `Bash(.../rb-compound harness *)` et `bulker *` ne suivent pas les corps copiés : ils appartenaient aux `allowed-tools` des skills de méthode. `boss` et `bulkman` dépendent des réglages de permission de Nicolas (livré par methods-into-agents, 376945e).
- 2026-11-29 — Accepté : dépendre du comportement de Claude Code pour la substitution de `${CLAUDE_PLUGIN_ROOT}` d'une mise à jour à l'autre. La sonde a été faite avec `--plugin-dir` ; la première livraison la refait sur le plugin installé (Nicolas).
- 2026-11-29 — Ordre : audit, suppressions, méthodes dans les agents, préfixe, réduction. Un commit par item mécanique, le déplacement avant le renommage, aucune autre branche ouverte pendant les deux (Nicolas).
- 2026-11-29 — La réduction du Boss vise moins que l'ancien agent (7 574 mots) ; ce que le Go garantit se réduit à l'appel de la commande ; la section Delivery ne se lit qu'avec `deliver` (Nicolas). La partie revue est remplacée par la décision du 2026-11-30 sur la revue dans la boucle de tddman.
- 2026-11-30 — Delivery avec `tidy run`, Pull request et auto-merge, et Merge gate quittent le corps du Boss pour `references/boss/delivery.md`, lu seulement quand `harness read` montre `delivery.branch`, posé par `deliver`. Un run atw sans `deliver` ne lance pas `tidy run`. Précise la décision du 2026-11-29 sur Delivery (D15, `lgtm (boss atw)`) ; la partie revue de D15 est remplacée par la décision suivante. La contradiction `Status:` est portée par boss-reduction (AC-BOSSREDUCTION-4).
- 2026-11-30 — La revue passe dans la boucle de tddman, story par story : checkbot (contrôles statiques : build, lint, formatage, tests) puis reviewbot (revue qualitative), chacun dans un contexte neuf ; tddman discute la réponse de reviewbot au lieu de l'appliquer comme un ordre. Aucune revue au moment de `deliver` (trop cher, la revue serait faite deux fois), aucune revue en CI de notre fait ; l'utilisateur lance un bot à la main s'il le veut (Nicolas). Remplace la partie revue de D15 et de la décision précédente. Porté par [tdd-review-loop](tdd-review-loop/tdd-review-loop.story.md).
- 2026-11-29 — Les fichiers annexes lus à la demande vivent dans `references/<agent>/` à la racine du plugin, hors de `agents/` et de `skills/` ; la première livraison vérifie qu'ils ne sont pas chargés comme agents (Nicolas, lgtm).
- 2026-11-29 — Le Boss ne démarre pas quand le working directory n'est pas propre. Règle déterministe : une vérification Go du harnais, appelée avant la Phase 1, pas de la prose ; un arbre sale est un refus, rien n'est écrit. Remplace ce que faisait `boss prepare` (commiter les documents modifiés à la main) et renverse la phrase actuelle du Boss « a dirty working tree is fine » (Nicolas). Porté par drop-roadmap-prepare.
- 2026-11-29 — Arbre propre : seuls les fichiers suivis modifiés ou indexés comptent, les fichiers non suivis sont ignorés (lgtm). Le Boss stage par chemin explicite ; un dossier non suivi d'un autre travail ne bloque pas. Contrepartie : un fichier non suivi peut finir dans un run sans avoir été vu. Ancienne OQ-AGENTITERATION-5.
- 2026-11-29 — Le total de référence du Boss est 12 737 mots (`SKILL.md` et ses six références, lus dans l'arbre commité) ; les 12 795 du Contexte ne se reproduisent pas depuis l'arbre. La cible de boss-reduction se mesure sur 12 737 (audit-boss).
- 2026-11-30 — Trois niveaux d'agents, lus au suffixe : boss ; *man, appelés par le développeur ; *bot, lancés par un *man ou le boss dans un contexte neuf, appelables à la main. codeman, doneman et reviewman deviennent codebot, donebot et reviewbot ; le skill `checker` disparaît, son corps devient l'agent checkbot, et un agent sans l'outil Agent rend l'appel checkbot à celui qui l'a lancé (OQ-AGENTLEVELS-3) ; aucun alias des anciens noms, `features/` inchangé (Nicolas). Porté par [agent-levels](agent-levels/agent-levels.story.md).
- 2026-11-30 — L'agent archiman est supprimé, dans sa propre story, drop-archiman ; les fichiers `*.archi.md` ne sont plus tenus par personne (Nicolas, OQ-AGENTLEVELS-1 et 2).
- 2026-11-30 — La porte `harness check boundaries` et les lignes `Mode :`, `Path :` et `— unchanged` des epics disparaissent : prématurées. Le chapitre `## Boundaries` et la notation du skill `boundaries` restent ; la boucle de correction tourne toujours en atw, le motif 5 réduit à une correction qui exige de changer le code d'une autre epic. L'idée revient plus tard depuis `features/__future/boundaries-gate/`. Remplace la partie `Path :` de la décision du 2026-11-29 sur la porte (Nicolas). Porté par [remove-boundaries-gate](remove-boundaries-gate/remove-boundaries-gate.story.md).
- 2026-11-30 — tddman lance lui-même checkbot puis reviewbot par l'outil Agent et porte la discussion ; `claude -p --agent` seulement si l'outil Agent manque ; la borne de deux relances du boss reste intacte. reviewbot ne lit que la story, son design et le diff, jamais le compte rendu de tddman ; une objection sans preuve est ignorée ; une objection maintenue après la seconde réponse de tddman devient une RLOQ du design, tranchée par le boss en atw. `harness check verdict`, `harness verdict write`, `harness check report` et `settings.review` sont supprimés. Porté par tdd-review-loop.
- 2026-11-30 — En atw, une story arrêtée au motif 7 avec checker vert est soumise SUBMITTED avec une entrée de fix ouverte, et le run continue ; les motifs 1 à 6 arrêtent comme avant. Un fix ouvert qui nomme une story bloque son DONE ; `deliver` sur une epic qui porte un fix ouvert ne soumet pas l'epic et ne merge pas la pull request, sauf merge manuel de Nicolas (OQ-SUBMITFIX-4). Renverse « An open fix does not block » de storyman, epicman et doneman (Nicolas). Porté par [submit-with-fix](submit-with-fix/submit-with-fix.story.md).
- 2026-11-30 — Une seule Definition of Done, commune à toutes les stories, dans `agents/doneman.md` §Finished and tested ; storyman done et epicman done la lisent sans la recopier. La story ne porte que ses Acceptance Criteria ; le submit se fonde sur les AC (Nicolas). Porté par [definition-of-done](definition-of-done/definition-of-done.story.md).
- 2026-11-30 — Les batchs disparaissent de Compound, sans alias : une story part quand les stories de son `dependsOn` (clé ajoutée au frontmatter des stories) sont SUBMITTED ou DONE ; un arrêt ne touche que la story et ses dépendantes ; entre stories indépendantes, l'ordre de À faire. La cible du run (l'epic, ou la story) identifie le run pour la reprise ; le fichier d'état garde par story son statut (en cours, soumise, arrêtée avec son motif, sautée) ; un `harness write` sur la même cible reprend, sur une autre il remplace (OQ-DROPBATCHES-4). La clé `grain` des fix est supprimée : un seul document `<owner>.fix.md`, un bug complexe devient une story (Nicolas). Porté par [drop-batches](drop-batches/drop-batches.story.md), livré en dernier dans le run qui l'implémente.

- 2026-12-01 — Livré par definition-of-done (77039ff) : la Definition of Done vit dans `agents/donebot.md` §1 (anciennement doneman §Finished and tested) ; la story ne porte que ses Acceptance Criteria.
- 2026-12-01 — Livré par submit-with-fix (b0a987d) : un fix ouvert bloque le DONE de la story et la porte de merge (`fix: open <key>`) ; la soumission avec fix ouvert au motif 7 ne vaut qu'en atw.
- 2026-12-01 — Livré par tdd-review-loop (da41eb6) : la revue vit dans la boucle de tddman ; `harness check verdict`, `harness verdict write`, `harness check report` et `settings.review` n'existent plus.
- 2026-11-30 — Livré par remove-boundaries-gate (96d29e2) : la recherche d'epic du harnais vit dans `go/internal/harness/epic.go` ; le motif d'arrêt 5 ne vaut plus que pour une correction qui exige de changer le code d'une autre epic.
- 2026-11-30 — wkman devient wkbot dans agent-levels, avec codebot, donebot et reviewbot ; aucun alias de l'ancien nom (lgtm boss atw, D21). Réf : Gap-AGENTLEVELS-1
- 2026-11-30 — La liste des agents du Boss gagne codebot et checkbot, jamais donebot ; `storyman done` lance donebot et checkbot ; tddman lance checkbot et reviewbot (D22). Réf : OQ-AGENTLEVELS-2
- 2026-11-30 — Le glossaire garde une entrée « archi file » reformulée : `*.archi.md`, un résumé soigné à côté du code que plus aucun agent ne tient ; l'entrée n'est pas supprimée (D24, lgtm boss atw). Réf : Gap-DROPARCHIMAN-1
- 2026-12-01 — `epicman done` lit `Checkbot: green <sha>` dans son prompt, comme donebot, et sinon rend `Launch: rbc:checkbot after <paths>` à son appelant ; epicman ne gagne pas l'outil Agent (D35, lgtm boss atw). Réf : Gap-DEFINITIONDONE-1
- 2026-12-01 — `harness stop --story <story> --motive <n> --detail <text>` tient un arrêt par story ; le Boss lit `dependsOn`, le Go le valide et tient l'état par story (lgtm bsman). Change la forme de `harness stop` dans les Boundaries de drop-batches ; les batchs de cette epic ne sont pas migrés ici, drop-batches les migre lui-même à l'implémentation, en dernier. Réf : OQ-DROPBATCHES-5
- 2026-12-02 — Le `dependsOn` d'une epic accepte aussi des slugs de story, résolus comme le `dependsOn` d'une story ; la règle d'écriture à deux éléments est dans `agents/epicman.md` (Nicolas). Livré par epic-story-deps (843782d).
- 2026-12-06 — Livré par boss-update (b223d21) : boss appelle `rbc bulker resolve --if-exists` directement au début de chaque run, sans lancer bulkman ; la réponse d'un bulk compte dès le run suivant sans `bulkman resolve` de l'utilisateur ; `harness check clean --target` tolère les documents Compound de la cible, et le commit update les inclut même sans réponse. Précise la décision du 2026-11-29 sur l'arbre propre (seuls les documents de la cible sont tolérés). `go/go.archi.md` reste à revoir.
- 2026-12-06 — Livré par boss-prepare (a59e10a) : `boss prepare [<cible>]` commite les documents Compound en attente, un commit par propriétaire, sur la branche courante (ni stash, ni checkout, ni reset) ; le classement est fait par le Go (`harness check clean --classify`), pas par la prose ; avec une cible, il lance `boss update` dessus et rapporte chaque epic. Le nom `prepare` revient avec ce seul sens, distinct de l'ancien `prepare` roadmap supprimé par drop-roadmap-prepare (Nicolas).

## Hors scope

- Un autre moteur que Claude Code (Mistral, agent local) : traité le jour où il l'est.
- Les documents sous `__done` : ni renommés, ni corrigés.
- La lecture double des deux préfixes, et la conservation des anciennes transcriptions, de l'historique de runs et des baselines.
- Le nom du dépôt et la marketplace `robusta-build`.
- La clé `module` et tout fichier de configuration (Rooftop, paliers de modèles) : ils reviendront, strictement facultatifs, quand Rooftop en aura besoin.
- Un remplaçant de `boss prepare` et `boss roadmap` : aucun agent, aucun renvoi.
