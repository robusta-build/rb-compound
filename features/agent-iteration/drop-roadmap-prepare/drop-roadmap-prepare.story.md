---
lastUpdate: '2026-11-29'
reintegration: '2026-11-29'
feature: drop-roadmap-prepare
infix: DROPROADMAP
status: ACTIVE
---
# Story : Supprimer boss prepare, boss roadmap et les fichiers de configuration, exiger un arbre propre

## Story

En tant que Nicolas, je veux que `boss prepare`, `boss roadmap`, les noms `roadmap.yaml`, `compound.yaml`, `rooftop.yaml` et la clé `module` disparaissent du plugin vivant, que la porte boundaries ne lise que les lignes `Path :`, et que le Boss refuse de démarrer sur un arbre sale, afin d'alléger le texte que `methods-into-agents` déplacera, de rendre la porte franchissable sur tout dépôt, et de remplacer par une règle déterministe ce que `boss prepare` commitait à la main.

## Contexte & objectif

Le rapport [audit-boss.report.md](../audit-boss/audit-boss.report.md) classe 2 894 mots de prose à part (`prepare.md` 1 781, `roadmap.md` 641, sections de `SKILL.md`) et relève une contradiction : `harness check boundaries` échoue sur `roadmap.yaml missing` (exit 1) dès que le fichier est absent, et la boucle de correction lit cet exit comme le motif d'arrêt 5. La porte ne passe sur aucun dépôt. Aucun projet n'a de `roadmap.yaml`.

Le Boss accepte aujourd'hui un arbre sale (« boss stages by explicit path and never stashes »). `boss prepare` commitait les documents modifiés avant le run ; sans lui, une vérification Go refuse le démarrage.

Partie Go (porte, schéma frontmatter, nouvelle vérification) : test d'abord, `rb-compound:tddman`. Partie prose : `rb-compound:codeman`. Les décisions sont dans l'épique et dans le brainstorm.

## Critères d'acceptation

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

Docman écrit après le code :

- change la porte boundaries et la liste des vérifications dans `go/internal/harness/README.md` et `harness.archi.md` — why: plus de `roadmap.yaml`, nouvelle vérification d'arbre propre.
- change `go/go.archi.md` — why: le module ne lit plus `roadmap.yaml`, nouvelle commande `harness check clean`.
- change `go/cmd/rb-compound/rb-compound.archi.md` — why: l'API CLI gagne `harness check clean`, la porte boundaries ne lit que l'épique et git.
- change `go/internal/frontmatter/frontmatter.archi.md` — why: la clé `module` quitte le schéma, 14 clés.
- change `README.md` et `rb-compound.archi.md` — why: `boss prepare` et `boss roadmap` n'existent plus.

Changés par l'implémentation (codeman, partie prose), docman vérifie seulement qu'ils sont à jour :

- `skills/compound-routine/references/ubiquitous-language.md` et `headers.md` — entrées roadmap.yaml, module et moduleOmitted retirées.
- `skills/boundaries/SKILL.md` — le module ne se localise plus par `roadmap.yaml`.
- `skills/epicman-method/SKILL.md` et son gabarit `assets/epic.template.md` — `Path :` exigé pour tout bloc, module et app compris.
- `agents/boss.md` — la description nomme encore les deux commandes.
- `features/harness/harness.epic.md` — l'item `compound.yaml` passe en Hors scope.

## Dependencies

- Dep 1 : `methods-into-agents` attend cette story (mêmes fichiers, moins de texte à déplacer).
