---
feature: epic-done
epic: agent-iteration-3
infix: EPICDONE
status: ACTIVE
---
# Story : `epic done` termine l'epic lui-même

## Story

En tant que Nicolas, je veux que `rbc:epicman done <epic>` mène l'epic jusqu'à son archivage afin de ne plus lancer un `storyman done` par story pour qu'un epic termine dans `features/__done/`.

## Contexte & objectif

Aujourd'hui `rbc:epicman done <epic>` passe les stories SUBMITTED à DONE et écrit `done` sur leurs lignes d'epic, puis laisse l'archivage à `rbc:storyman done <feature>`. `rbc:donebot` ne range un epic qu'« après l'archivage d'une story », quand toutes les stories sont dans `__done/` et que le To do est vide.

Conséquences observées : `features/agent-iteration` garde 17 stories DONE jamais archivées, car il fallait un `storyman done` par story; `features/agent-iteration-2` a toutes ses stories dans `__done/` et un To do vide, mais rien ne range l'epic puisqu'aucune story ne reste à archiver.

Le but : demander `done` sur un epic termine l'epic, sans lier son archivage à celui d'une story. Aucun agent nouveau; epicman n'a pas l'outil Agent et rend un appel `Launch:` comme pour checkbot.

## Acceptance Criteria

- AC-EPICDONE-1 : Given un epic dont les stories SUBMITTED passent la Definition of Done, When `rbc:epicman done <epic>` est lancé, Then elles passent à DONE et l'appel `rbc:donebot <epic>` est rendu pour archiver les stories de l'epic puis l'epic, sans `storyman done` par story.
- AC-EPICDONE-2 : Given un epic dont toutes les stories sont déjà dans `__done/` et dont le To do est vide, When `rbc:epicman done <epic>` est lancé, Then l'epic est rangé dans `features/__done/<epic>/` alors qu'aucune story n'est à archiver.
- AC-EPICDONE-3 : Given un epic dont le To do porte une ligne `not-ready`, When `done` est demandé, Then les stories prêtes sont terminées et archivées, l'epic reste en place et le rapport nomme les lignes du To do qui le retiennent.
- AC-EPICDONE-4 : Given un epic archivé, When on lit le projet, Then les chemins sont réécrits, les documents `*.fix.md` sont rangés avec lui et son `<epic>.bulk.md` est supprimé, comme pour l'archivage d'aujourd'hui.
- AC-EPICDONE-5 : Given les cas limites, When ils sont rejoués, Then une story refusée par un fix ouvert reste SUBMITTED et retient l'epic; `Checkbot: green <sha>` absent ou périmé donne un seul `Launch: rbc:checkbot after <paths>` pour tout l'epic; `rbc:storyman done <feature>` sur une story seule archive toujours son epic quand il devient complet; un epic déjà archivé ne change rien.

## Boundaries

Aucune API touchée : prose des agents `epicman` et `donebot`, de la routine et du README, aucun code Go ne change.

## Open Questions & Gaps

- OQ-EPICDONE-1 : `epic done` archive-t-il aussi chaque story DONE de l'epic dans le même appel, ou seulement l'epic une fois ses stories rangées ?
- Proposition : oui, un seul appel `rbc:donebot <epic>` archive les stories DONE puis l'epic.
- Rationale : c'est le défaut observé sur `agent-iteration` (17 stories à ranger une à une) que la story veut supprimer.
- Rloq : true
- Answer:

- OQ-EPICDONE-2 : Un epic dont le To do garde une ligne `not-ready` reste-t-il en place, ou est-il archivé en déplaçant ces lignes ?
- Proposition : il reste en place; seules ses stories terminées sont archivées et le rapport nomme les lignes restantes.
- Rationale : archiver un epic encore vivant perdrait du travail prévu; la règle actuelle de donebot §3 est conservée.
- Rloq : true
- Answer:

- OQ-EPICDONE-3 : Quel agent range l'epic : epicman rend-il un appel `Launch: rbc:donebot <epic>`, ou storyman reçoit-il un mode `done <epic>` ?
- Proposition : epicman rend `Launch: rbc:donebot <epic>` et donebot accepte un epic en cible.
- Rationale : epicman n'a pas l'outil Agent et rend déjà des `Launch:`; donebot est déjà l'agent qui déplace et réécrit les chemins.
- Rloq : false
- Answer: lgtm (storyman)

## Documentation updates

- change §Mode 4 `rbc:epicman done <epic>` in `agents/epicman.md` — why: l'archivage n'est plus laissé à `storyman done`, il rend `Launch: rbc:donebot <epic>`
- change §3 Archive an epic in `agents/donebot.md` — why: l'epic est une cible directe, plus seulement une suite d'archivage de story
- change §Routine étape 8 in `skills/compound-routine/SKILL.md` — why: décrire done par epic comme archivant stories et epic
- change la section done du `README.md` — why: même description, par story et par epic

## Dependencies

Aucune.
