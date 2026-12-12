---
feature: epic-done
epic: agent-iteration-3
infix: EPICDONE
status: ACTIVE
resolved: '2026-12-12'
---
# Story : `epic done` termine l'epic lui-même

## Story

En tant que Nicolas, je veux que `rbc:epicman done <epic>` mène l'epic jusqu'à son archivage afin de ne plus lancer un `storyman done` par story pour qu'un epic termine dans `features/__done/`.

## Contexte & objectif

Aujourd'hui `rbc:epicman done <epic>` passe les stories SUBMITTED à DONE et écrit `done` sur leurs lignes d'epic, puis laisse l'archivage à `rbc:storyman done <feature>`. `rbc:donebot` ne range un epic qu'« après l'archivage d'une story », quand toutes les stories sont dans `__done/` et que le To do est vide.

Conséquences observées : `features/agent-iteration` garde 17 stories DONE jamais archivées, car il fallait un `storyman done` par story; `features/agent-iteration-2` a toutes ses stories dans `__done/` et un To do vide, mais rien ne range l'epic puisqu'aucune story ne reste à archiver.

Le but : demander `done` sur un epic termine l'epic, sans lier son archivage à celui d'une story. Décisions : un seul appel `rbc:donebot <epic>` archive les stories terminées puis l'epic, et archiver une story range aussi son brainstorm et son design file; `donebot` reçoit l'epic comme cible directe; un epic qui garde une story ni DONE ni cancelled reste en place. Le statut `cancelled` existe pour les stories et les epics et compte comme terminé pour l'archivage de l'epic.

Annuler : `rbc:storyman cancel <story>` et `rbc:epicman cancel <epic>`, jamais boss. `storyman cancel` écrit `cancelled` et lance donebot, qui déplace la story dans `__cancelled/` avec son brainstorm et son design file, puis archive l'epic si elle devient complète. `epicman cancel` passe en `cancelled` les stories ni DONE ni cancelled et rend `Launch: rbc:donebot <epic>`. Ni checkbot ni Definition of Done : annuler n'est pas livrer. Un epic qui compte au moins une story DONE part dans `__done/`, même annulé, avec ses stories annulées; un epic sans story DONE part dans `__cancelled/`. La ligne d'epic gagne le statut `cancelled`, rangée dans Fait comme `done`.

Décisions de cadrage: un epic porte une clé optionnelle `status`, seule valeur `cancelled`, absente sinon, sans `statusDate` ni `commit`; une story `cancelled` porte `statusDate` seulement, `commit` et `branch` appartiennent au travail livré; `storyman cancel` est refusé sur une story DONE, et sur une story SUBMITTED seulement quand `epicman cancel` la balaie avec l'epic, jamais seule; une feature sans epic annulée part dans `features/__cancelled/<feature>/`; les lignes du To do d'un epic annulé sont écrites `cancelled` et rangées dans Fait avec lui.

Aucun agent nouveau; epicman n'a pas l'outil Agent et rend un appel `Launch:` comme pour checkbot.

## Acceptance Criteria

- AC-EPICDONE-1 : Given un epic dont les stories SUBMITTED passent la Definition of Done, When `rbc:epicman done <epic>` est lancé, Then elles passent à DONE et un seul appel `rbc:donebot <epic>` est rendu pour archiver les stories de l'epic, chacune avec son brainstorm et son design file, puis l'epic, sans `storyman done` par story.
- AC-EPICDONE-2 : Given un epic dont toutes les stories sont déjà dans `__done/` ou `__cancelled/` et dont le To do est vide, When `rbc:epicman done <epic>` est lancé, Then l'epic est rangé dans `features/__done/<epic>/` alors qu'aucune story n'est à archiver.
- AC-EPICDONE-3 : Given un epic qui garde une story ni DONE ni cancelled, When `done` est demandé, Then les stories terminées sont archivées, l'epic reste en place et le rapport nomme les stories qui le retiennent.
- AC-EPICDONE-4 : Given un epic archivé, When on lit le projet, Then les chemins sont réécrits, les documents `*.fix.md` sont rangés avec lui et son `<epic>.bulk.md` est supprimé, comme pour l'archivage d'aujourd'hui.
- AC-EPICDONE-5 : Given les cas limites, When ils sont rejoués, Then une story refusée par un fix ouvert reste SUBMITTED et retient l'epic; `Checkbot: green <sha>` absent ou périmé donne un seul `Launch: rbc:checkbot after <paths>` pour tout l'epic; `rbc:storyman done <feature>` sur une story seule archive toujours son epic quand il devient complet; un epic déjà archivé ne change rien; les dossiers `__future/` et `__chore/` sont ignorés et le rapport le dit; un epic dont toutes les stories sont `cancelled` et aucune DONE part dans `__cancelled/` avec le statut `cancelled`, même sans `epicman cancel`; un document `*.fix.md` d'une story annulée suit la story et reste ouvert; les liens vers une story annulée d'un epic rangé dans `__done/` pointent dans `__done/<epic>/__cancelled/`.
- AC-EPICDONE-6 : Given une story ou un epic au statut `cancelled`, When l'archivage tourne, Then la story cancelled compte comme terminée pour l'epic, et la story ou l'epic cancelled est déplacé dans `__cancelled/`, répertoire créé seulement quand il y a quelque chose à y mettre; un epic annulé qui compte une story DONE part dans `__done/` avec ses stories annulées, et une feature sans epic annulée part dans `features/__cancelled/<feature>/`.
- AC-EPICDONE-7 : Given une story ou un epic à abandonner, When `rbc:storyman cancel <story>` ou `rbc:epicman cancel <epic>` est lancé, Then le statut `cancelled` est écrit sans checkbot ni Definition of Done, `storyman cancel` est refusé sur une story DONE et sur une story SUBMITTED hors balayage d'un epic, et `epicman cancel` écrit `cancelled` sur les lignes encore au To do et les range dans Fait avec l'epic.

## Boundaries

Aucune API publique touchée. Prose des agents `epicman`, `storyman` et `donebot`, de la routine et du README. Le statut `cancelled` s'ajoute au jeu de statuts des stories validé par `rbc frontmatter` (`go/internal/frontmatter/schema.go`), avec `statusDate` seul; l'epic gagne une clé optionnelle `status`, seule valeur `cancelled`, sans `statusDate` ni `commit`.

Tout scan de `features/`, Go (`internal/bulker`, `internal/harness`) comme agents, saute `__cancelled/` comme `__done/`, sauf le parcours du frontmatter qui continue de le vérifier. Le code Go touché n'est donc plus seulement `schema.go` : les dossiers exclus du bulker et de harness (résolution de cible, recherche d'epic, `check fixes`, tolérance de `tidy`) suivent.

## Documentation updates

- create le mode `cancel` in `agents/epicman.md` et `agents/storyman.md` — why: `rbc:epicman cancel <epic>` et `rbc:storyman cancel <story>`, sans checkbot; ligne d'epic `cancelled` rangée dans Fait
- change §Mode 4 `rbc:epicman done <epic>` in `agents/epicman.md` — why: l'archivage n'est plus laissé à `storyman done`, il rend `Launch: rbc:donebot <epic>`
- change §3 Archive an epic in `agents/donebot.md` — why: l'epic est une cible directe, plus seulement une suite d'archivage de story; stories archivées avec brainstorm et design; `__cancelled/`
- change `go/internal/frontmatter/schema.go` et la doc du frontmatter — why: statut `cancelled` pour stories et epics
- change §Routine étape 8 in `skills/compound-routine/SKILL.md` — why: décrire done par epic comme archivant stories et epic
- change la section done du `README.md` — why: même description, par story et par epic
- change `skills/compound-routine/references/ubiquitous-language.md` — why: « An epic has no Status » devient faux avec la clé `status: cancelled`; ajouter `__cancelled/` et le verbe `cancel`
- change `skills/compound-routine/SKILL.md` §Agents — why: les statuts de ligne d'epic gagnent `cancelled`; `storyman cancel` lance donebot
- change `agents/boss.md` — why: boss ne lance jamais `cancel`; dossiers exclus des scans, `__cancelled/` comme `__done/`
- change §The index de `agents/epicman.md` — why: dérivation du statut de ligne et contenu de Done avec `cancelled`
- change `go/internal/frontmatter/frontmatter.archi.md` — why: statuts `cancelled` de la story et de l'epic, parcours qui vérifie encore `__cancelled/`

## Dependencies

Aucune.
