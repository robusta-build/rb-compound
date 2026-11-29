---
lastUpdate: '2026-11-29'
reintegration: '2026-11-29'
feature: drop-roadmap-prepare
infix: DROPROADMAP
status: SUBMITTED
statusDate: '2026-11-29'
commit: '3815651'
---
# Story : Supprimer boss prepare, boss roadmap et les fichiers de configuration, exiger un arbre propre

## Story

En tant que Nicolas, je veux que `boss prepare`, `boss roadmap`, les noms `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` et la clé `module` disparaissent du plugin vivant, que la porte boundaries ne lise que les lignes `Path :`, et que le Boss refuse de démarrer sur un arbre sale, afin d'alléger le texte que `methods-into-agents` déplacera, de rendre la porte franchissable sur tout dépôt, et de remplacer par une règle déterministe ce que `boss prepare` commitait à la main.

## Contexte & objectif

Le rapport [audit-boss.report.md](../audit-boss/audit-boss.report.md) relevait 2 894 mots de prose à part (`boss prepare`, `boss roadmap`) et une porte boundaries qui échouait sur `roadmap.yaml missing` sur tout dépôt. Le Boss acceptait un arbre sale ; une vérification Go le refuse désormais.

## Livré

### Exigences

- R-DROPROADMAP-01 : `CheckBoundaries` reads the epic and git, never a file of the repository root nor the merge-base's `roadmap.yaml`; `readRoadmap`, `parseRoadmap`, `roadmapModule`, `ownerOf`, `newModuleFailures`, `manifestNames` and the `--diff-filter=A` listing leave.
- R-DROPROADMAP-02 : every block needs a `Path :` line whatever its kind; a module or app block without one fails `NoPath`, subject its head line. `EpicBoundary.Kind`, `EpicBoundary.Name` and `moduleZoom()` leave.
- R-DROPROADMAP-03 : conflicting modes across blocks are keyed by cleaned path only.
- R-DROPROADMAP-04 : a touched file is judged by the longest cleaned path containing it; under no path it is ignored; under a `read-only` path it fails `ReadOnlyTouched`, subject that path.
- R-DROPROADMAP-05 : the reasons `RoadmapMissing`, `RoadmapUnreadable`, `UnknownModule`, `NewModule` and `UndeclaredTouched` leave, with their tests.
- R-DROPROADMAP-06 : `internal/harness` imports no YAML package; the import guard of `state_test.go` allows `internal/frontmatter` only.
- R-DROPROADMAP-07 : the kept tests of `boundaries_test.go`, `review_test.go` and `cmd/rb-compound/harness_test.go` run on fixtures without `roadmap.yaml`, every block with a `Path :` line; the review expectations `boundaries: roadmap.yaml missing` become the line the new gate prints for the same fixture.
- R-DROPROADMAP-21 : `CheckClean(dir)` returns the tracked paths modified, staged, deleted, renamed (both sides) or unmerged, each once, sorted, relative to the worktree root.
- R-DROPROADMAP-22 : untracked and ignored files are never listed.
- R-DROPROADMAP-23 : `CheckClean` writes nothing, the index included.
- R-DROPROADMAP-24 : outside a repository it returns `ErrNotRepository`.
- R-DROPROADMAP-25 : `harness check clean` prints the paths, exit 0 or 1; any argument, a non-repository or a git failure is exit 5 with one stderr line; `checkUsage` lists it.
- R-DROPROADMAP-26 : `harness check tree` keeps its name, arguments and output.
- R-DROPROADMAP-27 : the binaries of `go/bin/` are rebuilt in the Go commit.
- R-DROPROADMAP-41 : `module` leaves `keys` (14 keys, the `Keys` comment says so) and the optional keys of an epic; `dependsOn` stays.
- R-DROPROADMAP-42 : an epic carrying `module:` gets the `unknown-key` warning from `frontmatter check`; no file is rewritten.
- R-DROPROADMAP-43 : the bold marker `Module` leaves `markerKeys`: `frontmatter migrate` leaves a `**Module :**` line as body text: migrating it would write a key the check flags as unknown.
- R-DROPROADMAP-44 : the frontmatter tests drop `module` from the expected key list, the epic presence table and the marker table.
- R-DROPROADMAP-61 : the Boss runs `harness check clean` as the first command of every run in every mode, before `harness write`, Pick and Phase 1, and answers exit 1 and 5 as the `boss-method` block says. One place states it, at the head of Phase 1; the atw and pmf launch lines refer to it.
- R-DROPROADMAP-62 : Phase 1 step 5, "A dirty working tree is fine: boss stages by explicit path and never stashes.", leaves; the sentence on a switch that fails on a conflict stays. The project root holds `features/` or `CLAUDE.md`.
- R-DROPROADMAP-63 : `boss prepare` and `boss roadmap` leave §Input (syntax, examples, REJECT lines), the opening exception, §Pipeline Overview, Phase 1 and 2 (read-only pass, refusals, `nothing to prepare`), §References and §pmf; `references/prepare.md` and `references/roadmap.md` are deleted. No replacement command is named.
- R-DROPROADMAP-64 : `references/atw.md` §Scope drops `boss prepare` and `boss roadmap`; `agents/boss.md` description drops both commands.
- R-DROPROADMAP-65 : `skills/compound-routine/SKILL.md` §boss launches `boss <target>` and `boss atw <target>` only.
- R-DROPROADMAP-66 : `skills/fixman-method/references/fix-loop.md` drops "A repository without `roadmap.yaml` fails the gate there too."
- R-DROPROADMAP-67 : `skills/epicman-method/SKILL.md` and `skills/storyman-method/SKILL.md` each say once, where pending entries are described, that the human answers in the document, commits, then relaunches the Boss, which refuses a dirty tree.
- R-DROPROADMAP-81 : `skills/epicman-method/SKILL.md`: steps 4 and 6 write `dependsOn` only; §Module and dependencies becomes §Dependencies, without the `module` bullet, the main-module rule and the `roadmap.yaml` guarantees; the report block keeps the two dependency lines under `Dependencies:` (`Dépendances :`); the Boundaries paragraph requires `Path :` on every block, module and app included.
- R-DROPROADMAP-82 : `skills/epicman-method/assets/epic.template.md` drops the `module` key and its explanation, and requires `Path :` on every block.
- R-DROPROADMAP-83 : `skills/boundaries/SKILL.md`: the module entry no longer refers to `roadmap.yaml`; `Path :` is required on every block.
- R-DROPROADMAP-84 : `skills/compound-routine/references/ubiquitous-language.md` deletes the `roadmap.yaml` entry and rewrites the epic and module entries without `roadmap.yaml`, `boss roadmap` or the kinds it listed; the word module stays.
- R-DROPROADMAP-85 : `skills/compound-routine/references/headers.md` deletes `moduleOmitted` and renames `moduleBlock` to `dependsBlock` (`Dépendances :` | `Dependencies:`); `skills/compound-routine/references/frontmatter.md` drops `module` from the one-line keys, the epic optional keys and the key order.
- R-DROPROADMAP-86 : `features/harness/harness.epic.md`: the `compound.yaml` item of To do moves to Hors scope with a link to agent-iteration; the Boundaries sentence on the absent `roadmap.yaml` leaves; the dated decisions stay, outside the search of AC-DROPROADMAP-4.
- R-DROPROADMAP-87 : the search of AC-DROPROADMAP-4 for `boss prepare`, `boss roadmap`, `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` returns nothing over `agents/`, `skills/`, `go/`, `hooks/`, `README.md`, `rb-compound.archi.md` and `features/harness/harness.epic.md` outside its dated decisions; the rest of `features/harness/` stays as it is. Split per the [story §Documentation updates](./drop-roadmap-prepare.story.md#documentation-updates): docman writes `README.md`, `rb-compound.archi.md` and the Go READMEs and archi files after the code; the prose files of R-64 and R-81 to R-86 are codeman's, docman only checks them.

### Critères d'acceptation

- AC-DROPROADMAP-1 : Given un dépôt sans `roadmap.yaml` et une épique dont chaque bloc Boundaries, module et app compris, porte une ligne `Path :`, When la porte boundaries tourne, Then elle ne lit aucun fichier de configuration et son verdict ne dépend que du diff et des lignes `Path :` ; un fichier touché sous aucun `Path :` (un document de `features/`, le README racine) est ignoré, seul un fichier touché sous un `Path :` en lecture seule échoue.
- AC-DROPROADMAP-2 : Given un bloc Boundaries sans ligne `Path :`, y compris un bloc module ou app d'une épique écrite avant cette story, When la porte tourne, Then elle échoue sur ce bloc, nommé, comme elle le fait aujourd'hui pour un chemin absent.
- AC-DROPROADMAP-3 : Given deux blocs dont les `Path :` sont imbriqués avec des modes différents (`go` en lecture seule, `go/internal/harness` modifiable) ou un nouveau dossier avec son manifeste de build ajouté par le lot, When un fichier du dossier intérieur est touché ou que le dossier apparaît, Then le chemin le plus long décide et la porte ne signale rien sur le nouveau dossier : seule une ligne `Path :` déclare un dossier.
- AC-DROPROADMAP-4 : Given le plugin vivant (`agents/`, `skills/`, `go/`, `hooks/`, `README.md`, `rb-compound.archi.md`, et dans `features/harness/` le seul `harness.epic.md` hors de ses décisions datées), When on cherche `boss prepare`, `boss roadmap`, `roadmap.yaml`, `compound.yaml` et `rooftop.yaml`, Then il n'y a aucune occurrence, `prepare.md` et `roadmap.md` n'existent plus, et les prose d'epicman et de storyman décrivent l'étape humaine « répondre, committer, relancer » sans commande de remplacement. L'épique `agent-iteration`, ce brainstorm, le rapport d'audit, les stories SUBMITTED, `decisions-and-questions.md`, `__done`, le reste de `features/harness/` (`plan-action-boss.md`, documents des stories SUBMITTED) et les décisions datées de `harness.epic.md` sont exclus de la recherche et restent tels quels.
- AC-DROPROADMAP-5 : Given le schéma frontmatter, epicman, le gabarit d'épique, le glossaire, `headers.md` et la skill boundaries, When on les lit, Then la clé frontmatter `module`, `moduleOmitted` et les phrases qui déduisent un module de `roadmap.yaml` n'y figurent plus (le mot `module` reste dans le vocabulaire) ; `dependsOn` reste ; un document d'un autre projet qui porte encore `module:` est signalé par `frontmatter check` comme clé inconnue, sans être réécrit.
- AC-DROPROADMAP-6 : Given un fichier suivi modifié, indexé, supprimé ou en conflit de fusion, ou un run arrêté en cours d'étape qui l'a laissé, ou une réponse saisie dans un document suivi, When le Boss démarre, Then `harness check clean` échoue, le Boss refuse avant `harness write` et avant la Phase 1 en listant chaque chemin une fois, rien n'est écrit et rien n'est repris : l'utilisateur committe ou annule, puis relance. Given un arbre dont seuls des fichiers non suivis ou exclus par `info/exclude` diffèrent (dossier d'un autre travail, fichier d'état), Then la vérification passe. Given un dossier qui n'est pas un dépôt git, Then l'appel est invalide (exit 5).
- AC-DROPROADMAP-7 : Given les restes de l'ancien comportement, When on relit le code et la prose, Then la phrase « A dirty working tree is fine » a disparu de `skills/boss-method/SKILL.md` ; `harness check tree` compare toujours deux commits et la nouvelle vérification porte un autre nom ; les raisons `RoadmapMissing`, `RoadmapUnreadable`, `UnknownModule`, `NewModule`, `UndeclaredTouched`, la lecture YAML et leurs tests sont supprimés ; l'item `compound.yaml` de `features/harness/harness.epic.md` passe en Hors scope avec renvoi à agent-iteration.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` / skill `boss`  ──CLI──→  package `go`  [modified]
```

### CLI API of package `go` — modified

Mode : modifiable-by-this-epic
Path : go

Client code: le Boss, avant la Phase 1.

```
rb-compound harness check boundaries --epic <path> --base <ref>
  // lit les lignes `Path :` seules ; plus de roadmap.yaml, exit 0 | 1 une ligne par fait | 5 appel invalide

rb-compound harness check clean
  // nouveau ; refuse un arbre dont un fichier suivi est modifié ou indexé, les non suivis sont ignorés
  // stdout : un chemin par ligne ; exit 0 propre | 1 sale | 5 appel invalide ; n'écrit rien
```

La clé `module` quitte le schéma frontmatter (`go/internal/frontmatter`), sans nouvelle API.

## Décisions

- 2026-11-29 — La nouvelle vérification s'appelle `harness check clean` : `harness check tree` existe et compare deux commits. Why: deux commandes de même nom ne se distinguent pas dans la prose du Boss. Ref: OQ-AGENTITERATION-5.
- 2026-11-29 — Seuls les fichiers suivis modifiés ou indexés comptent ; les fichiers non suivis sont ignorés. Why: le Boss stage par chemin explicite, un dossier non suivi d'un autre travail ne doit pas bloquer. Ref: OQ-AGENTITERATION-5.
- 2026-11-29 — Un fichier touché sous aucun `Path :` est ignoré ; seul un fichier sous un `Path :` en lecture seule échoue, `UndeclaredTouched` part avec son test. Why: toute épique touche `features/`, le README et le glossaire, échouer sur ces fichiers ferait échouer chaque run. Ref: Gap-DROPROADMAP-1.
- 2026-11-29 — Dans `features/harness/`, la recherche des noms retirés ne couvre que `harness.epic.md`, hors de ses décisions datées. Why: les documents des stories SUBMITTED et les décisions datées sont de l'historique ; seul l'item `compound.yaml` ouvert bouge. Ref: Gap-DROPROADMAP-2.

## Documentation updates

- modifié la porte boundaries et la liste des vérifications dans `go/internal/harness/README.md` et `harness.archi.md`
- modifié `go/go.archi.md`, `go/cmd/rb-compound/rb-compound.archi.md` et `go/internal/frontmatter/frontmatter.archi.md` (14 clés)
- modifié `README.md` et `rb-compound.archi.md` : `boss prepare` et `boss roadmap` n'existent plus
- modifié `skills/compound-routine/references/frontmatter.md` et `headers.md` : clé `module` et marqueur retirés
- vérifié à jour : `ubiquitous-language.md`, `skills/boundaries/SKILL.md`, `skills/epicman-method/SKILL.md` et son gabarit, `agents/boss.md`, `features/harness/harness.epic.md`

## Dependencies

- Dep 1 : `methods-into-agents` attend cette story (mêmes fichiers, moins de texte à déplacer).
