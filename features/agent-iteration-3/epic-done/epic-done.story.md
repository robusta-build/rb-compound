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

Aucun agent nouveau; epicman n'a pas l'outil Agent et rend un appel `Launch:` comme pour checkbot.

## Acceptance Criteria

- AC-EPICDONE-1 : Given un epic dont les stories SUBMITTED passent la Definition of Done, When `rbc:epicman done <epic>` est lancé, Then elles passent à DONE et un seul appel `rbc:donebot <epic>` est rendu pour archiver les stories de l'epic, chacune avec son brainstorm et son design file, puis l'epic, sans `storyman done` par story.
- AC-EPICDONE-2 : Given un epic dont toutes les stories sont déjà dans `__done/` ou `__cancelled/` et dont le To do est vide, When `rbc:epicman done <epic>` est lancé, Then l'epic est rangé dans `features/__done/<epic>/` alors qu'aucune story n'est à archiver.
- AC-EPICDONE-3 : Given un epic qui garde une story ni DONE ni cancelled, When `done` est demandé, Then les stories terminées sont archivées, l'epic reste en place et le rapport nomme les stories qui le retiennent.
- AC-EPICDONE-4 : Given un epic archivé, When on lit le projet, Then les chemins sont réécrits, les documents `*.fix.md` sont rangés avec lui et son `<epic>.bulk.md` est supprimé, comme pour l'archivage d'aujourd'hui.
- AC-EPICDONE-5 : Given les cas limites, When ils sont rejoués, Then une story refusée par un fix ouvert reste SUBMITTED et retient l'epic; `Checkbot: green <sha>` absent ou périmé donne un seul `Launch: rbc:checkbot after <paths>` pour tout l'epic; `rbc:storyman done <feature>` sur une story seule archive toujours son epic quand il devient complet; un epic déjà archivé ne change rien.
- AC-EPICDONE-6 : Given une story ou un epic au statut `cancelled`, When l'archivage tourne, Then la story cancelled compte comme terminée pour l'epic, et la story ou l'epic cancelled est déplacé dans `__cancelled/`, répertoire créé seulement quand il y a quelque chose à y mettre.

## Boundaries

Aucune API publique touchée. Prose des agents `epicman`, `storyman` et `donebot`, de la routine et du README. Le statut `cancelled` (stories et epics) s'ajoute au jeu de statuts validé par `rbc frontmatter` (`go/internal/frontmatter/schema.go`) : ce seul code Go change.

## Open Questions & Gaps

- OQ-EPICDONE-4 : Quelle commande fait passer une story ou un epic à `cancelled`, et l'archive-t-elle aussitôt dans `__cancelled/` ?
- Proposition : `rbc:epicman cancel <epic | story>` écrit `cancelled` et rend `Launch: rbc:donebot` qui déplace vers `__cancelled/`.
- Rationale : la réponse à OQ-EPICDONE-2 fixe le statut et le répertoire mais nomme aucun déclencheur.
- Rloq: true
- Answer:

## Documentation updates

- change §Mode 4 `rbc:epicman done <epic>` in `agents/epicman.md` — why: l'archivage n'est plus laissé à `storyman done`, il rend `Launch: rbc:donebot <epic>`
- change §3 Archive an epic in `agents/donebot.md` — why: l'epic est une cible directe, plus seulement une suite d'archivage de story; stories archivées avec brainstorm et design; `__cancelled/`
- change `go/internal/frontmatter/schema.go` et la doc du frontmatter — why: statut `cancelled` pour stories et epics
- change §Routine étape 8 in `skills/compound-routine/SKILL.md` — why: décrire done par epic comme archivant stories et epic
- change la section done du `README.md` — why: même description, par story et par epic

## Dependencies

Aucune.
