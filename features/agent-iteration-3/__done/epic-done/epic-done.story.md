---
feature: epic-done
epic: agent-iteration-3
infix: EPICDONE
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : `epic done` termine l'epic lui-même

## Story

En tant que Nicolas, je veux que `rbc:epicman done <epic>` mène l'epic jusqu'à son archivage afin de ne plus lancer un `storyman done` par story pour qu'un epic termine dans `features/__done/`.

## Contexte & objectif

`rbc:donebot` reçoit désormais l'epic comme cible directe : un seul appel `rbc:donebot <epic>` archive les stories terminées (avec brainstorm et design file) puis l'epic quand rien ne le retient. Le statut `cancelled` (stories et epics) et le répertoire `__cancelled/` permettent d'abandonner par `rbc:storyman cancel` et `rbc:epicman cancel`, jamais par boss, sans checkbot ni Definition of Done.

## Livré

### Requirements

- R-EPICDONE-01: The story status set adds `cancelled`, carrying `statusDate` only.
- R-EPICDONE-02: The epic gains an optional `status` key, sole value `cancelled`, without `statusDate` nor `commit`.
- R-EPICDONE-03: `Statuses` returns `cancelled` for the epic and nothing for the brainstorm; its doc comment and `frontmatter.archi.md` say so.
- R-EPICDONE-04: `frontmatter.md` §Status sets, §Presence per kind and §Migrate state the new sets, the epic `status` and the `__cancelled/` walk.
- R-EPICDONE-21: `rbc:donebot <name>` resolves the name as an epic or a feature; both is a refusal naming both paths; an archived target changes nothing.
- R-EPICDONE-22: On an epic target, donebot archives each DONE story to `<epic>/__done/` and each cancelled story to `<epic>/__cancelled/`, and names each other story as retaining the epic.
- R-EPICDONE-23: Archiving a story moves its whole directory: brainstorm, design file and its own `*.fix.md`, which stays open.
- R-EPICDONE-24: An epic with no retaining story outside `__future/` and `__chore/`, and an empty To do, is archived to `features/__done/<epic>/` when its `__done/` holds a story, else to `features/__cancelled/<epic>/` with `status: cancelled`.
- R-EPICDONE-25: Archiving an epic, to either destination, rewrites the paths, moves its fix documents and deletes its `<epic>.bulk.md`, as §3 does today.
- R-EPICDONE-26: The epic check runs after every story archive, `rbc:donebot <feature>` included.
- R-EPICDONE-27: Archiving a cancelled story rewrites its epic line to `__cancelled/<story>/<story>.story.md`, status `cancelled`, and moves it to the end of Done in the same edit.
- R-EPICDONE-28: A cancelled feature without epic goes to `features/__cancelled/<feature>/`.
- R-EPICDONE-29: `__cancelled/` is created only when a move goes into it.
- R-EPICDONE-30: The report names the stories archived, archived-despite, retaining the epic, the ignored `__future/` and `__chore/` content, and the epic destination or why it stays.
- R-EPICDONE-31: The donebot description and §Invocation name its callers: `storyman done`, `storyman cancel`, and the caller of a `Launch: rbc:donebot` line.
- R-EPICDONE-41: `epicman done` ends on one `Launch: rbc:donebot <epic>`, followed by the fresh `Checkbot: green <sha>` of its prompt, unless a story is pending checkbot; the archiving no longer goes through `storyman done`.
- R-EPICDONE-42: `epicman done` on an epic with no story to promote still returns the donebot launch; on an archived epic it writes nothing and returns none.
- R-EPICDONE-43: `epicman cancel <epic>` writes `cancelled` on the stories neither DONE nor cancelled, on the epic block and on every To do line, moves those lines to Done, and returns `Launch: rbc:donebot <epic>`.
- R-EPICDONE-44: The index derives `cancelled` from a story under `__cancelled/` or with status `cancelled`; a `cancelled` line without story file stays `cancelled`; Done holds `submitted`, `done` and `cancelled`.
- R-EPICDONE-61: `storyman cancel <story>` writes `cancelled` and `statusDate` on an ACTIVE or READY story, then launches `rbc:donebot <feature>`, without checkbot nor Definition of Done.
- R-EPICDONE-62: `storyman cancel` refuses a DONE, SUBMITTED or LANDED story and writes nothing; on a cancelled story outside `__cancelled/` it launches donebot only.
- R-EPICDONE-63: The storyman mode list and golden rule 2 add `cancel`, which calls `rbc:donebot` only.
- R-EPICDONE-81: `compound-routine` §Routine step 8 and the README done section describe done per story and per epic, and `cancel`.
- R-EPICDONE-82: `__cancelled/` is skipped like `__done/` by every scan of `features/`, the frontmatter walk aside: Go (`internal/bulker`, `internal/harness`) and prose (the excluded folders of boss, the donebot scan, `epicman done`, `storyman resolve <epic>`, the location list of the glossary).

### Acceptance Criteria

- AC-EPICDONE-1 : Given un epic dont les stories SUBMITTED passent la Definition of Done, When `rbc:epicman done <epic>` est lancé, Then elles passent à DONE et un seul appel `rbc:donebot <epic>` est rendu pour archiver les stories de l'epic, chacune avec son brainstorm et son design file, puis l'epic, sans `storyman done` par story.
- AC-EPICDONE-2 : Given un epic dont toutes les stories sont déjà dans `__done/` ou `__cancelled/` et dont le To do est vide, When `rbc:epicman done <epic>` est lancé, Then l'epic est rangé dans `features/__done/<epic>/` alors qu'aucune story n'est à archiver.
- AC-EPICDONE-3 : Given un epic qui garde une story ni DONE ni cancelled, When `done` est demandé, Then les stories terminées sont archivées, l'epic reste en place et le rapport nomme les stories qui le retiennent.
- AC-EPICDONE-4 : Given un epic archivé, When on lit le projet, Then les chemins sont réécrits, les documents `*.fix.md` sont rangés avec lui et son `<epic>.bulk.md` est supprimé, comme pour l'archivage d'aujourd'hui.
- AC-EPICDONE-5 : Given les cas limites, When ils sont rejoués, Then une story refusée par un fix ouvert reste SUBMITTED et retient l'epic; `Checkbot: green <sha>` absent ou périmé donne un seul `Launch: rbc:checkbot after <paths>` pour tout l'epic; `rbc:storyman done <feature>` sur une story seule archive toujours son epic quand il devient complet; un epic déjà archivé ne change rien; les dossiers `__future/` et `__chore/` sont ignorés et le rapport le dit; un epic dont toutes les stories sont `cancelled` et aucune DONE part dans `__cancelled/` avec le statut `cancelled`, même sans `epicman cancel`; un document `*.fix.md` d'une story annulée suit la story et reste ouvert; les liens vers une story annulée d'un epic rangé dans `__done/` pointent dans `__done/<epic>/__cancelled/`.
- AC-EPICDONE-6 : Given une story ou un epic au statut `cancelled`, When l'archivage tourne, Then la story cancelled compte comme terminée pour l'epic, et la story ou l'epic cancelled est déplacé dans `__cancelled/`, répertoire créé seulement quand il y a quelque chose à y mettre; un epic annulé qui compte une story DONE part dans `__done/` avec ses stories annulées, et une feature sans epic annulée part dans `features/__cancelled/<feature>/`.
- AC-EPICDONE-7 : Given une story ou un epic à abandonner, When `rbc:storyman cancel <story>` ou `rbc:epicman cancel <epic>` est lancé, Then le statut `cancelled` est écrit sans checkbot ni Definition of Done, `storyman cancel` est refusé sur une story DONE et sur une story SUBMITTED hors balayage d'un epic, et `epicman cancel` écrit `cancelled` sur les lignes encore au To do et les range dans Fait avec l'epic.

## Boundaries

Aucune API publique touchée. Prose des agents `epicman`, `storyman` et `donebot`, de la routine et du README. Le statut `cancelled` s'ajoute au jeu de statuts des stories validé par `rbc frontmatter` (`go/internal/frontmatter/schema.go`), avec `statusDate` seul; l'epic gagne une clé optionnelle `status`, seule valeur `cancelled`, sans `statusDate` ni `commit`.

Tout scan de `features/`, Go (`internal/bulker`, `internal/harness`) comme agents, saute `__cancelled/` comme `__done/`, sauf le parcours du frontmatter qui continue de le vérifier.

## Décisions

- 2026-12-12 — un seul appel `rbc:donebot <epic>` archive les stories terminées puis l'epic; `epicman` n'a pas l'outil Agent et rend `Launch: rbc:donebot <epic>`. Why: ne plus lier l'archivage de l'epic à celui d'une story.
- 2026-12-12 — `cancel` appartient à `storyman` et `epicman`, jamais à boss; ni checkbot ni Definition of Done. Why: annuler n'est pas livrer.
- 2026-12-12 — un epic annulé qui compte une story DONE part dans `__done/`, sinon dans `__cancelled/`. Why: le travail livré reste dans l'historique des livraisons.

## Documentation updates

- changed le mode `cancel` et §Mode 4 `done` in `agents/epicman.md` et `agents/storyman.md`
- changed §3 Archive an epic in `agents/donebot.md`
- changed `go/internal/frontmatter/schema.go` et `references/frontmatter.md`
- changed §Routine étape 8 et §Agents in `skills/compound-routine/SKILL.md`, la section done du `README.md`
- changed `skills/compound-routine/references/ubiquitous-language.md`, `agents/boss.md`
- changed `go/internal/frontmatter/frontmatter.archi.md`
